package m8

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/feishu"
	"github.com/zhangzongchu2019/dingwei/internal/fileservice"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/inboundimage"
	"github.com/zhangzongchu2019/dingwei/internal/inboundpost"
	"github.com/zhangzongchu2019/dingwei/internal/model"
)

// Second-slice Feishu inbound post orchestration (S-FEISHU-IMAGE-SLICE2).
//
// A post (rich text) message is decomposed into ordered text runs and image
// positions. The extracted text routes through the existing chain exactly like
// pure text (selector included); each image position follows the first-slice
// private chain. One immutable manifest is published once and dispatched once;
// partial failures keep the text and mark the failed positions explicitly. The
// post flag is default-off and requires the first-slice flag; nothing here opens
// a new route or weakens any original gate.

const (
	feishuPostRefuseGroup   = "请私聊发送文字或图片"
	feishuPostRefuseCommand = "控制命令请纯文字发送，本条未执行"
	feishuPostRefuseParse   = "无法解析该富文本消息，请改用纯文字或单张图片重发"
	feishuPostRefuseMany    = "图片数量超出限制，请减少后重发"

	feishuPostTotalBudget   = 120 * time.Second
	feishuPostTotalBytes    = 10 << 20
	feishuPostProcessPositions = inboundpost.ProcessPositions
)

// dispatchFeishuInboundPost handles a recognized post shape. Group posts and
// control-command posts are refused with no download; text-only posts re-enter
// the text chain; image posts are durably accepted then processed async.
func (h *Hub) dispatchFeishuInboundPost(ctx context.Context, msg model.Message) (model.PrefixDispatchResult, bool, error) {
	reply := func(s string) (model.PrefixDispatchResult, bool, error) {
		return model.PrefixDispatchResult{Matched: true, Reply: s}, true, nil
	}
	if msg.ChatType != model.ChatPersonal {
		return reply(feishuPostRefuseGroup)
	}
	if msg.FeishuMsgID == "" {
		return reply(feishuImageRefuseRich)
	}
	proof, ok := feishuImageProof(msg)
	if !ok {
		h.feishuImageDenyAudit("feishu_post_proof")
		return reply(feishuImageRefuseIdentity)
	}
	post, err := inboundpost.Parse(msg.Content, h.FeishuPostPreferredLocale)
	if err != nil {
		if errors.Is(err, inboundpost.ErrTooManyImages) {
			return reply(feishuPostRefuseMany)
		}
		return reply(feishuPostRefuseParse)
	}
	u, ok := h.newPlatformFeishuUser(ctx, msg)
	if !ok || u == nil {
		return reply("你的账号未绑定或已停用，无法投递消息")
	}
	if u.State != identity.UserActive {
		return reply("你的账号已停用，无法投递消息")
	}
	if h.feishuPostIsControlCommand(ctx, msg, post.PureText()) {
		return reply(feishuPostRefuseCommand)
	}
	bs, fc := h.feishuMediaBindings(), h.feishuMediaFiles()
	if bs == nil || fc == nil || h.FeishuImageTokens == nil || h.FeishuImageNoticeSender == nil {
		return reply(feishuImageUnavailable)
	}
	now := h.now().UTC()
	// Text-only post (D-6, R2 F-FIS2-01): the same (bot,message) arbitration
	// lifecycle as image posts — accept a terminal empty-parts binding, then
	// close out dispatch without a descriptor. Never a direct re-entry bypass.
	if len(post.Images) == 0 {
		return h.dispatchFeishuInboundTextPost(ctx, msg, post, proof, bs, now)
	}
	b := identity.MediaBinding{
		ID: identity.ContactRandom(), BotChannelID: msg.BotChannelID, MessageID: msg.FeishuMsgID,
		ImageKey: "", Kind: "post", TextContent: post.Template(), PartsJSON: feishuPostSkeleton(post),
		Tenant: proof.Tenant, SenderOpenID: msg.SenderOpenID, AppID: proof.App, ContentSHA: proof.ContentSHA,
		Expires: now.Add(fileservice.FeishuMediaRetention),
	}
	created, err := bs.AcceptMediaBinding(ctx, b, now)
	if err != nil {
		return model.PrefixDispatchResult{}, true, err
	}
	if !created {
		return h.feishuPostReplayMatrix(ctx, bs, b.BotChannelID, b.MessageID)
	}
	h.enqueueFeishuImageJob(b)
	return reply(feishuImageAcceptAck)
}

// dispatchFeishuInboundTextPost runs the zero-image post through the unified
// arbitration: Accept (kind=post, empty parts skeleton) -> synchronous terminal
// Complete (one immutable empty-parts manifest) -> stored -> close-out dispatch
// with no descriptor. A replay hits the cross-shape matrix on the existing row.
func (h *Hub) dispatchFeishuInboundTextPost(ctx context.Context, msg model.Message, post inboundpost.Post, proof *model.FeishuAccountProof, bs feishuMediaBindingStore, now time.Time) (model.PrefixDispatchResult, bool, error) {
	b := identity.MediaBinding{
		ID: identity.ContactRandom(), BotChannelID: msg.BotChannelID, MessageID: msg.FeishuMsgID,
		ImageKey: "", Kind: "post", TextContent: post.Template(), PartsJSON: feishuPostSkeleton(post),
		Tenant: proof.Tenant, SenderOpenID: msg.SenderOpenID, AppID: proof.App, ContentSHA: proof.ContentSHA,
		Expires: now.Add(fileservice.FeishuMediaRetention),
	}
	created, err := bs.AcceptMediaBinding(ctx, b, now)
	if err != nil {
		return model.PrefixDispatchResult{}, true, err
	}
	if !created {
		return h.feishuPostReplayMatrix(ctx, bs, b.BotChannelID, b.MessageID)
	}
	payload, err := inboundimage.ParseParts(b.PartsJSON)
	if err != nil {
		return model.PrefixDispatchResult{}, true, err
	}
	asset := feishuPostTerminalAsset(b, payload.Source, payload.Locale, make([]inboundimage.ManifestPart, 0), 0)
	if err := bs.CompleteMediaBinding(ctx, b.ID, asset, now); err != nil {
		return model.PrefixDispatchResult{}, true, err
	}
	h.enqueueFeishuImageJob(b)
	return model.PrefixDispatchResult{Matched: true, Reply: feishuImageAcceptAck}, true, nil
}

// feishuPostReplayMatrix is the unified cross-shape replay matrix (R2): the
// lookup is by (bot,message) regardless of image_key; the existing row alone
// decides the outcome and the replay content is never downloaded or dispatched.
func (h *Hub) feishuPostReplayMatrix(ctx context.Context, bs feishuMediaBindingStore, botChannelID, messageID string) (model.PrefixDispatchResult, bool, error) {
	reply := func(s string) (model.PrefixDispatchResult, bool, error) {
		return model.PrefixDispatchResult{Matched: true, Reply: s}, true, nil
	}
	existing, e := bs.MediaBindingByMessageID(ctx, botChannelID, messageID)
	if e != nil {
		return model.PrefixDispatchResult{}, true, e
	}
	if existing == nil {
		return model.PrefixDispatchResult{}, true, identity.ErrMediaState
	}
	switch existing.State {
	case "dispatched":
		return model.PrefixDispatchResult{Matched: true}, true, nil
	case "failed":
		return reply(feishuImageFailedNotice)
	case "expired":
		return reply(feishuImageExpiredNotice)
	default:
		h.enqueueFeishuImageJob(*existing)
		return reply(feishuImageAcceptAck)
	}
}

// feishuPostTerminalAsset builds the one immutable terminal manifest/parts pair
// (shared by the download path and the zero-image synchronous completion).
func feishuPostTerminalAsset(cur identity.MediaBinding, source, locale string, parts []inboundimage.ManifestPart, total int64) identity.MediaAsset {
	manifest := inboundimage.ManifestV2{
		V: inboundimage.ManifestVersionV2, BotChannelID: cur.BotChannelID, AppID: cur.AppID,
		Tenant: cur.Tenant, SenderOpenID: cur.SenderOpenID, MessageID: cur.MessageID,
		EventID: "", ContentSHA: cur.ContentSHA, TextSHA: inboundimage.TextSHA(inboundpost.StripMarkers(cur.TextContent)),
		Source: source, Locale: locale, Parts: parts,
	}
	return identity.MediaAsset{
		Kind: "post", ManifestSHA: manifest.SHA(), Size: total,
		ManifestJSON: string(manifest.CanonicalJSON()),
		PartsJSON:    inboundimage.PartsJSON(inboundimage.PostParts{Source: source, Locale: locale, Parts: parts}),
	}
}

func feishuPostSkeleton(post inboundpost.Post) string {
	parts := make([]inboundimage.ManifestPart, 0, len(post.Images))
	for _, img := range post.Images {
		parts = append(parts, inboundimage.ManifestPart{Position: img.Position, ImageKey: img.ImageKey, Status: "pending"})
	}
	return inboundimage.PartsJSON(inboundimage.PostParts{Source: post.Source, Locale: post.Locale, Parts: parts})
}

// feishuPostIsControlCommand probes the explicit command surface with the same
// pure parsers the dispatch chain uses (zero execution). Session selectors are
// routing, not commands, and are excluded. Contextual aggregate-review keywords
// are not probed: their source checks run identically on the post text.
func (h *Hub) feishuPostIsControlCommand(ctx context.Context, msg model.Message, text string) bool {
	stripped := h.stripLeadingBotMentions(msg.BotChannelID, text)
	if _, _, ok := parseNewPlatformCommand(stripped); ok {
		return true
	}
	if _, ok := parseConsoleLoginCommand(stripped); ok {
		return true
	}
	if _, _, _, ok := parseSyncCommand(stripped); ok {
		return true
	}
	if _, _, ok := parseApplyKeyCommand(stripped); ok {
		return true
	}
	if _, _, _, ok := parseTerminalInputCommand(stripped); ok {
		return true
	}
	if _, _, ok := parseViewUnlockV2Command(stripped); ok {
		return true
	}
	if _, _, ok := parseMirrorCommand(stripped); ok {
		return true
	}
	switch strings.TrimSpace(stripped) {
	case "#在线", "#roster", "#清单":
		return true
	}
	if member, _, body, ok := h.parseMemberMention(msg.BotChannelID, text); ok {
		if target, err := h.resolveMemberByName(ctx, member); err == nil && target.OwnerKey == secOpsOwnerKey &&
			strings.HasPrefix(strings.TrimSpace(body), secOpsKeyword) {
			return true
		}
	}
	if h.Repo != nil {
		if routes, err := h.Repo.ListSystemRoutes(ctx); err == nil {
			for _, route := range routes {
				if strings.HasPrefix(stripped, route.Keyword) {
					return true
				}
			}
		}
		if rules, err := h.Repo.ListL1DecisionRules(ctx); err == nil {
			for _, rule := range rules {
				if !strings.HasPrefix(rule.ID, "l1_command_") {
					continue
				}
				if matched, err := h.l1RuleMatches(ctx, rule, msg, text); err == nil && matched {
					return true
				}
			}
		}
	}
	return false
}

// feishuPostDownloadAndStore resolves every image position under bounded budgets,
// then publishes one immutable manifest. Part failures never abort the others;
// the same image_key shares one download but counts per position.
func (h *Hub) feishuPostDownloadAndStore(ctx context.Context, bs feishuMediaBindingStore, cur identity.MediaBinding) {
	now := h.now().UTC()
	if !cur.Expires.After(now) {
		_ = bs.MarkMediaTerminal(ctx, cur.ID, "expired", now)
		h.feishuImageNotice(ctx, cur, feishuImageExpiredNotice)
		return
	}
	fc := h.feishuMediaFiles()
	if fc == nil || h.FeishuImageTokens == nil {
		return
	}
	payload, err := inboundimage.ParseParts(cur.PartsJSON)
	if err != nil {
		_ = bs.MarkMediaTerminal(ctx, cur.ID, "failed", h.now().UTC())
		h.feishuImageNotice(ctx, cur, feishuImageFailedNotice)
		return
	}
	skeleton := payload.Parts
	budget, cancel := context.WithTimeout(ctx, feishuPostTotalBudget)
	defer cancel()
	type resolved struct {
		asset inboundimage.ManifestPart
		bytes []byte
	}
	cache := map[string]resolved{}
	parts := make([]inboundimage.ManifestPart, 0, len(skeleton))
	var total int64
	var storedCount int
	for _, sk := range skeleton {
		part := inboundimage.ManifestPart{Position: sk.Position, ImageKey: sk.ImageKey, Status: inboundimage.PartFailed}
		if sk.Position > feishuPostProcessPositions {
			part.Reason = inboundimage.ReasonOverCap
			parts = append(parts, part)
			continue
		}
		if budget.Err() != nil {
			part.Reason = inboundimage.ReasonBudgetExceeded
			parts = append(parts, part)
			continue
		}
		if r, ok := cache[sk.ImageKey]; ok {
			// Shared download: reuse bytes, but count position and budget again.
			if r.asset.Status == inboundimage.PartStored && total+r.asset.Size <= feishuPostTotalBytes {
				part = r.asset
				part.Position = sk.Position
				total += part.Size
				storedCount++
			} else if r.asset.Status == inboundimage.PartStored {
				part.Reason = inboundimage.ReasonOverBudget
			} else {
				part.Reason = r.asset.Reason
			}
			parts = append(parts, part)
			continue
		}
		partCur := cur
		partCur.ImageKey = sk.ImageKey
		b, media, width, height, derr := h.feishuImageDownload(budget, partCur)
		if derr != nil {
			part.Reason = feishuPostDownloadReason(derr)
			cache[sk.ImageKey] = resolved{asset: part}
			parts = append(parts, part)
			continue
		}
		if total+int64(len(b)) > feishuPostTotalBytes {
			part.Reason = inboundimage.ReasonOverBudget
			cache[sk.ImageKey] = resolved{asset: part}
			parts = append(parts, part)
			continue
		}
		receipt, perr := h.feishuImagePut(budget, fc, cur.Tenant, b)
		if perr != nil {
			part.Reason = inboundimage.ReasonUnavailable
			cache[sk.ImageKey] = resolved{asset: part}
			parts = append(parts, part)
			continue
		}
		if receipt.SHA != inboundimage.AssetSHA(b) || receipt.Size != int64(len(b)) ||
			receipt.Media != media || receipt.Width != width || receipt.Height != height {
			part.Reason = inboundimage.ReasonMismatch
			cache[sk.ImageKey] = resolved{asset: part}
			parts = append(parts, part)
			continue
		}
		part = inboundimage.ManifestPart{
			Position: sk.Position, ImageKey: sk.ImageKey, Status: inboundimage.PartStored,
			AssetSHA: receipt.SHA, FileID: receipt.FileID, Media: media, Width: width, Height: height, Size: receipt.Size,
		}
		cache[sk.ImageKey] = resolved{asset: part, bytes: b}
		total += part.Size
		storedCount++
		parts = append(parts, part)
	}
	// All positions failed and no text: terminal, never dispatch an empty claim.
	if storedCount == 0 && strings.TrimSpace(inboundpost.StripMarkers(cur.TextContent)) == "" {
		_ = bs.MarkMediaTerminal(ctx, cur.ID, "failed", h.now().UTC())
		h.feishuImageNotice(ctx, cur, feishuPostConsolidatedNotice(parts))
		return
	}
	asset := feishuPostTerminalAsset(cur, payload.Source, payload.Locale, parts, total)
	if err := bs.CompleteMediaBinding(ctx, cur.ID, asset, h.now().UTC()); err != nil {
		if errors.Is(err, identity.ErrMediaBindingConflict) {
			_ = bs.MarkMediaTerminal(ctx, cur.ID, "failed", h.now().UTC())
			h.feishuImageNotice(ctx, cur, feishuImageMismatchNotice)
		}
		return
	}
	cur.State = "stored"
	cur.ManifestSHA, cur.ManifestJSON, cur.PartsJSON, cur.Size = asset.ManifestSHA, asset.ManifestJSON, asset.PartsJSON, asset.Size
	h.feishuPostDispatch(ctx, bs, cur)
}

// feishuPostDispatch establishes exactly one delivery through the routing chain.
// The body is the persisted template with terminal placeholders; the descriptor
// carries the stored parts for a v2 seat (or unsupported placeholders for v1).
func (h *Hub) feishuPostDispatch(ctx context.Context, bs feishuMediaBindingStore, cur identity.MediaBinding) {
	now := h.now().UTC()
	if !cur.Expires.After(now) {
		_ = bs.MarkMediaTerminal(ctx, cur.ID, "expired", now)
		h.feishuImageNotice(ctx, cur, feishuImageExpiredNotice)
		return
	}
	if id := h.feishuImageExistingDelivery(ctx, cur); id != "" {
		_ = bs.MarkMediaDispatched(ctx, cur.ID, id, now)
		return
	}
	payload, err := inboundimage.ParseParts(cur.PartsJSON)
	if err != nil {
		return
	}
	parts := payload.Parts
	placeholders := map[int]string{}
	descParts := []feishuMediaDescriptorPart{}
	for _, p := range parts {
		if p.Status == inboundimage.PartStored {
			placeholders[p.Position] = feishuPostSuccessPlaceholder(p.Position, p.Media, p.Width, p.Height)
			descParts = append(descParts, feishuMediaDescriptorPart{
				Position: p.Position, AssetID: p.AssetSHA, AssetSHA: p.AssetSHA,
				Media: p.Media, Width: p.Width, Height: p.Height, Size: p.Size,
			})
		} else {
			placeholders[p.Position] = feishuPostFailedPlaceholder(p.Position, p.Reason)
		}
	}
	body := inboundpost.RenderTemplate(cur.TextContent, placeholders)
	msg := feishuImageDispatchMessage(cur, body)
	ctx = withFeishuJournalMessageType(ctx, firstNonEmpty(cur.Kind, "post"))
	var desc *feishuMediaDescriptor
	if len(descParts) > 0 {
		desc = &feishuMediaDescriptor{ManifestSHA: cur.ManifestSHA, ExpiresAt: cur.Expires, IsPost: true, Parts: descParts, Template: cur.TextContent}
		ctx = context.WithValue(ctx, feishuMediaDescriptorContextKey{}, desc)
	}
	result, err := h.Dispatch(ctx, msg, body)
	if err != nil {
		return
	}
	if result.Reply != "" && !strings.HasPrefix(result.Reply, "已受理 #") {
		_ = bs.MarkMediaTerminal(ctx, cur.ID, "failed", h.now().UTC())
		h.feishuImageNotice(ctx, cur, result.Reply)
		return
	}
	for i := 0; i < 5; i++ {
		if id := h.feishuImageExistingDelivery(ctx, cur); id != "" {
			_ = bs.MarkMediaDispatched(ctx, cur.ID, id, h.now().UTC())
			if desc != nil && desc.outcome.unsupported {
				h.feishuImageNotice(ctx, cur, feishuImageUnsupportedPlaceholder)
			} else if hasFailedPart(parts) {
				h.feishuImageNotice(ctx, cur, feishuPostConsolidatedNotice(parts))
			}
			return
		}
		select {
		case <-time.After(200 * time.Millisecond):
		case <-ctx.Done():
			return
		}
	}
}

func hasFailedPart(parts []inboundimage.ManifestPart) bool {
	for _, p := range parts {
		if p.Status == inboundimage.PartFailed {
			return true
		}
	}
	return false
}

func feishuPostSuccessPlaceholder(pos int, media string, width, height int) string {
	label := "PNG"
	if media == "image/jpeg" {
		label = "JPEG"
	}
	return fmt.Sprintf("[飞书图片%d，%s，%d×%d，随本条输入提供]", pos, label, width, height)
}

func feishuPostUnsupportedPlaceholder(pos int) string {
	return fmt.Sprintf("[飞书图片%d未提供：该席位驱动不支持图片输入，请升级或发送文字说明]", pos)
}

func feishuPostFailedPlaceholder(pos int, reason string) string {
	return fmt.Sprintf("[飞书图片%d未提供：%s]", pos, feishuPostReasonText(reason))
}

func feishuPostReasonText(reason string) string {
	switch reason {
	case inboundimage.ReasonOverCap:
		return "超出每条4张图片限制"
	case inboundimage.ReasonOverBudget:
		return "超出每条10MiB总量限制"
	case inboundimage.ReasonTooLarge:
		return "超过单张5MiB限制"
	case inboundimage.ReasonFormat:
		return "仅支持PNG/JPEG"
	case inboundimage.ReasonDimensions:
		return "尺寸不符合要求（每边不少于10像素）"
	case inboundimage.ReasonTruncated, inboundimage.ReasonDecode:
		return "图片文件损坏"
	case inboundimage.ReasonForbidden, inboundimage.ReasonNotFound, inboundimage.ReasonBadRequest:
		return "图片未提供给Agent，请重发或联系机器人管理员"
	case inboundimage.ReasonMismatch:
		return "图片内容与原消息不符"
	case inboundimage.ReasonUnavailable:
		return "图片服务暂不可用"
	case "expired":
		return "图片资源已过期，请发送方重发"
	case "unsupported":
		return "该席位驱动不支持图片输入，请升级或发送文字说明"
	case "integrity":
		return "图片校验失败，请发送方重发"
	case "frame_budget":
		return "超出单轮输入预算，请发送方分条发送"
	default:
		return "暂未取到图片，请稍后重发"
	}
}

func feishuPostDownloadReason(err error) string {
	var se *feishu.ResourceStatusError
	switch {
	case errors.As(err, &se) && se.Code == 403:
		return inboundimage.ReasonForbidden
	case errors.As(err, &se) && se.Code == 404:
		return inboundimage.ReasonNotFound
	case errors.As(err, &se) && se.Code == 400:
		return inboundimage.ReasonBadRequest
	case errors.Is(err, feishu.ErrResourceTooLarge) || errors.Is(err, inboundimage.ErrSize):
		return inboundimage.ReasonTooLarge
	case errors.Is(err, inboundimage.ErrFormat):
		return inboundimage.ReasonFormat
	case errors.Is(err, inboundimage.ErrDimensions):
		return inboundimage.ReasonDimensions
	case errors.Is(err, inboundimage.ErrTruncated):
		return inboundimage.ReasonTruncated
	case errors.Is(err, inboundimage.ErrDecode):
		return inboundimage.ReasonDecode
	default:
		return inboundimage.ReasonFetchFailed
	}
}

func feishuPostConsolidatedNotice(parts []inboundimage.ManifestPart) string {
	var failed []string
	for _, p := range parts {
		if p.Status == inboundimage.PartFailed {
			failed = append(failed, fmt.Sprintf("第%d张（%s）", p.Position, feishuPostReasonText(p.Reason)))
		}
	}
	if len(failed) == 0 {
		return feishuImageFailedNotice
	}
	return "以下图片未提供给Agent：" + strings.Join(failed, "、") + "。文字已送达，请重发缺图或联系机器人管理员"
}
