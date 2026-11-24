package m8

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
)

func TestUnknownDeliveryRetryReusesOneStableDerivedID(t *testing.T) {
	original := "source-delivery-a"
	first := r52RetryDeliveryID(original)
	second := r52RetryDeliveryID(original)
	if first == "" || first == original || first != second {
		t.Fatalf("retry ID must be stable, non-empty and distinct from original: first=%q second=%q original=%q", first, second, original)
	}
}

func TestUnknownDeliveryRetryPreviewRequiresOwnerOriginAndCommitsDurably(t *testing.T) {
	h, db, ctx := newTestHub(t)
	h.consoleAuthEnabled = true
	h.PublicOrigin = "https://console.example"
	now := time.Now().UTC()
	if err := db.UpsertConsolePrincipal(ctx, model.ConsolePrincipal{ID: "owner-a", Provider: "feishu", ProviderIssuer: "app", ProviderSubject: "owner-a", DisplayName: "owner-a", Active: true}); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateConsoleSession(ctx, model.ConsoleSession{ID: "session-owner-a", PrincipalID: "owner-a", TokenHash: hashConsoleToken("token-owner-a"), ExpiresAt: now.Add(time.Hour)}, now); err != nil {
		t.Fatal(err)
	}
	if err := db.UpsertConsoleAgent(ctx, model.ConsoleAgent{ID: "agent-a", KeyID: "owner-a", SessionName: "seat-a", OwnerPrincipal: "owner-a", Active: true}); err != nil {
		t.Fatal(err)
	}
	for _, permission := range []string{"view", "interact"} {
		if err := db.UpsertConsoleAgentGrant(ctx, model.ConsoleAgentGrant{PrincipalID: "owner-a", AgentID: "agent-a", Permission: permission, Active: true}); err != nil {
			t.Fatal(err)
		}
	}
	env, err := json.Marshal(model.Envelope{ID: "source-message-a", From: sessionAddress("sender", "owner-a"), To: sessionAddress("seat-a", "owner-a"), Body: "redacted body", Meta: map[string]any{"kind": "content"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.EnqueueSessionDelivery(ctx, model.SessionDelivery{ID: "unknown-http", KeyID: "owner-a", SessionName: "seat-a", Envelope: string(env), SourceMessageID: "source-message-a", SourceType: "session_inbound", State: "sent", SourceAgentID: "sender-agent", TargetAgentID: "agent-a", CreatedAt: now.Add(-time.Minute)}); err != nil {
		t.Fatal(err)
	}
	bound, err := db.BindSessionDeliveryACK(ctx, "unknown-http", "owner-a", "seat-a", 2, "driver")
	if err != nil {
		t.Fatal(err)
	}
	queued := model.SessionDeliveryACK{DeliveryID: bound.ID, KeyID: bound.KeyID, SessionName: bound.SessionName, Protocol: 2, ProcessingMode: "driver", Generation: bound.AckGeneration, Phase: "queued", OccurredAt: now}
	if _, _, err := db.ApplySessionDeliveryACK(ctx, queued, now); err != nil {
		t.Fatal(err)
	}
	queued.Phase = "admission_unknown"
	if _, _, err := db.ApplySessionDeliveryACK(ctx, queued, now); err != nil {
		t.Fatal(err)
	}
	emptyTargetEnvelope, _ := json.Marshal(model.Envelope{ID: "source-message-empty-target", From: sessionAddress("sender", "owner-a"), To: sessionAddress("seat-a", "owner-a"), Body: "body", Meta: map[string]any{"kind": "content"}})
	if err := db.EnqueueSessionDelivery(ctx, model.SessionDelivery{ID: "unknown-empty-target", KeyID: "owner-a", SessionName: "seat-a", Envelope: string(emptyTargetEnvelope), SourceMessageID: "source-message-empty-target", SourceType: "session_inbound", State: "sent", SourceAgentID: "sender-agent", CreatedAt: now.Add(-time.Minute)}); err != nil {
		t.Fatal(err)
	}
	emptyBound, err := db.BindSessionDeliveryACK(ctx, "unknown-empty-target", "owner-a", "seat-a", 2, "driver")
	if err != nil {
		t.Fatal(err)
	}
	emptyAck := model.SessionDeliveryACK{DeliveryID: emptyBound.ID, KeyID: emptyBound.KeyID, SessionName: emptyBound.SessionName, Protocol: 2, ProcessingMode: "driver", Generation: emptyBound.AckGeneration, Phase: "queued", OccurredAt: now}
	if _, _, err := db.ApplySessionDeliveryACK(ctx, emptyAck, now); err != nil {
		t.Fatal(err)
	}
	emptyAck.Phase = "admission_unknown"
	if _, _, err := db.ApplySessionDeliveryACK(ctx, emptyAck, now); err != nil {
		t.Fatal(err)
	}
	getList := h.RequireConsoleAgent("view", h.HandleUnknownDeliveryList)
	req := httptest.NewRequest(http.MethodGet, "https://console.example/api/console/agents/seat-a/unconfirmed-deliveries", nil)
	req.SetPathValue("sessionName", "seat-a")
	req.AddCookie(&http.Cookie{Name: consoleSessionCookie, Value: "token-owner-a"})
	list := httptest.NewRecorder()
	getList(list, req)
	if list.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", list.Code, list.Body.String())
	}
	var page struct {
		SnapshotID string `json:"snapshot_id"`
		Items      []struct {
			ID         string `json:"id"`
			CanArchive bool   `json:"can_archive"`
			CanRetry   bool   `json:"can_retry"`
		} `json:"items"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &page); err != nil || page.SnapshotID == "" || len(page.Items) != 2 {
		t.Fatalf("list=%+v err=%v body=%s", page, err, list.Body.String())
	}
	var emptyTargetRetryable bool
	for _, row := range page.Items {
		if row.ID == "unknown-http" && !row.CanRetry {
			t.Fatalf("owned target row unexpectedly not retryable: %+v", row)
		}
		if row.ID == "unknown-empty-target" {
			if !row.CanArchive || row.CanRetry {
				t.Fatalf("empty target eligibility mismatch: %+v", row)
			}
			emptyTargetRetryable = true
		}
	}
	if !emptyTargetRetryable {
		t.Fatalf("empty target row missing: %+v", page.Items)
	}
	previewHandler := h.RequireConsoleAgent("interact", h.HandleUnknownDeliveryPreview)
	previewBody, _ := json.Marshal(map[string]any{"snapshot_id": page.SnapshotID, "action": "retry", "delivery_ids": []string{"unknown-http"}})
	post := func(handler http.HandlerFunc, path, body, origin string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "https://console.example"+path, strings.NewReader(body))
		r.SetPathValue("sessionName", "seat-a")
		r.Header.Set("Content-Type", "application/json")
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		r.AddCookie(&http.Cookie{Name: consoleSessionCookie, Value: "token-owner-a"})
		w := httptest.NewRecorder()
		handler(w, r)
		return w
	}
	emptyTargetBody, _ := json.Marshal(map[string]any{"snapshot_id": page.SnapshotID, "action": "retry", "delivery_ids": []string{"unknown-empty-target"}})
	if response := post(previewHandler, "/api/console/agents/seat-a/unconfirmed-deliveries/preview", string(emptyTargetBody), "https://console.example"); response.Code != http.StatusConflict || !strings.Contains(response.Body.String(), `"code":"not_retryable"`) {
		t.Fatalf("empty target preview status=%d body=%s", response.Code, response.Body.String())
	}
	badOrigin := post(previewHandler, "/api/console/agents/seat-a/unconfirmed-deliveries/preview", string(previewBody), "https://evil.example")
	if badOrigin.Code != http.StatusForbidden {
		t.Fatalf("cross-origin preview status=%d body=%s", badOrigin.Code, badOrigin.Body.String())
	}
	preview := post(previewHandler, "/api/console/agents/seat-a/unconfirmed-deliveries/preview", string(previewBody), "https://console.example")
	if preview.Code != http.StatusOK || strings.Contains(preview.Body.String(), "redacted body") {
		t.Fatalf("preview status=%d body=%s", preview.Code, preview.Body.String())
	}
	var ticket struct {
		OperationID       string `json:"operation_id"`
		ConfirmationToken string `json:"confirmation_token"`
	}
	if err := json.Unmarshal(preview.Body.Bytes(), &ticket); err != nil || ticket.OperationID == "" || ticket.ConfirmationToken == "" {
		t.Fatalf("ticket=%+v err=%v", ticket, err)
	}
	commitHandler := h.RequireConsoleAgent("interact", h.HandleUnknownDeliveryCommit)
	commitBody, _ := json.Marshal(unknownDeliveryCommitRequest{OperationID: ticket.OperationID, ConfirmationToken: ticket.ConfirmationToken})
	commit := post(commitHandler, "/api/console/agents/seat-a/unconfirmed-deliveries/commit", string(commitBody), "https://console.example")
	if commit.Code != http.StatusOK || !strings.Contains(commit.Body.String(), `"retry_ids"`) {
		t.Fatalf("commit status=%d body=%s", commit.Code, commit.Body.String())
	}
	var result struct {
		RetryIDs []string `json:"retry_ids"`
	}
	if err := json.Unmarshal(commit.Body.Bytes(), &result); err != nil || len(result.RetryIDs) != 1 || result.RetryIDs[0] != r52RetryDeliveryID("unknown-http") {
		t.Fatalf("result=%+v err=%v body=%s", result, err, commit.Body.String())
	}
	original, err := db.GetSessionDelivery(context.Background(), "unknown-http")
	if err != nil || original == nil || original.State != "dead" || original.LastError != "reissued_by_user" {
		t.Fatalf("original=%+v err=%v", original, err)
	}
	retry, err := db.GetSessionDelivery(context.Background(), result.RetryIDs[0])
	if err != nil || retry == nil || retry.State != "queued" || retry.TargetAgentID != "agent-a" || !strings.Contains(retry.Envelope, `"r52_retry_of":"unknown-http"`) {
		t.Fatalf("retry=%+v err=%v", retry, err)
	}
	// Retrying the same confirmation after the response is lost returns the
	// committed operation result, without creating a second durable delivery.
	replay := post(commitHandler, "/api/console/agents/seat-a/unconfirmed-deliveries/commit", string(commitBody), "https://console.example")
	if replay.Code != http.StatusOK || replay.Body.String() != commit.Body.String() {
		t.Fatalf("idempotent replay status=%d body=%s want=%s", replay.Code, replay.Body.String(), commit.Body.String())
	}

	archiveID := "unknown-http-archive"
	archiveEnvelope, _ := json.Marshal(model.Envelope{ID: "source-message-archive", From: sessionAddress("sender", "owner-a"), To: sessionAddress("seat-a", "owner-a"), Body: "archive body", Meta: map[string]any{"kind": "content"}})
	if err := db.EnqueueSessionDelivery(ctx, model.SessionDelivery{ID: archiveID, KeyID: "owner-a", SessionName: "seat-a", Envelope: string(archiveEnvelope), SourceMessageID: "source-message-archive", SourceType: "session_inbound", State: "sent", SourceAgentID: "sender-agent", TargetAgentID: "agent-a", CreatedAt: now.Add(-time.Minute)}); err != nil {
		t.Fatal(err)
	}
	archiveBound, err := db.BindSessionDeliveryACK(ctx, archiveID, "owner-a", "seat-a", 2, "driver")
	if err != nil {
		t.Fatal(err)
	}
	archiveAck := model.SessionDeliveryACK{DeliveryID: archiveBound.ID, KeyID: archiveBound.KeyID, SessionName: archiveBound.SessionName, Protocol: 2, ProcessingMode: "driver", Generation: archiveBound.AckGeneration, Phase: "queued", OccurredAt: now}
	if _, _, err := db.ApplySessionDeliveryACK(ctx, archiveAck, now); err != nil {
		t.Fatal(err)
	}
	archiveAck.Phase = "admission_unknown"
	if _, _, err := db.ApplySessionDeliveryACK(ctx, archiveAck, now); err != nil {
		t.Fatal(err)
	}
	// Invoke the authenticated handler with the same cookie shape as the first read.
	archiveListReq := httptest.NewRequest(http.MethodGet, "https://console.example/api/console/agents/seat-a/unconfirmed-deliveries", nil)
	archiveListReq.SetPathValue("sessionName", "seat-a")
	archiveListReq.AddCookie(&http.Cookie{Name: consoleSessionCookie, Value: "token-owner-a"})
	archiveList := httptest.NewRecorder()
	getList(archiveList, archiveListReq)
	if archiveList.Code != http.StatusOK {
		t.Fatalf("archive list status=%d body=%s", archiveList.Code, archiveList.Body.String())
	}
	var archivePage struct {
		SnapshotID string `json:"snapshot_id"`
		SampledAt  string `json:"sampled_at"`
	}
	if err := json.Unmarshal(archiveList.Body.Bytes(), &archivePage); err != nil || archivePage.SnapshotID == "" || archivePage.SampledAt == "" {
		t.Fatalf("archive list page=%+v err=%v body=%s", archivePage, err, archiveList.Body.String())
	}
	archivePreviewBody, _ := json.Marshal(map[string]any{"snapshot_id": archivePage.SnapshotID, "action": "archive", "delivery_ids": []string{archiveID}})
	archivePreview := post(previewHandler, "/api/console/agents/seat-a/unconfirmed-deliveries/preview", string(archivePreviewBody), "https://console.example")
	if archivePreview.Code != http.StatusOK {
		t.Fatalf("archive preview status=%d body=%s", archivePreview.Code, archivePreview.Body.String())
	}
	var archiveTicket struct {
		OperationID       string `json:"operation_id"`
		ConfirmationToken string `json:"confirmation_token"`
	}
	if err := json.Unmarshal(archivePreview.Body.Bytes(), &archiveTicket); err != nil || archiveTicket.OperationID == "" {
		t.Fatalf("archive ticket=%+v err=%v body=%s", archiveTicket, err, archivePreview.Body.String())
	}
	archiveCommitBody, _ := json.Marshal(unknownDeliveryCommitRequest{OperationID: archiveTicket.OperationID, ConfirmationToken: archiveTicket.ConfirmationToken})
	archiveCommit := post(commitHandler, "/api/console/agents/seat-a/unconfirmed-deliveries/commit", string(archiveCommitBody), "https://console.example")
	archived, archiveErr := db.GetSessionDelivery(ctx, archiveID)
	if archiveCommit.Code != http.StatusOK || archiveErr != nil || archived == nil || archived.State != "dead" {
		t.Fatalf("archive commit status=%d row=%+v err=%v body=%s", archiveCommit.Code, archived, archiveErr, archiveCommit.Body.String())
	}
}

func TestUnknownDeliveryListDoesNotExposeCrossOwnerRows(t *testing.T) {
	h, db, ctx := newTestHub(t)
	h.consoleAuthEnabled = true
	now := time.Now().UTC()
	for _, principal := range []string{"owner-a", "owner-b"} {
		if err := db.UpsertConsolePrincipal(ctx, model.ConsolePrincipal{ID: principal, Provider: "test", ProviderIssuer: "cross-owner", ProviderSubject: principal, DisplayName: principal, Active: true}); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.CreateConsoleSession(ctx, model.ConsoleSession{ID: "session-owner-a", PrincipalID: "owner-a", TokenHash: hashConsoleToken("token-owner-a"), ExpiresAt: now.Add(time.Hour)}, now); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateConsoleSession(ctx, model.ConsoleSession{ID: "session-owner-b", PrincipalID: "owner-b", TokenHash: hashConsoleToken("token-owner-b"), ExpiresAt: now.Add(time.Hour)}, now); err != nil {
		t.Fatal(err)
	}
	if err := db.UpsertConsoleAgent(ctx, model.ConsoleAgent{ID: "agent-b", KeyID: "owner-b", SessionName: "seat-b", OwnerPrincipal: "owner-b", Active: true}); err != nil {
		t.Fatal(err)
	}
	if err := db.UpsertConsoleAgentGrant(ctx, model.ConsoleAgentGrant{PrincipalID: "owner-b", AgentID: "agent-b", Permission: "view", Active: true}); err != nil {
		t.Fatal(err)
	}
	if err := db.EnqueueSessionDelivery(ctx, model.SessionDelivery{ID: "private-owner-b-delivery", KeyID: "owner-b", SessionName: "seat-b", Envelope: `{}`, SourceType: "session_inbound", State: "delivered", CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "https://console.example/api/console/agents/seat-b/unconfirmed-deliveries", nil)
	req.SetPathValue("sessionName", "seat-b")
	req.AddCookie(&http.Cookie{Name: consoleSessionCookie, Value: "token-owner-a"})
	w := httptest.NewRecorder()
	h.RequireConsoleAgent("view", h.HandleUnknownDeliveryList)(w, req)
	if w.Code != http.StatusForbidden || strings.Contains(w.Body.String(), "private-owner-b-delivery") {
		t.Fatalf("cross-owner list status=%d body=%s", w.Code, w.Body.String())
	}
}
