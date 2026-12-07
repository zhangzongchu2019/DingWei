package m8

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/externalsend"
	"github.com/zhangzongchu2019/dingwei/internal/feishu"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/redact"
)

// Default-open, fail closed when an explicit emergency stop is present.
func feishuContactsEnabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("WP_FEISHU_CONTACTS_ENABLED"))) {
	case "", "1", "true", "on":
		return true
	default:
		return false
	}
}
func (h *Hub) contactStore() identity.FeishuContactStore {
	if h.Identity == nil {
		return nil
	}
	s, _ := h.Identity.Store.(identity.FeishuContactStore)
	return s
}
func (h *Hub) contactPrincipal(ctx context.Context, msg model.Message) (identity.ContactPrincipal, bool) {
	var out identity.ContactPrincipal
	p := msg.FeishuAccount
	if cp := msg.FeishuContact; cp != nil {
		digest := identity.ContactDigest(msg.Content)
		expected := cp.StoredContentSHA
		if msg.SensitiveContent != "" {
			expected = cp.ContentSHA
		}
		if digest != expected {
			return out, false
		}
		p = &model.FeishuAccountProof{Verified: cp.Verified, Bot: cp.Bot, App: cp.App, Tenant: cp.Tenant, SenderTenant: cp.SenderTenant, Subject: cp.Subject, SenderType: cp.SenderType, MessageID: cp.MessageID, ContentSHA: digest}
	}
	if p == nil || !p.Verified || !trustedViewUnlockIngress(msg.IngressProvenance) || msg.ChatType != model.ChatPersonal || h.FeishuReplies == nil || !feishuStickyInProcess() {
		return out, false
	}
	digest := sha256.Sum256([]byte(msg.Content))
	if p.Bot != msg.BotChannelID || p.Subject == "" || p.Subject != msg.SenderOpenID || p.MessageID != msg.ID || p.Tenant == "" || p.Tenant != p.SenderTenant || p.SenderType != "user" || p.ContentSHA != hex.EncodeToString(digest[:]) {
		return out, false
	}
	scope, ok := h.FeishuReplies.Scope(p.Bot)
	if !ok || scope.App != p.App || scope.Tenant != p.Tenant || h.FeishuReplies.CheckDomain == nil || h.FeishuReplies.CheckDomain(ctx, scope) != nil {
		return out, false
	}
	out = identity.ContactPrincipal{ContactScope: identity.ContactScope{Bot: scope.Bot, App: scope.App, Tenant: scope.Tenant, Epoch: scope.Epoch}, OpenID: p.Subject}
	return out, true
}
func contactReply(text string) (model.PrefixDispatchResult, bool, error) {
	return model.PrefixDispatchResult{Matched: true, Reply: text}, true, nil
}
func (h *Hub) dispatchFeishuContact(ctx context.Context, msg model.Message, text string) (model.PrefixDispatchResult, bool, error) {
	s := h.contactStore()
	if s == nil {
		return model.PrefixDispatchResult{}, false, nil
	}
	command := strings.TrimSpace(strings.ReplaceAll(text, "＃", "#"))
	binding := strings.HasPrefix(command, "#联系绑定")
	if msg.ChatType != model.ChatPersonal {
		if binding {
			return contactReply("请在机器人私聊中绑定联系人。")
		}
		return model.PrefixDispatchResult{}, false, nil
	}
	p, valid := h.contactPrincipal(ctx, msg)
	// A verified subject with a changed domain must never fall back to legacy routes.
	if !valid {
		known, e := s.ContactSubjectKnown(ctx, msg.BotChannelID, msg.SenderOpenID)
		if e != nil {
			return model.PrefixDispatchResult{}, true, e
		}
		if known {
			return contactReply("联系人身份域验证失败，请在原机器人中重新绑定。")
		}
		if binding {
			return contactReply("联系人绑定失败：请在指定机器人的可信私聊中发送有效确认码。")
		}
		return model.PrefixDispatchResult{}, false, nil
	}
	grants, e := s.ContactGrants(ctx, p.ID())
	if e != nil {
		return model.PrefixDispatchResult{}, true, e
	}
	if !binding && len(grants) == 0 {
		known, e := s.ContactSubjectKnown(ctx, msg.BotChannelID, msg.SenderOpenID)
		if e != nil {
			return model.PrefixDispatchResult{}, true, e
		}
		if known {
			return contactReply("联系人身份域已变化，请重新绑定。")
		}
		return model.PrefixDispatchResult{}, false, nil
	}
	if !feishuContactsEnabled() {
		return contactReply("飞书联系人通道已暂停，请联系 Agent 所有者。")
	}
	if binding {
		if e = s.ContactBindingAttempt(ctx, p.ID(), h.now()); e != nil {
			return contactReply("绑定请求过于频繁或审计不可用，请稍后再试。")
		}
		fields := strings.Fields(command)
		if len(fields) != 2 || fields[0] != "#联系绑定" || !externalHex(fields[1], 32) {
			return contactReply(fmt.Sprintf("请发送：#联系绑定 确认码（%d分钟内有效）。", identity.ContactInviteTTL/time.Minute))
		}
		g, e := s.RedeemContactInvite(ctx, identity.ContactDigest(fields[1]), p, h.now().UTC())
		if e != nil {
			if errors.Is(e, identity.ErrContactDenied) || errors.Is(e, identity.ErrNotFound) {
				return contactReply("确认码无效、过期、已使用或目标已停用，请向 Agent 所有者重新索取。")
			}
			return contactReply("绑定结果未确认，请向 Agent 所有者核查，请勿重复使用确认码。")
		}
		a, e := h.Identity.Store.GetAgent(ctx, g.AgentID)
		if e != nil {
			return model.PrefixDispatchResult{}, true, e
		}
		if e = s.SelectContact(ctx, p.ID(), g.ID, h.now()); e != nil {
			return model.PrefixDispatchResult{}, true, e
		}
		return contactReply("已绑定，可联系 " + h.Identity.FullName(ctx, a) + "。授权包含双向私聊；发送 #完整全名 内容 可选择目标；多目标时也可沿用上次明确选择。")
	}
	if msg.FeishuReply != nil && (msg.FeishuReply.ParentID != "" || msg.FeishuReply.RootID != "") {
		return contactReply("联系人引用消息暂不支持，请另发 #完整全名 内容。")
	}
	// Preserve existing owner default routing unless the human explicitly entered
	// contact mode by binding/selecting; new grants alone cannot hijack owner chat.
	selected, e := s.ContactSelection(ctx, p.ID())
	if e != nil {
		return model.PrefixDispatchResult{}, true, e
	}
	if command == "#联系退出" {
		if e = s.SelectContact(ctx, p.ID(), "", h.now()); e != nil {
			return model.PrefixDispatchResult{}, true, e
		}
		return contactReply("已退出联系人会话模式；可发送 #完整全名 内容 重新选择。")
	}
	explicit := ""
	body := text
	if strings.HasPrefix(command, "#") {
		parts := strings.SplitN(command, " ", 2)
		if len(parts) == 2 {
			explicit = strings.TrimPrefix(parts[0], "#")
			body = parts[1]
		}
	}
	inboundID := identity.ContactDigest("feishu-contact-inbound-v1\x00" + p.ID() + "\x00" + msg.ID)
	priorGrant, e := s.ContactInboundGrant(ctx, inboundID)
	if e != nil {
		return model.PrefixDispatchResult{}, true, e
	}
	if priorGrant == "" && explicit == "" && selected == "" {
		if u, ok := h.newPlatformFeishuUser(ctx, msg); ok && u.State == identity.UserActive {
			agents, e := h.Identity.Store.ListAgents(ctx, u.UserIDLC())
			if e != nil {
				return model.PrefixDispatchResult{}, true, e
			}
			if len(agents) > 0 {
				return model.PrefixDispatchResult{}, false, nil
			}
		}
	}
	var candidates []identity.ContactGrant
	var names []string
	for _, g := range grants {
		if g.Revoked {
			continue
		}
		if _, e = s.CheckContactGrant(ctx, g.ID); e != nil {
			continue
		}
		a, e := h.Identity.Store.GetAgent(ctx, g.AgentID)
		if e != nil {
			continue
		}
		name := h.Identity.FullName(ctx, a)
		names = append(names, name)
		if priorGrant != "" || explicit == "" || strings.EqualFold(explicit, name) {
			candidates = append(candidates, g)
		}
	}
	var target *identity.ContactGrant
	if priorGrant != "" {
		for i := range candidates {
			if candidates[i].ID == priorGrant {
				target = &candidates[i]
				break
			}
		}
		if target == nil {
			return contactReply("旧消息的授权已失效，未改投其他 Agent。")
		}
	} else if explicit != "" {
		if len(candidates) == 1 {
			target = &candidates[0]
		}
	} else if selected != "" {
		for i := range candidates {
			if candidates[i].ID == selected {
				target = &candidates[i]
				break
			}
		}
		if target == nil {
			return contactReply("上次选择的联系人已不可用，请重新发送 #完整全名 内容 选择有权目标。")
		}
	} else if len(candidates) == 1 {
		target = &candidates[0]
	}
	if target == nil {
		sort.Strings(names)
		if len(names) == 0 {
			return contactReply("没有可用的授权联系人，请联系 Agent 所有者。")
		}
		return contactReply("请选择已授权 Agent，以 #完整全名 内容 发送：\n" + strings.Join(names, "\n"))
	}
	if strings.TrimSpace(body) == "" {
		return contactReply("请输入发送内容。")
	}
	a, e := h.Identity.Store.GetAgent(ctx, target.AgentID)
	if e != nil {
		return model.PrefixDispatchResult{}, true, e
	}
	if e = s.ReserveContactInbound(ctx, inboundID, target.ID, identity.ContactDigest(text), explicit != "", h.now()); e != nil {
		return contactReply("联系人消息未受理：授权或目标选择已变化，请重新确认。")
	}
	// Never let PM text/selector/prefix requests enter legacy control routing.
	env := model.Envelope{ID: msg.ID, From: feishuAddress(p.OpenID, AgentKeyID(a.OwnerLC), h.botName(p.Bot)), To: sessionAddress(identity.Lower(a.Name), AgentKeyID(a.OwnerLC)), Body: body, TS: h.now().Unix(), Meta: map[string]any{"type": "agent_route", "source_bot_channel_id": p.Bot, "source_chat_type": "personal", "source_chat_id": p.OpenID, "fpm_grant": target.ID, metaKeyReplyPolicy: replyPolicyExpectReply, "no_mirror": true}}
	if !msg.CreatedAt.IsZero() {
		env.TS = msg.CreatedAt.Unix()
	}
	e = s.WithContactGrant(ctx, target.ID, h.now(), func(g identity.ContactGrant) error {
		return h.routeToSession(ctx, AgentKeyID(a.OwnerLC), identity.Lower(a.Name), env, true)
	})
	if e != nil {
		return contactReply("投递结果未确认，可能已经到达；请勿重复发送，请联系 Agent 所有者核查。")
	}

	return contactReply("已受理，发给 " + h.Identity.FullName(ctx, a) + "；等待 Agent 处理。")
}
func (h *Hub) contactSource(ctx context.Context, env model.Envelope) (*identity.Agent, string, error) {
	var id, credential string
	if v, ok := ctx.Value(amrRootSourceIdentityContextKey{}).(amrRootSourceIdentity); ok {
		id, credential = v.agentID, v.credential
	} else if c, _ := ctx.Value(subAgentClientKey{}).(*sessionClient); c != nil {
		if !h.externalCurrentClient(c) {
			return nil, "", identity.ErrContactDenied
		}
		id, credential = c.metricsAgentID, c.fr1CredentialHash
	}
	if id == "" {
		if from, e := parseAddress(env.From); e == nil && from.Kind == addressSession {
			if _, known := h.newPlatformAgentAt(ctx, from.KeyID, from.SessionName); known {
				return nil, "", identity.ErrContactDenied
			}
		}
		return nil, "", nil
	}
	a, e := h.Identity.Store.GetAgent(ctx, id)
	if e != nil {
		return nil, "", e
	}
	if a.State != identity.AgentActive || a.CredentialHash != credential || !strings.EqualFold(env.From, sessionAddress(identity.Lower(a.Name), AgentKeyID(a.OwnerLC))) {
		return nil, "", identity.ErrContactDenied
	}
	return a, credential, nil
}

// The final bot/recipient are resolved before this guard. Both raw addresses
// and reply-to-origin pass here; helper-supplied grant IDs confer no authority.
func (h *Hub) routeFeishuContact(ctx context.Context, env model.Envelope, bot, to, text string) (bool, error) {
	s := h.contactStore()
	if s == nil {
		return false, nil
	}
	text = redact.Content(text)
	a, cred, e := h.contactSource(ctx, env)
	if e != nil {
		return true, e
	}
	if a == nil {
		return false, nil
	}
	// A persisted contact return never borrows a different permission source,
	// even if this PM later becomes the owner or a legitimate group peer.
	frozen := metaString(env.Meta, "fpm_grant")
	if frozen != "" {
		if !feishuContactsEnabled() || h.FeishuReplies == nil {
			return true, identity.ErrContactDenied
		}
		g, e := s.CheckContactGrant(ctx, frozen)
		if e != nil {
			return true, e
		}
		scope, ok := h.FeishuReplies.Scope(bot)
		if !ok || g.AgentID != a.ID || g.Principal.Bot != bot || g.Principal.OpenID != to || g.Principal.App != scope.App || g.Principal.Tenant != scope.Tenant || g.Principal.Epoch != scope.Epoch {
			return true, identity.ErrContactDenied
		}
		j := identity.ContactJob{ID: env.ID, GrantID: g.ID, AgentID: a.ID, Credential: cred, Bot: bot, Recipient: to, Text: text, Digest: identity.ContactDigest(bot + "\x00" + to + "\x00" + text)}
		return true, s.EnqueueContactJob(ctx, j, h.now())
	}
	recipient, e := h.Identity.Store.ResolveIdentity(ctx, identity.Identity{Provider: "feishu", Issuer: bot, Subject: to})
	if e == nil && recipient.State == identity.UserActive {
		if recipient.UserIDLC() == a.OwnerLC {
			return false, nil
		}
		if h.newPlatformUsersShareAgentGroup(ctx, recipient.UserIDLC(), a) {
			return false, nil
		}
	} else if e != nil && !errors.Is(e, identity.ErrNotFound) {
		return true, e
	}
	if !strings.HasPrefix(to, "ou_") {
		return true, identity.ErrContactDenied
	}
	if !feishuContactsEnabled() || h.FeishuReplies == nil {
		return true, identity.ErrContactDenied
	}
	scope, ok := h.FeishuReplies.Scope(bot)
	if !ok {
		return true, identity.ErrContactDenied
	}
	p := identity.ContactPrincipal{ContactScope: identity.ContactScope{Bot: scope.Bot, App: scope.App, Tenant: scope.Tenant, Epoch: scope.Epoch}, OpenID: to}
	grants, e := s.ContactGrants(ctx, p.ID())
	if e != nil {
		return true, e
	}
	for _, g := range grants {
		if !g.Revoked && g.AgentID == a.ID {
			frozen := metaString(env.Meta, "fpm_grant")
			if frozen != "" && frozen != g.ID {
				continue
			}
			j := identity.ContactJob{ID: env.ID, GrantID: g.ID, AgentID: a.ID, Credential: cred, Bot: bot, Recipient: to, Text: text, Digest: identity.ContactDigest(bot + "\x00" + to + "\x00" + text)}
			return true, s.EnqueueContactJob(ctx, j, h.now())
		}
	}
	return true, identity.ErrContactDenied
}

// A dedicated PG queue never enters the old retrying outbound writer. Admission
// is durable before the single network attempt; crash/timeout stays fenced.
func (h *Hub) RunFeishuContactOnce(ctx context.Context, send func(context.Context, feishu.OutMessage) (string, error)) (bool, error) {
	s := h.contactStore()
	if s == nil || !feishuContactsEnabled() {
		return false, nil
	}
	j, e := s.BeginContactJob(ctx, h.now())
	if e != nil || j == nil {
		return false, e
	}
	if j.State != "admitted" {
		return true, nil
	}
	g, e := s.CheckContactGrant(ctx, j.GrantID)
	if e != nil {
		return true, s.CompleteContactJob(ctx, j.ID, "", h.now())
	}
	if h.FeishuReplies == nil {
		return true, s.CompleteContactJob(ctx, j.ID, "", h.now())
	}
	scope, ok := h.FeishuReplies.Scope(j.Bot)
	if !ok || scope.App != g.Principal.App || scope.Tenant != g.Principal.Tenant || scope.Epoch != g.Principal.Epoch || h.FeishuReplies.CheckDomain == nil || h.FeishuReplies.CheckDomain(ctx, scope) != nil {
		return true, s.CompleteContactJob(ctx, j.ID, "", h.now())
	}
	work, stop := context.WithTimeout(ctx, 10*time.Second)
	defer stop()
	id, sendErr := send(work, feishu.OutMessage{BotChannelID: j.Bot, ToID: j.Recipient, ToType: "personal", Text: j.Text})
	if sendErr != nil {
		id = ""
	}
	save, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	return true, s.CompleteContactJob(save, j.ID, id, h.now())
}
func (h *Hub) admitContactDelivery(ctx context.Context, c *sessionClient, d *model.SessionDelivery, env model.Envelope, write func() error) error {
	id := metaString(env.Meta, "fpm_grant")
	if id == "" {
		return write()
	}
	if !feishuContactsEnabled() || h.contactStore() == nil {
		return identity.ErrContactDenied
	}
	return h.contactStore().WithContactGrant(ctx, id, h.now(), func(g identity.ContactGrant) error {
		if g.AgentID != d.TargetAgentID || AgentKeyID(g.Owner) != c.keyID {
			return identity.ErrContactDenied
		}
		return write()
	})
}

// The existing helper result key remains the only send ID. PG owns contact
// payload/result; SQLite's reserved result is never a consumable physical job.
func (h *Hub) projectContactExternalResult(ctx context.Context, r *externalsend.Record) *externalsend.Record {
	if r == nil || h.contactStore() == nil {
		return r
	}
	j, e := h.contactStore().ContactJob(ctx, r.JobID)
	if e != nil || j == nil {
		return r
	}
	out := *r
	if j.AgentID != r.Key.Sender || j.Credential != r.CredentialHash {
		out.State = externalsend.Rejected
		out.Reason = "permission_denied"
		return &out
	}
	switch j.State {
	case "queued":
		out.State = externalsend.Queued
	case "sent":
		out.State = externalsend.Sent
		out.MessageID = j.PhysicalID
	case "denied":
		out.State = externalsend.Rejected
		out.Reason = "permission_denied"
	default:
		out.State = externalsend.Unknown
		out.Reason = "outbound_confirmation_unavailable"
	}
	return &out
}
