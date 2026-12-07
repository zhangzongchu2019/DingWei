package m8

import (
	"context"
	"encoding/json"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/store"
)

// deliveryWithdrawalRepository is deliberately optional: the versioned control
// plane stays unavailable on older/fake repositories instead of weakening the
// durable nonce and connection fence.
type deliveryWithdrawalRepository interface {
	RequestSessionDeliveryWithdraw(context.Context, string, string, string, string, string, int, time.Time) (*store.SessionDeliveryWithdrawal, string, error)
	ListSessionDeliveryWithdrawing(context.Context, string, string, string, int) ([]store.SessionDeliveryWithdrawal, error)
	BindSessionDeliveryWithdrawConnection(context.Context, string, string, string, string, string, int) (bool, error)
	ConfirmSessionDeliveryWithdraw(context.Context, string, string, string, string, string, int, time.Time) (bool, error)
	AbortSessionDeliveryWithdraw(context.Context, string, string, string, string, string, int, time.Time) (bool, error)
}

func sessionSupportsDeliveryWithdraw(c *sessionClient) bool {
	if c == nil {
		return false
	}
	c.stateMu.Lock()
	defer c.stateMu.Unlock()
	return c.deliveryWithdrawV1
}

func deliveryWithdrawResult(status, id string) map[string]any {
	return map[string]any{
		"ok":          status == "withdrawn" || status == "already_withdrawn",
		"status":      status,
		"delivery_id": id,
		"withdrawn":   status == "withdrawn" || status == "already_withdrawn",
	}
}

func (h *Hub) writeDeliveryWithdrawResult(ctx context.Context, c *sessionClient, id, nonce, status string) {
	if c == nil || !inboxDeliveryID.MatchString(id) || !inboxInstance.MatchString(nonce) {
		return
	}
	bounded, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	_ = c.write(bounded, model.Envelope{
		ID: randomHex(16), From: sessionAddress(systemAddressName, c.keyID),
		To: sessionAddress(c.sessionName, c.keyID), TS: h.now().Unix(),
		Meta: map[string]any{
			"type": "delivery_withdraw_result_v1", "nonce": nonce,
			"delivery_id": id, "result": deliveryWithdrawResult(status, id),
			"no_mirror": true, "system": true,
		},
	})
}

// handleDeliveryWithdrawControl handles the sender side. A queued row settles
// locally; an already handed-off row is changed only when the current helper
// proves support for the versioned withdrawal protocol.
func (h *Hub) handleDeliveryWithdrawControl(ctx context.Context, c *sessionClient, env model.Envelope) bool {
	if metaString(env.Meta, "type") != "delivery_withdraw_request_v1" {
		return false
	}
	if c == nil || len(env.Body) != 0 {
		return true
	}
	now := h.now()
	h.mu.Lock()
	current := h.sessionClients[c.keyID][c.sessionName] == c
	if !current || (!c.lastDeliveryWithdrawAttempt.IsZero() && now.Sub(c.lastDeliveryWithdrawAttempt) < 100*time.Millisecond) {
		h.mu.Unlock()
		return true
	}
	c.lastDeliveryWithdrawAttempt = now
	h.mu.Unlock()
	nonce := metaString(env.Meta, "nonce")
	id := metaString(env.Meta, "delivery_id")
	if !inboxInstance.MatchString(nonce) || !inboxDeliveryID.MatchString(id) || setDeliveryControlKeys(env.Meta, "type", "nonce", "delivery_id", "no_mirror") {
		return true
	}
	bounded, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	// Reuse the status path's original-sender, active-owner, immutable-target and
	// current-ACL checks. No body, target epoch or private connection data is
	// returned by this mutation result.
	if h.deliveryStatusForSender(bounded, c, id)["ok"] != true {
		h.writeDeliveryWithdrawResult(bounded, c, id, nonce, "denied")
		return true
	}
	delivery, err := h.Repo.GetSessionDelivery(bounded, id)
	if err != nil || delivery == nil {
		h.writeDeliveryWithdrawResult(bounded, c, id, nonce, "unknown")
		return true
	}
	target, ok := h.newPlatformAgentAt(bounded, delivery.KeyID, delivery.SessionName)
	source, sourceOK := h.newPlatformAgentAt(bounded, c.keyID, c.sessionName)
	if !ok || !sourceOK || !deliveryOriginalIdentitiesMatch(delivery, source.ID, target.ID) {
		// Observation compatibility for pre-provenance rows is not mutation
		// authorization. Withdrawal always requires both immutable identities.
		h.writeDeliveryWithdrawResult(bounded, c, id, nonce, "denied")
		return true
	}
	targetID := delivery.TargetAgentID
	h.mu.Lock()
	targetClient := h.sessionClients[delivery.KeyID][delivery.SessionName]
	h.mu.Unlock()
	capable := sessionSupportsDeliveryWithdraw(targetClient)
	if targetClient != nil && targetClient.conn != nil {
		h.mu.Lock()
		current = h.sessionClients[targetClient.keyID][targetClient.sessionName] == targetClient
		h.mu.Unlock()
		capable = capable && current
	}
	if delivery.State == "withdrawing" {
		if targetClient != nil && !capable {
			h.writeDeliveryWithdrawResult(bounded, c, id, nonce, "upgrade_required")
			return true
		}
		if capable {
			h.backgroundWork("owned", func() { h.resumeSessionDeliveryWithdrawals(context.Background(), targetClient) })
		}
		h.writeDeliveryWithdrawResult(bounded, c, id, nonce, "withdrawing")
		return true
	}
	// Only a present helper known to be old is rejected before creating an
	// intent. Offline capability is unknowable: persist first, then resume on
	// the next capable connection instead of losing a long-offline withdrawal.
	if (delivery.State == "sent" || delivery.State == "delivered") && targetClient != nil && !capable {
		h.writeDeliveryWithdrawResult(bounded, c, id, nonce, "upgrade_required")
		return true
	}
	repo, ok := h.Repo.(deliveryWithdrawalRepository)
	if !ok {
		h.writeDeliveryWithdrawResult(bounded, c, id, nonce, "unknown")
		return true
	}
	connectionSeq := 0
	if targetClient != nil {
		connectionSeq = targetClient.connSeq
	}
	if connectionSeq < 1 {
		connectionSeq = 1 // local queued CAS has no target ACK to fence.
	}
	intent, result, err := repo.RequestSessionDeliveryWithdraw(bounded, id, delivery.KeyID, delivery.SessionName, targetID, nonce, connectionSeq, now.UTC())
	if err != nil {
		result = "unknown"
	}
	if result != "withdrawing" || intent == nil {
		if result == "withdrawn" || result == "already_withdrawn" {
			h.publishDeliveryUpdateForDelivery(*delivery, "withdrawn", "helper_received", "withdrawn", "")
		}
		h.writeDeliveryWithdrawResult(bounded, c, id, nonce, result)
		return true
	}
	// A pre-existing intent keeps its original nonce. Tell a newer caller that
	// it is still pending rather than waiting on an ACK it cannot correlate.
	if intent.Nonce != nonce {
		h.writeDeliveryWithdrawResult(bounded, c, id, nonce, "withdrawing")
		return true
	}
	h.publishDeliveryUpdateForDelivery(*delivery, "withdrawing", "helper_received", "withdrawing", "")
	if !capable {
		status := "withdrawing"
		if targetClient != nil {
			status = "upgrade_required"
		}
		h.writeDeliveryWithdrawResult(bounded, c, id, nonce, status)
		return true
	}
	if err := h.writeDeliveryWithdrawToHelper(bounded, targetClient, delivery, *intent); err != nil {
		h.writeDeliveryWithdrawResult(bounded, c, id, nonce, "unknown")
	}
	h.scheduleDeliveryWithdrawResume(targetClient, 2*time.Second)
	// No immediate success: only the current helper's durable ACK may settle it.
	return true
}

func setDeliveryControlKeys(meta map[string]any, allowed ...string) bool {
	if len(meta) != len(allowed) {
		return true
	}
	for _, key := range allowed {
		if _, ok := meta[key]; !ok {
			return true
		}
	}
	return false
}

func (h *Hub) writeDeliveryWithdrawToHelper(ctx context.Context, c *sessionClient, delivery *model.SessionDelivery, intent store.SessionDeliveryWithdrawal) error {
	if c == nil || delivery == nil || !sessionSupportsDeliveryWithdraw(c) {
		return errDeliveryWithdrawUnavailable
	}
	target, ok := h.newPlatformAgentAt(ctx, c.keyID, c.sessionName)
	if !ok || delivery.TargetAgentID == "" || delivery.TargetAgentID != target.ID || intent.TargetAgentID != target.ID {
		return errDeliveryWithdrawUnavailable
	}
	h.mu.Lock()
	current := h.sessionClients[c.keyID][c.sessionName] == c
	h.mu.Unlock()
	if !current && c.conn != nil {
		return errDeliveryWithdrawUnavailable
	}
	var original model.Envelope
	if json.Unmarshal([]byte(delivery.Envelope), &original) != nil {
		return errDeliveryWithdrawUnavailable
	}
	meta := map[string]any{
		"type": "delivery_withdraw_v1", "delivery_id": intent.DeliveryID,
		"nonce": intent.Nonce, "no_mirror": true, "system": true,
	}
	// Preserve only scoped-subagent route evidence, never the body or sender
	// metadata. The ACK path checks the same persisted route again.
	for _, key := range []string{"target_node_id", "lane_generation"} {
		if value, ok := original.Meta[key]; ok {
			meta[key] = value
		}
	}
	return c.write(ctx, model.Envelope{
		ID: randomHex(16), From: sessionAddress(systemAddressName, c.keyID),
		To: sessionAddress(c.sessionName, c.keyID), TS: h.now().Unix(), Meta: meta,
	})
}

var errDeliveryWithdrawUnavailable = &deliveryWithdrawUnavailableError{}

type deliveryWithdrawUnavailableError struct{}

func (*deliveryWithdrawUnavailableError) Error() string {
	return "delivery withdrawal connection unavailable"
}

// handleSessionDeliveryWithdrawAck runs before ordinary body routing. Every
// field is fenced by the current target connection and the persisted intent.
func (h *Hub) handleSessionDeliveryWithdrawAck(ctx context.Context, c *sessionClient, env model.Envelope) bool {
	if metaString(env.Meta, "type") != "delivery_withdraw_ack_v1" {
		return false
	}
	repo, ok := h.Repo.(deliveryWithdrawalRepository)
	if !ok || c == nil || !sessionSupportsDeliveryWithdraw(c) {
		return true
	}
	id := metaString(env.Meta, "delivery_id")
	nonce := metaString(env.Meta, "nonce")
	result := metaString(env.Meta, "result")
	if !inboxDeliveryID.MatchString(id) || !inboxInstance.MatchString(nonce) ||
		(result != "withdrawn" && result != "already_withdrawn" && result != "not_withdrawable") ||
		!h.subAgentACKAllowed(ctx, c, env, id) {
		return true
	}
	h.mu.Lock()
	current := h.sessionClients[c.keyID][c.sessionName] == c
	h.mu.Unlock()
	if !current && c.conn != nil {
		return true
	}
	delivery, err := h.Repo.GetSessionDelivery(ctx, id)
	if err != nil || delivery == nil || delivery.KeyID != c.keyID || delivery.SessionName != c.sessionName || delivery.State != "withdrawing" {
		return true
	}
	target, ok := h.newPlatformAgentAt(ctx, c.keyID, c.sessionName)
	if !ok || delivery.TargetAgentID == "" || delivery.TargetAgentID != target.ID {
		return true
	}
	targetID := target.ID
	settled := false
	status := "unknown"
	switch result {
	case "withdrawn", "already_withdrawn":
		settled, err = repo.ConfirmSessionDeliveryWithdraw(ctx, id, c.keyID, c.sessionName, targetID, nonce, c.connSeq, h.now().UTC())
		status = "withdrawn"
	case "not_withdrawable":
		settled, err = repo.AbortSessionDeliveryWithdraw(ctx, id, c.keyID, c.sessionName, targetID, nonce, c.connSeq, h.now().UTC())
		status = "not_withdrawable"
	}
	if err != nil || !settled {
		return true
	}
	publicState := "withdrawn"
	if result == "not_withdrawable" {
		publicState = "admission_unknown"
	}
	resultStatus := "withdrawn"
	publicReason := ""
	if result == "not_withdrawable" {
		resultStatus = "not_withdrawable"
		publicReason = "model_admission_unknown"
	}
	h.publishDeliveryUpdateForDelivery(*delivery, publicState, "helper_received", resultStatus, publicReason)
	// The durable nonce is also the original sender correlation nonce. If that
	// request is still pending, its authenticated current connection gets the
	// final answer; otherwise a repeat query/withdraw observes the same state.
	var original model.Envelope
	if json.Unmarshal([]byte(delivery.Envelope), &original) == nil {
		if from, parseErr := parseAddress(original.From); parseErr == nil {
			h.mu.Lock()
			sender := h.sessionClients[from.KeyID][from.SessionName]
			h.mu.Unlock()
			source, sourceOK := h.newPlatformAgentAt(ctx, from.KeyID, from.SessionName)
			target, targetOK := h.newPlatformAgentAt(ctx, delivery.KeyID, delivery.SessionName)
			if sourceOK && targetOK && deliveryOriginalIdentitiesMatch(delivery, source.ID, target.ID) {
				allowed, aclErr := h.Identity.AgentsCanCommunicate(ctx, source, target)
				if aclErr == nil && allowed {
					h.writeDeliveryWithdrawResult(ctx, sender, id, nonce, status)
				}
			}
		}
	}
	return true
}

// resumeSessionDeliveryWithdrawals advances the connection fence before resend.
// It never calls ClaimSessionDelivery and therefore cannot re-enter body work.
func (h *Hub) resumeSessionDeliveryWithdrawals(ctx context.Context, c *sessionClient) {
	repo, ok := h.Repo.(deliveryWithdrawalRepository)
	if !ok || !sessionSupportsDeliveryWithdraw(c) {
		return
	}
	bounded, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	retry := false
	defer func() {
		if retry {
			h.scheduleDeliveryWithdrawResume(c, 2*time.Second)
		}
	}()
	afterID := ""
	for {
		intents, err := repo.ListSessionDeliveryWithdrawing(bounded, c.keyID, c.sessionName, afterID, 256)
		if err != nil {
			return
		}
		for _, intent := range intents {
			afterID = intent.DeliveryID
			h.mu.Lock()
			current := h.sessionClients[c.keyID][c.sessionName] == c
			h.mu.Unlock()
			if !current && c.conn != nil {
				// A timer or first request may hold the replaced connection. Hand
				// the durable scan to the current capable connection instead of
				// silently abandoning an intent created after that connection's
				// own capability-time resume had already finished.
				h.mu.Lock()
				replacement := h.sessionClients[c.keyID][c.sessionName]
				h.mu.Unlock()
				if replacement != nil && replacement != c && sessionSupportsDeliveryWithdraw(replacement) {
					h.resumeSessionDeliveryWithdrawals(ctx, replacement)
				}
				return
			}
			if !sessionSupportsDeliveryWithdraw(c) {
				return
			}
			delivery, err := h.Repo.GetSessionDelivery(bounded, intent.DeliveryID)
			if err != nil || delivery == nil || delivery.State != "withdrawing" {
				continue
			}
			target, ok := h.newPlatformAgentAt(bounded, c.keyID, c.sessionName)
			if !ok || delivery.TargetAgentID == "" || delivery.TargetAgentID != target.ID || intent.TargetAgentID != target.ID {
				continue
			}
			bound, err := repo.BindSessionDeliveryWithdrawConnection(bounded, intent.DeliveryID, c.keyID, c.sessionName, intent.TargetAgentID, intent.Nonce, c.connSeq)
			if err != nil || !bound {
				continue
			}
			intent.ConnectionSeq = c.connSeq
			if h.writeDeliveryWithdrawToHelper(bounded, c, delivery, intent) == nil {
				retry = true
			}
		}
		if len(intents) < 256 || bounded.Err() != nil {
			return
		}
	}
}

func (h *Hub) scheduleDeliveryWithdrawResume(c *sessionClient, delay time.Duration) {
	if c == nil {
		return
	}
	if delay < 100*time.Millisecond {
		delay = 100 * time.Millisecond
	}
	time.AfterFunc(delay, func() {
		h.backgroundWork("owned", func() { h.resumeSessionDeliveryWithdrawals(context.Background(), c) })
	})
}
