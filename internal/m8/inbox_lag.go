package m8

import (
	"context"
	"encoding/json"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/model"
)

var inboxDeliveryID = regexp.MustCompile(`^dw-dlv_[0-9a-f]{32}$`)
var inboxInstance = regexp.MustCompile(`^[0-9a-f]{32}$`)

type inboxLagSample struct {
	Available      bool              `json:"available"`
	Schema         string            `json:"schema"`
	Instance       string            `json:"instance"`
	Seq            int64             `json:"seq"`
	Count          int64             `json:"disk_not_admitted_count"`
	Unknown        int64             `json:"dispatch_unknown_count"`
	Oldest         *int64            `json:"oldest_wait_ms"`
	ClockUncertain bool              `json:"clock_uncertain"`
	Deliveries     map[string]string `json:"deliveries"`
}
type inboxLagCache struct {
	sample   inboxLagSample
	received time.Time
}

func validInboxSample(s inboxLagSample) bool {
	if (s.Schema != "inbox-progress/v1" && s.Schema != "inbox-progress/v2") || !inboxInstance.MatchString(s.Instance) || s.Seq <= 0 || s.Seq > 1<<53 || s.Count < 0 || s.Unknown < 0 || s.Count > 1e9 || s.Unknown > 1e9 || len(s.Deliveries) > 256 {
		return false
	}
	if s.Count == 0 && s.Oldest != nil || s.Count > 0 && s.Oldest == nil {
		return false
	}
	if s.Oldest != nil && (*s.Oldest < 0 || *s.Oldest > 30*86400000) {
		return false
	}
	for id, stage := range s.Deliveries {
		if !inboxDeliveryID.MatchString(id) {
			return false
		}
		switch stage {
		case "disk_received", "adapter_queued", "dispatching", "model_admitted", "terminal", "unknown", "failed", "cancelled":
		default:
			return false
		}
	}
	return true
}

// Reserved telemetry/query controls never enter the conversation or delivery ACK pipeline.
func (h *Hub) handleInboxLagControl(ctx context.Context, c *sessionClient, env model.Envelope) bool {
	kind := metaString(env.Meta, "type")
	if kind != "inbox_progress_v1" && kind != "delivery_status_query_v1" {
		return false
	}
	if c == nil || len(env.Body) > 32768 {
		return true
	}
	now := h.now()
	h.mu.Lock()
	current := h.sessionClients[c.keyID][c.sessionName] == c
	lastAttempt := &c.lastInboxAttempt
	if kind == "delivery_status_query_v1" {
		lastAttempt = &c.lastInboxQuery
	}
	if !current || !lastAttempt.IsZero() && now.Sub(*lastAttempt) < 100*time.Millisecond {
		h.mu.Unlock()
		return true
	}
	*lastAttempt = now
	h.mu.Unlock()
	if kind == "delivery_status_query_v1" && metaBool(env.Meta, "receiver_backlog_v1") {
		if !h.receiverBacklogBinding(ctx, c) {
			return true
		}
	} else if _, ok := h.metricsBinding(ctx, c); !ok {
		return true
	}
	if kind == "delivery_status_query_v1" {
		nonce := metaString(env.Meta, "nonce")
		id := metaString(env.Meta, "delivery_id")
		if !inboxInstance.MatchString(nonce) || !inboxDeliveryID.MatchString(id) {
			return true
		}
		bounded, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		result := h.deliveryStatusForSender(bounded, c, id, metaBool(env.Meta, "receiver_backlog_v1"))
		_ = c.write(bounded, model.Envelope{ID: randomHex(16), From: sessionAddress(systemAddressName, c.keyID), To: sessionAddress(c.sessionName, c.keyID), TS: now.Unix(), Meta: map[string]any{"type": "delivery_status_result_v1", "nonce": nonce, "delivery_id": id, "result": result, "no_mirror": true, "system": true}})
		return true
	}
	var sample inboxLagSample
	decoder := json.NewDecoder(strings.NewReader(env.Body))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&sample) != nil || !validInboxSample(sample) {
		return true
	}
	var tail any
	if decoder.Decode(&tail) != io.EOF {
		return true
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.sessionClients[c.keyID][c.sessionName] != c {
		return true
	}
	if old := c.inboxLag; old != nil && (sample.Instance != old.sample.Instance || sample.Seq <= old.sample.Seq) {
		return true
	}
	c.inboxLag = &inboxLagCache{sample: sample, received: now}
	return true
}

// Public aggregate excludes delivery IDs and message contents. An absent or old
// snapshot is never represented as a fresh zero, and reads cannot renew it.
func (h *Hub) inboxLagForClient(ctx context.Context, c *sessionClient) map[string]any {
	result := map[string]any{"status": "offline", "source": "helper_self_report"}
	if c == nil {
		return result
	}
	if _, ok := h.metricsBinding(ctx, c); !ok {
		result["status"] = "unknown"
		return result
	}
	h.mu.Lock()
	if h.sessionClients[c.keyID][c.sessionName] != c {
		h.mu.Unlock()
		return result
	}
	if c.inboxLag == nil {
		h.mu.Unlock()
		result["status"] = "unsupported"
		return result
	}
	cache := c.inboxLag
	if !cache.sample.Available {
		h.mu.Unlock()
		result["status"] = "unknown"
		return result
	}
	sample := cache.sample
	h.mu.Unlock()
	// S-C5-ARCHIVE（C5A-003）：扣减「该席归档 ID∩上报 map 中 unknown 件」。
	// 一次部分索引查询（≤256 ID）；查询失败保持 helper 自报现状。map 256
	// 截断时扣减为下界（设计披露）。DB 查询不在 h.mu 内。
	resolvedUnknown := map[string]bool{}
	unknownEntries := 0
	if sample.Unknown > 0 {
		var unknownIDs []string
		for id, stage := range sample.Deliveries {
			if stage == "unknown" {
				unknownIDs = append(unknownIDs, id)
				unknownEntries++
			}
		}
		for id := range h.archivedDeliveryTimes(ctx, c.keyID, c.sessionName, unknownIDs) {
			resolvedUnknown[id] = true
		}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.sessionClients[c.keyID][c.sessionName] != c || c.inboxLag != cache {
		result["status"] = "unknown"
		return result
	}
	age := h.now().Sub(cache.received)
	result["observed_at_ms"] = c.inboxLag.received.UnixMilli()
	result["connection_generation"] = c.metricsGeneration
	result["connection_seq"] = c.connSeq
	result["sample_instance"] = c.inboxLag.sample.Instance
	result["sample_seq"] = c.inboxLag.sample.Seq
	if age < 0 || age >= 10*time.Second {
		result["status"] = "stale"
		return result
	}
	s := c.inboxLag.sample
	result["projection_seq"] = c.inboxProjectionSeq
	if s.Schema == "inbox-progress/v2" {
		// A truncated cohort cannot support an exact subtraction. Do not
		// guess or subtract a historical ID from another live unknown.
		if int64(unknownEntries) != s.Unknown {
			result["status"] = "unknown"
			return result
		}
		for id, stage := range s.Deliveries {
			if c.inboxCompleted[id] {
				if stage == "unknown" {
					resolvedUnknown[id] = true
				}
				if stage == "disk_received" || stage == "adapter_queued" || stage == "dispatching" {
					// No per-item age is available to recompute the oldest.
					result["status"] = "unknown"
					return result
				}
			}
		}
	}
	result["status"] = "ok"
	result["disk_not_admitted_count"] = s.Count
	unknown := s.Unknown - int64(len(resolvedUnknown))
	if unknown < 0 {
		unknown = 0
	}
	result["dispatch_unknown_count"] = unknown
	result["clock_uncertain"] = s.ClockUncertain
	result["remaining_fresh_ms"] = (10*time.Second - age).Milliseconds()
	result["oldest_wait_ms"] = nil
	if s.Oldest != nil {
		result["oldest_wait_ms"] = *s.Oldest + age.Milliseconds()
	}
	return result
}
func (h *Hub) currentInboxLag(ctx context.Context, fullName, agentID string) map[string]any {
	if h.Identity == nil {
		return map[string]any{"status": "unknown"}
	}
	ag, _, err := h.Identity.ResolveFullName(ctx, fullName)
	if err != nil || ag.ID != agentID {
		return map[string]any{"status": "unknown"}
	}
	h.mu.Lock()
	c := h.sessionClients[AgentKeyID(ag.OwnerLC)][ag.NameLC()]
	h.mu.Unlock()
	result := h.inboxLagForClient(ctx, c)
	result["agent_id"] = agentID
	return result
}

func deliveryOriginalIdentitiesMatch(delivery *model.SessionDelivery, sourceID, targetID string) bool {
	return delivery != nil && sourceID != "" && targetID != "" &&
		delivery.SourceAgentID == sourceID && delivery.TargetAgentID == targetID
}

// Durable provenance proves ownership; current membership is rechecked on every
// query (and on the immediate receipt path), including leader-only exclusions.
func (h *Hub) deliveryStatusForSender(ctx context.Context, c *sessionClient, id string, withBacklog ...bool) map[string]any {
	includeBacklog := len(withBacklog) > 0 && withBacklog[0]
	denied := map[string]any{"ok": false, "status": "denied"}
	if h.Repo == nil || h.Identity == nil || c == nil || !inboxDeliveryID.MatchString(id) {
		return denied
	}
	if includeBacklog {
		if !h.receiverBacklogBinding(ctx, c) {
			return denied
		}
	} else if _, ok := h.metricsBinding(ctx, c); !ok {
		return denied
	}
	delivery, err := h.Repo.GetSessionDelivery(ctx, id)
	if err != nil || delivery == nil {
		return denied
	}
	var original model.Envelope
	if json.Unmarshal([]byte(delivery.Envelope), &original) != nil || original.From != sessionAddress(c.sessionName, c.keyID) {
		return denied
	}
	source, ok := h.newPlatformAgentAt(ctx, c.keyID, c.sessionName)
	if !ok {
		return denied
	}
	target, ok := h.newPlatformAgentAt(ctx, delivery.KeyID, delivery.SessionName)
	if !ok {
		return denied
	}
	// New authoritative fields require immutable original identities. Rows with
	// any partial/mismatched provenance are indistinguishable from an unknown ID.
	// Pre-provenance legacy rows keep only their historical observational fields.
	legacyWithoutProvenance := delivery.SourceAgentID == "" && delivery.TargetAgentID == ""
	if !legacyWithoutProvenance && !deliveryOriginalIdentitiesMatch(delivery, source.ID, target.ID) {
		return denied
	}
	user, err := h.Identity.Store.GetUser(ctx, target.OwnerLC)
	if err != nil || user.State != identity.UserActive {
		return denied
	}
	allowed, err := h.Identity.AgentsCanCommunicate(ctx, source, target)
	if err != nil || !allowed {
		return denied
	}
	h.mu.Lock()
	targetClient := h.sessionClients[delivery.KeyID][delivery.SessionName]
	h.mu.Unlock()
	aggregate := h.inboxLagForClient(ctx, targetClient)
	phase := "unknown"
	if aggregate["status"] == "ok" {
		h.mu.Lock()
		if targetClient != nil && targetClient.inboxLag != nil && h.sessionClients[delivery.KeyID][delivery.SessionName] == targetClient && targetClient.inboxLag.sample.Seq == aggregate["sample_seq"] && targetClient.inboxLag.sample.Instance == aggregate["sample_instance"] {
			if s := targetClient.inboxLag.sample.Deliveries[id]; s != "" {
				phase = s
			}
		}
		h.mu.Unlock()
	}
	// S-C5-ARCHIVE（C5A-003）：归档件逐件状态返回 archived 阶段，优先于
	// helper 自报 map（map 可能仍列旧 unknown；归档是 Hub 权威终态）。
	archived := h.sessionDeliveryArchiveInfo(ctx, id) != nil
	if archived {
		phase = "archived"
	}
	// Legacy processed is intentionally not used as model admission evidence.
	// Sender receipts expose aggregate health, not the target's private epochs.
	delete(aggregate, "connection_generation")
	delete(aggregate, "sample_instance")
	result := map[string]any{"ok": true, "status": "ok", "delivery_id": id, "source_message_id": delivery.SourceMessageID, "phase": phase, "inbox_lag": aggregate}
	if legacyWithoutProvenance {
		return result
	}
	// No queue rank or durable state is read before immutable identity binding.
	deliveryState := publicDeliveryState(delivery.State)
	if archived {
		deliveryState = "archived"
	}
	var queuePosition any
	if position, err := h.Repo.SessionDeliveryQueuePosition(ctx, id, delivery.KeyID, delivery.SessionName, target.ID, h.now()); err == nil && position != nil {
		queuePosition = *position
	}
	publicState := map[string]any{
		"delivery_state": deliveryState, "queue_position": queuePosition,
		"terminal_reason": publicDeliveryTerminalReason(deliveryState, delivery.LastError),
		"withdrawn":       deliveryState == "withdrawn",
	}
	for key, value := range publicState {
		result[key] = value
	}
	if !includeBacklog {
		return result
	}
	// Authorization above is the original status query's check. The optional
	// aggregate itself reads only a ready scalar cache; queue_position above is
	// the separate, bounded P2d status read.
	if !strings.Contains(delivery.SourceType, "/subagent/") && deliveryOriginalIdentitiesMatch(delivery, source.ID, target.ID) {
		if b, ok := h.readyReceiverBacklog(delivery.KeyID, delivery.SessionName, target.ID); ok {
			result["receiver_backlog"] = b
			result["receiver_backlog_level"] = backlogLevel(b)
		}
		h.refreshReceiverBacklogLater(delivery.KeyID, delivery.SessionName, target.ID)
	}
	return result
}

// Current authenticated connection only. Completion is an observational fact,
// never a durable receipt, an ACK, or permission to replay uncertain input.
func (h *Hub) observeInboxCompletion(c *sessionClient, ev amrSessionEvent) {
	if c == nil || !amrTerminalEvent(ev) || !inboxDeliveryID.MatchString(ev.DeliveryID) {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.sessionClients[c.keyID][c.sessionName] != c || c.metricsAgentID == "" {
		return
	}
	if c.inboxCompleted[ev.DeliveryID] {
		return
	}
	if c.inboxCompleted == nil {
		c.inboxCompleted = make(map[string]bool)
	}
	if len(c.inboxCompletedOrder) >= 4096 {
		// At most 256 current sample IDs are pinned. A completion already
		// reflected in that sample must not reappear as unknown on a flood.
		evict := 0
		for evict < len(c.inboxCompletedOrder) {
			stage := ""
			if c.inboxLag != nil {
				stage = c.inboxLag.sample.Deliveries[c.inboxCompletedOrder[evict]]
			}
			if stage != "unknown" && stage != "disk_received" && stage != "adapter_queued" && stage != "dispatching" {
				break
			}
			evict++
		}
		if evict == len(c.inboxCompletedOrder) {
			return
		} // Defensive: never exceed the hard cap.
		delete(c.inboxCompleted, c.inboxCompletedOrder[evict])
		copy(c.inboxCompletedOrder[evict:], c.inboxCompletedOrder[evict+1:])
		c.inboxCompletedOrder = c.inboxCompletedOrder[:len(c.inboxCompletedOrder)-1]
	}
	c.inboxCompleted[ev.DeliveryID] = true
	c.inboxCompletedOrder = append(c.inboxCompletedOrder, ev.DeliveryID)
	if c.inboxProjectionSeq < 1<<53 {
		c.inboxProjectionSeq++
	}
}
