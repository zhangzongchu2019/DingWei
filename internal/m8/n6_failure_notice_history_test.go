package m8

import (
	"bytes"
	"context"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/store"
	"github.com/zhangzongchu2019/dingwei/internal/subagent"
)

func seedN6HistoryNotice(t *testing.T, h *Hub, db *store.SQLite, ctx context.Context, now time.Time) string {
	t.Helper()
	if err := db.UpsertSessionEndpoint(ctx, model.SessionEndpoint{KeyID: "sender-key", SessionName: "sender", OwnerKey: "owner", Active: false}); err != nil {
		t.Fatal(err)
	}
	if err := db.UpsertSessionEndpoint(ctx, model.SessionEndpoint{KeyID: "target-key", SessionName: "target", OwnerKey: "target-owner", Active: false}); err != nil {
		t.Fatal(err)
	}
	original := model.Envelope{ID: "source-message", From: "sender#sender-key", To: "target#target-key", Body: "PRIVATE ORIGINAL BODY MUST NOT LEAK"}
	raw, _ := json.Marshal(original)
	deliveryID := "n6-history-source"
	if err := db.EnqueueSessionDelivery(ctx, model.SessionDelivery{ID: deliveryID, KeyID: "target-key", SessionName: "target", SourceMessageID: original.ID, SourceType: "session_inbound", Envelope: string(raw), State: "queued", CreatedAt: now, NextAttemptAt: now}); err != nil {
		t.Fatal(err)
	}
	claimed, err := db.ClaimSessionDelivery(ctx, "target-key", "target", now)
	if err != nil || claimed == nil {
		t.Fatalf("claim source delivery: %+v %v", claimed, err)
	}
	bound, err := db.BindSessionDeliveryACK(ctx, deliveryID, "target-key", "target", 2, "driver")
	if err != nil {
		t.Fatalf("bind ACK: %v", err)
	}
	queued := model.SessionDeliveryACK{DeliveryID: deliveryID, KeyID: "target-key", SessionName: "target", Protocol: 2, ProcessingMode: "driver", Generation: bound.AckGeneration, Phase: "queued", OccurredAt: now}
	if _, _, err := db.ApplySessionDeliveryACK(ctx, queued, now); err != nil {
		t.Fatalf("queued ACK: %v", err)
	}
	failure := queued
	failure.Phase, failure.FailureReason, failure.Retryable = "failed", "session_unavailable", false
	if _, changed, err := db.ApplySessionDeliveryACK(ctx, failure, now.Add(time.Millisecond)); err != nil || !changed {
		t.Fatalf("terminal ACK changed=%v err=%v", changed, err)
	}
	h.NowFunc = func() time.Time { return now.Add(time.Second) }
	return deliveryID
}

func TestN6FailureNoticeHistoryAppendRetryAndStableLiveEvent(t *testing.T) {
	h, db, ctx := newTestHub(t)
	base := time.Date(2026, 11, 19, 10, 0, 0, 0, time.UTC)
	history, err := store.OpenSessionHistory(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = history.Close() })
	if err := history.SetEnabled(ctx, true, base); err != nil {
		t.Fatal(err)
	}
	h.SessionHistory, h.SessionHistoryEnabled = history, true
	deliveryID := seedN6HistoryNotice(t, h, db, ctx, base)
	if deliveryID != "n6-history-source" {
		t.Fatal(deliveryID)
	}
	repo := h.Repo.(n6FailureNoticeHistoryRepository)
	// A disabled History store is a durable projection failure: it must alert,
	// leave the SQLite outbox retryable, and not publish a false live success.
	if err := history.SetEnabled(ctx, false, base.Add(2*time.Second)); err != nil {
		t.Fatal(err)
	}
	var logBuf bytes.Buffer
	oldWriter := log.Writer()
	log.SetOutput(&logBuf)
	t.Cleanup(func() { log.SetOutput(oldWriter) })
	if err := h.projectFailureNoticeHistoryBatch(ctx, repo); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(logBuf.String(), "n6_history_projection_gap error_class=history_disabled") {
		t.Fatalf("missing bounded history gap alert: %q", logBuf.String())
	}
	if len(h.sessionEventRingForTest("sender-key", "sender")) != 0 {
		t.Fatal("failed History append was published as successful live event")
	}
	if err := history.SetEnabled(ctx, true, base.Add(5*time.Second)); err != nil {
		t.Fatal(err)
	}
	now := base.Add(5 * time.Second)
	claimed, err := repo.ClaimHubFailureNoticeViews(ctx, now, time.Second, 1)
	if err != nil || len(claimed) != 1 {
		t.Fatalf("retry claim=%+v err=%v", claimed, err)
	}
	if err := h.projectFailureNoticeHistoryOne(ctx, claimed[0]); err != nil {
		t.Fatal(err)
	}
	page, err := history.Page(ctx, "owner", "sender-key", "sender", "", nil)
	if err != nil || len(page.Events) != 1 {
		t.Fatalf("history events=%d err=%v page=%+v", len(page.Events), err, page)
	}
	event := page.Events[0]
	if event.EventID != model.FailureNoticeDeliveryID("n6-history-source") {
		t.Fatalf("event ID not stable from source notice: %q", event.EventID)
	}
	var payload map[string]any
	if err := json.Unmarshal(event.Event, &payload); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(event.Event), "PRIVATE ORIGINAL BODY") || payload["delivery_id"] != nil || payload["turn_id"] != nil {
		t.Fatalf("unsafe notice projection: %s", event.Event)
	}
	if payload["message_id"] != event.EventID || payload["kind"] != "error" {
		t.Fatalf("wrong event contract: %s", event.Event)
	}
	if got := h.sessionEventRingForTest("sender-key", "sender"); len(got) != 1 || !strings.Contains(got[0], event.EventID) {
		t.Fatalf("live event ring=%v", got)
	}
	// Simulate a crash after Append commit but before outbox completion: reclaim
	// after lease expiry and append again. Stable event_id must return same row.
	claimed, err = repo.ClaimHubFailureNoticeViews(ctx, now.Add(2*time.Second), time.Second, 1)
	if err != nil || len(claimed) != 1 {
		t.Fatalf("expired projection lease claim=%+v err=%v", claimed, err)
	}
	if err := h.projectFailureNoticeHistoryOne(ctx, claimed[0]); err != nil {
		t.Fatal(err)
	}
	if err := repo.CompleteHubFailureNoticeView(ctx, claimed[0].NoticeID, now.Add(2*time.Second)); err != nil {
		t.Fatal(err)
	}
	page, err = history.Page(ctx, "owner", "sender-key", "sender", "", nil)
	if err != nil || len(page.Events) != 1 {
		t.Fatalf("retry created duplicate history row: count=%d err=%v", len(page.Events), err)
	}
}

func TestN6FailureNoticeHistoryProjectsEnrolledSubAgentFromShortEndpoint(t *testing.T) {
	e := newAgentEnv(t)
	h, db := e.hub, e.hub.Repo.(*store.SQLite)
	h.Onboarding = identity.NewOnboarding(e.svc)
	root, err := e.svc.Store.GetAgent(e.ctx, e.agID)
	if err != nil {
		t.Fatal(err)
	}
	rootFullName := e.svc.FullName(e.ctx, root)
	rootRouteName := strings.ToLower(rootFullName)
	rootSession := strings.ToLower(root.Name)
	conn, status, body := e.dial(e.cred, "version=0.2.3.39&tool=codex")
	if conn == nil {
		t.Fatalf("credential WS enrollment status=%d body=%s", status, body)
	}
	reader(conn)
	t.Cleanup(func() { conn.CloseNow() })
	waitSessionOnline(t, h, AgentKeyID(root.OwnerLC), rootSession)
	endpoints, err := db.ListSessionEndpoints(e.ctx)
	if err != nil {
		t.Fatal(err)
	}
	endpointFound := false
	for _, endpoint := range endpoints {
		if endpoint.KeyID == AgentKeyID(root.OwnerLC) && endpoint.SessionName == rootSession && endpoint.FullSessionName == rootFullName {
			endpointFound = true
		}
	}
	if !endpointFound {
		t.Fatalf("credential WS did not persist short session plus canonical full name: %+v", endpoints)
	}
	history, err := store.OpenSessionHistory(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = history.Close() })
	if err := history.SetEnabled(e.ctx, true, time.Now()); err != nil {
		t.Fatal(err)
	}
	h.SessionHistory, h.SessionHistoryEnabled = history, true

	scope := &subagent.Scope{RootID: root.ID, FullName: "aa." + rootRouteName, NodeID: "node-a", Generation: 1, Path: []string{"aa"}}
	route, err := json.Marshal(subagent.DeliveryRoute{From: scope})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 19, 23, 0, 0, 0, time.UTC)
	item := store.HubFailureNoticeView{
		NoticeID: "notice-subagent", SourceDeliveryID: "source-subagent",
		SenderKeyID: AgentKeyID(root.OwnerLC), SenderSession: rootSession, SenderAgentID: root.ID,
		SenderRouteJSON: string(route), TargetLabel: "Agent「target」", ReasonCode: "session_unavailable", CreatedAt: now,
	}
	if err := h.projectFailureNoticeHistoryOne(e.ctx, item); err != nil {
		t.Fatalf("N6_ENROLLED_SUBAGENT_SHORT_ENDPOINT_PROJECTS: %v", err)
	}
	page, err := history.Page(e.ctx, AgentKeyID(root.OwnerLC), root.ID, rootSession, "", nil)
	if err != nil || len(page.Events) != 1 || page.Events[0].EventID != item.NoticeID {
		t.Fatalf("N6_ENROLLED_SUBAGENT_HISTORY_ROW: count=%d err=%v page=%+v", len(page.Events), err, page)
	}
}

func TestN6FailureNoticeHistoryProjectsEnrolledRootFromShortEndpoint(t *testing.T) {
	e := newAgentEnv(t)
	e.hub.Onboarding = identity.NewOnboarding(e.svc)
	conn, status, body := e.dial(e.cred, "version=0.3.0&tool=codex")
	if conn == nil {
		t.Fatalf("credential WS enrollment status=%d body=%s", status, body)
	}
	reader(conn)
	t.Cleanup(func() { conn.CloseNow() })
	db := e.hub.Repo.(*store.SQLite)
	now := time.Now().UTC()
	var endpointFound bool
	for i := 0; i < 100; i++ {
		endpoints, err := db.ListSessionEndpoints(e.ctx)
		if err != nil {
			t.Fatal(err)
		}
		for _, endpoint := range endpoints {
			if endpoint.KeyID == AgentKeyID("zzc") && endpoint.SessionName == "agentalpha167" {
				endpointFound = true
				break
			}
		}
		if endpointFound {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !endpointFound {
		t.Fatal("N6_AUTHENTICATED_ROOT_ENDPOINT_NOT_REGISTERED")
	}
	history, err := store.OpenSessionHistory(filepath.Join(t.TempDir(), "root-notice-history.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = history.Close() })
	if err := history.SetEnabled(e.ctx, true, now); err != nil {
		t.Fatal(err)
	}
	e.hub.SessionHistory, e.hub.SessionHistoryEnabled = history, true

	original, err := json.Marshal(model.Envelope{ID: "root-notice-source", From: "agentalpha167#" + AgentKeyID("zzc"), Body: "PRIVATE"})
	if err != nil {
		t.Fatal(err)
	}
	delivery := model.SessionDelivery{ID: "n6-authenticated-root-projection", KeyID: "target-key", SessionName: "target", Envelope: string(original), SourceType: "session_inbound", SourceAgentID: e.agID, State: "sent", Attempts: 1, CreatedAt: now}
	if err := db.EnqueueSessionDelivery(e.ctx, delivery); err != nil {
		t.Fatal(err)
	}
	if _, err := db.BindSessionDeliveryACK(e.ctx, delivery.ID, delivery.KeyID, delivery.SessionName, 2, "driver"); err != nil {
		t.Fatal(err)
	}
	ack := model.SessionDeliveryACK{DeliveryID: delivery.ID, KeyID: delivery.KeyID, SessionName: delivery.SessionName, Protocol: 2, ProcessingMode: "driver", Generation: 1, Phase: "queued", OccurredAt: now}
	if _, _, err := db.ApplySessionDeliveryACK(e.ctx, ack, now); err != nil {
		t.Fatal(err)
	}
	ack.Phase, ack.FailureReason = "failed", "session_unavailable"
	if _, _, err := db.ApplySessionDeliveryACK(e.ctx, ack, now); err != nil {
		t.Fatal(err)
	}
	notices, err := db.ClaimHubFailureNoticeViews(e.ctx, now.Add(time.Second), time.Second, 1)
	if err != nil || len(notices) != 1 {
		t.Fatalf("N6_ROOT_NOTICE_CLAIM: notices=%d err=%v", len(notices), err)
	}
	if err := e.hub.projectFailureNoticeHistoryOne(e.ctx, notices[0]); err != nil {
		t.Fatalf("N6_AUTHENTICATED_SHORT_ENDPOINT_PROJECTS_HISTORY: %v", err)
	}
	page, err := history.Page(e.ctx, AgentKeyID("zzc"), e.agID, "agentalpha167", "", nil)
	if err != nil || len(page.Events) != 1 {
		t.Fatalf("N6_ROOT_HISTORY_NOTICE_PRESENT: events=%d err=%v", len(page.Events), err)
	}
}

func TestN6PendingRootNoticeKeepsOriginalIdentityAfterSameNameReenrollment(t *testing.T) {
	e := newAgentEnv(t)
	e.hub.Onboarding = identity.NewOnboarding(e.svc)
	conn, status, body := e.dial(e.cred, "version=0.3.0&tool=codex")
	if conn == nil {
		t.Fatalf("credential WS %d %s", status, body)
	}
	reader(conn)
	t.Cleanup(func() { conn.CloseNow() })
	db := e.hub.Repo.(*store.SQLite)
	now := time.Now().UTC()
	history, err := store.OpenSessionHistory(filepath.Join(t.TempDir(), "re-enrollment-history.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = history.Close() })
	if err := history.SetEnabled(e.ctx, true, now); err != nil {
		t.Fatal(err)
	}
	e.hub.SessionHistory, e.hub.SessionHistoryEnabled = history, true
	oldID := e.agID
	original, _ := json.Marshal(model.Envelope{ID: "reenroll-source", From: "agentalpha167#" + AgentKeyID("zzc"), To: "target#target-key", Body: "PRIVATE"})
	delivery := model.SessionDelivery{ID: "n6-reenroll-source", KeyID: "target-key", SessionName: "target", Envelope: string(original), SourceType: "session_inbound", SourceAgentID: oldID, State: "sent", Attempts: 1, CreatedAt: now}
	if err := db.EnqueueSessionDelivery(e.ctx, delivery); err != nil {
		t.Fatal(err)
	}
	if _, err := db.BindSessionDeliveryACK(e.ctx, delivery.ID, delivery.KeyID, delivery.SessionName, 2, "driver"); err != nil {
		t.Fatal(err)
	}
	ack := model.SessionDeliveryACK{DeliveryID: delivery.ID, KeyID: delivery.KeyID, SessionName: delivery.SessionName, Protocol: 2, ProcessingMode: "driver", Generation: 1, Phase: "queued", OccurredAt: now}
	if _, _, err := db.ApplySessionDeliveryACK(e.ctx, ack, now); err != nil {
		t.Fatal(err)
	}
	ack.Phase, ack.FailureReason = "failed", "session_unavailable"
	if _, _, err := db.ApplySessionDeliveryACK(e.ctx, ack, now); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Revoke(e.ctx, "zzc", oldID); err != nil {
		t.Fatal(err)
	}
	_, replacementID := e.enroll("replacement-device", "agentalpha167")
	if replacementID == "" || replacementID == oldID {
		t.Fatalf("replacement did not get distinct identity: old=%s new=%s", oldID, replacementID)
	}
	notices, err := db.ClaimHubFailureNoticeViews(e.ctx, now.Add(time.Second), time.Second, 1)
	if err != nil || len(notices) != 1 || notices[0].SenderAgentID != oldID {
		t.Fatalf("notice did not retain original stable sender: %+v err=%v", notices, err)
	}
	if err := e.hub.projectFailureNoticeHistoryOne(e.ctx, notices[0]); err != nil {
		t.Fatal(err)
	}
	oldHistory, err := history.Page(e.ctx, AgentKeyID("zzc"), oldID, "agentalpha167", "", nil)
	if err != nil || len(oldHistory.Events) != 1 {
		t.Fatalf("N6_ORIGINAL_IDENTITY_HISTORY_MISSING: count=%d err=%v", len(oldHistory.Events), err)
	}
	newHistory, err := history.Page(e.ctx, AgentKeyID("zzc"), replacementID, "agentalpha167", "", nil)
	if err != nil || len(newHistory.Events) != 0 {
		t.Fatalf("N6_SAME_NAME_REENROLLMENT_INHERITED_NOTICE: count=%d err=%v", len(newHistory.Events), err)
	}
}

func TestN6LegacyRootNoticeWithoutStableIdentityFailsClosed(t *testing.T) {
	e := newAgentEnv(t)
	e.hub.Onboarding = identity.NewOnboarding(e.svc)
	conn, status, body := e.dial(e.cred, "version=0.3.0&tool=codex")
	if conn == nil {
		t.Fatalf("credential WS %d %s", status, body)
	}
	reader(conn)
	t.Cleanup(func() { conn.CloseNow() })
	history, err := store.OpenSessionHistory(filepath.Join(t.TempDir(), "missing-sender-id-history.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = history.Close() })
	now := time.Now().UTC()
	if err := history.SetEnabled(e.ctx, true, now); err != nil {
		t.Fatal(err)
	}
	e.hub.SessionHistory, e.hub.SessionHistoryEnabled = history, true
	item := store.HubFailureNoticeView{NoticeID: "legacy-no-id", SourceDeliveryID: "source", SenderKeyID: AgentKeyID("zzc"), SenderSession: "agentalpha167", TargetLabel: "target", ReasonCode: "session_unavailable", CreatedAt: now}
	if err := e.hub.projectFailureNoticeHistoryOne(e.ctx, item); err == nil {
		t.Fatal("N6_MISSING_STABLE_ID_REBOUND_BY_ENDPOINT")
	}
	page, err := history.Page(e.ctx, AgentKeyID("zzc"), e.agID, "agentalpha167", "", nil)
	if err != nil || len(page.Events) != 0 {
		t.Fatalf("missing identity produced history row: count=%d err=%v", len(page.Events), err)
	}
}

func TestN6ProjectorStartsAfterIdentityWiring(t *testing.T) {
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, filepath.Join("..", "..", "cmd", "workpulse", "main.go"), nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var start, wire token.Pos
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "run" {
			continue
		}
		ast.Inspect(fn.Body, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			switch callee := call.Fun.(type) {
			case *ast.Ident:
				if callee.Name == "wireNewPlatform" {
					wire = call.Pos()
				}
			case *ast.SelectorExpr:
				if callee.Sel.Name == "StartFailureNoticeHistoryProjector" {
					start = call.Pos()
				}
			}
			return true
		})
	}
	if start == token.NoPos || wire == token.NoPos || start < wire {
		t.Fatalf("N6_PROJECTOR_STARTS_BEFORE_IDENTITY_WIRING: projector=%v identity=%v", fs.Position(start), fs.Position(wire))
	}
}

func TestRouteToSessionPersistsAuthenticatedSenderAgentID(t *testing.T) {
	e := newAgentEnv(t)
	conn, status, body := e.dial(e.cred, "version=0.3.0&tool=codex")
	if conn == nil {
		t.Fatalf("credential WS %d %s", status, body)
	}
	reader(conn)
	t.Cleanup(func() { conn.CloseNow() })
	waitSessionOnline(t, e.hub, AgentKeyID("zzc"), "agentalpha167")
	db := e.hub.Repo.(*store.SQLite)
	if err := db.UpsertSessionEndpoint(e.ctx, model.SessionEndpoint{KeyID: "target-key", SessionName: "offline-target", OwnerKey: "target-owner", Active: false}); err != nil {
		t.Fatal(err)
	}
	if err := db.SetSessionEndpointDeliveryACK(e.ctx, "target-key", "offline-target", true); err != nil {
		t.Fatal(err)
	}
	e.hub.mu.Lock()
	source := e.hub.sessionClients[AgentKeyID("zzc")]["agentalpha167"]
	e.hub.mu.Unlock()
	if source == nil || source.metricsAgentID != e.agID {
		t.Fatalf("authenticated source client missing stable identity: %+v", source)
	}
	ctx := context.WithValue(e.ctx, subAgentClientKey{}, source)
	env := model.Envelope{ID: "stable-source-capture", From: "agentalpha167#" + AgentKeyID("zzc"), To: "offline-target#target-key", Body: "private"}
	if err := e.hub.routeToSession(ctx, "target-key", "offline-target", env, false); err != nil {
		t.Fatal(err)
	}
	delivery, err := db.ClaimSessionDelivery(e.ctx, "target-key", "offline-target", time.Now().UTC())
	if err != nil || delivery == nil || delivery.SourceAgentID != e.agID {
		t.Fatalf("authenticated source identity not persisted: delivery=%+v err=%v", delivery, err)
	}
}

func (h *Hub) sessionEventRingForTest(keyID, session string) []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	st := h.terminals[terminalKey(keyID, session)]
	if st == nil {
		return nil
	}
	return append([]string(nil), st.eventRing...)
}
