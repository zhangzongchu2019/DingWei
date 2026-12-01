package m8

import (
	"bytes"
	"context"
	"crypto/hmac"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/externalsend"
	"github.com/zhangzongchu2019/dingwei/internal/feishureply"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/redact"
)

const externalSendCapability = "external_send_receipt_v1"

type externalSendAdmissionKey struct{}
type ExternalSendRepository interface {
	GetExternalSendResult(context.Context, externalsend.Key) (*externalsend.Record, error)
	GetExternalSendJob(context.Context, string) (*externalsend.Record, error)
	GetExternalSendPayload(context.Context, string) (*model.Message, error)
	ReserveExternalSend(context.Context, externalsend.Record, externalsend.Limits) (*externalsend.Record, bool, error)
	CommitExternalSendMessage(context.Context, externalsend.Record, model.Message) error
	BeginExternalSend(context.Context, string, string) (*externalsend.Record, bool, error)
	CompleteExternalSend(context.Context, string, string, string, int64) error
	MarkExternalSendUnknown(context.Context, string, string) error
	RecoverExternalSendAttempts(context.Context) (int64, error)
	ExpireExternalSendResults(context.Context, time.Time) (int64, error)
	QuarantineExternalSendJob(context.Context, string) error
}
type ExternalSendService struct {
	Config externalsend.Config
	Key    []byte
	Repo   ExternalSendRepository
	// Validate is assigned by Hub and reused at physical dispatch, not supplied
	// by the envelope. A result lookup after reauthentication uses current identity.
	Validate func(context.Context, *externalsend.Record) error
}

func (h *Hub) ConfigureExternalSend(ctx context.Context, cfg externalsend.Config, key []byte) error {
	repo, ok := h.Repo.(ExternalSendRepository)
	if !ok || !cfg.Valid() {
		return errors.New("external_send_prerequisites")
	}
	if cfg.Enabled {
		if h.Identity == nil || h.FeishuReplies == nil || len(h.FeishuReplies.Domains) == 0 || len(key) < 16 {
			return errors.New("external_send_prerequisites")
		}
		for bot := range h.FeishuReplies.Domains {
			s, valid := h.FeishuReplies.Scope(bot)
			if !valid || h.FeishuReplies.CheckDomain == nil {
				return errors.New("external_send_domain_invalid")
			}
			if e := h.FeishuReplies.CheckDomain(ctx, s); e != nil {
				return errors.New("external_send_domain_unavailable")
			}
		}
	}
	if _, e := repo.RecoverExternalSendAttempts(ctx); e != nil {
		return errors.New("external_send_recovery_unavailable")
	}
	h.ExternalSends = &ExternalSendService{Config: cfg, Key: append([]byte(nil), key...), Repo: repo, Validate: h.validateExternalSendDispatch}
	return nil
}
func (h *Hub) externalSendIdentity(ctx context.Context, c *sessionClient) error {
	if c == nil || c.metricsAgentID == "" || c.fr1CredentialHash == "" || h.Identity == nil {
		return identity.ErrNotFound
	}
	if !h.externalCurrentClient(c) {
		return errors.New("permission_denied")
	}
	ag, e := h.Identity.Store.GetAgent(ctx, c.metricsAgentID)
	if e != nil {
		return e
	}
	if ag == nil || string(ag.Origin) == "external" || ag.State != identity.AgentActive || ag.CredentialHash != c.fr1CredentialHash || AgentKeyID(ag.OwnerLC) != c.keyID {
		return errors.New("permission_denied")
	}
	user, e := h.Identity.Store.GetUser(ctx, ag.OwnerLC)
	if e != nil {
		return e
	}
	if user == nil || user.State != identity.UserActive {
		return errors.New("permission_denied")
	}
	if !h.externalCurrentClient(c) {
		return errors.New("permission_denied")
	}
	return nil
}
func (h *Hub) validateExternalSendDispatch(ctx context.Context, r *externalsend.Record) error {
	if h.Identity == nil || h.FeishuReplies == nil {
		return errors.New("permission_denied")
	}
	ag, e := h.Identity.Store.GetAgent(ctx, r.Key.Sender)
	if e != nil {
		return e
	}
	if ag == nil || string(ag.Origin) == "external" || ag.State != identity.AgentActive || AgentKeyID(ag.OwnerLC) != r.Key.Owner || ag.CredentialHash != r.CredentialHash {
		return errors.New("permission_denied")
	}
	user, e := h.Identity.Store.GetUser(ctx, ag.OwnerLC)
	if e != nil {
		return e
	}
	if user == nil || user.State != identity.UserActive {
		return errors.New("permission_denied")
	}
	scope, ok := h.FeishuReplies.Scope(r.Bot)
	if !ok || scope.App != r.App || scope.Tenant != r.Tenant || scope.Epoch != r.Epoch || h.FeishuReplies.CheckDomain == nil {
		return errors.New("permission_denied")
	}
	return h.FeishuReplies.CheckDomain(ctx, scope)
}
func externalHex(s string, n int) bool {
	if len(s) != n || s != strings.ToLower(s) {
		return false
	}
	_, e := hex.DecodeString(s)
	return e == nil
}
func (h *Hub) writeExternalSendCapability(c *sessionClient, env model.Envelope) {
	if !metaBool(env.Meta, externalSendCapability) {
		return
	}
	nonce := metaString(env.Meta, "external_send_cap_nonce")
	if !externalHex(nonce, 32) {
		return
	}
	c.stateMu.Lock()
	c.externalSendReady = false
	c.stateMu.Unlock()
	s := h.ExternalSends
	if s == nil || !s.Config.Enabled {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	// Advertise protocol support from dedicated admission, independently of a
	// transient directory read. Every body/query still rechecks current authority;
	// withholding support on a PG outage would trigger unsafe legacy fallback.
	if c.metricsAgentID == "" || c.fr1CredentialHash == "" || h.Identity == nil {
		return
	}
	c.stateMu.Lock()
	c.externalSendReady = true
	c.externalSendRequired = true
	c.stateMu.Unlock()
	meta := map[string]any{"type": "outbound_capabilities", "version": 1, externalSendCapability: true, "external_send_cap_nonce": nonce, "external_sender_agent_id": c.metricsAgentID, "system": true, "no_mirror": true}
	if err := c.write(ctx, model.Envelope{ID: randomHex(16), From: sessionAddress(systemAddressName, c.keyID), To: sessionAddress(c.sessionName, c.keyID), TS: time.Now().Unix(), Meta: meta}); err != nil && c.conn != nil {
		c.conn.CloseNow()
	}
}
func (h *Hub) writeExternalSendResult(ctx context.Context, c *sessionClient, source, digest, nonce, typ, state, reason string, r *externalsend.Record) {
	meta := map[string]any{"type": typ, "version": 1, "source_message_id": source, "request_digest": digest, "nonce": nonce, "state": state, "reason": reason, "durable": r != nil, "system": true, "no_mirror": true}
	if r != nil && state == externalsend.Sent {
		meta["external_message_id"] = r.MessageID
	}
	_ = c.write(ctx, model.Envelope{ID: randomHex(16), From: sessionAddress(systemAddressName, c.keyID), To: sessionAddress(c.sessionName, c.keyID), TS: time.Now().Unix(), Meta: meta})
}

var externalTargetPart = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,128}$`)
var externalTargetID = regexp.MustCompile(`^(ou|oc)_[A-Za-z0-9_-]+$`)

func externalSendTarget(target, owner string) bool {
	if len(target) > 512 {
		return false
	}
	p := strings.Split(target, "#")
	if len(p) != 2 && len(p) != 3 {
		return false
	}
	if !externalTargetID.MatchString(p[0]) || p[1] != owner {
		return false
	}
	for _, v := range p[1:] {
		if !externalTargetPart.MatchString(v) {
			return false
		}
	}
	return true
}
func (h *Hub) handleExternalSend(ctx context.Context, c *sessionClient, env model.Envelope) bool {
	typ := metaString(env.Meta, "type")
	_, requested := env.Meta[externalSendCapability]
	query := typ == "external_send_status_query_v1"
	connectionCtx := ctx
	ctx, cancelRequest := context.WithTimeout(ctx, 3*time.Second)
	defer cancelRequest()
	// Only ordinary-send transport is B-owned. Automatic replies, mirrors,
	// producer and terminal/event frames keep their existing legacy path.
	fallback, markedFallback := env.Meta[externalSendCapability].(bool)
	explicitFallback := typ == "" && markedFallback && !fallback
	if (!requested || explicitFallback) && !strings.HasPrefix(typ, "external_send_") {
		// Agent recovery is consumed by handleRecoverableOutbound even when
		// malformed; it cannot fall through into a legacy Feishu send. A valid
		// Agent named ou_*/oc_* must retain its identity/consent routing path.
		if _, agentRecovery := env.Meta[outboundRecoveryKey]; agentRecovery && !requested {
			return false
		}
		c.stateMu.Lock()
		required := c.externalSendRequired
		c.stateMu.Unlock()
		if required && (explicitFallback || metaBool(env.Meta, ipcBodyAMRMetaKey)) {
			// Match the legacy router's parser, not only B's narrower valid
			// address grammar: trim/Unicode aliases must not reopen its queue.
			target, err := parseAddress(env.To)
			if err == nil && (target.Kind == addressFeishu || isAddressableFeishuID(target.SessionName)) {
				return true
			}
		} // Never fall back after this connection requested the supported protocol.
		return false
	}
	nonce := metaString(env.Meta, "external_send_nonce")
	source := env.ID
	digest := metaString(env.Meta, "external_request_digest")
	response := externalSendCapability
	if query {
		nonce = metaString(env.Meta, "nonce")
		source = metaString(env.Meta, "source_message_id")
		digest = metaString(env.Meta, "request_digest")
		response = "external_send_status_result_v1"
	}
	reply := func(state, reason string, r *externalsend.Record) {
		h.writeExternalSendResult(ctx, c, source, digest, nonce, response, state, reason, r)
	}
	if !externalHex(nonce, 32) || !externalHex(source, 32) || !externalsend.ValidDigest(digest) {
		return true
	}
	c.stateMu.Lock()
	ready := c.externalSendReady
	c.stateMu.Unlock()
	service := h.ExternalSends
	if !ready || service == nil || !service.Config.Enabled || h.externalSendIdentity(ctx, c) != nil {
		reply(externalsend.Rejected, "permission_denied", nil)
		return true
	}
	k := externalsend.Key{Sender: c.metricsAgentID, Owner: c.keyID, Source: source}
	if query {
		if !externalSendVersionOne(env.Meta["version"]) || env.Body != "" || env.To != sessionAddress(systemAddressName, c.keyID) && env.To != "workpulse#enrolled" {
			reply(externalsend.Rejected, "permission_denied", nil)
			return true
		}
		c.stateMu.Lock()
		sec := time.Now().Unix()
		if c.externalQuerySecond != sec {
			c.externalQuerySecond = sec
			c.externalQueryCount = 0
		}
		c.externalQueryCount++
		allowed := c.externalQueryCount <= service.Config.QueryPerSecond
		c.stateMu.Unlock()
		if !allowed {
			reply(externalsend.Unknown, "external_result_capacity", nil)
			return true
		}
		r, e := service.Repo.GetExternalSendResult(ctx, k)
		if e != nil || r == nil {
			reason := "external_result_unavailable"
			if errors.Is(e, externalsend.ErrExpired) {
				reason = "external_result_expired"
			}
			reply(externalsend.Unknown, reason, nil)
			return true
		}
		if r.RequestDigest != digest {
			reply(externalsend.Rejected, "idempotency_conflict", nil)
			return true
		}
		r = h.projectContactExternalResult(ctx, r)
		if restored := h.restoreExternalSendFact(ctx, r); restored != nil {
			r = restored
		}
		reply(r.State, r.Reason, r)
		return true
	}
	if !metaBool(env.Meta, externalSendCapability) || !externalSendTarget(env.To, c.keyID) || env.Body == "" || len(env.Body) > 1<<20 || !reliablePrimaryEnvelope(env) {
		reply(externalsend.Rejected, "permission_denied", nil)
		return true
	}
	clean := env
	clean.Meta = map[string]any{}
	for key, value := range env.Meta {
		if key != hubIngressMetaKey {
			clean.Meta[key] = value
		}
	}
	semantic, e := externalsend.SemanticDigest(clean)
	if e != nil {
		reply(externalsend.Rejected, "external_confirmation_invalid", nil)
		return true
	}
	c.stateMu.Lock()
	if c.externalWaiters >= service.Config.MaxPending {
		c.stateMu.Unlock()
		reply(externalsend.Unknown, "external_result_capacity", nil)
		return true
	}
	c.externalWaiters++
	c.stateMu.Unlock()
	release := func() { c.stateMu.Lock(); c.externalWaiters--; c.stateMu.Unlock() }
	in := externalsend.Record{Key: k, RequestDigest: digest, SemanticDigest: semantic, CredentialHash: c.fr1CredentialHash, KeyVersion: externalsend.KeyVersion}
	r, fresh, e := service.Repo.ReserveExternalSend(ctx, in, service.Config.Limits)
	if e != nil {
		release()
		reason := "external_admission_unavailable"
		state := externalsend.Unknown
		if errors.Is(e, externalsend.ErrConflict) {
			reason = "idempotency_conflict"
			state = externalsend.Rejected
		}
		if errors.Is(e, externalsend.ErrCapacity) {
			reason = "external_result_capacity"
			state = externalsend.Rejected
		}
		if errors.Is(e, externalsend.ErrExpired) {
			reason = "external_result_expired"
		}
		reply(state, reason, nil)
		return true
	}
	if fresh {
		routed := clean
		routed.ID = r.JobID
		delete(routed.Meta, externalSendCapability)
		delete(routed.Meta, "external_send_nonce")
		delete(routed.Meta, "external_request_digest")
		routed.Meta[hubIngressMetaKey] = hubIngressAgent
		routeCtx := context.WithValue(ctx, externalSendAdmissionKey{}, r)
		if metaBool(routed.Meta, ipcBodyAMRMetaKey) {
			delete(routed.Meta, ipcBodyAMRMetaKey)
			h.routeIPCSendBodyAMR(routeCtx, c, routed)
		}
		if e = h.RouteEnvelope(routeCtx, routed); e != nil {
			persist, cancelPersist := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
			_ = service.Repo.MarkExternalSendUnknown(persist, r.JobID, "")
			cancelPersist()
		}
	}
	// A bounded, connection-owned observer may return the completed API fact to
	// send(). It never performs the send itself and cannot authorize a replay.
	if !h.backgroundWork("owned", func() {
		defer release()
		observe, cancel := context.WithTimeout(connectionCtx, 2*time.Second)
		defer cancel()
		stopOnHub := context.AfterFunc(h.lifetime().ctx, cancel)
		defer stopOnHub()
		ticker := time.NewTicker(40 * time.Millisecond)
		defer ticker.Stop()
		latest := r
		for {
			if found, err := service.Repo.GetExternalSendResult(observe, k); err == nil && found != nil {
				latest = found
			}
			latest = h.projectContactExternalResult(observe, latest)
			if latest.State == externalsend.Sent || latest.State == externalsend.Unknown || latest.State == externalsend.Rejected {
				break
			}
			select {
			case <-observe.Done():
				goto done
			case <-ticker.C:
			}
		}
	done:
		writeCtx, stop := context.WithTimeout(connectionCtx, time.Second)
		defer stop()
		if h.externalSendIdentity(writeCtx, c) == nil {
			h.writeExternalSendResult(writeCtx, c, source, digest, nonce, response, latest.State, latest.Reason, latest)
		}
	}) {
		release()
	}
	return true
}
func (h *Hub) commitExternalSend(ctx context.Context, m model.Message, to string) (bool, error) {
	r, _ := ctx.Value(externalSendAdmissionKey{}).(*externalsend.Record)
	if r == nil || r.JobID != m.ID {
		return false, nil
	}
	service := h.ExternalSends
	if service == nil {
		return true, errors.New("external_send_unavailable")
	}
	scope, ok := h.FeishuReplies.Scope(m.BotChannelID)
	if !ok {
		return true, errors.New("external_send_domain_invalid")
	}
	in := *r
	in.Bot = scope.Bot
	in.App = scope.App
	in.Tenant = scope.Tenant
	in.Epoch = scope.Epoch
	in.Recipient = to
	in.ChatType = string(m.ChatType)
	in.FR1IntentID = m.FR1IntentID
	if e := service.Validate(ctx, &in); e != nil {
		return true, e
	}
	m.Direction = model.DirectionOut
	m.Content = redact.Content(m.Content)
	var content struct {
		Text string `json:"text"`
	}
	if json.Unmarshal([]byte(m.Content), &content) != nil {
		return true, errors.New("external_send_payload_invalid")
	}
	in.PayloadHMAC = externalsend.PayloadSignature(service.Key, in, content.Text)
	return true, service.Repo.CommitExternalSendMessage(ctx, in, m)
}

func decodeExternalSendNumbers(data []byte, env *model.Envelope) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(env); err != nil {
		return err
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return errors.New("external_confirmation_invalid")
	}
	return nil
}

// A PG fact may repair SQLite only by the same immutable job, actor, credential,
// scope and signed physical payload. Lookup never calls Send or changes routing.
func (h *Hub) restoreExternalSendFact(ctx context.Context, r *externalsend.Record) *externalsend.Record {
	if r.State != externalsend.Unknown && r.State != externalsend.Sending {
		return nil
	}
	s := h.ExternalSends
	if s == nil || r.Attempt == "" || r.FR1IntentID == "" || h.FeishuReplies == nil || h.FeishuReplies.Journal == nil || len(h.FeishuReplies.Key) < 16 {
		return nil
	}
	old, e := h.FeishuReplies.Journal.Get(ctx, r.FR1IntentID)
	if e != nil || old.State != "sent" || old.KeyVersion != feishureply.KeyVersion || old.MessageID == "" || old.ID != r.FR1IntentID || old.SourceID != r.JobID || old.SenderAgentID != r.Key.Sender || AgentKeyID(old.OwnerLC) != r.Key.Owner || old.SenderCredential != r.CredentialHash || old.Scope.Bot != r.Bot || old.Scope.App != r.App || old.Scope.Tenant != r.Tenant || old.Scope.Epoch != r.Epoch || old.Recipient != r.Recipient {
		return nil
	}
	m, e := s.Repo.GetExternalSendPayload(ctx, r.JobID)
	if e != nil || m == nil || m.FR1IntentID != r.FR1IntentID {
		return nil
	}
	var body struct {
		Text string `json:"text"`
	}
	if json.Unmarshal([]byte(m.Content), &body) != nil || !externalsend.VerifyPayload(s.Key, *r, body.Text) {
		return nil
	}
	p := feishureply.Payload{Channel: r.Bot, ToID: r.Recipient, ToType: r.ChatType, Text: body.Text}
	if !hmac.Equal([]byte(old.HMAC), []byte(feishureply.Signature(h.FeishuReplies.Key, old.Scope, old.SenderAgentID, old.OwnerLC, p))) {
		return nil
	}
	if e = s.Repo.CompleteExternalSend(ctx, r.JobID, r.Attempt, old.MessageID, time.Now().UnixMilli()); e != nil {
		return nil
	}
	got, e := s.Repo.GetExternalSendResult(ctx, r.Key)
	if e != nil {
		return nil
	}
	return got
}

func externalSendVersionOne(v any) bool {
	switch n := v.(type) {
	case int:
		return n == 1
	case float64:
		return n == 1
	case json.Number:
		return n.String() == "1"
	}
	return false
}

// Lifetime-owned cleanup remains active with capability admission off. Every
// batch commits separately and the entire tick has a bounded storage budget.
func (h *Hub) StartExternalSendMaintenance() {
	s := h.ExternalSends
	if s == nil {
		return
	}
	h.externalMaintenanceOnce.Do(func() {
		h.backgroundWork("owned", func() {
			timer := time.NewTicker(time.Minute)
			defer timer.Stop()
			for {
				select {
				case <-h.lifetime().ctx.Done():
					return
				case now := <-timer.C:
					ctx, cancel := context.WithTimeout(h.lifetime().ctx, 2*time.Second)
					for ctx.Err() == nil {
						n, e := s.Repo.ExpireExternalSendResults(ctx, now)
						if e != nil || n < 256 {
							break
						}
					}
					cancel()
				}
			}
		})
	})
}

func (h *Hub) externalCurrentClient(c *sessionClient) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return c != nil && h.sessionClients[c.keyID][c.sessionName] == c
}
