package main

import (
	"bytes"
	"context"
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

type externalCrashSpec struct{ DB, URL, Job, Point string }
type externalCrashResultRepo struct {
	m8.ExternalSendRepository
	Point string
}

func externalHardKill() { _ = syscall.Kill(os.Getpid(), syscall.SIGKILL); select {} }
func (r *externalCrashResultRepo) CompleteExternalSend(ctx context.Context, job, attempt, id string, ms int64) error {
	if r.Point == "after_api_before_result" {
		externalHardKill()
	}
	e := r.ExternalSendRepository.CompleteExternalSend(ctx, job, attempt, id, ms)
	if e == nil && r.Point == "after_result_before_ack" {
		externalHardKill()
	}
	return e
}

type externalCrashGateway struct {
	*externalHTTPWindowGateway
	Point string
}

func (g *externalCrashGateway) Send(ctx context.Context, out feishu.OutMessage) (string, error) {
	if g.Point == "after_sending_before_api" {
		externalHardKill()
	}
	return g.externalHTTPWindowGateway.Send(ctx, out)
}
func TestExternalCrashChild(t *testing.T) {
	path := os.Getenv("DW_EXTERNAL_CRASH_SPEC")
	if path == "" {
		return
	}
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	var spec externalCrashSpec
	if e = json.Unmarshal(raw, &spec); e != nil {
		t.Fatal(e)
	}
	target, e := url.Parse(spec.URL)
	if e != nil || target.Scheme != "http" || target.Hostname() != "127.0.0.1" || !strings.HasPrefix(filepath.Clean(spec.DB), filepath.Clean(os.TempDir())+string(os.PathSeparator)) {
		t.Fatal("synthetic local fixture only")
	}
	st, e := store.OpenSQLite(spec.DB)
	if e != nil {
		t.Fatal(e)
	}
	defer st.Close()
	ctx := context.Background()
	r, e := st.GetExternalSendJob(ctx, spec.Job)
	if e != nil || r == nil || r.Key.Sender != "stable" || r.Key.Owner != "owner" || r.Key.Source != strings.Repeat("1", 32) {
		t.Fatal("not the owned synthetic fixture")
	}
	m, e := st.GetExternalSendPayload(ctx, spec.Job)
	if e != nil || m == nil {
		t.Fatal(e)
	}
	cfg := externalsend.DefaultConfig()
	cfg.Enabled = true
	repo := &externalCrashResultRepo{ExternalSendRepository: st, Point: spec.Point}
	svc := &m8.ExternalSendService{Config: cfg, Key: []byte(strings.Repeat("k", 32)), Repo: repo, Validate: func(context.Context, *externalsend.Record) error { return nil }}
	gateway := &externalCrashGateway{externalHTTPWindowGateway: &externalHTTPWindowGateway{URL: spec.URL, Client: &http.Client{}, Returned: map[string]time.Time{}}, Point: spec.Point}
	if !runExternalSendJob(ctx, slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)), bus.NewDBQueue(st, model.DirectionOut), gateway, &feishureply.Controller{Latch: st}, svc, m) {
		t.Fatal("child fell through")
	}
}
func TestExternalActualProcessCrashBoundaries(t *testing.T) {
	for _, point := range []string{"after_sending_before_api", "api_response_lost", "after_api_before_result", "after_result_before_ack"} {
		t.Run(point, func(t *testing.T) {
			fixtureDB := filepath.Join(t.TempDir(), "app.db")
			st, svc, msg, queue, fr1 := nativeExternalFixtureAt(t, fixtureDB)
			ledger := &externalHTTPLedger{Accepted: map[string]int{}}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if point != "api_response_lost" {
					ledger.ServeHTTP(w, r)
					return
				}
				var out feishu.OutMessage
				if json.NewDecoder(r.Body).Decode(&out) != nil {
					t.Error("fake API body invalid")
					return
				}
				ledger.mu.Lock()
				ledger.Accepted[out.Text]++
				ledger.mu.Unlock()
				conn, _, err := w.(http.Hijacker).Hijack()
				if err != nil {
					t.Error(err)
					return
				}
				conn.Close()
			}))
			defer server.Close()
			specPath := filepath.Join(t.TempDir(), "child.json")
			b, _ := json.Marshal(externalCrashSpec{DB: fixtureDB, URL: server.URL, Job: msg.ID, Point: point})
			if err := os.WriteFile(specPath, b, 0o600); err != nil {
				t.Fatal(err)
			}
			executable, e := os.Executable()
			if e != nil {
				t.Fatal(e)
			}
			command := exec.Command(executable, "-test.run=^TestExternalCrashChild$", "-test.timeout=15s")
			command.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + t.TempDir(), "TMPDIR=/tmp", "TZ=UTC", "GOMAXPROCS=2", "HUB_TEST_PG_STRICT=1", "HUB_TEST_PG_SKIP_OK=0", "DW_EXTERNAL_CRASH_SPEC=" + specPath}
			output, childErr := command.CombinedOutput()
			if point == "api_response_lost" {
				if childErr != nil {
					t.Fatalf("lost response child: %v %s", childErr, output)
				}
			} else {
				exit, ok := childErr.(*exec.ExitError)
				if !ok {
					t.Fatalf("hard-kill point not reached: %v %s", childErr, output)
				}
				status, ok := exit.Sys().(syscall.WaitStatus)
				if !ok || !status.Signaled() || status.Signal() != syscall.SIGKILL {
					t.Fatalf("wrong process terminal: %v %s", childErr, output)
				}
			}
			if _, e = st.RecoverExternalSendAttempts(context.Background()); e != nil {
				t.Fatal(e)
			}
			recovered, e := st.GetExternalSendJob(context.Background(), msg.ID)
			if e != nil || recovered == nil {
				t.Fatal(e)
			}
			expect := externalsend.Unknown
			if point == "after_result_before_ack" {
				expect = externalsend.Sent
			}
			if recovered.State != expect {
				t.Fatalf("crash %s state=%s want%s", point, recovered.State, expect)
			}
			gateway := &externalHTTPWindowGateway{URL: server.URL, Client: server.Client(), Returned: map[string]time.Time{}}
			for i := 0; i < 3; i++ {
				runExternalSendJob(context.Background(), slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)), queue, gateway, fr1, svc, msg)
			}
			ledger.mu.Lock()
			accepted := ledger.Accepted["canary-body"]
			ledger.mu.Unlock()
			expectedAPI := 1
			if point == "after_sending_before_api" {
				expectedAPI = 0
			}
			if accepted != expectedAPI {
				t.Fatalf("crash recovery replayed API: accepted=%d want%d", accepted, expectedAPI)
			}
			unknown := 0
			if recovered.State == externalsend.Unknown {
				unknown = 1
			}
			t.Log(fmt.Sprintf("condition=%s independent_api_success_K=%d unknown_intents=%d recovered=%s duplicate_API=0; conditional denominator, never mixed into normal SLO", point, accepted, unknown, recovered.State))
		})
	}
}
