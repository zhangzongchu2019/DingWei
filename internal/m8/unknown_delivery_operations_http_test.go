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
			ID       string `json:"id"`
			CanRetry bool   `json:"can_retry"`
		} `json:"items"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &page); err != nil || page.SnapshotID == "" || len(page.Items) != 1 || page.Items[0].ID != "unknown-http" || !page.Items[0].CanRetry {
		t.Fatalf("list=%+v err=%v body=%s", page, err, list.Body.String())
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
}
