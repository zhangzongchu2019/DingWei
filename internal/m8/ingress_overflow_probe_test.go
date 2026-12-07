//go:build ingress_overflow_probe

package m8

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/store"
)

// 第一段专用：真实回环 HTTP/WS、合成身份与临时 SQLite，不改产品。
// 显式标签避免把已知必红的未来保护判据塞进默认构建门。
func overflowProbeIsolation(t *testing.T) {
	t.Helper()
	for _, k := range []string{"HOME", "WP_DB_PATH", "WP_ADDR", "WP_INTERNAL_ADDR"} {
		if os.Getenv(k) == "" {
			t.Fatalf("isolation prerequisite missing: %s", k)
		}
	}
	for _, v := range os.Environ() {
		k := strings.SplitN(v, "=", 2)[0]
		if strings.HasPrefix(k, "SH_") || strings.HasPrefix(k, "DINGWEI_") {
			t.Fatalf("inherited live environment: %s", k)
		}
	}
}

func overflowProbeHistory(t *testing.T, h *Hub, ctx context.Context) *store.SessionHistory {
	t.Helper()
	history, err := store.OpenSessionHistory(filepath.Join(t.TempDir(), "probe-history.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = history.Close() })
	if err = history.SetEnabled(ctx, true, time.Now()); err != nil {
		t.Fatal(err)
	}
	h.SessionHistory, h.SessionHistoryEnabled = history, true
	return history
}

type overflowProbeResult struct {
	Sent              int            `json:"events_sent"`
	SentBytes         int            `json:"wire_bytes"`
	BurstMS           float64        `json:"burst_ms"`
	BusinessWritten   bool           `json:"business_written"`
	BusinessDelivered bool           `json:"business_delivered"`
	Overflow          bool           `json:"overflow"`
	ConnectionEnded   bool           `json:"connection_ended"`
	End               map[string]any `json:"session_end"`
	OverflowRow       map[string]any `json:"overflow_row"`
}

func overflowProbeBurst(t *testing.T) overflowProbeResult {
	t.Helper()
	overflowProbeIsolation(t)
	e := newAgentEnv(t)
	overflowProbeHistory(t, e.hub, e.ctx)
	logs := &sessionDiagRecorder{changes: make(chan struct{}, 1)}
	e.hub.sessionJournal = logs.write
	codes, err := e.svc.Store.ListAgentGroups(e.ctx, e.agID)
	if err != nil || len(codes) == 0 {
		t.Fatal("synthetic sender group missing")
	}
	cred := e.enrollInGroup("overflow-sink", "ProbeSink", codes[0])
	sink, st, _ := e.dial(cred, "version=0.2.3.47")
	if sink == nil {
		t.Fatalf("sink handshake %d", st)
	}
	defer sink.CloseNow()
	source, st, _ := e.dial(e.cred, "version=0.2.3.47")
	if source == nil {
		t.Fatalf("source handshake %d", st)
	}
	defer source.CloseNow()
	waitSessionOnline(t, e.hub, AgentKeyID("zzc"), "agentalpha167")
	waitSessionOnline(t, e.hub, AgentKeyID("zzc"), "probesink")
	gotBusiness := make(chan struct{}, 1)
	gotControl := make(chan struct{}, 1)
	go func() {
		for {
			_, raw, err := sink.Read(e.ctx)
			if err != nil {
				return
			}
			var env model.Envelope
			if json.Unmarshal(raw, &env) == nil && env.ID == "overflow-control" {
				select {
				case gotControl <- struct{}{}:
				default:
				}
			}
			if json.Unmarshal(raw, &env) == nil && env.ID == "overflow-business-probe" {
				select {
				case gotBusiness <- struct{}{}:
				default:
				}
			}
		}
	}()
	sourceEnded := make(chan struct{})
	go func() {
		defer close(sourceEnded)
		for {
			if _, _, err := source.Read(e.ctx); err != nil {
				return
			}
		}
	}()
	call, cancel := context.WithTimeout(e.ctx, 8*time.Second)
	defer cancel()
	control, _ := json.Marshal(model.Envelope{ID: "overflow-control", From: "agentalpha167#enrolled", To: sessionAddress("probesink", AgentKeyID("zzc")), Body: "synthetic-control"})
	if err := source.Write(call, websocket.MessageText, control); err != nil {
		t.Fatal(err)
	}
	select {
	case <-gotControl:
	case <-time.After(time.Second):
		t.Fatal("fixture: idle business route did not deliver")
	}
	r := overflowProbeResult{}
	start := time.Now()
	for i := 0; i < 4096; i++ {
		if i == 1000 {
			b, _ := json.Marshal(model.Envelope{ID: "overflow-business-probe", From: "agentalpha167#enrolled", To: sessionAddress("probesink", AgentKeyID("zzc")), Body: "synthetic-business", Meta: map[string]any{"kind": "content"}})
			if source.Write(call, websocket.MessageText, b) != nil {
				break
			}
			r.BusinessWritten = true
			r.SentBytes += len(b)
		}
		body, _ := json.Marshal(map[string]any{"kind": "assistant_text", "text": strings.Repeat("x", 256), "sequence": i})
		b, _ := json.Marshal(model.Envelope{ID: fmt.Sprintf("overflow-event-%04d", i), From: "agentalpha167#enrolled", Body: string(body), Meta: map[string]any{"type": "session_event"}})
		if source.Write(call, websocket.MessageText, b) != nil {
			break
		}
		r.Sent++
		r.SentBytes += len(b)
	}
	r.BurstMS = float64(time.Since(start).Microseconds()) / 1000
	select {
	case <-sourceEnded:
		r.ConnectionEnded = true
	case <-time.After(3 * time.Second):
	}
	select {
	case <-gotBusiness:
		r.BusinessDelivered = true
	default:
	}
	r.Overflow = logs.has("session_ingress_overflow")
	if r.Overflow {
		waitFor(t, time.Second, "source session_end", func() bool {
			logs.mu.Lock()
			defer logs.mu.Unlock()
			for _, row := range logs.rows {
				if row["session"] == "agentalpha167" && row["event"] == "session_end" {
					return true
				}
			}
			return false
		})
	}
	logs.mu.Lock()
	for _, row := range logs.rows {
		if row["session"] == "agentalpha167" {
			if row["event"] == "session_end" {
				r.End = row
			}
			if row["event"] == "session_ingress_overflow" {
				r.OverflowRow = row
			}
		}
	}
	logs.mu.Unlock()
	for _, row := range []map[string]any{r.End, r.OverflowRow} {
		b, _ := json.Marshal(row)
		if strings.Contains(string(b), e.cred) || strings.Contains(string(b), cred) || strings.Contains(string(b), "synthetic-business") {
			t.Fatal("diagnostic leaked credential or body")
		}
	}
	b, _ := json.Marshal(r)
	t.Log("OVERFLOW_RESULT " + string(b))
	return r
}

func TestIngressOverflowBaseline(t *testing.T) {
	r := overflowProbeBurst(t)
	if !r.BusinessWritten || !r.Overflow || !r.ConnectionEnded || r.BusinessDelivered {
		t.Fatalf("baseline not reproduced: %+v", r)
	}
	if r.OverflowRow["limit"] != "connection_items" || r.OverflowRow["queue_peak_items"] != float64(2048) {
		t.Fatal("wrong resource limit", r.OverflowRow)
	}
}

// 未来实现必须把本测试跑绿；第一段保留真实业务断言红，不反转成通过。
func TestIngressEventBurstPreservesBusiness(t *testing.T) {
	r := overflowProbeBurst(t)
	if !r.BusinessWritten {
		t.Fatal("fixture: business frame never written")
	}
	if !r.BusinessDelivered || r.Overflow || r.ConnectionEnded {
		t.Fatalf("HIO-S001: session_event burst disconnected business channel or prevented delivery (delivered=%v overflow=%v ended=%v)", r.BusinessDelivered, r.Overflow, r.ConnectionEnded)
	}
}

func overflowProbeStats(t *testing.T, name string, ds []time.Duration) {
	t.Helper()
	sort.Slice(ds, func(i, j int) bool { return ds[i] < ds[j] })
	var total time.Duration
	for _, d := range ds {
		total += d
	}
	t.Logf("PATH_MEASURE name=%s n=%d total_ms=%.3f mean_us=%.3f p50_us=%.3f p95_us=%.3f max_us=%.3f events_per_second=%.1f", name, len(ds), float64(total.Microseconds())/1000, float64(total.Nanoseconds())/float64(len(ds))/1000, float64(ds[len(ds)/2].Nanoseconds())/1000, float64(ds[(len(ds)-1)*95/100].Nanoseconds())/1000, float64(ds[len(ds)-1].Nanoseconds())/1000, float64(len(ds))/total.Seconds())
}

func TestIngressPathMeasurements(t *testing.T) {
	overflowProbeIsolation(t)
	h, _, ctx := newTestHub(t)
	history := overflowProbeHistory(t, h, ctx)
	c := &sessionClient{keyID: "probe", ownerKey: "probe-owner", metricsAgentID: "probe-agent", sessionName: "probe"}
	body := `{"kind":"assistant_text","text":"` + strings.Repeat("x", 256) + `"}`
	for _, enabled := range []bool{false, true} {
		h.SessionHistoryEnabled = enabled
		ds := make([]time.Duration, 0, 256)
		for i := 0; i < 256; i++ {
			env := model.Envelope{ID: fmt.Sprintf("full-%v-%04d", enabled, i), Body: body, Meta: map[string]any{"type": "session_event"}}
			a := time.Now()
			if !h.handleSessionEventEnvelopeContext(ctx, c, env) {
				t.Fatal("event not handled")
			}
			ds = append(ds, time.Since(a))
		}
		overflowProbeStats(t, fmt.Sprintf("full_handler_history_%v", enabled), ds)
	}
	h.SessionHistoryEnabled = true
	for _, stage := range []string{"sanitize", "history_append", "publish_no_subscribers", "publish_full_subscriber"} {
		var unsub func()
		if stage == "publish_full_subscriber" {
			_, ch, u := h.subscribeSessionEvents(c.keyID, c.sessionName, "probe-slow")
			unsub = u
			for i := 0; i < cap(ch); i++ {
				ch <- body
			}
		}
		ds := make([]time.Duration, 0, 256)
		for i := 0; i < 256; i++ {
			a := time.Now()
			switch stage {
			case "sanitize":
				stripClientProvenance(body)
			case "history_append":
				if _, err := history.Append(ctx, c.ownerKey, c.metricsAgentID, c.sessionName, fmt.Sprintf("stage-%04d", i), "session_event", []byte(body), time.Now()); err != nil {
					t.Fatal(err)
				}
			default:
				h.publishSessionEvent(c.keyID, c.sessionName, body)
			}
			ds = append(ds, time.Since(a))
		}
		if unsub != nil {
			unsub()
		}
		overflowProbeStats(t, stage, ds)
	}
	// 仅本地故障注入：SQLite 读事务升级可能立即 BUSY，而不是等满 busy_timeout。
	// 外部故障客户端持锁；Hub包不新增数据库句柄，遵守仓储边界。
	lock := exec.Command("python3", "-u", "-c", `import sqlite3,sys
c=sqlite3.connect(sys.argv[1]); c.execute('BEGIN IMMEDIATE')
print('LOCKED',flush=True); sys.stdin.readline(); c.rollback(); c.close()
`, history.Path())
	lock.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + os.Getenv("HOME")}
	out, err := lock.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	in, err := lock.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = lock.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = in.Close(); _ = lock.Process.Kill() }()
	scan := bufio.NewScanner(out)
	if !scan.Scan() || scan.Text() != "LOCKED" {
		t.Fatal("external lock fixture not ready")
	}
	done := make(chan error, 1)
	start := time.Now()
	go func() {
		_, err := history.Append(ctx, c.ownerKey, c.metricsAgentID, c.sessionName, "db-lock-probe", "session_event", []byte(body), time.Now())
		done <- err
	}()
	var appendErr error
	select {
	case appendErr = <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("locked Append exceeded bounded wait")
	}
	if appendErr == nil {
		t.Fatal("Append committed through external write lock")
	}
	appendDuration := time.Since(start)
	if _, err = in.Write([]byte("release\n")); err != nil {
		t.Fatal(err)
	}
	if err = lock.Wait(); err != nil {
		t.Fatal("external lock fixture did not exit cleanly")
	}
	if _, err := history.Append(ctx, c.ownerKey, c.metricsAgentID, c.sessionName, "db-unlocked-probe", "session_event", []byte(body), time.Now()); err != nil {
		t.Fatal("Append did not recover after unlock", err)
	}
	t.Logf("PATH_FAULT name=sqlite_write_lock outcome=append_error append_ms=%.3f recovery=success", float64(appendDuration.Microseconds())/1000)
	// 发布段只测自己受控持有的 h.mu，不据此声称生产锁持有者已确定。
	h.mu.Lock()
	pub := make(chan struct{})
	start = time.Now()
	go func() { h.publishSessionEvent(c.keyID, c.sessionName, body); close(pub) }()
	time.Sleep(120 * time.Millisecond)
	select {
	case <-pub:
		h.mu.Unlock()
		t.Fatal("publish bypassed controlled h.mu")
	default:
	}
	h.mu.Unlock()
	select {
	case <-pub:
	case <-time.After(time.Second):
		t.Fatal("publish did not resume")
	}
	t.Logf("PATH_FAULT name=publish_hub_mutex held_ms=120 publish_ms=%.3f", float64(time.Since(start).Microseconds())/1000)
}
