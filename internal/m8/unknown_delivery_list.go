package m8

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/store"
)

type unknownDeliverySnapshotReader interface {
	ReadSessionDeliveryUnknownSnapshot(context.Context, string, string, int) (*store.SessionDeliveryUnknownRead, error)
}

func (h *Hub) HandleUnknownDeliveryList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	principal, agentID, keyID, sessionName, ok := h.unknownDeliverySeat(w, r)
	if !ok {
		return
	}
	if h.unknownSnapshots == nil {
		writeUnknownJSONError(w, http.StatusServiceUnavailable, "snapshot_signer_unavailable")
		return
	}
	reader, ok := h.Repo.(unknownDeliverySnapshotReader)
	if !ok {
		writeUnknownJSONError(w, http.StatusServiceUnavailable, "snapshot_unavailable")
		return
	}
	limit := 50
	if raw := r.URL.Query().Get("limit"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > 100 {
			writeUnknownJSONError(w, http.StatusBadRequest, "invalid_limit")
			return
		}
		limit = value
	}
	state := r.URL.Query().Get("state")
	if state != "" && state != "admission_unknown" && state != "injected" && state != "delivered" {
		writeUnknownJSONError(w, http.StatusBadRequest, "invalid_state")
		return
	}
	now := h.now().UTC()
	var snapshotID string
	var offset int
	var snapshot *unknownDeliverySnapshot
	var firstCursor string
	if cursor := r.URL.Query().Get("cursor"); cursor != "" {
		var err error
		snapshotID, offset, snapshot, err = h.unknownSnapshots.parseCursor(cursor, principal, agentID)
		if err != nil {
			if err.Error() == "snapshot_expired" {
				writeUnknownJSONError(w, http.StatusConflict, "snapshot_expired")
			} else {
				writeUnknownJSONError(w, http.StatusBadRequest, "invalid_cursor")
			}
			return
		}
		firstCursor = h.unknownSnapshots.cursor(snapshotID, principal, agentID, 0)
	} else {
		read, err := reader.ReadSessionDeliveryUnknownSnapshot(r.Context(), keyID, sessionName, unknownDeliverySnapshotMaxRows)
		if errors.Is(err, store.ErrSessionDeliveryUnknownSnapshotTooLarge) {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			w.WriteHeader(http.StatusRequestEntityTooLarge)
			_ = json.NewEncoder(w).Encode(map[string]any{"code": "range_too_large", "total": read.Total, "message": "范围过大，请按时间分段"})
			return
		}
		if err != nil || read == nil {
			writeUnknownJSONError(w, http.StatusServiceUnavailable, "snapshot_unavailable")
			return
		}
		sortUnknownDeliveryRows(read.Rows)
		snapshotID, err = h.unknownSnapshots.create(principal, agentID, keyID, sessionName, read, now)
		if err != nil {
			code := "snapshot_budget_exceeded"
			status := http.StatusRequestEntityTooLarge
			if err.Error() == "snapshot_principal_limit" {
				code = "snapshot_limit"
				status = http.StatusTooManyRequests
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(map[string]any{"code": code, "total": read.Total, "counts": read.ByState, "message": "无法建立完整快照，请缩小范围后重试"})
			return
		}
		h.unknownSnapshots.mu.Lock()
		snapshot = h.unknownSnapshots.snapshots[snapshotID]
		h.unknownSnapshots.mu.Unlock()
		firstCursor = h.unknownSnapshots.cursor(snapshotID, principal, agentID, 0)
	}
	items, nextCursor, _, err := h.unknownSnapshots.page(snapshotID, principal, agentID, state, offset, limit, snapshot)
	if err != nil {
		writeUnknownJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	filterCount := snapshot.data.Total
	if state != "" {
		filterCount = snapshot.data.ByState[state]
	}
	type item struct {
		ID              string `json:"id"`
		SourceMessageID string `json:"source_message_id,omitempty"`
		State           string `json:"state"`
		CreatedAt       string `json:"created_at"`
		UpdatedAt       string `json:"updated_at"`
		TimeParseError  bool   `json:"time_parse_error"`
		SourceAgentID   string `json:"source_agent_id,omitempty"`
		AckProtocol     int    `json:"ack_protocol,omitempty"`
		ProcessingMode  string `json:"processing_mode,omitempty"`
		AckGeneration   int    `json:"ack_generation,omitempty"`
		InjectedAt      string `json:"injected_at,omitempty"`
		TurnID          string `json:"turn_id,omitempty"`
		TurnOutcome     string `json:"turn_outcome,omitempty"`
		CanArchive      bool   `json:"can_archive"`
		CanRetry        bool   `json:"can_retry"`
		ActionReason    string `json:"action_reason"`
	}
	responseItems := make([]item, 0, len(items))
	canAct := func(row store.SessionDeliveryUnknownReadRow) bool {
		if !row.TimeValid || row.ProcessedAt != "" || row.TargetAgentID != "" && row.TargetAgentID != agentID {
			return false
		}
		if row.LeaseUntil != "" {
			lease, err := time.Parse(time.RFC3339Nano, row.LeaseUntil)
			if err != nil || now.Before(lease) {
				return false
			}
		}
		return row.State == "admission_unknown" || row.State == "injected" || row.State == "delivered"
	}
	for _, row := range items {
		eligible := canAct(row)
		canRetry := eligible && !row.RetryDerivative && row.TargetAgentID == agentID && row.State == "admission_unknown" && row.LastError == "model_admission_unknown" && row.AckProtocol == 2 && row.ProcessingMode == "driver" && row.SourceAgentID != ""
		reason := "preview_required"
		if !eligible {
			reason = "identity_or_state_unproven"
		} else if !canRetry {
			reason = "archive_only_or_manual_review"
		}
		responseItems = append(responseItems, item{ID: row.ID, SourceMessageID: row.SourceMessageID, State: row.State, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, TimeParseError: !row.TimeValid, SourceAgentID: row.SourceAgentID, AckProtocol: row.AckProtocol, ProcessingMode: row.ProcessingMode, AckGeneration: row.AckGeneration, InjectedAt: row.InjectedAt, TurnID: row.TurnID, TurnOutcome: row.TurnOutcome, CanArchive: eligible, CanRetry: canRetry, ActionReason: reason})
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(map[string]any{"snapshot_id": snapshotID, "sampled_at": snapshot.createdAt.Format(time.RFC3339Nano), "agent_id": agentID, "total": snapshot.data.Total, "counts": snapshot.data.ByState, "filter_count": filterCount, "items": responseItems, "first_cursor": firstCursor, "next_cursor": nextCursor, "unparseable_time_count": snapshot.data.Unparseable})
}

func (h *Hub) unknownDeliverySeat(w http.ResponseWriter, r *http.Request) (principal, agentID, keyID, sessionName string, ok bool) {
	fullName := strings.TrimSpace(r.PathValue("sessionName"))
	if h.Onboarding != nil {
		agent, _, err := h.Identity.ResolveFullName(r.Context(), viewRoot(fullName))
		if err != nil || agent == nil || agent.State != identity.AgentActive || fullName != viewRoot(fullName) {
			http.NotFound(w, r)
			return "", "", "", "", false
		}
		principal, agentID, keyID, sessionName = agent.OwnerLC, agent.ID, AgentKeyID(agent.OwnerLC), agent.NameLC()
		return principal, agentID, keyID, sessionName, principal != "" && agentID != ""
	}
	agent, agentOK := r.Context().Value(consoleAgentContextKey{}).(model.ConsoleAgent)
	principal, principalOK := r.Context().Value(consolePrincipalContextKey{}).(string)
	if !agentOK || !principalOK || principal == "" || principal != agent.OwnerPrincipal || agent.ID == "" {
		http.NotFound(w, r)
		return "", "", "", "", false
	}
	return principal, agent.ID, agent.KeyID, agent.SessionName, true
}

func writeUnknownJSONError(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"code": code})
}
