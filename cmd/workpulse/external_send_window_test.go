package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/bus"
	"github.com/zhangzongchu2019/dingwei/internal/externalsend"
	"github.com/zhangzongchu2019/dingwei/internal/feishu"
	"github.com/zhangzongchu2019/dingwei/internal/feishureply"
	"github.com/zhangzongchu2019/dingwei/internal/m8"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/store"
)

// This is a local independent HTTP acceptance ledger, not a real Feishu
// deployment or a substitute for the separate pinned-SDK retry tests.
type externalHTTPLedger struct {
	mu       sync.Mutex
	Accepted map[string]int
}

func (l *externalHTTPLedger) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var out feishu.OutMessage
	if r.Method != "POST" || json.NewDecoder(r.Body).Decode(&out) != nil || out.Text == "" {
		http.Error(w, "invalid synthetic request", 400)
		return
	}
	l.mu.Lock()
	l.Accepted[out.Text]++
	l.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": map[string]string{"message_id": fmt.Sprintf("om_%x", sha256.Sum256([]byte(out.Text)))}})
}

type externalHTTPWindowGateway struct {
	feishu.Stub
	URL      string
	Client   *http.Client
	Returned map[string]time.Time
	Mu       sync.Mutex
}

func (g *externalHTTPWindowGateway) Send(ctx context.Context, out feishu.OutMessage) (string, error) {
	b, e := json.Marshal(out)
	if e != nil {
		return "", e
	}
	req, e := http.NewRequestWithContext(ctx, "POST", g.URL, bytes.NewReader(b))
	if e != nil {
		return "", e
	}
	response, e := g.Client.Do(req)
	if e != nil {
		return "", e
	}
	defer response.Body.Close()
	var result struct {
		Code int `json:"code"`
		Data struct {
			MessageID string `json:"message_id"`
		} `json:"data"`
	}
	if e = json.NewDecoder(response.Body).Decode(&result); e != nil {
		return "", e
	}
	if response.StatusCode != 200 || result.Code != 0 || result.Data.MessageID == "" {
		return "", fmt.Errorf("synthetic API rejected")
	}
	g.Mu.Lock()
	g.Returned[result.Data.MessageID] = time.Now() // monotonic, immediately before returning to production worker
	g.Mu.Unlock()
	return result.Data.MessageID, nil
}

type externalWindowRepo struct {
	m8.ExternalSendRepository
	Gateway  *externalHTTPWindowGateway
	Samples  []int64
	Measured map[string]bool
	Primary  []int64
	Mu       sync.Mutex
}

func (r *externalWindowRepo) CompleteExternalSend(ctx context.Context, job, attempt, id string, ms int64) error {
	start := time.Now()
	e := r.ExternalSendRepository.CompleteExternalSend(ctx, job, attempt, id, ms)
	end := time.Now()
	r.Mu.Lock()
	defer r.Mu.Unlock()
	if e == nil && !r.Measured[id] {
		r.Gateway.Mu.Lock()
		defer r.Gateway.Mu.Unlock()
		if returned, ok := r.Gateway.Returned[id]; ok {
			r.Samples = append(r.Samples, end.Sub(returned).Nanoseconds())
			r.Primary = append(r.Primary, end.Sub(start).Nanoseconds())
			r.Measured[id] = true
		}
	}
	return e
}
func externalQuantiles(samples []int64) map[string]int64 {
	sorted := append([]int64(nil), samples...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	if len(sorted) == 0 {
		return nil
	}
	at := func(p float64) int64 {
		i := int(math.Ceil(p*float64(len(sorted)))) - 1
		if i < 0 {
			i = 0
		}
		return sorted[i]
	}
	return map[string]int64{"p50": at(.5), "p95": at(.95), "p99": at(.99), "max": sorted[len(sorted)-1]}
}

// Invoke explicitly with -benchtime=10000x. Both the 1-iteration calibration
// and final result report their own denominators, never blend fault injections.
func BenchmarkExternalSendPersistedWindow(b *testing.B) { benchmarkExternalWindow(b, 1, false) }
func BenchmarkExternalSendConcurrent50PressureWindow(b *testing.B) {
	benchmarkExternalWindow(b, 50, true)
}
func benchmarkExternalWindow(b *testing.B, concurrency int, pressure bool) {
	ctx := context.Background()
	st, e := store.OpenSQLite(filepath.Join(b.TempDir(), "app.db"))
	if e != nil {
		b.Fatal(e)
	}
	defer st.Close()
	if e = st.Migrate(ctx); e != nil {
		b.Fatal(e)
	}
	ledger := &externalHTTPLedger{Accepted: map[string]int{}}
	server := httptest.NewServer(ledger)
	defer server.Close()
	gateway := &externalHTTPWindowGateway{URL: server.URL, Client: server.Client(), Returned: map[string]time.Time{}}
	wrapped := &externalWindowRepo{ExternalSendRepository: st, Gateway: gateway, Measured: map[string]bool{}}
	cfg := externalsend.DefaultConfig()
	cfg.Enabled = true
	key := []byte(strings.Repeat("k", 32))
	svc := &m8.ExternalSendService{Config: cfg, Key: key, Repo: wrapped, Validate: func(context.Context, *externalsend.Record) error { return nil }}
	queue := bus.NewDBQueue(st, model.DirectionOut)
	fr1 := &feishureply.Controller{Latch: st}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	var unknown atomic.Int64
	var next atomic.Int64
	errorsOut := make(chan error, concurrency+1)
	pressureDone := make(chan struct{})
	pressureStopped := make(chan struct{})
	if pressure {
		f, err := os.Create(filepath.Join(b.TempDir(), "owned-pressure.bin"))
		if err != nil {
			b.Fatal(err)
		}
		go func() {
			defer close(pressureStopped)
			defer f.Close()
			buf := make([]byte, 65536)
			tick := time.NewTicker(10 * time.Millisecond)
			defer tick.Stop()
			for {
				select {
				case <-pressureDone:
					return
				case <-tick.C:
					if _, e := f.WriteAt(buf, 0); e != nil {
						errorsOut <- e
						return
					}
					if e := f.Sync(); e != nil {
						errorsOut <- e
						return
					}
				}
			}
		}()
	} else {
		close(pressureStopped)
	}
	b.ResetTimer()
	var workers sync.WaitGroup
	for worker := 0; worker < concurrency; worker++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for {
				i := int(next.Add(1)) - 1
				if i >= b.N {
					return
				}
				source := fmt.Sprintf("%032x", i+1)
				text := source
				record, _, err := st.ReserveExternalSend(ctx, externalsend.Record{Key: externalsend.Key{Sender: fmt.Sprintf("synthetic-agent-%02d", i%50), Owner: "synthetic-owner", Source: source}, RequestDigest: strings.Repeat("a", 64), SemanticDigest: strings.Repeat("b", 64), CredentialHash: "synthetic-credential", KeyVersion: externalsend.KeyVersion}, cfg.Limits)
				if err != nil {
					errorsOut <- err
					return
				}
				record.Bot = "bot"
				record.App = "app"
				record.Tenant = "tenant"
				record.Epoch = "epoch"
				record.Recipient = "ou_FAKE00005"
				record.ChatType = "personal"
				record.PayloadHMAC = externalsend.PayloadSignature(key, *record, text)
				raw, _ := json.Marshal(map[string]string{"text": text})
				message := model.Message{ID: record.JobID, Direction: model.DirectionOut, ChatEntityID: "bot:personal:ou_FAKE00005", BotChannelID: "bot", ChatType: model.ChatPersonal, Content: string(raw)}
				if err = st.CommitExternalSendMessage(ctx, *record, message); err != nil {
					errorsOut <- err
					return
				}
				if !runExternalSendJob(ctx, logger, queue, gateway, fr1, svc, &message) {
					errorsOut <- fmt.Errorf("B business fell through")
					return
				}
				fact, err := st.GetExternalSendResult(ctx, record.Key)
				if err != nil {
					errorsOut <- err
					return
				}
				if fact.State != externalsend.Sent {
					unknown.Add(1)
				}
			}
		}()
	}
	workers.Wait()
	close(pressureDone)
	<-pressureStopped
	close(errorsOut)
	for err := range errorsOut {
		b.Error(err)
	}
	if b.Failed() {
		return
	}
	b.StopTimer()
	ledger.mu.Lock()
	accepted := len(ledger.Accepted)
	duplicates := 0
	for _, n := range ledger.Accepted {
		if n > 1 {
			duplicates += n - 1
		}
	}
	ledger.mu.Unlock()
	if accepted != b.N || duplicates != 0 || len(wrapped.Samples) != b.N || unknown.Load() != 0 {
		b.Fatalf("normal acceptance window N=%d accepted=%d samples=%d U=%d duplicates=%d", b.N, accepted, len(wrapped.Samples), unknown.Load(), duplicates)
	}
	upper := 1 - math.Pow(.05, 1/float64(accepted))
	result := map[string]any{"kind": "normal_local_independent_http", "samples": b.N, "agents": 50, "concurrent_workers": concurrency, "owned_disk_pressure": pressure, "api_real_success_K": accepted, "unknown_response_lost": 0, "unknown_post_return": unknown.Load(), "duplicate_api_acceptances": duplicates, "unknown_fraction": float64(unknown.Load()) / float64(accepted), "zero_failure_95pct_upper": upper, "window_ns": externalQuantiles(wrapped.Samples), "first_result_transaction_ns": externalQuantiles(wrapped.Primary), "raw_window_ns": wrapped.Samples, "raw_first_transaction_ns": wrapped.Primary, "live_feishu": false, "sdk_exercised_here": false}
	if path := os.Getenv("DW_EXTERNAL_SEND_WINDOW_REPORT"); path != "" {
		encoded, _ := json.MarshalIndent(result, "", "  ")
		if e = os.WriteFile(path, append(encoded, '\n'), 0o600); e != nil {
			b.Fatal(e)
		}
	}
	b.ReportMetric(float64(externalQuantiles(wrapped.Samples)["p99"]), "window-p99-ns")
	b.ReportMetric(float64(unknown.Load()), "post-return-unknown")
	b.Logf("API success K=%d U_response_lost=0 U_post_return=%d duplicate=0 upper95=%g; local fake HTTP, no real Feishu", accepted, unknown.Load(), upper)
}
