package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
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

const externalRandomSeed = "B-fixed-seed-20261125-v1"

func externalRandomPoint(source string) string {
	digest := sha256.Sum256([]byte(externalRandomSeed + "/" + source))
	n := binary.BigEndian.Uint32(digest[:4]) % 1000
	switch {
	case n < 10:
		return "pre_api"
	case n < 20:
		return "api_response_lost"
	case n < 30:
		return "post_api_before_return"
	case n < 40:
		return "post_return_before_result"
	case n < 50:
		return "post_result_before_ack"
	default:
		return "normal"
	}
}
func externalRandomKey(index int) externalsend.Key {
	return externalsend.Key{Sender: fmt.Sprintf("synthetic-agent-%02d", index%50), Owner: "synthetic-owner", Source: fmt.Sprintf("%032x", index)}
}

type externalRandomSpec struct {
	DB, URL      string
	Start, Count int
}
type externalRandomRepo struct {
	m8.ExternalSendRepository
	Point string
}

func (r *externalRandomRepo) CompleteExternalSend(ctx context.Context, job, attempt, id string, ms int64) error {
	if r.Point == "post_return_before_result" {
		externalHardKill()
	}
	e := r.ExternalSendRepository.CompleteExternalSend(ctx, job, attempt, id, ms)
	if e == nil && r.Point == "post_result_before_ack" {
		externalHardKill()
	}
	return e
}

type externalRandomGateway struct {
	*externalHTTPWindowGateway
	Point string
}

func (g *externalRandomGateway) Send(ctx context.Context, out feishu.OutMessage) (string, error) {
	if g.Point == "pre_api" {
		externalHardKill()
	}
	id, e := g.externalHTTPWindowGateway.Send(ctx, out)
	if e == nil && g.Point == "post_api_before_return" {
		externalHardKill()
	}
	return id, e
}
func TestExternalRandomCrashChild(t *testing.T) {
	path := os.Getenv("DW_EXTERNAL_RANDOM_CRASH_SPEC")
	if path == "" {
		return
	}
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	var spec externalRandomSpec
	if e = json.Unmarshal(raw, &spec); e != nil {
		t.Fatal(e)
	}
	u, e := url.Parse(spec.URL)
	if e != nil || u.Scheme != "http" || u.Hostname() != "127.0.0.1" || !strings.HasPrefix(filepath.Clean(spec.DB), filepath.Clean(os.TempDir())+string(os.PathSeparator)) || spec.Start < 1 || spec.Count < 1 || spec.Count > 100 {
		t.Fatal("owned bounded synthetic local fixture only")
	}
	st, e := store.OpenSQLite(spec.DB)
	if e != nil {
		t.Fatal(e)
	}
	defer st.Close()
	ctx := context.Background()
	cfg := externalsend.DefaultConfig()
	cfg.Enabled = true
	key := []byte(strings.Repeat("k", 32))
	queue := bus.NewDBQueue(st, model.DirectionOut)
	fr1 := &feishureply.Controller{Latch: st}
	logger := slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))
	for index := spec.Start; index < spec.Start+spec.Count; index++ {
		k := externalRandomKey(index)
		point := externalRandomPoint(k.Source)
		r, fresh, e := st.ReserveExternalSend(ctx, externalsend.Record{Key: k, RequestDigest: strings.Repeat("1", 64), SemanticDigest: strings.Repeat("2", 64), CredentialHash: "synthetic-credential", KeyVersion: 1}, cfg.Limits)
		if e != nil || !fresh {
			t.Fatalf("synthetic random reserve fresh=%t err=%v", fresh, e)
		}
		r.Bot = "bot"
		r.App = "app"
		r.Tenant = "tenant"
		r.Epoch = "epoch"
		r.Recipient = "ou_FAKE00005"
		r.ChatType = "personal"
		r.PayloadHMAC = externalsend.PayloadSignature(key, *r, k.Source)
		body, _ := json.Marshal(map[string]string{"text": k.Source})
		msg := model.Message{ID: r.JobID, Direction: model.DirectionOut, BotChannelID: r.Bot, ChatEntityID: "bot:personal:ou_FAKE00005", ChatType: model.ChatPersonal, Content: string(body)}
		if e = st.CommitExternalSendMessage(ctx, *r, msg); e != nil {
			t.Fatal(e)
		}
		repo := &externalRandomRepo{ExternalSendRepository: st, Point: point}
		service := &m8.ExternalSendService{Config: cfg, Key: key, Repo: repo, Validate: func(context.Context, *externalsend.Record) error { return nil }}
		gateway := &externalRandomGateway{externalHTTPWindowGateway: &externalHTTPWindowGateway{URL: spec.URL, Client: &http.Client{Timeout: time.Second}, Returned: map[string]time.Time{}}, Point: point}
		if !runExternalSendJob(ctx, logger, queue, gateway, fr1, service, &msg) {
			t.Fatal("random B fixture fell through legacy")
		}
	}
}

// Explicit independent experiment: -benchtime=10000x. Fixed, predeclared 1%
// thresholds at each of five boundaries, never tuned to meet the normal SLO.
// A process really receives SIGKILL; the parent API ledger survives it.
func BenchmarkExternalRandomCrashWindow(b *testing.B) {
	path := filepath.Join(b.TempDir(), "random.db")
	st, e := store.OpenSQLite(path)
	if e != nil {
		b.Fatal(e)
	}
	defer st.Close()
	ctx := context.Background()
	if e = st.Migrate(ctx); e != nil {
		b.Fatal(e)
	}
	ledger := &externalHTTPLedger{Accepted: map[string]int{}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var out feishu.OutMessage
		if json.NewDecoder(r.Body).Decode(&out) != nil {
			http.Error(w, "synthetic invalid", 400)
			return
		}
		ledger.mu.Lock()
		ledger.Accepted[out.Text]++
		ledger.mu.Unlock()
		if externalRandomPoint(out.Text) == "api_response_lost" {
			conn, _, e := w.(http.Hijacker).Hijack()
			if e == nil {
				conn.Close()
			}
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": map[string]string{"message_id": fmt.Sprintf("om_%x", sha256.Sum256([]byte(out.Text)))}})
	}))
	defer server.Close()
	executable, e := os.Executable()
	if e != nil {
		b.Fatal(e)
	}
	dir := b.TempDir()
	specPath := filepath.Join(dir, "child.json")
	processes, kills, next := 0, 0, 1
	b.ResetTimer()
	for {
		ledger.mu.Lock()
		success := len(ledger.Accepted)
		ledger.mu.Unlock()
		if success >= b.N {
			break
		}
		if next > 10*b.N+1000 {
			b.Fatal("fixed-seed random experiment made insufficient bounded progress")
		}
		spec := externalRandomSpec{DB: path, URL: server.URL, Start: next, Count: 100}
		raw, _ := json.Marshal(spec)
		if e = os.WriteFile(specPath, raw, 0600); e != nil {
			b.Fatal(e)
		}
		c := exec.Command(executable, "-test.run=^TestExternalRandomCrashChild$", "-test.timeout=30s")
		c.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + dir, "TMPDIR=/tmp", "TZ=UTC", "GOMAXPROCS=2", "DW_EXTERNAL_RANDOM_CRASH_SPEC=" + specPath}
		out, childErr := c.CombinedOutput()
		processes++
		if childErr != nil {
			exit, ok := childErr.(*exec.ExitError)
			if !ok {
				b.Fatalf("random child %v %s", childErr, out)
			}
			status, ok := exit.Sys().(syscall.WaitStatus)
			if !ok || !status.Signaled() || status.Signal() != syscall.SIGKILL {
				b.Fatalf("random child unexpected failure %v %s", childErr, out)
			}
			kills++
		}
		if _, e = st.RecoverExternalSendAttempts(ctx); e != nil {
			b.Fatal(e)
		}
		next += spec.Count
	}
	b.StopTimer()
	counts := map[string]int{}
	unknownResponse, unknownReturn, duplicates, accepted := 0, 0, 0, 0
	rawRows := []map[string]any{}
	for index := 1; index < next; index++ {
		k := externalRandomKey(index)
		r, e := st.GetExternalSendResult(ctx, k)
		if e != nil {
			b.Fatal(e)
		}
		if r == nil {
			continue
		}
		point := externalRandomPoint(k.Source)
		counts[point]++
		ledger.mu.Lock()
		calls := ledger.Accepted[k.Source]
		ledger.mu.Unlock()
		if calls > 1 {
			duplicates += calls - 1
		}
		if calls > 0 {
			accepted++
		}
		if r.State != externalsend.Unknown && r.State != externalsend.Sent {
			b.Fatalf("random crash left nonterminal state=%s point=%s", r.State, point)
		}
		if calls > 0 && r.State == externalsend.Unknown {
			switch point {
			case "api_response_lost", "post_api_before_return":
				unknownResponse++
			case "post_return_before_result":
				unknownReturn++
			default:
				b.Fatalf("unexpected unknown after independent acceptance point=%s", point)
			}
		}
		rawRows = append(rawRows, map[string]any{"trial_index": index, "point": point, "api_acceptances": calls, "recovered": r.State})
	}
	if accepted < b.N || duplicates != 0 || (b.N >= 1000 && (unknownResponse == 0 || unknownReturn == 0 || kills == 0)) {
		b.Fatalf("random coverage accepted=%d U_response=%d U_post_return=%d duplicate=%d kills=%d", accepted, unknownResponse, unknownReturn, duplicates, kills)
	}
	result := map[string]any{"kind": "fixed_seed_actual_process_faults", "seed": externalRandomSeed, "requested_minimum_api_success": b.N, "api_real_success_K": accepted, "unknown_response_lost": unknownResponse, "unknown_post_return": unknownReturn, "unknown_fraction": float64(unknownResponse+unknownReturn) / float64(accepted), "duplicate_api_acceptances": duplicates, "processes": processes, "SIGKILL_processes": kills, "point_trials": counts, "point_thresholds_per_thousand": map[string]int{"pre_api": 10, "api_response_lost": 10, "post_api_before_return": 10, "post_return_before_result": 10, "post_result_before_ack": 10}, "normal_SLO_claimed": false, "live_feishu": false, "raw_trials": rawRows}
	if report := os.Getenv("DW_EXTERNAL_RANDOM_REPORT"); report != "" {
		raw, _ := json.MarshalIndent(result, "", "  ")
		if e = os.WriteFile(report, append(raw, '\n'), 0600); e != nil {
			b.Fatal(e)
		}
	}
	b.Logf("fixed seed API success K=%d response-lost U=%d post-return U=%d duplicates=%d SIGKILL=%d; deliberately injected faults, not normal SLO", accepted, unknownResponse, unknownReturn, duplicates, kills)
}
