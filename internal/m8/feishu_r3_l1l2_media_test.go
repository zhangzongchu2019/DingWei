package m8

import (
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/bus"
	"github.com/zhangzongchu2019/dingwei/internal/model"
)

// R3 named tests B (media-wired rig, real PG identity store), frozen design
// f36ccd2b §19. Permanent implementation-delivery tests (promoted from probes
// P2/P6). Uses the existing imgFixture rig. Helpers r3ExtractText / r3WSSpy
// live in feishu_r3_l1l2_ingress_test.go (same package).

// P2: post first -> text second, same message_id. The post is accepted and
// dispatched exactly once (binding=1, download=1, delivery=1); the later text
// event is dropped at ingress (no second claim, counts unchanged).
func TestR3ProbePostFirstTextSecondDeliveryOnce(t *testing.T) {
	r := imgFixture(t)
	r.enablePost(true)
	ctx := r.e.ctx
	db := r.repo.SQLite
	// Use the real durable inbound queue: it persists via the same
	// INSERT OR IGNORE message SQL AND re-attaches the in-memory FeishuAccount
	// proof on Dequeue (rememberAccount/takeAccount), exactly as production.
	q := bus.NewDBQueue(db, model.DirectionIn)
	post := r.postMsg("om_r3b1", postContent("look", "img_r3b1"))
	if err := q.Enqueue(ctx, post); err != nil {
		t.Fatal(err)
	}
	got, err := q.Dequeue(ctx)
	if err != nil || got == nil || got.ID != post.ID {
		t.Fatalf("FIRST_CLAIM got=%v err=%v", got, err)
	}
	res, err := r.e.hub.Dispatch(ctx, *got, r3ExtractText(got.Content))
	if err != nil || !res.Matched || res.Reply != feishuImageAcceptAck {
		t.Fatalf("POST_ACCEPT res=%+v err=%v", res, err)
	}
	r.waitState("om_r3b1", "", "dispatched")
	if n := len(r.deliveriesFor("om_r3b1")); n != 1 {
		t.Fatalf("POST_FIRST_DELIVERY got=%d want=1", n)
	}
	if n := r.bindingCount("om_r3b1"); n != 1 {
		t.Fatalf("POST_FIRST_BINDING got=%d want=1", n)
	}
	paths1 := len(r.downloadPaths())
	if paths1 != 1 {
		t.Fatalf("POST_FIRST_DOWNLOAD got=%d want=1", paths1)
	}
	if err := q.Ack(ctx, got.ID); err != nil {
		t.Fatal(err)
	}
	text := r.postMsg("om_r3b1", "look")
	text.Content = `{"text":"look"}`
	if err := q.Enqueue(ctx, text); err != nil {
		t.Fatal(err)
	}
	again, err := q.Dequeue(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if again != nil {
		t.Fatalf("CROSS_SHAPE_SECOND_CLAIM id=%s content=%s", again.ID, again.Content)
	}
	if n := len(r.deliveriesFor("om_r3b1")); n != 1 {
		t.Fatalf("POST_FIRST_TEXT_SECOND_DELIVERY got=%d want=1", n)
	}
	if n := r.bindingCount("om_r3b1"); n != 1 {
		t.Fatalf("POST_FIRST_TEXT_SECOND_BINDING got=%d want=1", n)
	}
	if n := len(r.downloadPaths()); n != paths1 {
		t.Fatalf("POST_FIRST_TEXT_SECOND_DOWNLOAD_CHANGED got=%d want=%d", n, paths1)
	}
	// R3-TEXT-04 witness (frozen design f36ccd2b §19.4): drive a second
	// periodic reconcile pass after the terminal state. Recovery must only
	// re-touch unfinished (pending/stored) media-binding rows; the dispatched
	// row must never re-enter the download/dispatch path. Removing the scan
	// state filter + the process switch guard reds the download-once conjunct
	// of POST_FIRST_TEXT_SECOND_DELIVERY_ONCE (delivery itself stays 1 because
	// the L2 control-task gate holds — design §19.1).
	hub := r.e.hub
	hub.reconcileFeishuImageBindings(ctx)
	waitFor(t, 10*time.Second, "r3 reconcile settle", func() bool {
		hub.feishuImageMu.Lock()
		defer hub.feishuImageMu.Unlock()
		return len(hub.feishuImageInflight) == 0
	})
	if n := len(r.deliveriesFor("om_r3b1")); n != 1 {
		t.Fatalf("POST_FIRST_TEXT_SECOND_DELIVERY got=%d want=1", n)
	}
	if n := r.bindingCount("om_r3b1"); n != 1 {
		t.Fatalf("POST_FIRST_TEXT_SECOND_BINDING got=%d want=1", n)
	}
	if n := len(r.downloadPaths()); n != paths1 {
		t.Fatalf("POST_FIRST_TEXT_SECOND_DOWNLOAD_CHANGED got=%d want=%d", n, paths1)
	}
	t.Logf("R3-PROBE P2 PASS delivery=1 binding=1 download=1 claims=1 (post-first/text-second)")
}

// P6: text first -> post second on the media-wired rig, WS prefix route.
// Directly refutes the R2 residual note's "post Accept 受理 + 至多一次无效下载":
// the post event never reaches Dispatch, so zero Accept, zero download, zero
// binding, zero delivery; the single business dispatch is the text WS forward.
func TestR3ProbeTextFirstPostSecondNoBindingNoDownload(t *testing.T) {
	r := imgFixture(t)
	r.enablePost(true)
	hub := r.e.hub
	ctx := r.e.ctx
	db := r.repo.SQLite
	q := bus.NewDBQueue(db, model.DirectionIn)
	plain := setupRoute(t, hub, ctx, "svc1", "devplatform:personal:ou_alice", "bot", true)
	n := r3WSSpy(t, hub, ctx, plain)
	text := model.Message{
		ID: "om_r3b2", FeishuMsgID: "om_r3b2", BotChannelID: "devplatform",
		ChatEntityID: "devplatform:personal:ou_alice", ChatType: model.ChatPersonal,
		SenderOpenID: "ou_alice", Direction: model.DirectionIn,
		IngressProvenance: model.IngressFeishuWSAuthenticated,
		Content:           `{"text":"bot hello"}`,
	}
	if err := q.Enqueue(ctx, text); err != nil {
		t.Fatal(err)
	}
	got, err := q.Dequeue(ctx)
	if err != nil || got == nil || got.ID != text.ID {
		t.Fatalf("FIRST_CLAIM got=%v err=%v", got, err)
	}
	if _, err := hub.Dispatch(ctx, *got, r3ExtractText(got.Content)); err != nil {
		t.Fatal(err)
	}
	if err := q.Ack(ctx, got.ID); err != nil {
		t.Fatal(err)
	}
	if v := n.Load(); v != 1 {
		t.Fatalf("TEXT_FIRST_FORWARD_COUNT got=%d want=1", v)
	}
	post := r.postMsg("om_r3b2", postContent("bot hello", "img_r3b2"))
	if err := q.Enqueue(ctx, post); err != nil {
		t.Fatal(err)
	}
	again, err := q.Dequeue(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if again != nil {
		t.Fatalf("CROSS_SHAPE_SECOND_CLAIM id=%s content=%s", again.ID, again.Content)
	}
	if v := n.Load(); v != 1 {
		t.Fatalf("TEXT_FIRST_POST_SECOND_FORWARD got=%d want=1", v)
	}
	if bc := r.bindingCount("om_r3b2"); bc != 0 {
		t.Fatalf("TEXT_FIRST_POST_SECOND_BINDING_NONZERO got=%d want=0", bc)
	}
	if dl := len(r.downloadPaths()); dl != 0 {
		t.Fatalf("TEXT_FIRST_POST_SECOND_DOWNLOAD_NONZERO got=%d want=0", dl)
	}
	if dv := len(r.deliveriesFor("om_r3b2")); dv != 0 {
		t.Fatalf("TEXT_FIRST_POST_SECOND_SESSION_DELIVERY got=%d want=0", dv)
	}
	t.Logf("R3-PROBE P6 PASS forward=1 binding=0 download=0 session_delivery=0 (post never accepted)")
}
