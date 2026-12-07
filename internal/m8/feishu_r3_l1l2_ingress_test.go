package m8

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/zhangzongchu2019/dingwei/internal/bus"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
	"github.com/zhangzongchu2019/dingwei/internal/store"
	_ "modernc.org/sqlite"
)

// R3 named tests (S-FEISHU-IMAGE-SLICE2 frozen design f36ccd2b §19, option b).
// Permanent implementation-delivery tests (promoted from design-stage probes
// P1/P3/P4/P5). Pin the two pre-existing durable dedup layers that close the
// text-first/post-second residual window:
//   L1 ingress : message PK INSERT OR IGNORE (EnqueueMessage/BatchEnqueueMessages)
//   L2 dispatch: control_task PK gate (EnqueueControlTask inserted=false -> cached result)
// L2 sits upstream of EVERY dispatchL1 sub-path (WS prefix forward, member
// mention, selector, default/sticky), so the reviewer's named uncovered paths
// are all behind the same atomic gate.
//
// R3.1 (togpt60 design-r3 review 9ac42488 item 3): every enqueue/claim/ack in
// P1/P3/P4/P5 now goes through the REAL durable queue API, not raw store calls:
//   - P1/P4/P5 use bus.NewDBQueue (synchronous, same as probe B).
//   - P3 uses bus.NewDBQueue for concurrent single enqueues + claim loop AND the
//     production bus.NewBestEffortDBQueue (AsyncDBQueue -> BatchEnqueueMessages)
//     for the mixed batch, so both real write paths are exercised.
//   - P4 drives a REAL lease expiry: it backdates message.processed_at past the
//     5-minute messageProcessingLease, then re-claims through q.Dequeue (the
//     ClaimNextMessage expired-lease UPDATE re-queues and re-claims the SAME
//     row). It is no longer a manual Hub.Dispatch re-call.

func r3ExtractText(content string) string {
	var obj map[string]any
	if err := json.Unmarshal([]byte(content), &obj); err == nil {
		for _, key := range []string{"text", "content"} {
			if v, ok := obj[key].(string); ok {
				return strings.TrimSpace(v)
			}
		}
	}
	return strings.TrimSpace(content)
}

func r3PostJSON(text, key string) string {
	return `{"content":[[{"tag":"text","text":"` + text + `"},{"tag":"img","image_key":"` + key + `"}]]}`
}

func r3TextMsg(id, text string) model.Message {
	return model.Message{
		ID: id, FeishuMsgID: id, BotChannelID: "dev",
		ChatEntityID: "dev:personal:ou_alice", ChatType: model.ChatPersonal,
		SenderOpenID: "ou_alice", Direction: model.DirectionIn,
		IngressProvenance: model.IngressFeishuWSAuthenticated,
		Content:           `{"text":"` + text + `"}`,
	}
}

func r3PostMsg(id, text, key string) model.Message {
	m := r3TextMsg(id, text)
	m.Content = r3PostJSON(text, key)
	return m
}

func r3WSSpy(t *testing.T, hub *Hub, ctx context.Context, plain string) *atomic.Int64 {
	t.Helper()
	var n atomic.Int64
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ws/service/{serviceID}", hub.HandleWS)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http")+"/ws/service/svc1?api_key="+plain, nil)
	if err != nil {
		t.Fatalf("ws dial: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close(websocket.StatusNormalClosure, "done") })
	waitServiceOnline(t, hub, "svc1", true)
	go func() {
		for {
			_, data, err := conn.Read(ctx)
			if err != nil {
				return
			}
			var req ForwardRequest
			_ = json.Unmarshal(data, &req)
			n.Add(1)
			resp, _ := json.Marshal(ForwardResponse{Reply: "re:" + req.Text})
			_ = conn.Write(ctx, websocket.MessageText, resp)
		}
	}()
	return &n
}

// r3Setup mirrors newTestHub (hub_test.go) verbatim — OpenSQLite/Migrate/New with
// ConsoleAuthDisabled, hub.Close cleanup, newSessionNotice=false, testHubContextKey
// — but captures the DB file path so r3ExpireLease can backdate the processing
// lease on the SAME database. (Go 1.22 testing.TempDir() returns a NEW numbered
// subdir per call, so the path cannot be recovered by calling TempDir() again.)
func r3Setup(t *testing.T) (*Hub, *store.SQLite, context.Context, *atomic.Int64, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "m8.db")
	db, err := store.OpenSQLite(path)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()
	if err := db.Migrate(ctx); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	hub := New(db, ConsoleAuthDisabled())
	t.Cleanup(hub.Close)
	hub.newSessionNotice = false
	ctx = context.WithValue(ctx, testHubContextKey{}, hub)
	hub.RegisterBot("dev", "UnifiedRobot")
	plain := setupRoute(t, hub, ctx, "svc1", "dev:personal:ou_alice", "bot", true)
	n := r3WSSpy(t, hub, ctx, plain)
	return hub, db, ctx, n, path
}

func r3RowsFor(t *testing.T, db *store.SQLite, ctx context.Context, id string) []model.Message {
	t.Helper()
	rows, err := db.RecentMessages(ctx, model.MessageFilter{ChatEntityID: "dev:personal:ou_alice", Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	var out []model.Message
	for _, m := range rows {
		if m.ID == id {
			out = append(out, m)
		}
	}
	return out
}

// r3ExpireLease deterministically expires the inbound processing lease for id
// by backdating message.processed_at past messageProcessingLease (5m) on the
// SAME database file the store uses (path captured by r3Setup). The next real
// q.Dequeue -> ClaimNextMessage runs the production expired-lease UPDATE
// (status='queued' WHERE status='processing' AND processed_at < now-5m) and
// re-claims the SAME row. This drives the actual queue reclaim path; it is not
// a manual Dispatch re-call. The backdate goes through the repo package pool
// (repo.OpenSQLite + NewAccessCtx), not a raw handle, so the repo-package
// boundary ratchet is respected; the store connection is idle here (single
// writer) and the WAL write lock is acquired cleanly.
func r3ExpireLease(t *testing.T, path, id string) {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)", path)
	ctx := context.Background()
	pool, err := repo.OpenSQLite(ctx, dsn)
	if err != nil {
		t.Fatalf("repo open: %v", err)
	}
	defer pool.Close()
	access, err := repo.NewAccessCtx("test-team", "r3-lease")
	if err != nil {
		t.Fatalf("access ctx: %v", err)
	}
	old := time.Now().UTC().Add(-6 * time.Minute).Format(time.RFC3339)
	res, err := pool.Exec(ctx, access, `UPDATE message SET processed_at=? WHERE id=?`, old, id)
	if err != nil {
		t.Fatalf("backdate lease: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		t.Fatalf("backdate lease rows=%d want=1", n)
	}
}

// P1: text first -> post second, same message_id, WS prefix route, REAL queue.
// The post event must be dropped at ingress (L1): no second claim, no second
// forward, no media binding Accept, row content stays the first (text) shape.
func TestR3ProbeTextFirstPostSecondWSOneshot(t *testing.T) {
	hub, db, ctx, n, _ := r3Setup(t)
	q := bus.NewDBQueue(db, model.DirectionIn)
	first := r3TextMsg("om_r3a1", "bot hello")
	if err := q.Enqueue(ctx, first); err != nil {
		t.Fatal(err)
	}
	got, err := q.Dequeue(ctx)
	if err != nil || got == nil || got.ID != first.ID {
		t.Fatalf("FIRST_CLAIM got=%v err=%v", got, err)
	}
	res, err := hub.Dispatch(ctx, *got, r3ExtractText(got.Content))
	if err != nil || !res.Matched {
		t.Fatalf("FIRST_DISPATCH res=%+v err=%v", res, err)
	}
	if err := q.Ack(ctx, got.ID); err != nil {
		t.Fatal(err)
	}
	if v := n.Load(); v != 1 {
		t.Fatalf("TEXT_FIRST_FORWARD_COUNT got=%d want=1", v)
	}
	second := r3PostMsg("om_r3a1", "bot hello", "img_r3a1")
	if err := q.Enqueue(ctx, second); err != nil {
		t.Fatal(err)
	}
	again, err := q.Dequeue(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if again != nil {
		t.Fatalf("CROSS_SHAPE_SECOND_CLAIM id=%s content=%s", again.ID, again.Content)
	}
	rows := r3RowsFor(t, db, ctx, "om_r3a1")
	if len(rows) != 1 {
		t.Fatalf("CROSS_SHAPE_ROW_COUNT got=%d want=1", len(rows))
	}
	if rows[0].Content != first.Content {
		t.Fatalf("FIRST_WINS_CONTENT_CHANGED got=%s want=%s", rows[0].Content, first.Content)
	}
	if v := n.Load(); v != 1 {
		t.Fatalf("TEXT_FIRST_POST_SECOND_FORWARD_COUNT got=%d want=1", v)
	}
	task, err := db.GetControlTask(ctx, "om_r3a1")
	if err != nil || task == nil || task.Status != "done" {
		t.Fatalf("CONTROL_TASK_STATE task=%+v err=%v", task, err)
	}
	t.Logf("R3-PROBE P1 PASS rows=1 claims=1 forward=1 first_wins=text control_task=done (real bus.NewDBQueue)")
}

// P3: concurrent cross-shape enqueue of the same message_id through REAL queues
// (8 goroutines via bus.NewDBQueue single INSERT OR IGNORE + a mixed batch via
// the production AsyncDBQueue BatchEnqueueMessages). Exactly one durable row,
// exactly one claim/dispatch.
func TestR3ProbeConcurrentCrossShapeOneClaim(t *testing.T) {
	hub, db, ctx, n, _ := r3Setup(t)
	q := bus.NewDBQueue(db, model.DirectionIn)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			var m model.Message
			if i%2 == 0 {
				m = r3TextMsg("om_r3a2", "bot hello")
			} else {
				m = r3PostMsg("om_r3a2", "bot hello", "img_r3a2")
			}
			if err := q.Enqueue(ctx, m); err != nil {
				t.Error(err)
			}
		}(i)
	}
	wg.Wait()
	aqCtx, aqCancel := context.WithCancel(ctx)
	defer aqCancel()
	aq := bus.NewBestEffortDBQueue(aqCtx, db, model.DirectionIn, bus.AsyncDBQueueConfig{
		QueueSize: 16, BatchSize: 2, FlushInterval: time.Hour,
	})
	if err := aq.Enqueue(aqCtx, r3TextMsg("om_r3a2", "bot hello")); err != nil {
		t.Fatal(err)
	}
	if err := aq.Enqueue(aqCtx, r3PostMsg("om_r3a2", "bot hello", "img_r3a2")); err != nil {
		t.Fatal(err)
	}
	claims := 0
	deadline := time.Now().Add(3 * time.Second)
	var nilSince time.Time
	for {
		got, err := q.Dequeue(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if got != nil {
			claims++
			if _, err := hub.Dispatch(ctx, *got, r3ExtractText(got.Content)); err != nil {
				t.Fatal(err)
			}
			if err := q.Ack(ctx, got.ID); err != nil {
				t.Fatal(err)
			}
			nilSince = time.Time{}
			continue
		}
		if claims >= 1 {
			if nilSince.IsZero() {
				nilSince = time.Now()
			}
			if time.Since(nilSince) > 150*time.Millisecond {
				break
			}
		} else if time.Now().After(deadline) {
			t.Fatalf("CROSS_SHAPE_NO_CLAIM within deadline")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if claims != 1 {
		t.Fatalf("CROSS_SHAPE_CONCURRENT_CLAIMS got=%d want=1", claims)
	}
	if rows := r3RowsFor(t, db, ctx, "om_r3a2"); len(rows) != 1 {
		t.Fatalf("CROSS_SHAPE_CONCURRENT_ROWS got=%d want=1", len(rows))
	}
	if v := n.Load(); v > 1 {
		t.Fatalf("CROSS_SHAPE_CONCURRENT_FORWARD got=%d want<=1", v)
	}
	t.Logf("R3-PROBE P3 PASS rows=1 claims=1 forward=%d (<=1) (real DBQueue singles + production async batch)", n.Load())
}

// P4: REAL lease-expiry reclaim through the queue. After the first claim+dispatch
// the row is left un-acked; its processing lease is expired (processed_at
// backdated past 5m) and q.Dequeue re-claims the SAME row via the production
// expired-lease UPDATE. Re-dispatch of the re-claimed row (identical, mutated
// text, selector-shaped text) must NOT re-forward: the control_task gate returns
// the cached result before any L1 sub-path (WS/member/selector/default) runs.
func TestR3ProbeReclaimControlGateWS(t *testing.T) {
	hub, db, ctx, n, path := r3Setup(t)
	q := bus.NewDBQueue(db, model.DirectionIn)
	first := r3TextMsg("om_r3a3", "bot hello")
	if err := q.Enqueue(ctx, first); err != nil {
		t.Fatal(err)
	}
	got, err := q.Dequeue(ctx)
	if err != nil || got == nil {
		t.Fatalf("FIRST_CLAIM got=%v err=%v", got, err)
	}
	res, err := hub.Dispatch(ctx, *got, r3ExtractText(got.Content))
	if err != nil || !res.Matched {
		t.Fatalf("FIRST_DISPATCH res=%+v err=%v", res, err)
	}
	if v := n.Load(); v != 1 {
		t.Fatalf("TEXT_FIRST_FORWARD_COUNT got=%d want=1", v)
	}
	// Reclaim #1: real lease expiry -> queue re-claims the SAME un-acked row.
	r3ExpireLease(t, path, "om_r3a3")
	again, err := q.Dequeue(ctx)
	if err != nil || again == nil || again.ID != "om_r3a3" {
		t.Fatalf("LEASE_EXPIRY_RECLAIM got=%v err=%v (want same row om_r3a3)", again, err)
	}
	res2, err := hub.Dispatch(ctx, *again, r3ExtractText(again.Content))
	if err != nil {
		t.Fatal(err)
	}
	if res2.Reply != res.Reply {
		t.Fatalf("RECLAIM_NOT_CACHED first=%q reclaim=%q", res.Reply, res2.Reply)
	}
	if v := n.Load(); v != 1 {
		t.Fatalf("RECLAIM_FORWARD_REDISPATCH got=%d want=1", v)
	}
	// Reclaim #2: real lease expiry again; re-dispatch with mutated text that
	// would match a different L1 sub-path. Gate keys on message id, not text.
	r3ExpireLease(t, path, "om_r3a3")
	again2, err := q.Dequeue(ctx)
	if err != nil || again2 == nil || again2.ID != "om_r3a3" {
		t.Fatalf("LEASE_EXPIRY_RECLAIM_2 got=%v err=%v", again2, err)
	}
	if _, err := hub.Dispatch(ctx, *again2, "bot completely different"); err != nil {
		t.Fatal(err)
	}
	if v := n.Load(); v != 1 {
		t.Fatalf("RECLAIM_MUTATED_TEXT_REDISPATCH got=%d want=1", v)
	}
	// Reclaim #3: real lease expiry again; selector-shaped text (dispatchSelector).
	r3ExpireLease(t, path, "om_r3a3")
	again3, err := q.Dequeue(ctx)
	if err != nil || again3 == nil || again3.ID != "om_r3a3" {
		t.Fatalf("LEASE_EXPIRY_RECLAIM_3 got=%v err=%v", again3, err)
	}
	if _, err := hub.Dispatch(ctx, *again3, "＃someagent hi"); err != nil {
		t.Fatal(err)
	}
	if v := n.Load(); v != 1 {
		t.Fatalf("RECLAIM_SELECTOR_TEXT_REDISPATCH got=%d want=1", v)
	}
	task, err := db.GetControlTask(ctx, "om_r3a3")
	if err != nil || task == nil || task.Status != "done" {
		t.Fatalf("CONTROL_TASK_STATE task=%+v err=%v", task, err)
	}
	t.Logf("R3-PROBE P4 PASS forward=1 across 3 REAL lease-expiry reclaims (identical/mutated/selector); cached_reply=%q", res.Reply)
}

// P5 control: distinct message_ids both dispatch through the REAL queue (probe
// is not vacuously blocking).
func TestR3ProbeDistinctIDsBothDispatch(t *testing.T) {
	hub, db, ctx, n, _ := r3Setup(t)
	q := bus.NewDBQueue(db, model.DirectionIn)
	for _, id := range []string{"om_r3a4", "om_r3a5"} {
		if err := q.Enqueue(ctx, r3TextMsg(id, "bot hello")); err != nil {
			t.Fatal(err)
		}
	}
	claims := 0
	for {
		got, err := q.Dequeue(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if got == nil {
			break
		}
		claims++
		if _, err := hub.Dispatch(ctx, *got, r3ExtractText(got.Content)); err != nil {
			t.Fatal(err)
		}
		if err := q.Ack(ctx, got.ID); err != nil {
			t.Fatal(err)
		}
	}
	if claims != 2 {
		t.Fatalf("DISTINCT_ID_CLAIMS got=%d want=2", claims)
	}
	if v := n.Load(); v != 2 {
		t.Fatalf("DISTINCT_ID_FORWARD got=%d want=2", v)
	}
	t.Logf("R3-PROBE P5 PASS claims=2 forward=2 (distinct ids both dispatch, real bus.NewDBQueue)")
}
