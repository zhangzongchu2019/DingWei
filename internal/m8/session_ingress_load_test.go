package m8

import (
	"context"
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/zhangzongchu2019/dingwei/internal/model"
)

func TestHIOContinuousOverloadDiagnostics(t *testing.T) {
	for _, offered := range []int{1000, 0} {
		name := "unpaced"
		if offered > 0 {
			name = "paced_1000_per_second"
		}
		t.Run(name, func(t *testing.T) {
			e := newAgentEnv(t)
			laneHistory(t, e)
			logs := &sessionDiagRecorder{changes: make(chan struct{}, 1)}
			e.hub.sessionJournal = logs.write
			conn, _, _ := e.dial(e.cred, "")
			if conn == nil {
				t.Fatal("connection absent")
			}
			defer conn.CloseNow()
			ended := reader(conn)
			waitSessionOnline(t, e.hub, AgentKeyID("zzc"), "agentalpha167")
			e.hub.mu.Lock()
			c := e.hub.sessionClients[AgentKeyID("zzc")]["agentalpha167"]
			e.hub.mu.Unlock()
			start := time.Now()
			sent := 0
			failed := false
			call, cancel := context.WithTimeout(e.ctx, 8*time.Second)
			defer cancel()
			limit := 200000
			if offered > 0 {
				limit = 1000
			}
			for i := 0; i < limit; i++ {
				if offered > 0 {
					target := start.Add(time.Duration(i) * time.Second / time.Duration(offered))
					if d := time.Until(target); d > 0 {
						time.Sleep(d)
					}
				}
				raw, _ := json.Marshal(laneEvent(i))
				if err := conn.Write(call, websocket.MessageText, raw); err != nil {
					failed = true
					break
				}
				sent++
				if offered == 0 && time.Since(start) > 5*time.Second {
					break
				}
			}
			elapsed := time.Since(start)
			if offered > 0 {
				if failed {
					t.Fatal("low sustained offered rate disconnected")
				}
				laneWaitEmpty(t, c)
				select {
				case <-ended:
					t.Fatal("low rate connection ended")
				default:
				}
				t.Logf("offered=%d/s sent=%d measured_write_rate=%.1f/s elapsed=%s no_disconnect", offered, sent, float64(sent)/elapsed.Seconds(), elapsed)
				return
			}
			select {
			case <-ended:
			case <-time.After(2 * time.Second):
				t.Fatal("unpaced sustained overload did not reach bounded limit")
			}
			waitFor(t, time.Second, "overload session_end diagnostic", func() bool { return logs.has("session_end") })
			row := logs.one(t, "session_end")
			if row["reason"] != "business_queue_overflow" || row["limit"] != "connection_items" {
				t.Fatal("overload misclassified", row["reason"], row["limit"])
			}
			state := row["ingress_overflow_snapshot"].(map[string]any)
			if state["items"] != float64(2048) {
				t.Fatal("overload threshold changed", state)
			}
			types := state["types"].(map[string]any)
			event := types["session_event"].([]any)
			if event[0].(float64)-event[1].(float64)-event[2].(float64) != state["items"].(float64) {
				t.Fatal("overflow type counters not conserved", state)
			}
			b, _ := json.Marshal(row)
			if len(b) > 4096 || strings.Contains(string(b), "hio-event-") {
				t.Fatal("diagnostic bound or ID privacy lost")
			}
			t.Logf("offered=unpaced sent=%d measured_write_rate=%.1f/s elapsed=%s threshold=2048 session_end=%s", sent, float64(sent)/elapsed.Seconds(), elapsed, b)
		})
	}
}

func TestHIOJournalTruncatesDetailAndRemainsNonblocking(t *testing.T) {
	h, _, _ := newTestHub(t)
	d := newSessionDiagnostics(h, "trusted")
	c := &sessionClient{ownerKey: "owner", sessionName: "trusted", diag: d}
	d.client = c
	q := &sessionIngress{h: h, c: c}
	c.ingress = q
	for i := range q.counts {
		q.counts[i] = sessionFrameCounts{Accepted: math.MaxUint64, Handled: math.MaxUint64, Abandoned: math.MaxUint64, Rejected: math.MaxUint64, Bytes: math.MaxUint64}
		d.outbound[i] = [3]uint64{math.MaxUint64, math.MaxUint64, math.MaxUint64}
	}
	q.overflowSnapshot = q.ingressSnapshotLocked()
	var raw []byte
	h.sessionJournal = func(b []byte) bool { raw = append([]byte(nil), b...); return true }
	d.end()
	if len(raw) == 0 || len(raw) > 4096 {
		t.Fatal("saturated diagnostic was dropped instead of bounded detail truncation")
	}
	var row map[string]any
	if json.Unmarshal(raw, &row) != nil || row["detail_truncated"] != true {
		t.Fatal("detail truncation not explicit")
	}
	// Full sink returns false immediately; existing global rate gate remains in use.
	h.sessionJournal = func([]byte) bool { return false }
	start := time.Now()
	for i := 0; i < 1000; i++ {
		newSessionDiagnostics(h, "trusted").end()
	}
	if time.Since(start) > time.Second {
		t.Fatal("diagnostic sink blocked producer")
	}
}

func TestHIOForgedFromNeverBecomesDiagnosticSource(t *testing.T) {
	e := newAgentEnv(t)
	history := laneHistory(t, e)
	logs := &sessionDiagRecorder{changes: make(chan struct{}, 1)}
	e.hub.sessionJournal = logs.write
	conn, _, _ := e.dial(e.cred, "")
	if conn == nil {
		t.Fatal("peer absent")
	}
	defer conn.CloseNow()
	e.sendEnv(conn, model.Envelope{ID: "PRIVATE-ID", From: "forged-seat#attacker", Body: `{"kind":"assistant_text","text":"PRIVATE-BODY"}`, Meta: map[string]any{"type": "session_event"}})
	if got := e.readEnvUntil(conn, time.Second, func(env model.Envelope) bool { return metaBool(env.Meta, "error") }); got == nil {
		t.Fatal("forged source event not rejected")
	}
	e.hub.mu.Lock()
	c := e.hub.sessionClients[AgentKeyID("zzc")]["agentalpha167"]
	e.hub.mu.Unlock()
	laneWaitEmpty(t, c)
	conn.Close(websocket.StatusNormalClosure, "done")
	waitFor(t, time.Second, "rejected event diagnostic", func() bool { return logs.has("session_end") })
	row := logs.one(t, "session_end")
	b, _ := json.Marshal(row)
	if strings.Contains(string(b), "forged-seat") || strings.Contains(string(b), "PRIVATE-") {
		t.Fatal("diagnostic trusted raw From or leaked content")
	}
	state := row["ingress_counts"].(map[string]any)
	types := state["types"].(map[string]any)
	counts := types["session_event"].([]any)
	if counts[3] != float64(1) {
		t.Fatal("validation rejection not counted", counts)
	}
	p, err := history.Page(e.ctx, c.ownerKey, c.metricsAgentID, c.sessionName, "", nil)
	if err != nil || p.HighWater != 0 {
		t.Fatal("unauthenticated event entered history")
	}
}
