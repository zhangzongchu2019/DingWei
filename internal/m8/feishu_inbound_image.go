package m8

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/feishu"
	"github.com/zhangzongchu2019/dingwei/internal/fileservice"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/inboundimage"
	"github.com/zhangzongchu2019/dingwei/internal/inboundpost"
	"github.com/zhangzongchu2019/dingwei/internal/model"
)

// First-slice Feishu inbound image orchestration (S-FEISHU-IMAGE-SLICE1).
//
// Scope: one owner private-chat single-image message from the authenticated
// native WS ingress. Acceptance is a durable pending binding row; download,
// validation and private storage run in bounded async workers (never in the
// SDK callback or the main FIFO); dispatch reuses the existing routing chain
// exactly once with a system placeholder text. Reply-channel images keep the
// baseline text hard gates untouched. The feature flag is default-off; nothing
// here opens FR1, default rules or any outbound path.
//
// The capability negotiation (feishu_image_input_v1) and byte transport to the
// seat are later slices; this slice never sends image bytes to a helper and
// never claims a model has seen an image.

const (
	feishuImageAcceptAck      = "已受理图片，正在处理，结果将另行反馈。"
	feishuImageRefuseRich     = "请私聊发送单张 PNG/JPEG 图片"
	feishuImageRefuseIdentity = "无法确认消息来源，图片未受理"
	feishuImageUnavailable    = "图片服务暂不可用，请稍后重发或发送文字说明"
	feishuImageFailedNotice   = "图片未提供给Agent，请重发或联系机器人管理员"
	feishuImageExpiredNotice  = "图片已过期，请作为新消息重发"
	feishuImageMismatchNotice = "图片内容与原消息不符，请重发"

	feishuImageWorkers          = 2
	feishuImageDownloadAttempts = 3
	feishuImageDownloadBudget   = 30 * time.Second
	feishuImagePutAttempts      = 3
	feishuImagePutBudget        = 15 * time.Second
	feishuImageReconcileEvery   = 30 * time.Second
	feishuImageRecoveryBatch    = 100
)

// feishuMediaBindingStore is the narrow durable binding surface (PG identity
// store). A missing implementation fails closed, never a memory fallback.
type feishuMediaBindingStore interface {
	AcceptMediaBinding(context.Context, identity.MediaBinding, time.Time) (bool, error)
	CompleteMediaBinding(context.Context, string, identity.MediaAsset, time.Time) error
	MarkMediaDispatched(context.Context, string, string, time.Time) error
	MarkMediaTerminal(context.Context, string, string, time.Time) error
	MediaBindingByMessage(context.Context, string, string, string) (*identity.MediaBinding, error)
	MediaBindingByMessageID(context.Context, string, string) (*identity.MediaBinding, error)
	MediaBindingByDelivery(context.Context, string) (*identity.MediaBinding, error)
	RecoverableMediaBindings(context.Context, time.Time, int) ([]identity.MediaBinding, error)
}

// FeishuResourceTokenSource supplies the per-bot tenant_access_token used only
// for the official inbound resource download. Implemented by feishu.MultiGateway.
type FeishuResourceTokenSource interface {
	ResourceToken(ctx context.Context, botChannelID string) (string, error)
}

func (h *Hub) feishuMediaBindings() feishuMediaBindingStore {
	if h.Identity == nil {
		return nil
	}
	s, _ := h.Identity.Store.(feishuMediaBindingStore)
	return s
}

func (h *Hub) feishuMediaFiles() feishuMediaFileClient {
	c, _ := h.fileIssuer.(feishuMediaFileClient)
	return c
}

// feishuTextContent mirrors worker extractText: an object with a string text
// or content field is ordinary text and keeps the baseline path untouched.
func feishuTextContent(content string) bool {
	var obj map[string]json.RawMessage
	if json.Unmarshal([]byte(content), &obj) != nil {
		return false
	}
	for _, key := range []string{"text", "content"} {
		if raw, ok := obj[key]; ok {
			var s string
			if json.Unmarshal(raw, &s) == nil {
				return true
			}
		}
	}
	return false
}

// feishuImageProof reconstructs the adapter-verified native identity exactly
// like the contact channel: the persisted contact proof is authoritative; the
// in-memory account proof is the live fallback. Body-supplied metadata never
// reaches either field.
func feishuImageProof(msg model.Message) (*model.FeishuAccountProof, bool) {
	p := msg.FeishuAccount
	if cp := msg.FeishuContact; cp != nil {
		digest := identity.ContactDigest(msg.Content)
		expected := cp.StoredContentSHA
		if msg.SensitiveContent != "" {
			expected = cp.ContentSHA
		}
		if digest != expected {
			return nil, false
		}
		p = &model.FeishuAccountProof{Verified: cp.Verified, Bot: cp.Bot, App: cp.App, Tenant: cp.Tenant, SenderTenant: cp.SenderTenant, Subject: cp.Subject, SenderType: cp.SenderType, MessageID: cp.MessageID, ContentSHA: digest}
	}
	if p == nil || !p.Verified || msg.ChatType != model.ChatPersonal {
		return nil, false
	}
	digest := sha256.Sum256([]byte(msg.Content))
	if p.Bot != msg.BotChannelID || p.App == "" || p.Subject == "" || p.Subject != msg.SenderOpenID ||
		p.MessageID != msg.ID || p.Tenant == "" || p.Tenant != p.SenderTenant || p.SenderType != "user" ||
		p.ContentSHA != hex.EncodeToString(digest[:]) {
		return nil, false
	}
	return p, true
}

// feishuImageDenyAudit emits the minimal isolation deny record at the proof
// gate: timestamp, domain (identity per gate convention) and a closed-set
// reason code. It never carries image_key, file_id, message_id or content.
func (h *Hub) feishuImageDenyAudit(reason string) {
	at := h.now().UTC()
	if h.FeishuImageOnDeny != nil {
		h.FeishuImageOnDeny(at, "identity", reason)
		return
	}
	log.Printf("tenant_deny domain=identity reason=%s at=%s", reason, at.Format(time.RFC3339Nano))
}

// dispatchFeishuInboundImage is hooked after the clarification reply gate and
// before the control-task enqueue. With the flag off it is a zero-change
// passthrough. Recognized single images are durably accepted before any
// network work; every other rich content is an explicit refusal, never a
// silent drop into the LLM route.
func (h *Hub) dispatchFeishuInboundImage(ctx context.Context, msg model.Message, text string) (model.PrefixDispatchResult, bool, error) {
	if !h.FeishuInboundImageEnabled || msg.IngressProvenance != model.IngressFeishuWSAuthenticated || msg.Direction != model.DirectionIn {
		return model.PrefixDispatchResult{}, false, nil
	}
	// Reply-channel images (R9/clarification/FR1/return-address) keep the
	// baseline path and their original text hard gates; this slice never
	// intercepts them.
	if msg.FeishuReply != nil || feishuTextContent(msg.Content) {
		return model.PrefixDispatchResult{}, false, nil
	}
	reply := func(s string) (model.PrefixDispatchResult, bool, error) {
		return model.PrefixDispatchResult{Matched: true, Reply: s}, true, nil
	}
	imageKey, err := inboundimage.ParseImageContent(msg.Content)
	if err != nil || msg.ChatType != model.ChatPersonal || msg.FeishuMsgID == "" {
		// Not a native single image: try the second-slice post path before the
		// rich refusal. The post flag requires the image flag (guarded above).
		if h.FeishuInboundPostEnabled && inboundpost.LooksLikePost(msg.Content) {
			return h.dispatchFeishuInboundPost(ctx, msg)
		}
		return reply(feishuImageRefuseRich)
	}
	proof, ok := feishuImageProof(msg)
	if !ok {
		h.feishuImageDenyAudit("feishu_image_proof")
		return reply(feishuImageRefuseIdentity)
	}
	u, ok := h.newPlatformFeishuUser(ctx, msg)
	if !ok || u == nil {
		return reply("你的账号未绑定或已停用，无法投递消息")
	}
	if u.State != identity.UserActive {
		return reply("你的账号已停用，无法投递消息")
	}
	bs, fc := h.feishuMediaBindings(), h.feishuMediaFiles()
	if bs == nil || fc == nil || h.FeishuImageTokens == nil || h.FeishuImageNoticeSender == nil {
		return reply(feishuImageUnavailable)
	}
	now := h.now().UTC()
	b := identity.MediaBinding{
		ID: identity.ContactRandom(), BotChannelID: msg.BotChannelID, MessageID: msg.FeishuMsgID,
		ImageKey: imageKey, Tenant: proof.Tenant, SenderOpenID: msg.SenderOpenID,
		AppID: proof.App, ContentSHA: proof.ContentSHA, Expires: now.Add(fileservice.FeishuMediaRetention),
	}
	created, err := bs.AcceptMediaBinding(ctx, b, now)
	if err != nil {
		// Transient persistence failure: the same durable inbound event retries
		// with the same message identity; never a new ID.
		return model.PrefixDispatchResult{}, true, err
	}
	if !created {
		existing, e := bs.MediaBindingByMessage(ctx, b.BotChannelID, b.MessageID, b.ImageKey)
		if e != nil {
			return model.PrefixDispatchResult{}, true, e
		}
		if existing == nil {
			// R2 cross-shape replay: the message may already hold a post row
			// (image_key ''); the unified lookup hits it and the matrix applies.
			existing, e = bs.MediaBindingByMessageID(ctx, b.BotChannelID, b.MessageID)
			if e != nil {
				return model.PrefixDispatchResult{}, true, e
			}
		}
		if existing == nil {
			return model.PrefixDispatchResult{}, true, identity.ErrMediaState
		}
		switch existing.State {
		case "dispatched":
			// A bound delivery is never re-sent; replay stays silent.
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
	h.enqueueFeishuImageJob(b)
	return reply(feishuImageAcceptAck)
}

// enqueueFeishuImageJob runs one binding through the bounded worker pool:
// two global workers, one per sender, deduplicated by binding ID so a replay
// or reconcile never doubles the work.
func (h *Hub) enqueueFeishuImageJob(b identity.MediaBinding) {
	h.feishuImageMu.Lock()
	if h.feishuImageInflight == nil {
		h.feishuImageInflight = map[string]bool{}
	}
	if h.feishuImageInflight[b.ID] {
		h.feishuImageMu.Unlock()
		return
	}
	if h.feishuImageSem == nil {
		h.feishuImageSem = make(chan struct{}, feishuImageWorkers)
	}
	if h.feishuImageSenderLocks == nil {
		h.feishuImageSenderLocks = map[string]*sync.Mutex{}
	}
	key := b.BotChannelID + "\x00" + b.SenderOpenID
	lock := h.feishuImageSenderLocks[key]
	if lock == nil {
		lock = &sync.Mutex{}
		h.feishuImageSenderLocks[key] = lock
	}
	sem := h.feishuImageSem
	h.feishuImageInflight[b.ID] = true
	h.feishuImageMu.Unlock()
	started := h.backgroundWork("owned", func() {
		defer func() {
			h.feishuImageMu.Lock()
			delete(h.feishuImageInflight, b.ID)
			h.feishuImageMu.Unlock()
		}()
		select {
		case sem <- struct{}{}:
			defer func() { <-sem }()
		case <-h.lifetime().ctx.Done():
			return
		}
		lock.Lock()
		defer lock.Unlock()
		h.processFeishuImageBinding(h.lifetime().ctx, b)
	})
	if !started {
		h.feishuImageMu.Lock()
		delete(h.feishuImageInflight, b.ID)
		h.feishuImageMu.Unlock()
	}
}

func (h *Hub) processFeishuImageBinding(ctx context.Context, b identity.MediaBinding) {
	bs := h.feishuMediaBindings()
	if bs == nil || ctx.Err() != nil {
		return
	}
	cur, err := bs.MediaBindingByMessage(ctx, b.BotChannelID, b.MessageID, b.ImageKey)
	if err != nil || cur == nil {
		return
	}
	switch cur.State {
	case "pending":
		if cur.Kind == "post" {
			h.feishuPostDownloadAndStore(ctx, bs, *cur)
		} else {
			h.feishuImageDownloadAndStore(ctx, bs, *cur)
		}
	case "stored":
		if cur.Kind == "post" {
			h.feishuPostDispatch(ctx, bs, *cur)
		} else {
			h.feishuImageDispatch(ctx, bs, *cur)
		}
	}
}

// feishuImageDownload fetches the resource with bounded attempts and a hard
// total budget. Permanent refusals (403/404/400, policy violations) are never
// retried; network/429/5xx back off and respect a bounded Retry-After.
func (h *Hub) feishuImageDownload(ctx context.Context, cur identity.MediaBinding) ([]byte, string, int, int, error) {
	dl := feishu.ResourceDownloader{}
	if h.FeishuImageDownloader != nil {
		dl = *h.FeishuImageDownloader
	}
	budget, cancel := context.WithTimeout(ctx, feishuImageDownloadBudget)
	defer cancel()
	var lastErr error
	for attempt := 0; attempt < feishuImageDownloadAttempts; attempt++ {
		if attempt > 0 {
			wait := time.Duration(1<<uint(attempt-1)) * time.Second
			var se *feishu.ResourceStatusError
			if errors.As(lastErr, &se) && se.RetryAfter > 0 {
				wait = se.RetryAfter
			}
			select {
			case <-time.After(wait):
			case <-budget.Done():
				return nil, "", 0, 0, lastErr
			}
		}
		token, err := h.FeishuImageTokens.ResourceToken(budget, cur.BotChannelID)
		if err != nil {
			lastErr = err
			continue
		}
		b, media, width, height, err := dl.DownloadImage(budget, cur.MessageID, cur.ImageKey, token)
		if err == nil {
			return b, media, width, height, nil
		}
		lastErr = err
		var se *feishu.ResourceStatusError
		if errors.As(err, &se) && (se.Code == 400 || se.Code == 403 || se.Code == 404) {
			return nil, "", 0, 0, err
		}
		if errors.Is(err, feishu.ErrResourceTooLarge) || errors.Is(err, feishu.ErrResourceIDInvalid) ||
			errors.Is(err, inboundimage.ErrSize) || errors.Is(err, inboundimage.ErrFormat) ||
			errors.Is(err, inboundimage.ErrDimensions) || errors.Is(err, inboundimage.ErrTruncated) ||
			errors.Is(err, inboundimage.ErrDecode) {
			return nil, "", 0, 0, err
		}
	}
	return nil, "", 0, 0, lastErr
}

func (h *Hub) feishuImageDownloadAndStore(ctx context.Context, bs feishuMediaBindingStore, cur identity.MediaBinding) {
	now := h.now().UTC()
	if !cur.Expires.After(now) {
		_ = bs.MarkMediaTerminal(ctx, cur.ID, "expired", now)
		h.feishuImageNotice(ctx, cur, feishuImageExpiredNotice)
		return
	}
	fc := h.feishuMediaFiles()
	if fc == nil || h.FeishuImageTokens == nil {
		return // fail closed; reconcile retries when services return
	}
	b, media, width, height, err := h.feishuImageDownload(ctx, cur)
	if err != nil {
		_ = bs.MarkMediaTerminal(ctx, cur.ID, "failed", h.now().UTC())
		h.feishuImageNotice(ctx, cur, feishuImageDownloadFailureNotice(err))
		return
	}
	receipt, err := h.feishuImagePut(ctx, fc, cur.Tenant, b)
	if err != nil {
		_ = bs.MarkMediaTerminal(ctx, cur.ID, "failed", h.now().UTC())
		h.feishuImageNotice(ctx, cur, feishuImageUnavailable)
		return
	}
	if receipt.SHA != inboundimage.AssetSHA(b) || receipt.Size != int64(len(b)) ||
		receipt.Media != media || receipt.Width != width || receipt.Height != height {
		_ = bs.MarkMediaTerminal(ctx, cur.ID, "failed", h.now().UTC())
		h.feishuImageNotice(ctx, cur, feishuImageMismatchNotice)
		return
	}
	manifest := inboundimage.Manifest{
		V: inboundimage.ManifestVersion, BotChannelID: cur.BotChannelID, AppID: cur.AppID,
		Tenant: cur.Tenant, SenderOpenID: cur.SenderOpenID, MessageID: cur.MessageID,
		// Non-reply native messages carry no durable event ID in the baseline
		// model; message-level replay dedup is the inbound unique key plus the
		// binding unique key. The field stays empty, never fabricated.
		EventID: "", ContentSHA: cur.ContentSHA, ImageKey: cur.ImageKey,
		AssetSHA: receipt.SHA, Media: media, Width: width, Height: height, Size: int64(len(b)),
	}
	asset := identity.MediaAsset{
		ManifestSHA: manifest.SHA(), AssetSHA: receipt.SHA, FileID: receipt.FileID,
		Media: media, Width: width, Height: height, Size: receipt.Size,
		ManifestJSON: string(manifest.CanonicalJSON()),
	}
	if err := bs.CompleteMediaBinding(ctx, cur.ID, asset, h.now().UTC()); err != nil {
		if errors.Is(err, identity.ErrMediaBindingConflict) {
			_ = bs.MarkMediaTerminal(ctx, cur.ID, "failed", h.now().UTC())
			h.feishuImageNotice(ctx, cur, feishuImageMismatchNotice)
		}
		// Transient persistence failure leaves the row pending; reconcile
		// re-downloads and the identical manifest completes idempotently.
		return
	}
	cur.State = "stored"
	cur.ManifestSHA, cur.AssetSHA, cur.FileID = asset.ManifestSHA, asset.AssetSHA, asset.FileID
	cur.Media, cur.Width, cur.Height, cur.Size = asset.Media, asset.Width, asset.Height, asset.Size
	cur.ManifestJSON = asset.ManifestJSON
	h.feishuImageDispatch(ctx, bs, cur)
}

func (h *Hub) feishuImagePut(ctx context.Context, fc feishuMediaFileClient, tenant string, b []byte) (FeishuMediaReceipt, error) {
	budget, cancel := context.WithTimeout(ctx, feishuImagePutBudget)
	defer cancel()
	var lastErr error
	for attempt := 0; attempt < feishuImagePutAttempts; attempt++ {
		if attempt > 0 {
			select {
			case <-time.After(time.Duration(1<<uint(attempt-1)) * 500 * time.Millisecond):
			case <-budget.Done():
				return FeishuMediaReceipt{}, lastErr
			}
		}
		r, err := fc.PutFeishuMedia(budget, tenant, b)
		if err == nil {
			return r, nil
		}
		lastErr = err
	}
	return FeishuMediaReceipt{}, lastErr
}

// feishuImageDispatch establishes exactly one final delivery through the
// existing routing chain. The placeholder is ordinary text for routing; the
// durable binding (manifest bytes included) is the media record later slices
// bind byte transport to. A routing refusal is terminal and forwarded to the
// sender; an unknown result is never re-dispatched under a new identity.
func (h *Hub) feishuImageDispatch(ctx context.Context, bs feishuMediaBindingStore, cur identity.MediaBinding) {
	now := h.now().UTC()
	if !cur.Expires.After(now) {
		_ = bs.MarkMediaTerminal(ctx, cur.ID, "expired", now)
		h.feishuImageNotice(ctx, cur, feishuImageExpiredNotice)
		return
	}
	// Crash window: the delivery may already exist while the binding is still
	// stored. The read-only lookup never creates a sticky operation.
	if id := h.feishuImageExistingDelivery(ctx, cur); id != "" {
		_ = bs.MarkMediaDispatched(ctx, cur.ID, id, now)
		return
	}
	placeholder := feishuImagePlaceholder(cur)
	msg := feishuImageDispatchMessage(cur, placeholder)
	ctx = withFeishuJournalMessageType(ctx, firstNonEmpty(cur.Kind, "image"))
	desc := &feishuMediaDescriptor{
		ManifestSHA: cur.ManifestSHA, AssetID: cur.AssetSHA,
		AssetSHA: cur.AssetSHA, Media: cur.Media, Width: cur.Width, Height: cur.Height,
		Size: cur.Size, ExpiresAt: cur.Expires,
	}
	ctx = context.WithValue(ctx, feishuMediaDescriptorContextKey{}, desc)
	result, err := h.Dispatch(ctx, msg, placeholder)
	if err != nil {
		return // transient; reconcile retries with the same message identity
	}
	if result.Reply != "" && !strings.HasPrefix(result.Reply, "已受理 #") {
		// Routing refusal or target-selection guidance: terminal, tell sender.
		_ = bs.MarkMediaTerminal(ctx, cur.ID, "failed", h.now().UTC())
		h.feishuImageNotice(ctx, cur, result.Reply)
		return
	}
	for i := 0; i < 5; i++ {
		if id := h.feishuImageExistingDelivery(ctx, cur); id != "" {
			_ = bs.MarkMediaDispatched(ctx, cur.ID, id, h.now().UTC())
			if desc.outcome.unsupported {
				h.feishuImageNotice(ctx, cur, feishuImageUnsupportedPlaceholder)
			}
			return
		}
		select {
		case <-time.After(200 * time.Millisecond):
		case <-ctx.Done():
			return
		}
	}
	// Leave stored: reconcile keeps trying to bind the existing delivery and
	// never enqueues a second one (control-task and sticky dedup hold).
}

func (h *Hub) feishuImageExistingDelivery(ctx context.Context, cur identity.MediaBinding) string {
	repo, ok := h.Repo.(interface {
		FindFeishuStickyDeliveryBySource(context.Context, string) (string, error)
	})
	if !ok {
		return ""
	}
	id, err := repo.FindFeishuStickyDeliveryBySource(ctx, cur.MessageID)
	if err != nil {
		return ""
	}
	return id
}

func feishuImagePlaceholder(cur identity.MediaBinding) string {
	label := "PNG"
	if cur.Media == "image/jpeg" {
		label = "JPEG"
	}
	return fmt.Sprintf("[飞书图片1，%s，%d×%d，随本条输入提供]", label, cur.Width, cur.Height)
}

// feishuImageDispatchMessage rebuilds the routing message from the durable
// binding. The placeholder content is ordinary text; the original native
// content and its ContentSHA remain preserved in the binding and the inbound
// message row, never rewritten there.
func feishuImageDispatchMessage(cur identity.MediaBinding, placeholder string) model.Message {
	content, _ := json.Marshal(map[string]string{"text": placeholder})
	return model.Message{
		ID: cur.MessageID, FeishuMsgID: cur.MessageID,
		ChatEntityID:      cur.BotChannelID + ":personal:" + cur.SenderOpenID,
		BotChannelID:      cur.BotChannelID,
		ChatType:          model.ChatPersonal,
		SenderOpenID:      cur.SenderOpenID,
		IngressProvenance: model.IngressFeishuWSAuthenticated,
		Content:           string(content),
		CreatedAt:         cur.Created,
	}
}

// feishuImageNotice sends a bounded sender notice with a deterministic request
// identity derived from the binding, so a retry never duplicates the notice.
func (h *Hub) feishuImageNotice(ctx context.Context, cur identity.MediaBinding, text string) {
	if h.FeishuImageNoticeSender == nil {
		return
	}
	sendCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	_, _ = h.FeishuImageNoticeSender(sendCtx, cur.BotChannelID, cur.SenderOpenID, "feishu-image:"+cur.ID+":"+text, text)
}

func feishuImageDownloadFailureNotice(err error) string {
	var se *feishu.ResourceStatusError
	switch {
	case errors.As(err, &se) && (se.Code == 403 || se.Code == 404 || se.Code == 400):
		return feishuImageFailedNotice
	case errors.Is(err, feishu.ErrResourceTooLarge) || errors.Is(err, inboundimage.ErrSize):
		return "图片超过单张5MiB限制，请压缩后重发"
	case errors.Is(err, inboundimage.ErrFormat):
		return "仅支持 PNG/JPEG 图片，请转换格式后重发"
	case errors.Is(err, inboundimage.ErrDimensions):
		return "图片尺寸不符合要求（每边不少于10像素），请重发"
	case errors.Is(err, inboundimage.ErrTruncated) || errors.Is(err, inboundimage.ErrDecode):
		return "图片文件损坏，请重发"
	default:
		return "暂未取到图片，请稍后重发"
	}
}

// StartFeishuInboundImageRecovery resumes accepted-but-undispatched bindings
// after a crash and reconciles stragglers periodically. A pending row resumes
// download; a stored row resumes binding to the existing delivery. Dispatched
// and terminal rows are never returned, so recovery never re-sends.
func (h *Hub) StartFeishuInboundImageRecovery() {
	if !h.FeishuInboundImageEnabled {
		return
	}
	h.feishuImageRecoverOnce.Do(func() {
		h.backgroundWork("owned", func() {
			ctx := h.lifetime().ctx
			h.reconcileFeishuImageBindings(ctx)
			ticker := time.NewTicker(feishuImageReconcileEvery)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					h.reconcileFeishuImageBindings(ctx)
				}
			}
		})
	})
}

func (h *Hub) reconcileFeishuImageBindings(ctx context.Context) {
	bs := h.feishuMediaBindings()
	if bs == nil {
		return
	}
	rows, err := bs.RecoverableMediaBindings(ctx, h.now().UTC(), feishuImageRecoveryBatch)
	if err != nil {
		return
	}
	for _, b := range rows {
		if ctx.Err() != nil {
			return
		}
		h.enqueueFeishuImageJob(b)
	}
}
