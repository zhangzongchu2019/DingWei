package m8

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/zhangzongchu2019/dingwei/internal/feishureply"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/redact"
	"github.com/zhangzongchu2019/dingwei/internal/store"
	"strconv"
	"strings"
	"time"
)

func (h *Hub) prepareFeishuReply(ctx context.Context, env model.Envelope, m *model.Message, to string) error {
	c := h.FeishuReplies
	if c == nil || !c.Enabled || m.ChatType != model.ChatPersonal || m.SensitiveContent != "" || h.Identity == nil || !feishuStickyInProcess() {
		return nil
	}
	var id, credential string
	if source, ok := ctx.Value(amrRootSourceIdentityContextKey{}).(amrRootSourceIdentity); ok {
		id, credential = source.agentID, source.credential
	} else if source, _ := ctx.Value(subAgentClientKey{}).(*sessionClient); source != nil {
		id, credential = source.metricsAgentID, source.fr1CredentialHash
	}
	// No identity means a legacy/system message: never invent an original sender.
	if id == "" || credential == "" || metaBool(env.Meta, "system") {
		return nil
	}
	ag, e := h.Identity.Store.GetAgent(ctx, id)
	if e != nil {
		return e
	}
	if ag == nil || ag.State != identity.AgentActive || ag.CredentialHash != credential {
		return feishureply.ErrDenied
	}
	recipient, e := h.Identity.Store.ResolveIdentity(ctx, identity.Identity{Provider: "feishu", Issuer: m.BotChannelID, Subject: to})
	if e != nil {
		if errors.Is(e, identity.ErrNotFound) {
			return nil
		}
		return e
	}
	if recipient == nil || recipient.UserIDLC() != ag.OwnerLC {
		return nil
	}
	if recipient.State != identity.UserActive {
		return feishureply.ErrDenied
	}
	scope, ok := c.Scope(m.BotChannelID)
	if !ok {
		return feishureply.ErrDenied
	}
	// Match the redaction that SQLite applies; use precisely what the writer sends.
	m.Content = redact.Content(m.Content)
	var body struct {
		Text string `json:"text"`
	}
	if json.Unmarshal([]byte(m.Content), &body) != nil {
		return feishureply.ErrDenied
	}
	in, e := c.Prepare(ctx, feishureply.Intent{SourceID: m.ID, SenderAgentID: id, SenderCredential: credential, OwnerLC: ag.OwnerLC, Scope: scope, Recipient: to, RecipientUserLC: recipient.UserIDLC(), ChatID: m.ChatEntityID}, feishureply.Payload{Channel: m.BotChannelID, ToID: to, ToType: string(m.ChatType), Text: body.Text})
	if e != nil {
		return e
	}
	m.FR1IntentID = in.ID
	return nil
}
func fr1ReplyResult(text string) (model.PrefixDispatchResult, bool, error) {
	return model.PrefixDispatchResult{Matched: true, Reply: text}, true, nil
}
func (h *Hub) dispatchFeishuReply(ctx context.Context, msg model.Message, text string) (model.PrefixDispatchResult, bool, error) {
	c := h.FeishuReplies
	if c == nil || !c.Enabled || msg.ChatType != model.ChatPersonal || msg.FeishuReply == nil || (msg.FeishuReply.ParentID == "" && msg.FeishuReply.RootID == "") {
		return model.PrefixDispatchResult{}, false, nil
	}
	deny := func() (model.PrefixDispatchResult, bool, error) {
		return fr1ReplyResult("无法验证这条回复的原消息归属，正文未投递；请用 #席位 内容 显式选择。")
	}
	if msg.FeishuReply.ParentID == "" {
		return deny()
	}
	if c.Journal == nil || h.Identity == nil || !feishuStickyInProcess() || !trustedViewUnlockIngress(msg.IngressProvenance) {
		return deny()
	}
	r := msg.FeishuReply
	s, ok := c.Scope(msg.BotChannelID)
	digest := sha256.Sum256([]byte(msg.Content))
	millis, e := strconv.ParseInt(r.CreatedMillis, 10, 64)
	created := time.UnixMilli(millis).UTC()
	now := h.now().UTC()
	if c.CheckDomain != nil {
		if e := c.CheckDomain(ctx, s); e != nil {
			return deny()
		}
	}
	if !ok || !r.FR1Verified || r.AppID != s.App || r.Tenant != s.Tenant || r.SenderTenant != s.Tenant || r.SenderType != "user" || r.MessageID == "" || r.MessageID != msg.FeishuMsgID || r.ParentID == r.MessageID || r.EventID == "" || r.ChatID == "" || r.MessageType != "text" || !hmac.Equal([]byte(r.ContentSHA), []byte(hex.EncodeToString(digest[:]))) || e != nil || millis <= 0 || created.After(now.Add(120*time.Second)) || now.Sub(created) > feishureply.Retention || msg.SenderOpenID == "" {
		return deny()
	}
	// SDK was suppressed in Dispatch already. Verified standard webhook gets the
	// same mirror check here without changing PM/clarification Authenticated.
	if !r.Authenticated && h.ExternalCopyReplies != nil {
		copy, e := h.ExternalCopyReplies.IsCopyReply(ctx, msg.BotChannelID, r.ParentID)
		if e != nil {
			return deny()
		}
		if copy {
			return fr1ReplyResult("")
		}
	}
	u, e := h.Identity.Store.ResolveIdentity(ctx, identity.Identity{Provider: "feishu", Issuer: msg.BotChannelID, Subject: msg.SenderOpenID})
	if e != nil || u == nil || u.State != identity.UserActive {
		return deny()
	}
	// Render before the operation HMAC and SQLite envelope. A pre-upgrade
	// operation freezes its old body: only its exact old signature can select
	// the legacy representation, never a transport/meta hint from a helper.
	originalText := text
	text = h.feishuReturnBody(msg, AgentKeyID(u.UserIDLC()), text)
	old, readErr := c.Journal.GetOperation(ctx, feishureply.OperationID(s, r.MessageID))
	if readErr != nil && !errors.Is(readErr, feishureply.ErrMissing) {
		return deny()
	}
	if readErr == nil {
		legacyMAC := feishureply.Signature(c.Key, s, msg.SenderOpenID, u.UserIDLC(), feishureply.Payload{Channel: msg.BotChannelID, ToID: r.ParentID, ToType: "reply", Text: originalText + "\x00" + r.ContentSHA})
		if hmac.Equal([]byte(old.HMAC), []byte(legacyMAC)) {
			text = originalText
		}
	}
	mac := feishureply.Signature(c.Key, s, msg.SenderOpenID, u.UserIDLC(), feishureply.Payload{Channel: msg.BotChannelID, ToID: r.ParentID, ToType: "reply", Text: text + "\x00" + r.ContentSHA})
	operation := feishureply.Operation{Scope: s, InboundID: r.MessageID, PrincipalLC: u.UserIDLC(), HMAC: mac, CreatedAt: created, Decision: "miss"}
	in, e := c.Journal.Lookup(ctx, s, r.ParentID)
	if e == nil {
		if in.Recipient != msg.SenderOpenID || in.ChatID != msg.BotChannelID+":personal:"+msg.SenderOpenID || in.RecipientUserLC != u.UserIDLC() || in.OwnerLC != u.UserIDLC() {
			return deny()
		}
		operation.Decision = "hit"
		operation.TargetAgentID = in.SenderAgentID
		operation.IntentID = in.ID
	} else if !errors.Is(e, feishureply.ErrMissing) {
		return deny()
	}
	operation, e = c.Journal.Decide(ctx, operation)
	if e != nil {
		return deny()
	}
	if operation.Decision != "hit" {
		agents, full, e := h.stickyAgents(ctx, u.UserIDLC())
		if e != nil {
			return deny()
		}
		return fr1ReplyResult("未找到这条原消息的席位映射，正文未投递。\n" + stickyCandidates(agents, full, ""))
	}
	ag, e := h.Identity.Store.GetAgent(ctx, operation.TargetAgentID)
	if e != nil || ag == nil || ag.State != identity.AgentActive || ag.OwnerLC != operation.PrincipalLC {
		return deny()
	}
	h.mu.Lock()
	target := h.sessionClients[AgentKeyID(ag.OwnerLC)][ag.NameLC()]
	h.mu.Unlock()
	if target == nil || target.metricsAgentID != ag.ID {
		return deny()
	}
	repo, ok := h.Repo.(interface {
		EnqueueSessionDelivery(context.Context, model.SessionDelivery) error
		GetFR1Delivery(context.Context, string) (*model.SessionDelivery, error)
	})
	if !ok {
		return deny()
	}
	release := h.fr1DispatchLanes.acquire(store.FeishuStickyKey{UserIDLC: operation.PrincipalLC, BotChannelID: operation.ID})
	defer release()
	// Operation ID and envelope are stable across callback replays; no mutable
	// lookup/name or current clock can alter a prior accepted decision.
	deliveryID := "fr1_" + operation.ID
	env := model.Envelope{ID: operation.InboundID, From: feishuAddress(msg.SenderOpenID, AgentKeyID(ag.OwnerLC), h.botName(msg.BotChannelID)), To: sessionAddress(ag.NameLC(), AgentKeyID(ag.OwnerLC)), Body: text, TS: created.Unix(), Meta: map[string]any{"type": "delivery", "kind": "content", "delivery_id": deliveryID, "delivery_version": 1, "ack_required": true, "source_message_id": operation.InboundID, "chat_type": "personal", "bot_channel_id": msg.BotChannelID, "fr1_operation_id": operation.ID}}
	stored, e := repo.GetFR1Delivery(ctx, operation.ID)
	if e != nil {
		return deny()
	}
	if stored != nil {
		var previous model.Envelope
		if json.Unmarshal([]byte(stored.Envelope), &previous) != nil || previous.ID != env.ID || previous.Body != env.Body || previous.From != env.From || previous.To != env.To || metaString(previous.Meta, "fr1_operation_id") != operation.ID || stored.ID != deliveryID || stored.KeyID != target.keyID || stored.SessionName != target.sessionName {
			return deny()
		}
	} else {
		if operation.State == "accepted" {
			return deny()
		} // N-1: accepted but missing is corruption, not replay authorization.
		h.annotateSourceContext(ctx, env.Meta, msg)
		raw, marshalErr := json.Marshal(sessionClientEnvelope(env))
		if marshalErr != nil {
			return deny()
		}
		d := model.SessionDelivery{Provenance: provenanceJSON(env), ID: deliveryID, FR1OperationID: operation.ID, KeyID: target.keyID, SessionName: target.sessionName, Envelope: string(raw), SourceMessageID: operation.InboundID, SourceType: "feishu_inbound"}
		if e = repo.EnqueueSessionDelivery(ctx, d); e != nil {
			return fr1ReplyResult("该回复的投递尚未确认，正文未改投其他席位；请稍后查询或重试原回复。")
		}
		h.publishInputObservation(d.KeyID, d.SessionName, env, d.ID, "hub_received", "primary", true, target)
		h.publishSourceCopyObservation(env, d.ID, "hub_received")
	}
	if e = c.Journal.Accept(ctx, operation.ID, deliveryID); e != nil {
		return fr1ReplyResult("该回复的入队结果待确认，请勿改投；重试原回复只核对原投递。")
	}
	h.scheduleSessionDeliveryDrain(target, time.Millisecond)
	return fr1ReplyResult("")
}

// Called with the actual connection write gate held, before any physical write.
// PG authorization finishes BEFORE the socket operation: no PG lock spans I/O.
func (h *Hub) admitFeishuReply(ctx context.Context, c *sessionClient, d *model.SessionDelivery, env model.Envelope) error {
	ref := metaString(env.Meta, "fr1_operation_id")
	if ref == "" && d.FR1OperationID == "" {
		return nil
	}
	if ref == "" || ref != d.FR1OperationID || h.FeishuReplies == nil || h.FeishuReplies.Journal == nil {
		return feishureply.ErrDenied
	}
	j := h.FeishuReplies.Journal
	o, e := j.GetOperation(ctx, ref)
	if e != nil {
		return e
	}
	if o.Decision != "hit" || o.State != "accepted" || o.DeliveryID != d.ID || o.TargetAgentID != c.metricsAgentID || o.PrincipalLC == "" || !h.now().Before(o.ExpiresAt) {
		return feishureply.ErrDenied
	}
	s, ok := h.FeishuReplies.Scope(o.Scope.Bot)
	if !ok || s != o.Scope {
		return feishureply.ErrDenied
	}
	h.mu.Lock()
	current := h.sessionClients[c.keyID][c.sessionName] == c
	h.mu.Unlock()
	if !current || c.fr1CredentialHash == "" || AgentKeyID(o.PrincipalLC) != c.keyID {
		return feishureply.ErrDenied
	}
	// Body/target must match the retained SQLite record; env only adds protocol
	// metadata during drain. No helper-supplied fr1 marker may enter this path.
	var stored model.Envelope
	if json.Unmarshal([]byte(d.Envelope), &stored) != nil || stored.Body != env.Body || stored.From != env.From || stored.To != env.To {
		return feishureply.ErrConflict
	}
	if h.FeishuReplies.CheckDomain != nil {
		if e := h.FeishuReplies.CheckDomain(ctx, o.Scope); e != nil {
			return e
		}
	}
	if e := j.Authorize(ctx, o.TargetAgentID, o.PrincipalLC, c.fr1CredentialHash); e != nil {
		return e
	}
	// Registration/reconnect may replace the connection while PG admission waits.
	// Fence again after commit; a later replacement is at most the admitted write.
	h.mu.Lock()
	current = h.sessionClients[c.keyID][c.sessionName] == c
	h.mu.Unlock()
	if !current || !h.now().Before(o.ExpiresAt) {
		return feishureply.ErrDenied
	}
	return nil
}

// Do not permit arbitrary helper envelopes to manufacture an internal reference.
func rejectFR1Ingress(env model.Envelope) error {
	for k := range env.Meta {
		if strings.HasPrefix(k, "fr1_") {
			return feishureply.ErrDenied
		}
	}
	return nil
}

// Maintenance belongs to the Hub lifetime, independent of capture/sticky flags
// and joined before storage closes. Calling twice does not spawn a second loop.
func (h *Hub) StartFeishuReplyMaintenance() {
	c := h.FeishuReplies
	if c == nil || c.Journal == nil {
		return
	}
	h.fr1MaintenanceOnce.Do(func() {
		c.Reconcile = h.reconcileFR1Pending
		h.backgroundWork("owned", func() { c.Maintain(h.lifetime().ctx) })
	})
}

// Reconcile only a delivery that already exists in SQLite. A PG decision with
// no SQLite body remains pending: maintenance never invents a fresh submission.
func (h *Hub) reconcileFR1Pending(ctx context.Context) error {
	h.fr1ReconcileMu.Lock()
	defer h.fr1ReconcileMu.Unlock()
	c := h.FeishuReplies
	if c == nil || c.Journal == nil {
		return feishureply.ErrDenied
	}
	repo, ok := h.Repo.(interface {
		FR1QueuedDeliveries(context.Context, string, int) ([]model.SessionDelivery, error)
		GetFR1Message(context.Context, string) (*model.Message, error)
	})
	if !ok {
		return feishureply.ErrDenied
	}
	rows, e := repo.FR1QueuedDeliveries(ctx, h.fr1ReconcileCursor, 200)
	if e != nil {
		return e
	}
	if len(rows) == 0 {
		h.fr1ReconcileCursor = ""
		return nil
	}
	for _, d := range rows {
		o, e := c.Journal.GetOperation(ctx, d.FR1OperationID)
		if e != nil {
			if errors.Is(e, feishureply.ErrMissing) {
				h.fr1ReconcileCursor = d.ID
				continue
			}
			return e
		}
		settled := o.State == "accepted" && o.DeliveryID == d.ID
		if !settled && o.State != "pending" && o.State != "unconfirmed" {
			h.fr1ReconcileCursor = d.ID
			continue
		}
		m, e := repo.GetFR1Message(ctx, o.InboundID)
		if e != nil {
			return e
		}
		if e = h.fr1StoredDecision(o, d, m); e != nil {
			h.fr1ReconcileCursor = d.ID
			continue
		}
		if !settled {
			if e = c.Journal.Accept(ctx, o.ID, d.ID); e != nil {
				return e
			}
		}
		h.fr1ReconcileCursor = d.ID
		h.mu.Lock()
		target := h.sessionClients[d.KeyID][d.SessionName]
		h.mu.Unlock()
		if target != nil && target.metricsAgentID == o.TargetAgentID {
			h.scheduleSessionDeliveryDrain(target, time.Millisecond)
		}
	}
	return nil
}
func (h *Hub) fr1StoredDecision(o feishureply.Operation, d model.SessionDelivery, m *model.Message) error {
	c := h.FeishuReplies
	if c == nil || len(c.Key) < 16 || m == nil || m.FeishuReply == nil || !m.FeishuReply.FR1Verified || !trustedViewUnlockIngress(m.IngressProvenance) || o.Decision != "hit" || !h.now().Before(o.ExpiresAt) || d.FR1OperationID != o.ID || d.ID != "fr1_"+o.ID || d.SourceMessageID != o.InboundID || m.FeishuMsgID != o.InboundID || m.BotChannelID != o.Scope.Bot || m.SenderOpenID == "" || d.KeyID != AgentKeyID(o.PrincipalLC) {
		return feishureply.ErrDenied
	}
	s, ok := c.Scope(o.Scope.Bot)
	if !ok || s != o.Scope {
		return feishureply.ErrDenied
	}
	var env model.Envelope
	if json.Unmarshal([]byte(d.Envelope), &env) != nil || metaString(env.Meta, "fr1_operation_id") != o.ID || env.To != sessionAddress(d.SessionName, d.KeyID) {
		return feishureply.ErrConflict
	}
	from, e := parseAddress(env.From)
	if e != nil || from.Kind != addressFeishu || from.OpenID != m.SenderOpenID || from.KeyID != d.KeyID {
		return feishureply.ErrDenied
	}
	r := m.FeishuReply
	mac := feishureply.Signature(c.Key, o.Scope, m.SenderOpenID, o.PrincipalLC, feishureply.Payload{Channel: m.BotChannelID, ToID: r.ParentID, ToType: "reply", Text: env.Body + "\x00" + r.ContentSHA})
	if !hmac.Equal([]byte(mac), []byte(o.HMAC)) {
		return feishureply.ErrConflict
	}
	return nil
}
