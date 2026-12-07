package m8

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/identity/httpapi"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/store"
)

func seedNewplatUnknownDelivery(t *testing.T, v *viewEnv, id, envelope string, now time.Time) *store.SQLite {
	t.Helper()
	db, ok := v.hub.Repo.(*store.SQLite)
	if !ok {
		t.Fatalf("repo type=%T, want SQLite", v.hub.Repo)
	}
	agent, err := v.svc.Store.FindAgentByName(v.ctx, "zzc", "kimi")
	if err != nil || agent == nil {
		t.Fatalf("resolve newplat agent: %v", err)
	}
	keyID := AgentKeyID("zzc")
	if envelope == "" {
		payload, marshalErr := json.Marshal(model.Envelope{ID: id + "-source", From: sessionAddress("sender", keyID), To: sessionAddress("kimi", keyID), Body: "test body", Meta: map[string]any{"kind": "content"}})
		if marshalErr != nil {
			t.Fatal(marshalErr)
		}
		envelope = string(payload)
	}
	if err := db.EnqueueSessionDelivery(v.ctx, model.SessionDelivery{ID: id, KeyID: keyID, SessionName: "kimi", Envelope: envelope, SourceMessageID: id + "-source", SourceType: "session_inbound", State: "sent", SourceAgentID: "sender-agent", TargetAgentID: agent.ID, CreatedAt: now.Add(-time.Minute)}); err != nil {
		t.Fatal(err)
	}
	bound, err := db.BindSessionDeliveryACK(v.ctx, id, keyID, "kimi", 2, "driver")
	if err != nil {
		t.Fatal(err)
	}
	ack := model.SessionDeliveryACK{DeliveryID: bound.ID, KeyID: bound.KeyID, SessionName: bound.SessionName, Protocol: 2, ProcessingMode: "driver", Generation: bound.AckGeneration, Phase: "queued", OccurredAt: now}
	if _, _, err := db.ApplySessionDeliveryACK(v.ctx, ack, now); err != nil {
		t.Fatal(err)
	}
	ack.Phase = "admission_unknown"
	if _, _, err := db.ApplySessionDeliveryACK(v.ctx, ack, now); err != nil {
		t.Fatal(err)
	}
	return db
}

type derivativeOnReadUnknownDeliveryRepo struct {
	*store.SQLite
	deliveryID string
	derivative bool
}

func (r *derivativeOnReadUnknownDeliveryRepo) GetSessionDelivery(ctx context.Context, id string) (*model.SessionDelivery, error) {
	delivery, err := r.SQLite.GetSessionDelivery(ctx, id)
	if err == nil && delivery != nil && r.derivative && id == r.deliveryID {
		delivery.Envelope = `{"meta":{"r52_retry_of":"prior-a"}}`
	}
	return delivery, err
}

func (r *derivativeOnReadUnknownDeliveryRepo) IsUnknownDeliveryRetryDerivative(ctx context.Context, id string) (bool, error) {
	if r.derivative && id == r.deliveryID {
		return true, nil
	}
	return r.SQLite.IsUnknownDeliveryRetryDerivative(ctx, id)
}

func newplatUnknownRequest(t *testing.T, v *viewEnv, handler http.HandlerFunc, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, npOrigin+path, strings.NewReader(body))
	req.SetPathValue("sessionName", "Kimi.zzc")
	req.AddCookie(&http.Cookie{Name: httpapi.SessionCookie, Value: v.tokZZC})
	if method != http.MethodGet {
		req.Header.Set("Origin", npOrigin)
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	handler(w, req)
	return w
}

func TestUnknownDeliveryOperationsNewplatMode(t *testing.T) {
	for _, action := range []string{"archive", "retry"} {
		t.Run(action, func(t *testing.T) {
			v := newViewEnv(t)
			now := time.Now().UTC().Truncate(time.Microsecond)
			deliveryID := "newplat-unknown-" + action
			db := seedNewplatUnknownDelivery(t, v, deliveryID, "", now)

			list := newplatUnknownRequest(t, v, v.hub.RequireConsoleAgentWithSession("view", v.hub.HandleUnknownDeliveryList), http.MethodGet,
				"/api/console/agents/Kimi.zzc/unconfirmed-deliveries?owner=attacker&principal_id=attacker&key_id=owner-b&session_name=other", "")
			if list.Code != http.StatusOK {
				t.Fatalf("list status=%d body=%s", list.Code, list.Body.String())
			}
			var page struct {
				SnapshotID string `json:"snapshot_id"`
				SampledAt  string `json:"sampled_at"`
				Items      []struct {
					ID         string `json:"id"`
					CanArchive bool   `json:"can_archive"`
					CanRetry   bool   `json:"can_retry"`
				} `json:"items"`
			}
			if err := json.Unmarshal(list.Body.Bytes(), &page); err != nil || page.SnapshotID == "" || len(page.Items) != 1 || page.Items[0].ID != deliveryID || !page.Items[0].CanArchive || (action == "retry" && !page.Items[0].CanRetry) {
				t.Fatalf("list decode err=%v page=%+v body=%s", err, page, list.Body.String())
			}

			previewBody, _ := json.Marshal(map[string]any{"snapshot_id": page.SnapshotID, "action": action, "delivery_ids": []string{deliveryID}})
			preview := newplatUnknownRequest(t, v, v.hub.RequireConsoleAgentWithSession("interact", v.hub.HandleUnknownDeliveryPreview), http.MethodPost,
				"/api/console/agents/Kimi.zzc/unconfirmed-deliveries/preview", string(previewBody))
			if preview.Code != http.StatusOK {
				t.Fatalf("preview status=%d body=%s", preview.Code, preview.Body.String())
			}
			var ticket struct {
				OperationID       string `json:"operation_id"`
				ConfirmationToken string `json:"confirmation_token"`
			}
			if err := json.Unmarshal(preview.Body.Bytes(), &ticket); err != nil || ticket.OperationID == "" || ticket.ConfirmationToken == "" {
				t.Fatalf("preview ticket=%+v err=%v body=%s", ticket, err, preview.Body.String())
			}
			commitBody, _ := json.Marshal(unknownDeliveryCommitRequest{OperationID: ticket.OperationID, ConfirmationToken: ticket.ConfirmationToken})
			commit := newplatUnknownRequest(t, v, v.hub.RequireConsoleAgentWithSession("interact", v.hub.HandleUnknownDeliveryCommit), http.MethodPost,
				"/api/console/agents/Kimi.zzc/unconfirmed-deliveries/commit", string(commitBody))
			if commit.Code != http.StatusOK {
				t.Fatalf("commit status=%d body=%s", commit.Code, commit.Body.String())
			}
			original, err := db.GetSessionDelivery(context.Background(), deliveryID)
			if err != nil || original == nil || original.State != "dead" {
				t.Fatalf("original=%+v err=%v", original, err)
			}
			if action == "archive" {
				return
			}
			var result struct {
				RetryIDs []string `json:"retry_ids"`
			}
			if err := json.Unmarshal(commit.Body.Bytes(), &result); err != nil || len(result.RetryIDs) != 1 || result.RetryIDs[0] != r52RetryDeliveryID(deliveryID) {
				t.Fatalf("retry result=%+v err=%v body=%s", result, err, commit.Body.String())
			}
		})
	}
}

func TestUnknownDeliveryNewplatRetryPreviewRejectsDerivative(t *testing.T) {
	v := newViewEnv(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	seedNewplatUnknownDelivery(t, v, "newplat-retry-root", `{}`, now)
	derivativeEnvelope := `{"meta":{"r52_retry_of":"newplat-retry-root"}}`
	seedNewplatUnknownDelivery(t, v, "newplat-derivative", derivativeEnvelope, now)
	list := newplatUnknownRequest(t, v, v.hub.RequireConsoleAgentWithSession("view", v.hub.HandleUnknownDeliveryList), http.MethodGet,
		"/api/console/agents/Kimi.zzc/unconfirmed-deliveries", "")
	var page struct {
		SnapshotID string `json:"snapshot_id"`
		Items      []struct {
			ID       string `json:"id"`
			CanRetry bool   `json:"can_retry"`
		} `json:"items"`
	}
	if list.Code != http.StatusOK || json.Unmarshal(list.Body.Bytes(), &page) != nil || page.SnapshotID == "" || len(page.Items) != 2 {
		t.Fatalf("list status=%d body=%s", list.Code, list.Body.String())
	}
	for _, item := range page.Items {
		if item.ID == "newplat-derivative" && item.CanRetry {
			t.Fatalf("list marked derived delivery retryable: %+v", item)
		}
	}
	body, _ := json.Marshal(map[string]any{"snapshot_id": page.SnapshotID, "action": "retry", "delivery_ids": []string{"newplat-derivative"}})
	preview := newplatUnknownRequest(t, v, v.hub.RequireConsoleAgentWithSession("interact", v.hub.HandleUnknownDeliveryPreview), http.MethodPost,
		"/api/console/agents/Kimi.zzc/unconfirmed-deliveries/preview", string(body))
	if preview.Code != http.StatusConflict || !strings.Contains(preview.Body.String(), `"code":"not_retryable"`) {
		t.Fatalf("derivative preview status=%d body=%s", preview.Code, preview.Body.String())
	}
}

func TestUnknownDeliveryNewplatRetryCommitRejectsNewlyMarkedDerivative(t *testing.T) {
	v := newViewEnv(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	db := seedNewplatUnknownDelivery(t, v, "newplat-race-root", `{}`, now)
	repo := &derivativeOnReadUnknownDeliveryRepo{SQLite: db, deliveryID: "newplat-race-root"}
	v.hub.Repo = repo
	list := newplatUnknownRequest(t, v, v.hub.RequireConsoleAgentWithSession("view", v.hub.HandleUnknownDeliveryList), http.MethodGet,
		"/api/console/agents/Kimi.zzc/unconfirmed-deliveries", "")
	var page struct {
		SnapshotID string `json:"snapshot_id"`
	}
	if list.Code != http.StatusOK || json.Unmarshal(list.Body.Bytes(), &page) != nil || page.SnapshotID == "" {
		t.Fatalf("list status=%d body=%s", list.Code, list.Body.String())
	}
	previewBody, _ := json.Marshal(map[string]any{"snapshot_id": page.SnapshotID, "action": "retry", "delivery_ids": []string{"newplat-race-root"}})
	preview := newplatUnknownRequest(t, v, v.hub.RequireConsoleAgentWithSession("interact", v.hub.HandleUnknownDeliveryPreview), http.MethodPost,
		"/api/console/agents/Kimi.zzc/unconfirmed-deliveries/preview", string(previewBody))
	var ticket struct {
		OperationID       string `json:"operation_id"`
		ConfirmationToken string `json:"confirmation_token"`
	}
	if preview.Code != http.StatusOK || json.Unmarshal(preview.Body.Bytes(), &ticket) != nil || ticket.OperationID == "" || ticket.ConfirmationToken == "" {
		t.Fatalf("preview status=%d body=%s", preview.Code, preview.Body.String())
	}
	repo.derivative = true
	commitBody, _ := json.Marshal(unknownDeliveryCommitRequest{OperationID: ticket.OperationID, ConfirmationToken: ticket.ConfirmationToken})
	commit := newplatUnknownRequest(t, v, v.hub.RequireConsoleAgentWithSession("interact", v.hub.HandleUnknownDeliveryCommit), http.MethodPost,
		"/api/console/agents/Kimi.zzc/unconfirmed-deliveries/commit", string(commitBody))
	if commit.Code != http.StatusConflict || !strings.Contains(commit.Body.String(), `"code":"operation_conflict"`) {
		t.Fatalf("commit derivative status=%d body=%s", commit.Code, commit.Body.String())
	}
	original, err := db.GetSessionDelivery(v.ctx, "newplat-race-root")
	if err != nil || original == nil || original.State != "admission_unknown" {
		t.Fatalf("source changed after rejected derivative commit: row=%+v err=%v", original, err)
	}
	if retry, err := db.GetSessionDelivery(v.ctx, r52RetryDeliveryID("newplat-race-root")); err != nil || retry != nil {
		t.Fatalf("retry was created after derivative rejection: row=%+v err=%v", retry, err)
	}
}
