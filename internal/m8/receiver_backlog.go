package m8

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/model"
)

const receiverBacklogCapability = "receiver-backlog/v1"
const receiverBacklogFreshness = 15 * time.Second // 5s telemetry heartbeat x 3.

type receiverBacklogSample struct {
	Schema       string `json:"schema"`
	Instance     string `json:"instance"`
	Seq          int64  `json:"seq"`
	Available    bool   `json:"available"`
	LocalPending *int64 `json:"local_pending"`
	Busy         *bool  `json:"busy"`
	LongTurn     *bool  `json:"long_turn"`
	Oldest       *int64 `json:"oldest_age_seconds"`
	AsOf         string `json:"as_of"`
	AgeMS        *int64 `json:"age_ms"`
}
type receiverBacklogCache struct {
	sample   receiverBacklogSample
	received time.Time
}
type receiverBacklogRepository interface {
	ReadDeliveryBacklog(context.Context, string, string, string) (model.DeliveryBacklogCounts, error)
}

// Unlike disk metrics this exposes no host/namespace resources. Both hosted and
// selfhost Agents may report their own authenticated delivery queue, never From.
func (h *Hub) receiverBacklogBinding(ctx context.Context, c *sessionClient) bool {
	if h.Identity == nil || c == nil || c.metricsAgentID == "" {
		return false
	}
	ag, err := h.Identity.Store.GetAgent(ctx, c.metricsAgentID)
	if err != nil || ag == nil || ag.State != identity.AgentActive || (ag.Origin != identity.OriginSelfhost && ag.Origin != identity.OriginHosted) || AgentKeyID(ag.OwnerLC) != c.keyID || ag.NameLC() != c.sessionName {
		return false
	}
	u, err := h.Identity.Store.GetUser(ctx, ag.OwnerLC)
	return err == nil && u != nil && u.State == identity.UserActive
}

func decodeReceiverBacklog(raw any) (receiverBacklogSample, bool) {
	var s receiverBacklogSample
	fields, ok := raw.(map[string]any)
	if !ok || len(fields) > 10 {
		return s, false
	}
	for _, v := range fields {
		switch v := v.(type) {
		case string:
			if len(v) > 64 {
				return s, false
			}
		case nil, bool, float64, int, int64, json.Number:
		default:
			return s, false
		}
	}
	data, err := json.Marshal(raw)
	if err != nil || len(data) > 2048 {
		return s, false
	}
	d := json.NewDecoder(strings.NewReader(string(data)))
	d.DisallowUnknownFields()
	if d.Decode(&s) != nil {
		return s, false
	}
	var tail any
	if d.Decode(&tail) != io.EOF {
		return s, false
	}
	if s.AgeMS == nil || *s.AgeMS < 0 || *s.AgeMS > 315360000000 {
		return s, false
	}
	if s.Schema != receiverBacklogCapability || !inboxInstance.MatchString(s.Instance) || s.Seq < 1 || s.Seq > 1<<53 {
		return s, false
	}
	if _, err := time.Parse(time.RFC3339Nano, s.AsOf); err != nil {
		return s, false
	}
	if !s.Available {
		return s, s.LocalPending == nil && s.Busy == nil && s.LongTurn == nil && s.Oldest == nil
	}
	if s.LocalPending == nil || *s.LocalPending < 0 || *s.LocalPending > 1e9 {
		return s, false
	}
	if *s.LocalPending == 0 && s.Oldest != nil || *s.LocalPending > 0 && (s.Oldest == nil || *s.Oldest < 0 || *s.Oldest > 315360000) {
		return s, false
	}
	if s.LongTurn != nil && *s.LongTurn && (s.Busy == nil || !*s.Busy) {
		return s, false
	}
	return s, true
}

// Advisory telemetry never rejects an ACK, acknowledges a delivery, or changes
// retry/termination policy. An old/replayed sample cannot extend freshness.
func (h *Hub) observeReceiverBacklog(ctx context.Context, c *sessionClient, raw any) {
	if raw == nil || c == nil {
		return
	}
	now := h.now()
	h.mu.Lock()
	if h.sessionClients[c.keyID][c.sessionName] != c || !c.lastBacklogAttempt.IsZero() && now.Sub(c.lastBacklogAttempt) < 100*time.Millisecond {
		h.mu.Unlock()
		return
	}
	c.lastBacklogAttempt = now
	h.mu.Unlock()
	s, ok := decodeReceiverBacklog(raw)
	if !ok {
		return
	}
	h.mu.Lock()
	old := c.receiverBacklog
	replayed := old != nil && (s.Instance != old.sample.Instance || s.Seq <= old.sample.Seq)
	h.mu.Unlock()
	if replayed {
		return
	}
	// The immutable Agent ID/key/session were bound at credential admission.
	// Do not put fresh identity/database reads on the ACK worker. The detached
	// aggregate reader rechecks active identity before publishing any view.
	if c.metricsAgentID == "" {
		return
	}
	// Anchor to the Reader arrival, not the time the business worker finally
	// processes the frame. ACKs may also carry a cached helper observation.
	received := now
	if c.ingress != nil {
		c.ingress.mu.Lock()
		at := c.ingress.activeAt
		c.ingress.mu.Unlock()
		if !at.IsZero() {
			received = at
		}
	}
	received = received.Add(-time.Duration(*s.AgeMS) * time.Millisecond)
	h.mu.Lock()
	if h.sessionClients[c.keyID][c.sessionName] != c {
		h.mu.Unlock()
		return
	}
	if old := c.receiverBacklog; old != nil && (s.Instance != old.sample.Instance || s.Seq <= old.sample.Seq) {
		h.mu.Unlock()
		return
	}
	c.receiverBacklog = &receiverBacklogCache{sample: s, received: received}
	h.mu.Unlock()
	if c.conn != nil {
		h.refreshReceiverBacklogLater(c.keyID, c.sessionName, c.metricsAgentID)
	}

}

func (h *Hub) handleReceiverBacklogHeartbeat(ctx context.Context, c *sessionClient, env model.Envelope) bool {
	if metaString(env.Meta, "type") != "receiver_backlog_v1" {
		return false
	}
	h.observeReceiverBacklog(ctx, c, env.Meta["receiver_backlog"])
	return true // Reserved even if rejected: never a model/business message.
}

func backlogThresholds() (int64, int64) {
	parse := func(name string, fallback int64) int64 {
		n, e := strconv.ParseInt(os.Getenv(name), 10, 64)
		if e != nil || n < 1 || n > 315360000 {
			return fallback
		}
		return n
	}
	notice := parse("DW_DELIVERY_BACKLOG_NOTICE_SECONDS", 1800)
	alert := parse("DW_DELIVERY_BACKLOG_ALERT_SECONDS", 14400)
	if alert <= notice {
		return 1800, 14400
	}
	return notice, alert
}
func backlogLevel(b model.ReceiverBacklog) string {
	if b.OldestPendingAgeSeconds == nil {
		return "unknown"
	}
	n, a := backlogThresholds()
	if *b.OldestPendingAgeSeconds > a {
		return "alert"
	}
	if *b.OldestPendingAgeSeconds > n {
		return "notice"
	}
	return "normal"
}

// Snapshot has exactly the seven public fields from DESIGN §6. Unknowns are
// null. Stale reports contribute no local/busy values; queue age is the oldest
// *known* pending age, a lower bound when the helper is stale.
func (h *Hub) receiverBacklogForTarget(ctx context.Context, keyID, session, agentID string) model.ReceiverBacklog {
	out := model.ReceiverBacklog{Stale: true}
	if h.Identity == nil || agentID == "" {
		return out
	}
	ag, err := h.Identity.Store.GetAgent(ctx, agentID)
	if err != nil || ag == nil || ag.State != identity.AgentActive || (ag.Origin != identity.OriginSelfhost && ag.Origin != identity.OriginHosted) || AgentKeyID(ag.OwnerLC) != keyID || ag.NameLC() != session {
		return out
	}
	user, err := h.Identity.Store.GetUser(ctx, ag.OwnerLC)
	if err != nil || user == nil || user.State != identity.UserActive {
		return out
	}
	now := h.now()
	var oldest *int64
	// Observational reads have a hard budget and cannot change accepted/outcome.
	if repo, ok := h.Repo.(receiverBacklogRepository); ok {
		bounded, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
		counts, err := repo.ReadDeliveryBacklog(bounded, keyID, session, agentID)
		cancel()
		if err == nil && !counts.UnknownScope {
			n := counts.Queued
			out.HubQueued = &n
			if counts.Oldest != nil {
				age := int64(now.Sub(*counts.Oldest) / time.Second)
				if age >= 0 {
					oldest = &age
				}
			}
		}
	}
	h.mu.Lock()
	c := h.sessionClients[keyID][session]
	var cache *receiverBacklogCache
	if c != nil && c.metricsAgentID == agentID {
		cache = c.receiverBacklog
	}
	if cache != nil {
		at := cache.received.UTC().Format(time.RFC3339Nano)
		out.AsOf = &at
	}
	if cache != nil && cache.sample.Available {
		age := now.Sub(cache.received)
		if age >= 0 && age < receiverBacklogFreshness {
			s := cache.sample
			out.ReceiverLocalPending = s.LocalPending
			out.ReceiverBusy = s.Busy
			out.ReceiverLongTurn = s.LongTurn
			out.Stale = out.HubQueued == nil
			at := cache.received.UTC().Format(time.RFC3339Nano)
			out.AsOf = &at
			if s.Oldest != nil {
				a := *s.Oldest + int64(age/time.Second)
				if oldest == nil || a > *oldest {
					oldest = &a
				}
			}
		}
	}
	h.mu.Unlock()
	if oldest == nil && !out.Stale && out.HubQueued != nil && *out.HubQueued == 0 && out.ReceiverLocalPending != nil && *out.ReceiverLocalPending == 0 {
		n := int64(0)
		oldest = &n
	}
	out.OldestPendingAgeSeconds = oldest
	return out
}

// Owner's existing Console agent guard supplies the canonical authorized name.
func (h *Hub) HandleConsoleReceiverBacklog(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "method not allowed", 405)
		return
	}
	owner, ok := h.helperConsoleActor(w, r)
	if !ok {
		return
	}
	full := r.PathValue("sessionName")
	if h.Identity == nil {
		http.NotFound(w, r)
		return
	}
	ag, _, err := h.Identity.ResolveFullName(r.Context(), full)
	if err != nil || ag == nil || ag.State != identity.AgentActive {
		http.NotFound(w, r)
		return
	}
	if ag.OwnerLC != owner {
		http.Error(w, "forbidden", 403)
		return
	}
	b := h.receiverBacklogForTarget(r.Context(), AgentKeyID(ag.OwnerLC), ag.NameLC(), ag.ID)
	n, a := backlogThresholds()
	w.Header().Set("Content-Type", "application/json")
	remaining := int64(0)
	if !b.Stale && b.AsOf != nil {
		if at, e := time.Parse(time.RFC3339Nano, *b.AsOf); e == nil {
			remaining = (receiverBacklogFreshness - h.now().Sub(at)).Milliseconds()
			if remaining < 0 {
				remaining = 0
			}
		}
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"receiver_backlog_valid_for_ms": remaining, "agent_id": ag.ID, "receiver_backlog": b, "receiver_backlog_level": backlogLevel(b), "receiver_backlog_policy": map[string]int64{"notice_seconds": n, "alert_seconds": a}})
}

// Only ready, recent views may be attached to receipts/status. Slow storage is
// detached from the delivery worker and the caller never waits for a cache miss.
type receiverBacklogView struct {
	value               *model.ReceiverBacklog
	captured, attempted time.Time
	connection          *sessionClient
	pending             bool
}

func backlogViewKey(key, session, agent string) string {
	return key + "\x00" + session + "\x00" + agent
}
func (h *Hub) refreshReceiverBacklogLater(key, session, agent string) {
	if agent == "" {
		return
	}
	now := h.now()
	k := backlogViewKey(key, session, agent)
	h.mu.Lock()
	if h.receiverBacklogViews == nil {
		h.receiverBacklogViews = make(map[string]*receiverBacklogView)
	}
	if h.receiverBacklogWorkers == nil {
		h.receiverBacklogWorkers = make(chan struct{}, 8)
	}
	view := h.receiverBacklogViews[k]
	if view != nil && (view.pending || (!view.attempted.IsZero() && now.Sub(view.attempted) >= 0 && now.Sub(view.attempted) < time.Second)) {
		h.mu.Unlock()
		return
	}
	if view == nil {
		if len(h.receiverBacklogViews) >= 4096 {
			for id, v := range h.receiverBacklogViews {
				if !v.pending && now.Sub(v.attempted) > time.Minute {
					delete(h.receiverBacklogViews, id)
				}
			}
			if len(h.receiverBacklogViews) >= 4096 {
				h.mu.Unlock()
				return
			}
		}
		view = &receiverBacklogView{}
		h.receiverBacklogViews[k] = view
	}
	workers := h.receiverBacklogWorkers
	select {
	case workers <- struct{}{}:
	default:
		h.mu.Unlock()
		return
	}
	view.pending = true
	view.attempted = now
	conn := h.sessionClients[key][session]
	h.mu.Unlock()
	run := func() {
		defer func() { <-workers }()
		ctx, cancel := context.WithTimeout(h.backgroundContext(), 50*time.Millisecond)
		defer cancel()
		captured := h.now()
		b := h.receiverBacklogForTarget(ctx, key, session, agent)
		h.mu.Lock()
		defer h.mu.Unlock()
		if h.receiverBacklogViews[k] != view {
			return
		}
		view.pending = false
		if ctx.Err() != nil || h.sessionClients[key][session] != conn {
			return
		}
		view.value = &b
		view.captured = captured
		view.connection = conn
	}
	if !h.backgroundWork("owned", run) {
		<-workers
		h.mu.Lock()
		view.pending = false
		h.mu.Unlock()
	}
}
func (h *Hub) readyReceiverBacklog(key, session, agent string) (model.ReceiverBacklog, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	v := h.receiverBacklogViews[backlogViewKey(key, session, agent)]
	now := h.now()
	if v == nil || v.value == nil || h.sessionClients[key][session] != v.connection || now.Sub(v.captured) < 0 || now.Sub(v.captured) >= 5*time.Second {
		return model.ReceiverBacklog{}, false
	}
	b := *v.value
	if b.HubQueued == nil && b.ReceiverLocalPending == nil {
		return model.ReceiverBacklog{}, false
	}
	if !b.Stale && b.AsOf != nil {
		at, e := time.Parse(time.RFC3339Nano, *b.AsOf)
		if e != nil || now.Sub(at) < 0 || now.Sub(at) >= receiverBacklogFreshness {
			return model.ReceiverBacklog{}, false
		}
	}
	if b.OldestPendingAgeSeconds != nil && ((b.HubQueued != nil && *b.HubQueued > 0) || (b.ReceiverLocalPending != nil && *b.ReceiverLocalPending > 0)) {
		age := *b.OldestPendingAgeSeconds + int64(now.Sub(v.captured)/time.Second)
		b.OldestPendingAgeSeconds = &age
	}
	return b, true
}
