package m8

import (
	"context"
	"encoding/json"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/zhangzongchu2019/dingwei/internal/model"
)

func hioLastSourceEnd(logs *sessionDiagRecorder, session string) map[string]any {
	logs.mu.Lock()
	defer logs.mu.Unlock()
	for i := len(logs.rows) - 1; i >= 0; i-- {
		row := logs.rows[i]
		if row["event"] == "session_end" && row["session"] == session {
			return row
		}
	}
	return nil
}

// Measurements stop at a bounded observation interval; overload is a recorded
// result, not a functional failure or a reason to skip the acceptance gate.
func hioObserve(c *sessionClient, ended <-chan struct{}, budget time.Duration) (disconnected, drained bool) {
	start := time.Now()
	deadline := start.Add(budget)
	for time.Now().Before(deadline) {
		select {
		case <-ended:
			return true, false
		default:
		}
		c.ingress.mu.Lock()
		n := c.ingress.items
		c.ingress.mu.Unlock()
		if n == 0 && time.Since(start) >= 100*time.Millisecond {
			return false, true
		}
		time.Sleep(time.Millisecond)
	}
	return false, false
}

func TestHIOUnpaced4096Characterization(t *testing.T) {
	logs := &sessionDiagRecorder{changes: make(chan struct{}, 1)}
	f := newACKV2FixtureWithKindHook(t, true, "", false, func(e *agentEnv) {
		laneHistory(t, e)
		e.hub.sessionJournal = logs.write
	})
	groups, _ := f.svc.Store.ListAgentGroups(f.ctx, f.agID)
	cred := f.enrollInGroup("hio-unpaced-target", "UnpacedSink", groups[0])
	sink, _, _ := f.dial(cred, "")
	if sink == nil {
		t.Fatal("measurement sink absent")
	}
	defer sink.CloseNow()
	var business, confirms atomic.Int64
	go func() {
		for {
			_, raw, err := sink.Read(f.ctx)
			if err != nil {
				return
			}
			var env model.Envelope
			if json.Unmarshal(raw, &env) == nil && env.Body == "synthetic characterization business" {
				business.Add(1)
			}
		}
	}()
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
				confirms.Add(1)
			}
		}
	}()
	call, cancel := context.WithTimeout(f.ctx, 8*time.Second)
	defer cancel()
	write := func(env model.Envelope) bool {
		raw, _ := json.Marshal(env)
		return f.conn.Write(call, websocket.MessageText, raw) == nil
	}
	start := time.Now()
	sent, writtenBusiness := 0, 0
	ackWritten, writeFailed := false, false
	for i := 0; i < 4096; i++ {
		if !write(laneEvent(i)) {
			writeFailed = true
			break
		}
		sent++
		if i == 1000 || i == 2000 || i == 3000 {
			if !write(model.Envelope{ID: fmt.Sprintf("char-business-%d", i), From: "agentalpha167#enrolled", To: sessionAddress("unpacedsink", AgentKeyID("zzc")), Body: "synthetic characterization business"}) {
				writeFailed = true
				break
			}
			writtenBusiness++
		}
		if i == 1500 {
			ackWritten = write(f.ack("queued", "", "", f.stamp))
			if !ackWritten {
				writeFailed = true
				break
			}
		}
	}
	elapsed := time.Since(start)
	disconnected, drained := hioObserve(f.client, ended, 3*time.Second)
	f.conn.CloseNow()
	waitFor(t, time.Second, "characterization source diagnostic", func() bool { return hioLastSourceEnd(logs, "agentalpha167") != nil })
	row := map[string]any{"mode": "unpaced_4096_with_ACK", "sent_events": sent, "elapsed_ms": float64(elapsed.Microseconds()) / 1000, "measured_write_rate": float64(sent) / elapsed.Seconds(), "write_failed": writeFailed, "business_written": writtenBusiness, "business_observed": business.Load(), "ACK_written": ackWritten, "ACK_confirmed": confirms.Load(), "self_disconnected": disconnected, "drained": drained, "forced_close_after_observation": !disconnected, "session_end": hioLastSourceEnd(logs, "agentalpha167")}
	b, _ := json.Marshal(row)
	t.Logf("HIO_UNPACED %s", b)
}

// The synthetic helper retains the same stable IDs across reconnect attempts.
// Because session_event has no durable per-event ACK, a disconnected attempt
// conservatively replays the whole unconfirmed backlog. This is a model, not
// evidence that the production helper implements that replay policy.
func TestHIOReconnectBacklogCharacterization(t *testing.T) {
	for _, n := range []int{1000, 2000, 4000} {
		t.Run(fmt.Sprintf("backlog_%d", n), func(t *testing.T) {
			e := newAgentEnv(t)
			laneHistory(t, e)
			logs := &sessionDiagRecorder{changes: make(chan struct{}, 1)}
			e.hub.sessionJournal = logs.write
			groups, _ := e.svc.Store.ListAgentGroups(e.ctx, e.agID)
			cred := e.enrollInGroup("hio-replay-target", "ReplaySink", groups[0])
			sink, _, _ := e.dial(cred, "")
			if sink == nil {
				t.Fatal("replay sink absent")
			}
			defer sink.CloseNow()
			var delivered atomic.Int64
			go func() {
				for {
					_, raw, err := sink.Read(e.ctx)
					if err != nil {
						return
					}
					var env model.Envelope
					if json.Unmarshal(raw, &env) == nil && env.Body == "synthetic reconnect business" {
						delivered.Add(1)
					}
				}
			}()
			initial, _, _ := e.dial(e.cred, "")
			if initial == nil {
				t.Fatal("initial connection absent")
			}
			initial.CloseNow()
			waitFor(t, time.Second, "initial offline", func() bool { return !e.hub.sessionOnline(AgentKeyID("zzc"), "agentalpha167") })
			// Construct the backlog while offline, rather than counting writes
			// to a live connection as events accumulated during disconnection.
			backlog := make([]model.Envelope, n)
			for i := range backlog {
				backlog[i] = laneEvent(i)
			}
			consecutive := 0
			for attempt := 1; attempt <= 3; attempt++ {
				conn, _, _ := e.dial(e.cred, "")
				if conn == nil {
					t.Fatal("reconnect fixture absent")
				}
				var c *sessionClient
				waitFor(t, time.Second, "reconnected client published", func() bool {
					e.hub.mu.Lock()
					defer e.hub.mu.Unlock()
					c = e.hub.sessionClients[AgentKeyID("zzc")]["agentalpha167"]
					return c != nil && c.ingress != nil
				})
				transportEnded := reader(conn)
				ended := make(chan struct{})
				go func() { <-transportEnded; close(ended) }()
				before := delivered.Load()
				start, sent := time.Now(), 0
				businessWritten, failed := false, false
				for i, env := range backlog {
					raw, _ := json.Marshal(env)
					if conn.Write(e.ctx, websocket.MessageText, raw) != nil {
						failed = true
						break
					}
					sent++
					if i == n/2 {
						raw, _ = json.Marshal(model.Envelope{ID: fmt.Sprintf("replay-business-%d", attempt), From: "agentalpha167#enrolled", To: sessionAddress("replaysink", AgentKeyID("zzc")), Body: "synthetic reconnect business"})
						businessWritten = conn.Write(e.ctx, websocket.MessageText, raw) == nil
						if !businessWritten {
							failed = true
							break
						}
					}
				}
				elapsed := time.Since(start)
				disconnected, drained := hioObserve(c, ended, 3*time.Second)
				if disconnected {
					consecutive++
				}
				conn.CloseNow()
				waitFor(t, time.Second, "replay generation offline", func() bool { return !e.hub.sessionOnline(AgentKeyID("zzc"), "agentalpha167") })
				waitFor(t, time.Second, "replay generation diagnostic", func() bool {
					row := hioLastSourceEnd(logs, "agentalpha167")
					return row != nil && row["conn_seq"] == float64(c.connSeq)
				})
				row := map[string]any{"backlog": n, "attempt": attempt, "sent_events": sent, "elapsed_ms": float64(elapsed.Microseconds()) / 1000, "measured_write_rate": float64(sent) / elapsed.Seconds(), "write_failed": failed, "business_written": businessWritten, "business_observed_this_attempt": delivered.Load() - before, "self_disconnected": disconnected, "drained": drained, "consecutive_self_disconnects": consecutive, "forced_close_after_observation": !disconnected, "session_end": hioLastSourceEnd(logs, "agentalpha167")}
				b, _ := json.Marshal(row)
				t.Logf("HIO_RECONNECT %s", b)
				if !disconnected {
					break
				}
			}
		})
	}
}
