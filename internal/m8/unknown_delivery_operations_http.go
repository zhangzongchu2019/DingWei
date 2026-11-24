package m8

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/store"
	"github.com/zhangzongchu2019/dingwei/internal/trustedorigin"
)

type unknownDeliveryOperationStore interface {
	CreateUnknownDeliveryOperation(context.Context, store.UnknownDeliveryOperationPreview) error
	GetUnknownDeliveryOperation(context.Context, string, string) (store.UnknownDeliveryOperationPreview, string, string, error)
	CommitUnknownDeliveryOperation(context.Context, string, string, string, string, map[string]model.SessionDelivery, time.Time) (store.UnknownDeliveryOperationResult, error)
	IsUnknownDeliveryRetryDerivative(context.Context, string) (bool, error)
}

func unknownDeliveryIsRetryDerivative(delivery model.SessionDelivery) bool {
	var envelope model.Envelope
	if err := json.Unmarshal([]byte(delivery.Envelope), &envelope); err != nil {
		return false
	}
	return strings.TrimSpace(metaString(envelope.Meta, "r52_retry_of")) != ""
}

type unknownDeliveryPreviewRequest struct {
	SnapshotID  string   `json:"snapshot_id"`
	Action      string   `json:"action"`
	DeliveryIDs []string `json:"delivery_ids"`
}

type unknownDeliveryCommitRequest struct {
	OperationID       string `json:"operation_id"`
	ConfirmationToken string `json:"confirmation_token"`
}

func (h *Hub) HandleUnknownDeliveryPreview(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if !validUnknownDeliveryWriteRequest(w, r, h) {
		return
	}
	principal, agentID, keyID, sessionName, ok := h.unknownDeliverySeat(w, r)
	if !ok {
		return
	}
	consoleSession, sessionOK := r.Context().Value(consoleSessionContextKey{}).(model.ConsoleSession)
	if !sessionOK || consoleSession.ID == "" || consoleSession.PrincipalID != principal {
		http.NotFound(w, r)
		return
	}
	repo, ok := h.Repo.(unknownDeliveryOperationStore)
	if !ok {
		writeUnknownJSONError(w, http.StatusServiceUnavailable, "operations_unavailable")
		return
	}
	var req unknownDeliveryPreviewRequest
	if !decodeUnknownDeliveryJSON(w, r, &req) || req.Action != "archive" && req.Action != "retry" || len(req.DeliveryIDs) == 0 || len(req.DeliveryIDs) > 100 || req.SnapshotID == "" {
		writeUnknownJSONError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	ids := append([]string(nil), req.DeliveryIDs...)
	sort.Strings(ids)
	for i, id := range ids {
		if strings.TrimSpace(id) == "" || (i > 0 && ids[i-1] == id) {
			writeUnknownJSONError(w, http.StatusBadRequest, "invalid_selection")
			return
		}
	}
	if h.unknownSnapshots == nil {
		writeUnknownJSONError(w, http.StatusServiceUnavailable, "snapshot_signer_unavailable")
		return
	}
	h.unknownSnapshots.mu.Lock()
	h.unknownSnapshots.prune(h.now().UTC())
	snapshot := h.unknownSnapshots.snapshots[req.SnapshotID]
	if snapshot == nil || snapshot.principal != principal || snapshot.agentID != agentID || snapshot.keyID != keyID || snapshot.sessionName != sessionName {
		h.unknownSnapshots.mu.Unlock()
		writeUnknownJSONError(w, http.StatusConflict, "snapshot_expired")
		return
	}
	rows := make(map[string]store.SessionDeliveryUnknownReadRow, len(snapshot.data.Rows))
	for _, row := range snapshot.data.Rows {
		rows[row.ID] = row
	}
	sampledAt := snapshot.createdAt
	h.unknownSnapshots.mu.Unlock()
	now := h.now().UTC()
	selection := make([]store.UnknownDeliveryOperationSelection, 0, len(ids))
	for _, id := range ids {
		row, exists := rows[id]
		if !exists || !row.TimeValid || row.ProcessedAt != "" || row.SourceAgentID == "" && req.Action == "retry" {
			writeUnknownJSONError(w, http.StatusConflict, "selection_changed")
			return
		}
		if row.LeaseUntil != "" {
			lease, err := time.Parse(time.RFC3339Nano, row.LeaseUntil)
			if err != nil || now.Before(lease) {
				writeUnknownJSONError(w, http.StatusConflict, "active_processing")
				return
			}
		}
		item := store.UnknownDeliveryOperationSelection{DeliveryID: row.ID, State: row.State, UpdatedAt: row.UpdatedAt, SourceAgentID: row.SourceAgentID, TargetAgentID: row.TargetAgentID,
			AckProtocol: row.AckProtocol, ProcessingMode: row.ProcessingMode, AckGeneration: row.AckGeneration, LastError: row.LastError, LeaseUntil: row.LeaseUntil, ProcessedAt: row.ProcessedAt,
			SnapshotCutoff: sampledAt.UTC().Format(time.RFC3339Nano)}
		if req.Action == "retry" {
			if row.State != "admission_unknown" || row.LastError != "model_admission_unknown" || row.AckProtocol != 2 || row.ProcessingMode != "driver" || row.TargetAgentID != agentID {
				writeUnknownJSONError(w, http.StatusConflict, "not_retryable")
				return
			}
			delivery, err := h.Repo.GetSessionDelivery(r.Context(), row.ID)
			if err != nil || delivery == nil || delivery.TargetAgentID != agentID {
				writeUnknownJSONError(w, http.StatusConflict, "identity_unproven")
				return
			}
			derivative, err := repo.IsUnknownDeliveryRetryDerivative(r.Context(), row.ID)
			if err != nil {
				writeUnknownJSONError(w, http.StatusServiceUnavailable, "operation_unavailable")
				return
			}
			if derivative || unknownDeliveryIsRetryDerivative(*delivery) {
				writeUnknownJSONError(w, http.StatusConflict, "not_retryable")
				return
			}
			if _, err := r52RetryEnvelope(*delivery, keyID, sessionName); err != nil {
				writeUnknownJSONError(w, http.StatusConflict, "envelope_unavailable")
				return
			}
			item.RetryDeliveryID = r52RetryDeliveryID(row.ID)
			if prior, lookupErr := h.Repo.GetSessionDelivery(r.Context(), item.RetryDeliveryID); lookupErr != nil {
				writeUnknownJSONError(w, http.StatusServiceUnavailable, "operation_unavailable")
				return
			} else if prior != nil {
				var priorEnv model.Envelope
				if prior.KeyID != keyID || prior.SessionName != sessionName || prior.TargetAgentID != agentID || json.Unmarshal([]byte(prior.Envelope), &priorEnv) != nil || metaString(priorEnv.Meta, "r52_retry_of") != row.ID {
					writeUnknownJSONError(w, http.StatusConflict, "identity_unproven")
					return
				}
			}
		}
		selection = append(selection, item)
	}
	requestBytes, _ := json.Marshal(struct {
		SnapshotID string   `json:"snapshot_id"`
		Action     string   `json:"action"`
		IDs        []string `json:"ids"`
	}{req.SnapshotID, req.Action, ids})
	requestSum := sha256.Sum256(requestBytes)
	snapshotSum := sha256.Sum256([]byte(req.SnapshotID + "\x00" + strings.Join(ids, "\x00")))
	var operationRaw, tokenRaw [24]byte
	if _, err := rand.Read(operationRaw[:]); err != nil {
		writeUnknownJSONError(w, http.StatusServiceUnavailable, "operation_unavailable")
		return
	}
	if _, err := rand.Read(tokenRaw[:]); err != nil {
		writeUnknownJSONError(w, http.StatusServiceUnavailable, "operation_unavailable")
		return
	}
	operationID := hex.EncodeToString(operationRaw[:])
	confirmationToken := hex.EncodeToString(tokenRaw[:])
	tokenSum := sha256.Sum256([]byte(confirmationToken))
	preview := store.UnknownDeliveryOperationPreview{OperationID: operationID, ActorID: principal, ConsoleSessionID: consoleSession.ID, KeyID: keyID, SessionName: sessionName, AgentID: agentID,
		Action: req.Action, RequestSHA256: hex.EncodeToString(requestSum[:]), Selection: selection, SnapshotSHA256: hex.EncodeToString(snapshotSum[:]),
		ConfirmationTokenSHA256: hex.EncodeToString(tokenSum[:]), ExpiresAt: now.Add(5 * time.Minute), CreatedAt: now}
	if err := repo.CreateUnknownDeliveryOperation(r.Context(), preview); err != nil {
		writeUnknownJSONError(w, http.StatusServiceUnavailable, "operation_unavailable")
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{"operation_id": operationID, "confirmation_token": confirmationToken, "action": req.Action, "count": len(selection), "sampled_at": sampledAt, "expires_at": preview.ExpiresAt, "warning": "这些消息可能已经执行；重新投递可能重复执行任务", "delivery_ids": ids})
}

func (h *Hub) HandleUnknownDeliveryCommit(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if !validUnknownDeliveryWriteRequest(w, r, h) {
		return
	}
	principal, agentID, keyID, sessionName, ok := h.unknownDeliverySeat(w, r)
	if !ok {
		return
	}
	repo, ok := h.Repo.(unknownDeliveryOperationStore)
	if !ok {
		writeUnknownJSONError(w, http.StatusServiceUnavailable, "operations_unavailable")
		return
	}
	var req unknownDeliveryCommitRequest
	if !decodeUnknownDeliveryJSON(w, r, &req) || len(req.OperationID) != 48 || len(req.ConfirmationToken) != 48 {
		writeUnknownJSONError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	preview, state, _, err := repo.GetUnknownDeliveryOperation(r.Context(), req.OperationID, principal)
	if err != nil || preview.AgentID != agentID || preview.KeyID != keyID || preview.SessionName != sessionName {
		http.NotFound(w, r)
		return
	}
	if state == "committed" {
		result, err := repo.CommitUnknownDeliveryOperation(r.Context(), req.OperationID, principal, hashUnknownDeliveryToken(req.ConfirmationToken), preview.RequestSHA256, nil, h.now().UTC())
		if err != nil {
			writeUnknownJSONError(w, http.StatusConflict, "operation_conflict")
			return
		}
		writeUnknownDeliveryOperationResult(w, result)
		return
	}
	if state != "previewed" {
		writeUnknownJSONError(w, http.StatusConflict, "operation_conflict")
		return
	}
	retryRows := make(map[string]model.SessionDelivery)
	var retryEnvelopes []model.Envelope
	if preview.Action == "retry" {
		for _, item := range preview.Selection {
			original, err := h.Repo.GetSessionDelivery(r.Context(), item.DeliveryID)
			if err != nil || original == nil || original.TargetAgentID != agentID || item.TargetAgentID != agentID {
				writeUnknownJSONError(w, http.StatusConflict, "identity_unproven")
				return
			}
			derivative, err := repo.IsUnknownDeliveryRetryDerivative(r.Context(), item.DeliveryID)
			if err != nil {
				writeUnknownJSONError(w, http.StatusServiceUnavailable, "operation_unavailable")
				return
			}
			if derivative || unknownDeliveryIsRetryDerivative(*original) {
				writeUnknownJSONError(w, http.StatusConflict, "operation_conflict")
				return
			}
			env, err := r52RetryEnvelope(*original, keyID, sessionName)
			if err != nil {
				writeUnknownJSONError(w, http.StatusConflict, "envelope_unavailable")
				return
			}
			if env.Meta == nil {
				env.Meta = map[string]any{}
			}
			env.Meta["type"] = "delivery"
			env.Meta["delivery_id"] = r52RetryDeliveryID(original.ID)
			env.Meta["delivery_version"] = 1
			env.Meta["ack_required"] = true
			env.Meta["source_message_id"] = env.ID
			payload, err := json.Marshal(sessionClientEnvelope(env))
			if err != nil {
				writeUnknownJSONError(w, http.StatusConflict, "envelope_unavailable")
				return
			}
			retryRows[item.DeliveryID] = model.SessionDelivery{ID: item.RetryDeliveryID, KeyID: keyID, SessionName: sessionName, Envelope: string(payload), SourceMessageID: env.ID,
				SourceType: original.SourceType, Provenance: original.Provenance, SourceAgentID: original.SourceAgentID, TargetAgentID: agentID}
			retryEnvelopes = append(retryEnvelopes, env)
		}
	}
	var result store.UnknownDeliveryOperationResult
	commit := func() error {
		var commitErr error
		result, commitErr = repo.CommitUnknownDeliveryOperation(r.Context(), req.OperationID, principal, hashUnknownDeliveryToken(req.ConfirmationToken), preview.RequestSHA256, retryRows, h.now().UTC())
		return commitErr
	}
	if h.Onboarding != nil && h.Identity != nil {
		auth, authOK := h.Identity.Store.(identity.SpecReviewAuthorizationStore)
		if !authOK {
			writeUnknownJSONError(w, http.StatusServiceUnavailable, "authorization_unavailable")
			return
		}
		err = auth.WithOwnedAgentAuthorization(r.Context(), principal, agentID, func(agent identity.Agent, check func() error) error {
			if agent.ID != agentID || agent.OwnerLC != principal || AgentKeyID(agent.OwnerLC) != keyID || agent.NameLC() != sessionName {
				return identity.ErrForbidden
			}
			if err := check(); err != nil {
				return err
			}
			return commit()
		})
	} else {
		err = commit()
	}
	if err != nil {
		if errors.Is(err, store.ErrUnknownDeliveryOperationConflict) {
			writeUnknownJSONError(w, http.StatusConflict, "selection_changed")
		} else {
			writeUnknownJSONError(w, http.StatusServiceUnavailable, "operation_unavailable")
		}
		return
	}
	// Durable rows and the audit are committed first. Routing now only wakes the
	// normal durable delivery path; a wakeup failure cannot undo or duplicate it.
	for _, env := range retryEnvelopes {
		if err := h.routeToSession(r.Context(), keyID, sessionName, env, false); err != nil {
			log.Printf("unknown delivery retry durable wake failed operation_id=%s reason=%q", req.OperationID, err.Error())
		}
	}
	writeUnknownDeliveryOperationResult(w, result)
}

func (h *Hub) HandleUnknownDeliveryOperationResult(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	principal, agentID, keyID, sessionName, ok := h.unknownDeliverySeat(w, r)
	if !ok {
		return
	}
	repo, ok := h.Repo.(unknownDeliveryOperationStore)
	if !ok {
		writeUnknownJSONError(w, http.StatusServiceUnavailable, "operations_unavailable")
		return
	}
	p, state, resultJSON, err := repo.GetUnknownDeliveryOperation(r.Context(), strings.TrimSpace(r.PathValue("operationID")), principal)
	if err != nil || p.AgentID != agentID || p.KeyID != keyID || p.SessionName != sessionName {
		http.NotFound(w, r)
		return
	}
	if state != "committed" {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(map[string]any{"operation_id": p.OperationID, "state": state})
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = io.WriteString(w, resultJSON)
}

func validUnknownDeliveryWriteRequest(w http.ResponseWriter, r *http.Request, h *Hub) bool {
	if r.Method != http.MethodPost || r.URL.RawQuery != "" || r.Header.Get("Content-Type") != "application/json" {
		writeUnknownJSONError(w, http.StatusBadRequest, "invalid_request")
		return false
	}
	origin, err := url.Parse(r.Header.Get("Origin"))
	if err != nil || origin.User != nil || origin.RawQuery != "" || origin.Fragment != "" || origin.Path != "" || (origin.Scheme != "http" && origin.Scheme != "https") ||
		!trustedorigin.AuthorityMatches(origin.Host, r.Host, len(h.TrustedOrigins) > 0) ||
		!h.originAllowed(r.Header.Get("Origin"), h.PublicOrigin == "" || r.Header.Get("Origin") == h.PublicOrigin, len(r.Header.Values("Origin"))) || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		writeUnknownJSONError(w, http.StatusForbidden, "origin_mismatch")
		return false
	}
	return true
}

func decodeUnknownDeliveryJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return false
	}
	return decoder.Decode(new(any)) == io.EOF
}

func hashUnknownDeliveryToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func writeUnknownDeliveryOperationResult(w http.ResponseWriter, result store.UnknownDeliveryOperationResult) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(result)
}
