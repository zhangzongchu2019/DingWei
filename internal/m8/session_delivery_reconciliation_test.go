package m8

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
)

func TestSessionDeliveryReconciliationIsOwnerOnlyReadOnlyAndBodyFree(t *testing.T) {
	h, db, ctx := newTestHub(t)
	h.consoleAuthEnabled = true
	now := time.Now().UTC()
	for _, principal := range []string{"owner-a", "owner-b"} {
		if err := db.UpsertConsolePrincipal(ctx, model.ConsolePrincipal{ID: principal, Provider: "feishu", ProviderIssuer: "app", ProviderSubject: principal, DisplayName: principal, Active: true}); err != nil {
			t.Fatal(err)
		}
		if err := db.CreateConsoleSession(ctx, model.ConsoleSession{ID: "session-" + principal, PrincipalID: principal, TokenHash: hashConsoleToken("token-" + principal), ExpiresAt: now.Add(time.Hour)}, now); err != nil {
			t.Fatal(err)
		}
	}
	agent := model.ConsoleAgent{ID: "agent-a", KeyID: "owner-a", SessionName: "seat-a", OwnerPrincipal: "owner-a", Active: true}
	if err := db.UpsertConsoleAgent(ctx, agent); err != nil {
		t.Fatal(err)
	}
	for _, principal := range []string{"owner-a", "owner-b"} {
		if err := db.UpsertConsoleAgentGrant(ctx, model.ConsoleAgentGrant{PrincipalID: principal, AgentID: agent.ID, Permission: "view", Active: true}); err != nil {
			t.Fatal(err)
		}
	}
	admittedAt := now.Add(-2 * time.Hour)
	if err := db.EnqueueSessionDelivery(ctx, model.SessionDelivery{ID: "reconcile-http", KeyID: "owner-a", SessionName: "seat-a", Envelope: `SECRET_BODY`, SourceMessageID: "source-1", SourceType: "session_inbound", State: "sent", CreatedAt: admittedAt}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.BindSessionDeliveryACK(ctx, "reconcile-http", "owner-a", "seat-a", 2, "driver"); err != nil {
		t.Fatal(err)
	}
	queuedACK := model.SessionDeliveryACK{DeliveryID: "reconcile-http", KeyID: "owner-a", SessionName: "seat-a", Protocol: 2, ProcessingMode: "driver", Generation: 1, Phase: "queued", OccurredAt: admittedAt}
	if _, _, err := db.ApplySessionDeliveryACK(ctx, queuedACK, now); err != nil {
		t.Fatal(err)
	}
	if _, _, err := db.ApplySessionDeliveryACK(ctx, model.SessionDeliveryACK{DeliveryID: "reconcile-http", KeyID: "owner-a", SessionName: "seat-a", Protocol: 2, ProcessingMode: "driver", Generation: 1, Phase: "injected", OccurredAt: admittedAt, TurnID: "turn-1"}, now); err != nil {
		t.Fatal(err)
	}
	wrapped := h.RequireConsoleAgent("view", h.HandleSessionDeliveryReconciliation)
	for _, tc := range []struct {
		principal string
		want      int
	}{{"owner-a", http.StatusOK}, {"owner-b", http.StatusNotFound}} {
		req := httptest.NewRequest(http.MethodGet, "/api/console/agents/seat-a/admitted-reconciliation", nil)
		req.SetPathValue("sessionName", "seat-a")
		req.AddCookie(&http.Cookie{Name: consoleSessionCookie, Value: "token-" + tc.principal})
		w := httptest.NewRecorder()
		wrapped(w, req)
		if w.Code != tc.want {
			t.Fatalf("principal=%s status=%d body=%s", tc.principal, w.Code, w.Body.String())
		}
		if tc.principal == "owner-a" {
			if !strings.Contains(w.Body.String(), `"delivery_id":"reconcile-http"`) || !strings.Contains(w.Body.String(), `"turn_id":"turn-1"`) || !strings.Contains(w.Body.String(), `"terminal_turn_outcome"`) {
				t.Fatalf("missing reconciliation evidence: %s", w.Body.String())
			}
			if strings.Contains(w.Body.String(), "SECRET_BODY") || w.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("body leaked or cache allowed: %s", w.Body.String())
			}
		}
	}
	for _, row := range []model.SessionDelivery{
		{ID: "unknown-a", KeyID: "owner-a", SessionName: "seat-a", Envelope: "not-returned", SourceMessageID: "s-a", SourceType: "session_inbound", State: "admission_unknown", CreatedAt: now.Add(-time.Minute)},
		{ID: "unknown-b", KeyID: "owner-a", SessionName: "seat-a", Envelope: "not-returned", SourceMessageID: "s-b", SourceType: "session_inbound", State: "delivered", CreatedAt: now.Add(-2 * time.Minute)},
	} {
		if err := db.EnqueueSessionDelivery(ctx, row); err != nil {
			t.Fatal(err)
		}
	}
	list := h.RequireConsoleAgent("view", h.HandleUnknownDeliveryList)
	request := func(rawQuery string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/api/console/agents/seat-a/unconfirmed-deliveries?"+rawQuery, nil)
		req.SetPathValue("sessionName", "seat-a")
		req.AddCookie(&http.Cookie{Name: consoleSessionCookie, Value: "token-owner-a"})
		w := httptest.NewRecorder()
		list(w, req)
		return w
	}
	first := request("limit=2")
	if first.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", first.Code, first.Body.String())
	}
	var page struct {
		Total  int              `json:"total"`
		Counts map[string]int   `json:"counts"`
		Items  []map[string]any `json:"items"`
		First  string           `json:"first_cursor"`
		Next   string           `json:"next_cursor"`
	}
	if err := json.Unmarshal(first.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if page.Total != 3 || len(page.Items) != 2 || page.First == "" || page.Next == "" || page.Counts["admission_unknown"] != 1 || page.Counts["delivered"] != 1 || page.Counts["injected"] != 1 {
		t.Fatalf("first page=%+v", page)
	}
	if err := db.EnqueueSessionDelivery(ctx, model.SessionDelivery{ID: "concurrent-add", KeyID: "owner-a", SessionName: "seat-a", State: "admission_unknown", CreatedAt: now.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	filtered := request("limit=2&state=admission_unknown&cursor=" + url.QueryEscape(page.First))
	if filtered.Code != http.StatusOK || !strings.Contains(filtered.Body.String(), `"snapshot_id":"`) || !strings.Contains(filtered.Body.String(), `"filter_count":1`) {
		t.Fatalf("filter did not reuse same authorized snapshot: status=%d body=%s", filtered.Code, filtered.Body.String())
	}
	second := request("limit=2&cursor=" + url.QueryEscape(page.Next))
	if second.Code != http.StatusOK {
		t.Fatalf("next status=%d body=%s", second.Code, second.Body.String())
	}
	var nextPage struct {
		Items []map[string]any `json:"items"`
		Next  string           `json:"next_cursor"`
	}
	if err := json.Unmarshal(second.Body.Bytes(), &nextPage); err != nil {
		t.Fatal(err)
	}
	if len(nextPage.Items) != 1 || nextPage.Next != "" || nextPage.Items[0]["id"] == page.Items[0]["id"] || strings.Contains(second.Body.String(), "concurrent-add") || !strings.Contains(second.Body.String(), `"total":3`) {
		t.Fatalf("second page=%+v first=%+v", nextPage, page)
	}
	unauthorized := httptest.NewRequest(http.MethodGet, "/api/console/agents/seat-a/unconfirmed-deliveries?cursor="+url.QueryEscape(page.First), nil)
	unauthorized.SetPathValue("sessionName", "seat-a")
	unauthorized.AddCookie(&http.Cookie{Name: consoleSessionCookie, Value: "token-owner-b"})
	denied := httptest.NewRecorder()
	list(denied, unauthorized)
	if denied.Code != http.StatusNotFound || strings.Contains(denied.Body.String(), "unknown-a") || strings.Contains(denied.Body.String(), `"total"`) {
		t.Fatalf("cross-owner snapshot leaked: status=%d body=%s", denied.Code, denied.Body.String())
	}
}
