package m8

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
)

// S-NOTICE-TOAST 项5 甲：reconciliation 加性终态三字段＋可选 ids 限定。
// 纯加性、无 schema／迁移、授权边界不变（仍只本席）；旧客户端忽略新字段不报错。
func TestSessionDeliveryReconciliationNoticeToastTerminalFieldsAndIDsFilter(t *testing.T) {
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
	processed := func(id, turn string) {
		t.Helper()
		if err := db.EnqueueSessionDelivery(ctx, model.SessionDelivery{ID: id, KeyID: "owner-a", SessionName: "seat-a", Envelope: `SECRET_BODY`, SourceMessageID: "src-" + id, SourceType: "session_inbound", State: "sent", CreatedAt: admittedAt}); err != nil {
			t.Fatal(err)
		}
		if _, err := db.BindSessionDeliveryACK(ctx, id, "owner-a", "seat-a", 2, "driver"); err != nil {
			t.Fatal(err)
		}
		for _, ack := range []model.SessionDeliveryACK{
			{DeliveryID: id, KeyID: "owner-a", SessionName: "seat-a", Protocol: 2, ProcessingMode: "driver", Generation: 1, Phase: "queued", OccurredAt: admittedAt},
			{DeliveryID: id, KeyID: "owner-a", SessionName: "seat-a", Protocol: 2, ProcessingMode: "driver", Generation: 1, Phase: "injected", OccurredAt: admittedAt, TurnID: turn},
			{DeliveryID: id, KeyID: "owner-a", SessionName: "seat-a", Protocol: 2, ProcessingMode: "driver", Generation: 1, Phase: "processed", OccurredAt: admittedAt.Add(time.Minute), TurnID: turn, TurnOutcome: "completed"},
		} {
			if _, _, err := db.ApplySessionDeliveryACK(ctx, ack, now); err != nil {
				t.Fatal(err)
			}
		}
	}
	processed("nt-processed", "turn-1")
	processed("nt-second", "turn-2")
	// 他席投递：即便带 ids 请求本席也取不到（授权边界＝本席）。
	if err := db.EnqueueSessionDelivery(ctx, model.SessionDelivery{ID: "nt-otherseat", KeyID: "owner-a", SessionName: "seat-b", Envelope: `SECRET_BODY`, SourceMessageID: "src-other", SourceType: "session_inbound", State: "sent", CreatedAt: admittedAt}); err != nil {
		t.Fatal(err)
	}
	wrapped := h.RequireConsoleAgent("view", h.HandleSessionDeliveryReconciliation)
	request := func(rawQuery string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/api/console/agents/seat-a/admitted-reconciliation?"+rawQuery, nil)
		req.SetPathValue("sessionName", "seat-a")
		req.AddCookie(&http.Cookie{Name: consoleSessionCookie, Value: "token-owner-a"})
		w := httptest.NewRecorder()
		wrapped(w, req)
		return w
	}
	type histItem struct {
		DeliveryID     string `json:"delivery_id"`
		State          string `json:"state"`
		TurnID         string `json:"turn_id"`
		TurnOutcome    string `json:"turn_outcome"`
		AckProtocol    int    `json:"ack_protocol"`
		ProcessingMode string `json:"processing_mode"`
	}
	decode := func(w *httptest.ResponseRecorder) []histItem {
		t.Helper()
		if w.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
		if strings.Contains(w.Body.String(), "SECRET_BODY") {
			t.Fatalf("body leaked: %s", w.Body.String())
		}
		var payload struct {
			History []histItem `json:"history"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}
		return payload.History
	}
	// 全量（旧客户端路径）：两条 processed 行均带新三字段。
	all := decode(request(""))
	if len(all) != 2 {
		t.Fatalf("expected 2 history rows, got %+v", all)
	}
	for _, row := range all {
		if row.State != "processed" || row.TurnOutcome != "completed" || row.AckProtocol != 2 || row.ProcessingMode != "driver" {
			t.Fatalf("additive terminal fields missing/wrong: %+v", row)
		}
	}
	// ids 限定：只回 nt-processed。
	filtered := decode(request("ids=nt-processed"))
	if len(filtered) != 1 || filtered[0].DeliveryID != "nt-processed" || filtered[0].TurnOutcome != "completed" || filtered[0].AckProtocol != 2 || filtered[0].ProcessingMode != "driver" {
		t.Fatalf("ids filter wrong: %+v", filtered)
	}
	// 跨席 ID 取不到（即便显式请求）。
	cross := decode(request("ids=nt-otherseat"))
	if len(cross) != 0 {
		t.Fatalf("cross-seat ID must not be fetchable: %+v", cross)
	}
	// 旧客户端对照：只解旧字段，忽略新字段不报错、旧字段 intact。
	w := request("ids=nt-processed")
	var oldClient struct {
		History []struct {
			DeliveryID string `json:"delivery_id"`
			State      string `json:"state"`
			TurnID     string `json:"turn_id"`
		} `json:"history"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &oldClient); err != nil {
		t.Fatalf("old client decode must ignore additive fields: %v", err)
	}
	if len(oldClient.History) != 1 || oldClient.History[0].DeliveryID != "nt-processed" || oldClient.History[0].State != "processed" || oldClient.History[0].TurnID != "turn-1" {
		t.Fatalf("old client fields changed: %+v", oldClient.History)
	}
}
