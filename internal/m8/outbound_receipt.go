package m8

import (
	"context"
	"encoding/hex"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/subagent"
)

const inboxReceiptRequestKey = "inbox_receipt_v1"

// Observation requests never require or change a target delivery mode.
func inboxReceiptRequested(env model.Envelope) bool {
	requested, ok := env.Meta[inboxReceiptRequestKey].(bool)
	nonce := metaString(env.Meta, outboundReceiptNonceKey)
	_, err := hex.DecodeString(nonce)
	return ok && requested && len(nonce) == 32 && err == nil
}

const outboundReceiptRequestKey = "outbound_receipt_v1"
const outboundReceiptNonceKey = "outbound_receipt_nonce"

func outboundReceiptRequested(env model.Envelope) bool {
	requested, ok := env.Meta[outboundReceiptRequestKey].(bool)
	return ok && requested
}

// Explicit opt-in only. A nil RouteEnvelope result alone isn't acceptance:
// loop termination/dedup can return nil without queuing. Success is emitted at
// the actual durable enqueue site, never by this ingress wrapper.
func (h *Hub) handleConfirmedOutbound(ctx context.Context, c *sessionClient, env model.Envelope) bool {
	if !outboundReceiptRequested(env) {
		return false
	}
	nonce := metaString(env.Meta, outboundReceiptNonceKey)
	_, nonceErr := hex.DecodeString(nonce)
	target, err := parseAddress(env.To)
	if nonceErr != nil || len(nonce) != 32 || err != nil || target.Kind != addressSession || target.SessionName == systemAddressName || isAddressableFeishuID(target.SessionName) || strings.HasPrefix(env.To, "@") || strings.HasPrefix(env.To, "#") || !reliablePrimaryEnvelope(env) || len(env.ID) > 128 {
		h.writeOutboundReceipt(ctx, c, env.ID, nonce, "rejected", "")
		return true
	}
	if err := h.RouteEnvelope(ctx, env); err != nil {
		// No raw error, target metadata, original body, or credentials in receipt.
		h.writeOutboundReceipt(ctx, c, env.ID, nonce, "rejected", "")
	}
	return true
}

func (h *Hub) writeOutboundReceipt(ctx context.Context, c *sessionClient, sourceID, nonce, state, deliveryID string, backlog ...model.ReceiverBacklog) {
	if c == nil || len(sourceID) > 128 {
		return
	}
	if len(nonce) != 32 {
		nonce = ""
	}
	meta := map[string]any{"type": "outbound_receipt", "version": 1, "source_message_id": sourceID, "nonce": nonce, "state": state, "durable": state == "queued", "system": true, "no_mirror": true}
	if deliveryID != "" {
		meta["delivery_id"] = deliveryID
	}
	c.stateMu.Lock()
	backlogRequested := c.receiverBacklogRequested
	c.stateMu.Unlock()
	if backlogRequested && state == "queued" && len(backlog) > 0 {
		meta["receiver_backlog"] = backlog[0]
		meta["receiver_backlog_level"] = backlogLevel(backlog[0])
	}
	// Failed receipt write does not undo a committed queue item. The sender must
	// retain an uncertain outcome and must not blindly resubmit the envelope.
	if err := c.write(ctx, model.Envelope{ID: randomHex(16), From: sessionAddress(systemAddressName, c.keyID), To: sessionAddress(c.sessionName, c.keyID), TS: time.Now().Unix(), Meta: meta}); err != nil {
		c.obsConn.OutboundReceiptWriteFailed()
	}
}

func (h *Hub) writeQueuedReceiptToSource(ctx context.Context, env model.Envelope, nonce, deliveryID string, target ...string) {
	source, err := parseAddress(env.From)
	if err != nil || source.Kind != addressSession {
		return
	}
	h.mu.Lock()
	c := h.sessionClients[source.KeyID][source.SessionName]
	h.mu.Unlock()
	if route, _ := ctx.Value(subAgentDeliveryKey{}).(*subagent.DeliveryRoute); route != nil && route.From != nil {
		c, _ = ctx.Value(subAgentClientKey{}).(*sessionClient)
	}
	// RouteEnvelope already authorized these exact immutable source/target
	// identities before committing. No new lookup may delay the durable receipt.
	var ready []model.ReceiverBacklog
	opted := false
	if c != nil {
		c.stateMu.Lock()
		opted = c.receiverBacklogRequested
		c.stateMu.Unlock()
	}
	if opted && len(target) == 3 && c != nil && c.metricsAgentID != "" && target[2] != "" && func() bool {
		r, _ := ctx.Value(subAgentDeliveryKey{}).(*subagent.DeliveryRoute)
		return r == nil || (r.To == nil && r.From == nil)
	}() {
		if b, ok := h.readyReceiverBacklog(target[0], target[1], target[2]); ok {
			ready = append(ready, b)
		}
		h.refreshReceiverBacklogLater(target[0], target[1], target[2])
	}
	h.writeOutboundReceipt(ctx, c, env.ID, nonce, "queued", deliveryID, ready...)
}

// Only new clients explicitly request this safe, body-free capability response.
// Old Hub versions won't answer; a new helper then refuses before sending body.
func (h *Hub) writeOutboundCapabilities(c *sessionClient, env model.Envelope) {
	if !outboundReceiptRequested(env) {
		return
	}
	nonce := metaString(env.Meta, "outbound_receipt_cap_nonce")
	if _, err := hex.DecodeString(nonce); err != nil || len(nonce) != 32 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	metadata := map[string]any{"type": "outbound_capabilities", "version": 1, "nonce": nonce, "durable_agent_queue": h.Repo != nil, "system": true, "no_mirror": true}
	if metaBool(env.Meta, "receiver_backlog_v1") {
		c.stateMu.Lock()
		c.receiverBacklogRequested = true
		c.stateMu.Unlock()
		metadata["receiver_backlog_v1"] = true
	}
	if _, ok := h.Repo.(outboundIntentRepository); ok && h.Identity != nil && c.metricsAgentID != "" {
		// Protocol support is independent of a temporarily unavailable directory.
		// Otherwise one failed identity read could masquerade as an old Hub and
		// incorrectly reject locally accepted, never-yet-written intents.
		metadata[outboundRecoveryKey] = true
		metadata["sender_agent_id"] = c.metricsAgentID
		metadata["targets"] = []map[string]any{}
		metadata["targets_available"] = false
		source, e := h.Identity.Store.GetAgent(ctx, c.metricsAgentID)
		if e == nil && source.State == "active" && string(source.Origin) != "external" {
			user, e := h.Identity.Store.GetUser(ctx, source.OwnerLC)
			if e == nil && user.State == "active" {
				candidates, e := h.Identity.MentionCandidates(ctx, source.ID)
				if e == nil {
					targets := []map[string]any{{"agent_id": source.ID, "full_name": source.NameLC() + "." + user.ShortNameLC(), "aliases": []string{c.sessionName, sessionAddress(source.NameLC(), AgentKeyID(source.OwnerLC))}}}
					for _, candidate := range candidates {
						if len(targets) >= 1024 {
							break
						}
						targets = append(targets, map[string]any{"agent_id": candidate.Agent.ID, "full_name": candidate.FullName, "aliases": []string{candidate.Insert, sessionAddress(candidate.Agent.NameLC(), AgentKeyID(candidate.Agent.OwnerLC))}})
					}
					metadata["targets"] = targets
					metadata["targets_available"] = true
				}
			}
		}
	}

	c.stateMu.Lock()
	c.targetResolveNonce = ""
	c.stateMu.Unlock()
	if requested, _ := env.Meta["target_resolve_v1"].(bool); requested && metadata[outboundRecoveryKey] == true {
		c.stateMu.Lock()
		c.targetResolveNonce = nonce
		c.stateMu.Unlock()
		metadata["target_resolve_v1"] = true
	}
	_ = c.write(ctx, model.Envelope{ID: randomHex(16), From: sessionAddress(systemAddressName, c.keyID), To: sessionAddress(c.sessionName, c.keyID), TS: time.Now().Unix(), Meta: metadata})
}
