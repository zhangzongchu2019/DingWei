package m8

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/store"
)

type sessionDeliveryReconciliationReader interface {
	ListSessionDeliveryReconciliation(context.Context, string, string) ([]store.SessionDeliveryReconciliationRow, error)
}

// HandleSessionDeliveryReconciliation exposes admitted lifecycle evidence to
// the already-authorized owner of one seat. It is intentionally read-only and
// separates unresolved current rows from historical terminal rows.
func (h *Hub) HandleSessionDeliveryReconciliation(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var keyID, sessionName string
	if h.Onboarding != nil {
		fullName := strings.TrimSpace(r.PathValue("sessionName"))
		agent, _, err := h.Identity.ResolveFullName(r.Context(), viewRoot(fullName))
		if err != nil || agent == nil || agent.OwnerLC == "" || agent.State != "active" || fullName != viewRoot(fullName) {
			http.NotFound(w, r)
			return
		}
		keyID = AgentKeyID(agent.OwnerLC)
		sessionName = agent.NameLC()
	} else {
		agent, ok := r.Context().Value(consoleAgentContextKey{}).(model.ConsoleAgent)
		principal, principalOK := r.Context().Value(consolePrincipalContextKey{}).(string)
		if !ok || !principalOK || principal == "" || principal != agent.OwnerPrincipal || agent.ID == "" {
			http.NotFound(w, r)
			return
		}
		keyID, sessionName = agent.KeyID, agent.SessionName
	}
	reader, ok := h.Repo.(sessionDeliveryReconciliationReader)
	if !ok || keyID == "" || sessionName == "" {
		writeUnknownJSONError(w, http.StatusServiceUnavailable, "reconciliation_unavailable")
		return
	}
	rows, err := reader.ListSessionDeliveryReconciliation(r.Context(), keyID, sessionName)
	if err != nil {
		writeUnknownJSONError(w, http.StatusServiceUnavailable, "reconciliation_unavailable")
		return
	}
	type item struct {
		DeliveryID      string     `json:"delivery_id"`
		SourceMessageID string     `json:"source_message_id,omitempty"`
		State           string     `json:"state"`
		TurnID          string     `json:"turn_id,omitempty"`
		TurnOutcome     string     `json:"turn_outcome,omitempty"`
		AckProtocol     int        `json:"ack_protocol,omitempty"`
		ProcessingMode  string     `json:"processing_mode,omitempty"`
		AdmittedAt      *time.Time `json:"admitted_at,omitempty"`
		AdmittedAgeSec  int64      `json:"admitted_age_seconds,omitempty"`
		LastProgressAt  *time.Time `json:"last_progress_at,omitempty"`
		MissingEvidence []string   `json:"missing_evidence,omitempty"`
	}
	now := h.now().UTC()
	// S-NOTICE-TOAST 项5 甲：可选 ids 限定（纯加性、授权边界不变）。带 ids 时只回
	// 本席这些 ID 的行，供 View 低频对账只取等待条涉及的 ID；不带 ids 时回全量（旧客户端不变）。
	idFilter := map[string]bool{}
	for _, raw := range r.URL.Query()["ids"] {
		for _, id := range strings.Split(raw, ",") {
			id = strings.TrimSpace(id)
			if id != "" && len(idFilter) < 200 {
				idFilter[id] = true
			}
		}
	}
	var current, history []item
	for _, row := range rows {
		if len(idFilter) > 0 && !idFilter[row.DeliveryID] {
			continue
		}
		out := item{DeliveryID: row.DeliveryID, SourceMessageID: row.SourceMessageID, State: row.State,
			TurnID: row.TurnID, TurnOutcome: row.TurnOutcome, AckProtocol: row.AckProtocol, ProcessingMode: row.ProcessingMode,
			AdmittedAt: row.AdmittedAt, LastProgressAt: row.LastProgressAt,
			MissingEvidence: append([]string(nil), row.MissingEvidence...)}
		if row.AdmittedAt != nil {
			age := now.Sub(*row.AdmittedAt)
			if age < 0 {
				age = 0
			}
			out.AdmittedAgeSec = int64(age / time.Second)
		}
		if row.State == "injected" && (row.TurnOutcome == "" || len(row.MissingEvidence) > 0) {
			current = append(current, out)
		} else {
			history = append(history, out)
		}
	}
	h.mu.Lock()
	connected := h.sessionClients[keyID] != nil && h.sessionClients[keyID][sessionName] != nil
	h.mu.Unlock()
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"sampled_at":      now,
		"current_runtime": map[string]any{"connected": connected, "unresolved_admitted": current},
		"history":         history,
	})
}
