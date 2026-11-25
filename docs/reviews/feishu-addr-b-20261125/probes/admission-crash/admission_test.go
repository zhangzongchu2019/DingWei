package admission_test

import (
	"context"
	"encoding/json"
	"github.com/zhangzongchu2019/dingwei/internal/externalsend"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/store"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

type fixture struct{ DB, Phase string }

func intent() externalsend.Record {
	return externalsend.Record{Key: externalsend.Key{Sender: "synthetic", Owner: "synthetic-owner", Source: strings.Repeat("a", 32)}, RequestDigest: strings.Repeat("1", 64), SemanticDigest: strings.Repeat("2", 64), CredentialHash: "synthetic-credential", KeyVersion: 1}
}
func TestAdmissionCrashChild(t *testing.T) {
	path := os.Getenv("B_ADMISSION_CRASH_SPEC")
	if path == "" {
		return
	}
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	var f fixture
	if e = json.Unmarshal(raw, &f); e != nil {
		t.Fatal(e)
	}
	if !strings.HasPrefix(filepath.Clean(f.DB), filepath.Clean(os.TempDir())+string(os.PathSeparator)) {
		t.Fatal("owned synthetic tmp DB required")
	}
	db, e := store.OpenSQLite(f.DB)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	ctx := context.Background()
	r, _, e := db.ReserveExternalSend(ctx, intent(), externalsend.DefaultLimits())
	if e != nil {
		t.Fatal(e)
	}
	if f.Phase == "queued" {
		r.Bot = "bot"
		r.App = "app"
		r.Tenant = "tenant"
		r.Epoch = "epoch"
		r.Recipient = "ou_synthetic"
		r.ChatType = "personal"
		r.PayloadHMAC = strings.Repeat("3", 64)
		if e = db.CommitExternalSendMessage(ctx, *r, model.Message{ID: r.JobID, Direction: model.DirectionOut, Content: `{"text":"synthetic"}`}); e != nil {
			t.Fatal(e)
		}
	} else if f.Phase != "preparing" {
		t.Fatal("invalid bounded phase")
	}
	_ = syscall.Kill(os.Getpid(), syscall.SIGKILL)
	select {}
}
func TestActualPreparingAndQueuedProcessCrashAdmission(t *testing.T) {
	for _, phase := range []string{"preparing", "queued"} {
		t.Run(phase, func(t *testing.T) {
			dir := t.TempDir()
			f := fixture{DB: filepath.Join(dir, "app.db"), Phase: phase}
			db, e := store.OpenSQLite(f.DB)
			if e != nil {
				t.Fatal(e)
			}
			defer db.Close()
			ctx := context.Background()
			if e = db.Migrate(ctx); e != nil {
				t.Fatal(e)
			}
			raw, _ := json.Marshal(f)
			path := filepath.Join(dir, "spec.json")
			if e = os.WriteFile(path, raw, 0600); e != nil {
				t.Fatal(e)
			}
			exe, e := os.Executable()
			if e != nil {
				t.Fatal(e)
			}
			command := exec.Command(exe, "-test.run=^TestAdmissionCrashChild$", "-test.timeout=10s")
			command.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + dir, "TMPDIR=/tmp", "TZ=UTC", "GOMAXPROCS=2", "B_ADMISSION_CRASH_SPEC=" + path}
			output, err := command.CombinedOutput()
			exit, ok := err.(*exec.ExitError)
			if !ok {
				t.Fatalf("expected actual SIGKILL: %v %s", err, output)
			}
			status, ok := exit.Sys().(syscall.WaitStatus)
			if !ok || !status.Signaled() || status.Signal() != syscall.SIGKILL {
				t.Fatal("wrong actual process terminal")
			}
			if _, e = db.RecoverExternalSendAttempts(ctx); e != nil {
				t.Fatal(e)
			}
			r, e := db.GetExternalSendResult(ctx, intent().Key)
			if e != nil || r == nil {
				t.Fatal(e)
			}
			want := externalsend.Unknown
			if phase == "queued" {
				want = externalsend.Queued
			}
			if r.State != want {
				t.Fatalf("state=%s want=%s", r.State, want)
			}
			duplicate, fresh, e := db.ReserveExternalSend(ctx, intent(), externalsend.DefaultLimits())
			if e != nil || fresh || duplicate.JobID != r.JobID {
				t.Fatalf("crash reran admission: %+v fresh=%t err=%v", duplicate, fresh, e)
			}
			_, first, e := db.BeginExternalSend(ctx, r.JobID, "first-after-restart")
			if e != nil || first != (phase == "queued") {
				t.Fatalf("wrong first physical token eligibility=%t err=%v", first, e)
			}
			if _, second, e := db.BeginExternalSend(ctx, r.JobID, "second-after-restart"); e != nil || second {
				t.Fatal("second physical token authorized", e)
			}
			t.Logf("phase=%s hard_kill=true actual_API_calls=0 first_token_after_recovery=%t duplicate_admission=false; storage-boundary probe, no Gateway instantiated", phase, first)
		})
	}
}
