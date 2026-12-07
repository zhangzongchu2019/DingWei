package m8

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/store"
)

func laneHistory(t *testing.T, e *agentEnv) *store.SessionHistory {
	t.Helper()
	h, err := store.OpenSessionHistory(filepath.Join(t.TempDir(), "lanes.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Close() })
	if err = h.SetEnabled(e.ctx, true, time.Now()); err != nil {
		t.Fatal(err)
	}
	e.hub.SessionHistory = h
	e.hub.SessionHistoryEnabled = true
	return h
}
func laneEvent(i int) model.Envelope {
	b, _ := json.Marshal(map[string]any{"kind": "assistant_text", "text": strings.Repeat("x", 256), "sequence": i})
	return model.Envelope{ID: fmt.Sprintf("hio-event-%05d", i), From: "agentalpha167#enrolled", Body: string(b), Meta: map[string]any{"type": "session_event"}}
}
func laneWaitEmpty(t *testing.T, c *sessionClient) {
	t.Helper()
	waitFor(t, 8*time.Second, "canonical and business ownership drained", func() bool { c.ingress.mu.Lock(); defer c.ingress.mu.Unlock(); return c.ingress.items == 0 })
}
func laneHistoryCount(t *testing.T, h *store.SessionHistory, c *sessionClient, want int64) {
	t.Helper()
	p, err := h.Page(context.Background(), c.ownerKey, c.metricsAgentID, c.sessionName, "", nil)
	if err != nil || p.HighWater != want {
		t.Fatalf("canonical persisted highwater=%d want=%d err=%v", p.HighWater, want, err)
	}
	if len(p.Gaps) != 0 {
		t.Fatal("canonical history has gap", p.Gaps)
	}
	// Check every retained ID/sequence, across all pages, in strict FIFO order.
	expected := want
	var before *int64
	for {
		p, err = h.Page(context.Background(), c.ownerKey, c.metricsAgentID, c.sessionName, "", before)
		if err != nil {
			t.Fatal(err)
		}
		for i := len(p.Events) - 1; i >= 0; i-- {
			var ev struct {
				Sequence int `json:"sequence"`
			}
			if json.Unmarshal(p.Events[i].Event, &ev) != nil || int64(ev.Sequence) != expected-1 || p.Events[i].EventID != fmt.Sprintf("hio-event-%05d", expected-1) {
				t.Fatalf("event FIFO/identity mismatch at %d", expected)
			}
			expected--
		}
		if !p.HasOlder {
			break
		}
		before = p.BeforeSeq
	}
	if expected != 0 {
		t.Fatal("canonical missing rows", expected)
	}
}

// 2026-11-28T07:19:24Z leader clarification: fixed 8000/s acceptance;
// unpaced overload and reconnect replay are separate measurements.
func TestHIO4096EventsBusinessAndACKStayConnected(t *testing.T) { laneBurst(t, 8000) }

func laneBurst(t *testing.T, offered int) {
	t.Helper()
	var history *store.SessionHistory
	f := newACKV2FixtureWithKindHook(t, true, "", false, func(e *agentEnv) { history = laneHistory(t, e) })
	codes, _ := f.svc.Store.ListAgentGroups(f.ctx, f.agID)
	cred := f.enrollInGroup("hio-target", "LaneSink", codes[0])
	sink, _, _ := f.dial(cred, "")
	if sink == nil {
		t.Fatal("sink absent")
	}
	defer sink.CloseNow()
	delivered := make(chan string, 8)
	go func() {
		for {
			_, raw, err := sink.Read(f.ctx)
			if err != nil {
				return
			}
			var env model.Envelope
			if json.Unmarshal(raw, &env) == nil && strings.HasPrefix(env.ID, "hio-business-") {
				delivered <- env.ID
			}
		}
	}()
	confirms := make(chan model.Envelope, 8)
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		for {
			_, raw, err := f.conn.Read(f.ctx)
			if err != nil {
				return
			}
			var env model.Envelope
			if json.Unmarshal(raw, &env) == nil && metaString(env.Meta, "type") == "delivery_ack_confirm" {
				confirms <- env
			}
		}
	}()
	send := func(env model.Envelope) {
		raw, err := json.Marshal(env)
		if err != nil {
			t.Fatal(err)
		}
		if err = f.conn.Write(f.ctx, websocket.MessageText, raw); err != nil {
			t.Fatalf("HIO-S001: connection ended during burst before all business/ACK could be delivered: %v", err)
		}
	}
	start := time.Now()
	want := 0
	for i := 0; i < 4096; i++ {
		if offered > 0 {
			if delay := time.Until(start.Add(time.Duration(i) * time.Second / time.Duration(offered))); delay > 0 {
				time.Sleep(delay)
			}
		}
		send(laneEvent(i))
		if i == 1000 || i == 2000 || i == 3000 {
			send(model.Envelope{ID: fmt.Sprintf("hio-business-%d", want), From: "agentalpha167#enrolled", To: sessionAddress("lanesink", AgentKeyID("zzc")), Body: "synthetic business"})
			want++
		}
		if i == 1500 {
			send(f.ack("queued", "", "", f.stamp))
		}
	}
	sendElapsed := time.Since(start)
	for i := 0; i < want; i++ {
		select {
		case id := <-delivered:
			if id != fmt.Sprintf("hio-business-%d", i) {
				t.Fatal("business lane lost FIFO", id)
			}
		case <-ended:
			t.Fatal("HIO-S001 business connection ended during burst")
		case <-time.After(8 * time.Second):
			t.Fatal("HIO-S001 business not delivered")
		}
	}
	select {
	case ack := <-confirms:
		if metaInt(ack.Meta, "ack_generation") != 1 || metaString(ack.Meta, "state") != "queued" {
			t.Fatal("wrong ACK generation/state")
		}
	case <-ended:
		t.Fatal("HIO-S001 ACK connection ended")
	case <-time.After(8 * time.Second):
		t.Fatal("ACK not committed/confirmed")
	}
	laneWaitEmpty(t, f.client)
	laneHistoryCount(t, history, f.client, 4096)
	select {
	case <-ended:
		t.Fatal("HIO-S001 connection closed after burst")
	default:
	}
	if row := f.record(); row.State != "delivered" {
		t.Fatal("ACK confirmation ahead of real ledger", row.State)
	}
	t.Logf("HIO-S001 events=4096 business=%d ACK_generation=1 canonical_unique_ordered=4096 queue_limit=%d offered_rate=%d measured_write_rate=%.1f send_elapsed=%s elapsed=%s", want, sessionIngressItems, offered, 4096/sendElapsed.Seconds(), sendElapsed, time.Since(start))
}

type laneACKRepo struct {
	store.Repository
	history               *store.SessionHistory
	owner, agent, session string
	entered, release      chan struct{}
	once                  sync.Once
	violation             chan string
}

func (r *laneACKRepo) ApplySessionDeliveryACK(ctx context.Context, a model.SessionDeliveryACK, now time.Time) (*model.SessionDelivery, bool, error) {
	if a.DeliveryID == "ack-wire" {
		p, err := r.history.Page(ctx, r.owner, r.agent, r.session, "", nil)
		if err != nil || p.HighWater != 64 {
			select {
			case r.violation <- "ACK overtook canonical commit prefix":
			default:
			}
		}
		r.once.Do(func() { close(r.entered) })
		select {
		case <-r.release:
		case <-ctx.Done():
			return nil, false, ctx.Err()
		}
	}
	return r.Repository.ApplySessionDeliveryACK(ctx, a, now)
}
func TestHIOACKWaitsForCanonicalAndLedgerCommit(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	defer once.Do(func() { close(release) })
	var repo *laneACKRepo
	f := newACKV2FixtureWithKindHook(t, true, "", false, func(e *agentEnv) {
		history := laneHistory(t, e)
		repo = &laneACKRepo{Repository: e.hub.Repo, history: history, owner: AgentKeyID("zzc"), agent: e.agID, session: "agentalpha167", entered: make(chan struct{}), release: make(chan struct{}), violation: make(chan string, 1)}
		e.hub.Repo = repo
		e.hub.sessionEventBeforeStore = func(ctx context.Context) {
			select {
			case <-entered:
			default:
				close(entered)
			}
			select {
			case <-release:
			case <-ctx.Done():
			}
		}
	})
	var commitOnce sync.Once
	defer commitOnce.Do(func() { close(repo.release) })
	for i := 0; i < 64; i++ {
		f.sendEnv(f.conn, laneEvent(i))
	}
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("store gate absent")
	}
	f.sendEnv(f.conn, f.ack("queued", "", "", f.stamp))
	select {
	case <-repo.entered:
		t.Fatal("HIO ACK crossed uncommitted event barrier")
	case <-time.After(60 * time.Millisecond):
	}
	once.Do(func() { close(release) })
	select {
	case <-repo.entered:
	case <-time.After(2 * time.Second):
		t.Fatal("ACK never reached ledger after history commit")
	}
	select {
	case v := <-repo.violation:
		t.Fatal(v)
	default:
	}
	if row := f.record(); row.State != "sent" {
		t.Fatal("uncommitted ACK appeared durable")
	}
	// A real connection read must not see a confirm while the real ledger is held.
	got := make(chan model.Envelope, 1)
	go func() {
		if env := f.readEnvUntil(f.conn, 3*time.Second, func(e model.Envelope) bool { return metaString(e.Meta, "type") == "delivery_ack_confirm" }); env != nil {
			got <- *env
		}
	}()
	select {
	case <-got:
		t.Fatal("ACK confirmed before ledger commit")
	case <-time.After(60 * time.Millisecond):
	}
	commitOnce.Do(func() { close(repo.release) })
	select {
	case ack := <-got:
		if metaInt(ack.Meta, "ack_generation") != 1 {
			t.Fatal("ACK generation lost")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("committed ACK not confirmed")
	}
	if row := f.record(); row.State != "delivered" {
		t.Fatal("real ledger not committed")
	}
}

func TestHIODiagnosticsPrivacySourceAndAccounting(t *testing.T) {
	h, _, _ := newTestHub(t)
	d := newSessionDiagnostics(h, "trusted-seat")
	c := &sessionClient{ownerKey: "trusted-owner", sessionName: "trusted-seat", diag: d}
	d.client = c
	raw := []byte(`{"from":"FORGED-SOURCE","id":"PRIVATE-MESSAGE-ID","body":"PRIVATE-BODY","headers":"PRIVATE-HEADER","url":"https://dw123.ai"}`)
	q := &sessionIngress{h: h, c: c, items: 3, bytes: len(raw), hasActive: true, activeFrame: sessionFrame{data: raw}, eventActive: 1}
	c.ingress = q
	q.counts[frameSessionEvent] = sessionFrameCounts{Accepted: 5, Handled: 2, Abandoned: 1, Bytes: 1234}
	q.counts[frameOutbound] = sessionFrameCounts{Accepted: 1, Handled: 0, Bytes: uint64(len(raw))}
	q.reading = false
	// accepted 6 - handled 2 - abandoned 1 = 3 owned; active2 + queued1.
	row := d.snapshot("session_end")
	b, _ := json.Marshal(row)
	for _, bad := range []string{"FORGED-SOURCE", "PRIVATE-BODY", "PRIVATE-HEADER", "PRIVATE-MESSAGE-ID", "dw123.ai"} {
		if strings.Contains(string(b), bad) {
			t.Fatalf("HIO diagnostic leaked body/identity data: %s", bad)
		}
	}
	if !strings.Contains(string(b), "trusted-seat") || len(b) > 4096 {
		t.Fatal("authenticated source or log bound lost")
	}
	state := row["ingress_counts"].(map[string]any)
	if state["items"] != 3 || state["active"] != 2 || state["queued"] != 1 {
		t.Fatal("ingress accounting not conserved", state)
	}
	for i := 0; i < 1000; i++ {
		d.worker(fmt.Sprintf("ATTACKER-TYPE-%d", i))
	}
	if d.lastWorkerType != "other" {
		t.Fatal("type cardinality unbounded")
	}
	n := uint64(math.MaxUint64 - 1)
	saturatingAdd(&n, 4)
	if n != math.MaxUint64 {
		t.Fatal("counter wrapped")
	}
}

func TestHIOEventBatchFailureKeepsBusinessAndGap(t *testing.T) {
	var history *store.SessionHistory
	f := newACKV2FixtureWithKindHook(t, true, "", false, func(e *agentEnv) { history = laneHistory(t, e) })
	history.Close() // real storage failure; instance remains enabled to exercise gap.
	_, events, unsub := f.hub.subscribeSessionEvents(f.client.keyID, f.client.sessionName, "hio-gap")
	defer unsub()
	f.sendEnv(f.conn, laneEvent(0))
	waitFor(t, 2*time.Second, "failed batch visible history gap", func() bool {
		select {
		case raw := <-events:
			var ev map[string]any
			_ = json.Unmarshal([]byte(raw), &ev)
			_, gap := ev["_history_gap"]
			_, cursor := ev["_history"]
			if gap && cursor {
				t.Fatal("failed persistence forged history cursor")
			}
			return gap
		default:
			return false
		}
	})
	f.sendAndConfirm("queued", "", "", f.stamp)
	if row := f.record(); row.State != "delivered" {
		t.Fatal("failed history disabled reliable business ledger")
	}
}

func TestHIOCompletionBroadcastWakesAllCausalWaiters(t *testing.T) {
	q := &sessionIngress{eventNotify: make(chan struct{}, 1)}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	ready := make(chan struct{}, 16)
	done := make(chan error, 16)
	for i := 0; i < 16; i++ {
		go func() { ready <- struct{}{}; done <- q.waitUntil(ctx, 1) }()
	}
	for i := 0; i < 16; i++ {
		<-ready
	}
	time.Sleep(10 * time.Millisecond)
	q.eventFinished(1)
	for i := 0; i < 16; i++ {
		select {
		case err := <-done:
			if err != nil {
				t.Fatal("causal waiter remained blocked after committed prefix", err)
			}
		case <-time.After(500 * time.Millisecond):
			t.Fatal("ACK and event waiters did not all observe completion")
		}
	}
}

// The history gate is on the same pre-append boundary in both scalar and
// grouped handlers, so removing lane separation exercises the same slow sink.
func TestHIOBusinessContinuesWhileCanonicalCommitBlocked(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	var releaseOnce, enterOnce sync.Once
	defer releaseOnce.Do(func() { close(release) })
	f := newACKV2FixtureWithKindHook(t, true, "", false, func(e *agentEnv) {
		laneHistory(t, e)
		e.hub.sessionEventBeforeStore = func(ctx context.Context) {
			enterOnce.Do(func() { close(entered) })
			select {
			case <-release:
			case <-ctx.Done():
			}
		}
	})
	groups, _ := f.svc.Store.ListAgentGroups(f.ctx, f.agID)
	sinkCred := f.enrollInGroup("hio-stall-target", "StallSink", groups[0])
	sink, _, _ := f.dial(sinkCred, "")
	if sink == nil {
		t.Fatal("sink absent")
	}
	defer sink.CloseNow()
	delivered := make(chan struct{}, 1)
	go func() {
		for {
			_, raw, err := sink.Read(f.ctx)
			if err != nil {
				return
			}
			var env model.Envelope
			if json.Unmarshal(raw, &env) == nil && env.ID == "business-during-history-stall" {
				delivered <- struct{}{}
				return
			}
		}
	}()
	raw, _ := json.Marshal(laneEvent(0))
	if err := f.conn.Write(f.ctx, websocket.MessageText, raw); err != nil {
		t.Fatal(err)
	}
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("history gate not entered")
	}
	raw, _ = json.Marshal(model.Envelope{ID: "business-during-history-stall", From: "agentalpha167#enrolled", To: sessionAddress("stallsink", AgentKeyID("zzc")), Body: "synthetic business"})
	if err := f.conn.Write(f.ctx, websocket.MessageText, raw); err != nil {
		t.Fatal(err)
	}
	select {
	case <-delivered:
	case <-time.After(300 * time.Millisecond):
		t.Fatal("HIO separated business lane stalled behind canonical history commit")
	}
	releaseOnce.Do(func() { close(release) })
	laneWaitEmpty(t, f.client)
}
