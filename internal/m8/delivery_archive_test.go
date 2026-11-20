package m8

import (
	"context"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/store"
)

// G7：状态栏扣减（归档∩上报 unknown）＋逐件 archived 阶段优先于 helper map。
func TestInboxLagArchivedSubtractionAndArchivedPhase(t *testing.T) {
	h, target, _ := diskEnv(t)
	ctx := context.Background()
	now := time.Now()
	h.NowFunc = func() time.Time { return now }
	e := &agentEnv{t: t, ctx: ctx, hub: h, svc: h.Identity}
	_, sourceID := e.enroll("arch-source", "Source")
	source := &sessionClient{keyID: target.keyID, sessionName: "source", metricsAgentID: sourceID, metricsGeneration: strings.Repeat("b", 32)}
	h.sessionClients[source.keyID][source.sessionName] = source
	group, err := h.Identity.CreateGroup(ctx, "zzc", target.metricsAgentID, "arch")
	if err != nil {
		t.Fatal(err)
	}
	if err := h.Identity.JoinGroup(ctx, "zzc", group.Code, sourceID); err != nil {
		t.Fatal(err)
	}
	archivedID := "dw-dlv_" + strings.Repeat("a", 32)
	liveID := "dw-dlv_" + strings.Repeat("b", 32)
	for _, item := range []struct {
		id      string
		created time.Time
	}{{archivedID, now.Add(-2 * time.Hour)}, {liveID, now}} {
		raw, _ := json.Marshal(model.Envelope{From: sessionAddress(source.sessionName, source.keyID), Body: "body"})
		if err := h.Repo.EnqueueSessionDelivery(ctx, model.SessionDelivery{ID: item.id, KeyID: target.keyID, SessionName: target.sessionName, Envelope: string(raw), SourceMessageID: "msg-" + item.id, SourceType: "agent_route", State: "admission_unknown", CreatedAt: item.created}); err != nil {
			t.Fatal(err)
		}
	}
	age := int64(60000)
	sample := inboxLagSample{Available: true, Schema: "inbox-progress/v1", Instance: strings.Repeat("a", 32), Seq: 1, Count: 2, Unknown: 2, Oldest: &age,
		Deliveries: map[string]string{archivedID: "unknown", liveID: "unknown"}}
	raw, _ := json.Marshal(sample)
	h.handleInboxLagControl(ctx, target, model.Envelope{Body: string(raw), Meta: map[string]any{"type": "inbox_progress_v1"}})
	if got := h.inboxLagForClient(ctx, target); got["status"] != "ok" || got["dispatch_unknown_count"] != int64(2) {
		t.Fatalf("pre-archive aggregate=%+v", got)
	}
	cutoff := now.Add(-time.Minute)
	if _, err := h.Repo.(*store.SQLite).ApplySessionDeliveryArchiveBatch(ctx, target.keyID, target.sessionName, cutoff, "arch-g7", "ops-1", now, 500); err != nil {
		t.Fatal(err)
	}
	got := h.inboxLagForClient(ctx, target)
	if got["status"] != "ok" || got["dispatch_unknown_count"] != int64(1) {
		t.Fatalf("post-archive aggregate must subtract archived∩unknown: %+v", got)
	}
	if got := h.deliveryStatusForSender(ctx, source, archivedID); got["ok"] != true || got["phase"] != "archived" {
		t.Fatalf("archived delivery phase=%+v", got)
	}
	if got := h.deliveryStatusForSender(ctx, source, liveID); got["ok"] != true || got["phase"] != "unknown" {
		t.Fatalf("live delivery phase=%+v", got)
	}
	// helper 重启后 map 不再列归档件：扣减不放大（下界语义）。
	now = now.Add(time.Second)
	sample2 := inboxLagSample{Available: true, Schema: "inbox-progress/v1", Instance: strings.Repeat("a", 32), Seq: 2, Count: 1, Unknown: 1, Oldest: &age,
		Deliveries: map[string]string{liveID: "unknown"}}
	raw2, _ := json.Marshal(sample2)
	h.handleInboxLagControl(ctx, target, model.Envelope{Body: string(raw2), Meta: map[string]any{"type": "inbox_progress_v1"}})
	if got := h.inboxLagForClient(ctx, target); got["dispatch_unknown_count"] != int64(1) {
		t.Fatalf("subtraction must not over-count: %+v", got)
	}
}

// G8（Hub 侧）：回放出口把归档件旧 unknown delivery_update 改写为终态 archived，
// 清除重试授权元数据；未归档与非投递事件逐字不动。
func TestReplayRewritesArchivedDeliveryUpdatesOnly(t *testing.T) {
	h, db, ctx := newTestHub(t)
	keyID, session := AgentKeyID("zzc"), "seat"
	archivedID := "dw-dlv_" + strings.Repeat("a", 32)
	liveID := "dw-dlv_" + strings.Repeat("b", 32)
	now := time.Now().UTC()
	cutoff := now.Add(-time.Minute)
	for _, item := range []struct {
		id      string
		created time.Time
	}{{archivedID, now.Add(-2 * time.Hour)}, {liveID, now}} {
		raw, _ := json.Marshal(model.Envelope{From: sessionAddress(session, keyID), Body: "body"})
		if err := db.EnqueueSessionDelivery(ctx, model.SessionDelivery{ID: item.id, KeyID: keyID, SessionName: session, Envelope: string(raw), SourceMessageID: "msg-" + item.id, SourceType: "agent_route", State: "admission_unknown", CreatedAt: item.created}); err != nil {
			t.Fatal(err)
		}
	}
	h.publishDeliveryUpdateWithMetadata(keyID, session, "msg-1", archivedID, "admission_unknown", "helper_received", "", "model_admission_unknown", map[string]any{"delivery": map[string]any{"role": "primary"}})
	h.publishDeliveryUpdate(keyID, session, "msg-2", liveID, "admission_unknown", "helper_received", "", "model_admission_unknown")
	h.publishSessionEvent(keyID, session, `{"kind":"assistant_text","text":"untouched"}`)
	// liveID 创建于 cutoff 之后 ⇒ 只有 archivedID 入范围，证改写选择性。
	if affected, err := db.ApplySessionDeliveryArchiveBatch(ctx, keyID, session, cutoff, "arch-replay", "ops-1", now, 500); err != nil || affected != 1 {
		t.Fatalf("affected=%d err=%v", affected, err)
	}
	snap, ok := h.subscribeExistingSessionEventsSeqSnapshot(keyID, session, "arch-test")
	if !ok {
		t.Fatal("snapshot unavailable")
	}
	defer snap.Unsub()
	rewritten := h.rewriteArchivedDeliveryReplay(ctx, keyID, session, snap.Replay)
	if len(rewritten) != len(snap.Replay) {
		t.Fatalf("length changed %d→%d", len(snap.Replay), len(rewritten))
	}
	var archivedEvent, liveEvent map[string]any
	for index, ev := range rewritten {
		var event map[string]any
		if json.Unmarshal([]byte(ev.Data), &event) != nil {
			t.Fatal(ev.Data)
		}
		switch event["observed_delivery_id"] {
		case archivedID:
			archivedEvent = event
		case liveID:
			liveEvent = event
			if ev.Data != snap.Replay[index].Data {
				t.Fatal("live delivery replay mutated")
			}
		default:
			if ev.Data != snap.Replay[index].Data {
				t.Fatal("non-delivery replay mutated")
			}
		}
	}
	if archivedEvent == nil || liveEvent == nil {
		t.Fatal("missing events")
	}
	if archivedEvent["delivery_status"] != "archived" || archivedEvent["delivery_stage"] != "archived" || archivedEvent["reason"] != "archived_pre_upgrade" || archivedEvent["cancellable"] != false {
		t.Fatalf("archived projection=%+v", archivedEvent)
	}
	if _, granted := archivedEvent["delivery"]; granted {
		t.Fatal("archived projection must not carry retry-granting delivery metadata")
	}
	if liveEvent["reason"] != "model_admission_unknown" {
		t.Fatalf("live projection=%+v", liveEvent)
	}
}

// 接线钉值：两个回放出口（内网 SSE＋console mux）都必须经过归档改写。
func TestReplayExitsWireArchivedRewrite(t *testing.T) {
	fset := token.NewFileSet()
	required := map[string]bool{"HandleInternalViewEvents": false, "serveMuxSources": false}
	for _, file := range []string{"terminal.go", "console_mux_transport.go"} {
		parsed, err := parser.ParseFile(fset, file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range parsed.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			if _, want := required[fn.Name.Name]; !want {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				if selector, ok := call.Fun.(*ast.SelectorExpr); ok && selector.Sel.Name == "rewriteArchivedDeliveryReplay" {
					required[fn.Name.Name] = true
				}
				return true
			})
		}
	}
	for name, wired := range required {
		if !wired {
			t.Fatalf("replay exit %s does not call rewriteArchivedDeliveryReplay", name)
		}
	}
}
