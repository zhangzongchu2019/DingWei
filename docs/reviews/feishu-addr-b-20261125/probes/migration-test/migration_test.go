package migration_test

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/externalsend"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/store"
	"github.com/zhangzongchu2019/dingwei/internal/store/pgtest"
)

type readback struct {
	SQLite       map[string]string `json:"sqlite_ledger"`
	PG           map[string]string `json:"pg_ledger"`
	History      map[string]string `json:"history_ledger"`
	SQLiteCount  int               `json:"sqlite_count"`
	PGCount      int               `json:"pg_count"`
	HistoryCount int               `json:"history_count"`
	Applied      []string          `json:"pg_applied"`
}

func run(t *testing.T, root, path, dsn, phase string, want int) readback {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	command := exec.CommandContext(ctx, "go", "run", "./docs/reviews/r64b-integration-20261124/probe/migration-tool", path, phase)
	command.Dir = root
	command.Env = append(os.Environ(), "R64B_PROBE_DSN="+dsn)
	out, e := command.CombinedOutput()
	safe := strings.ReplaceAll(string(out), dsn, "REDACTED_EPHEMERAL_DSN")
	if e != nil {
		t.Fatalf("migration %s: %v %s", phase, e, safe)
	}
	lines := strings.Split(strings.TrimSpace(safe), "\n")
	var x readback
	if e = json.Unmarshal([]byte(lines[len(lines)-1]), &x); e != nil {
		t.Fatal(e)
	}
	if x.SQLiteCount != want || x.PGCount != 23 || x.HistoryCount != 2 {
		t.Fatalf("migration ledger count mismatch %+v", x)
	}
	dir := os.Getenv("B_MIGRATION_EVIDENCE")
	if dir == "" {
		t.Fatal("B_MIGRATION_EVIDENCE required")
	}
	if e = os.WriteFile(filepath.Join(dir, phase+".json"), []byte(lines[len(lines)-1]+"\n"), 0600); e != nil {
		t.Fatal(e)
	}
	t.Logf("phase=%s app=%d history=%d PG=%d appliedPG=%d", phase, x.SQLiteCount, x.HistoryCount, x.PGCount, len(x.Applied))
	return x
}
func isolateFixture(t *testing.T, path string) {
	t.Helper()
	ctx := context.Background()
	db, e := store.OpenSQLite(path)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	for n := 1; n <= 3; n++ {
		in := externalsend.Record{Key: externalsend.Key{Sender: "synthetic", Owner: "synthetic-owner", Source: strings.Repeat(string(rune('a'+n)), 32)}, RequestDigest: strings.Repeat("1", 64), SemanticDigest: strings.Repeat("2", 64), CredentialHash: "synthetic-credential", KeyVersion: 1}
		r, _, e := db.ReserveExternalSend(ctx, in, externalsend.DefaultLimits())
		if e != nil {
			t.Fatal(e)
		}
		r.Bot = "bot"
		r.App = "app"
		r.Tenant = "tenant"
		r.Epoch = "epoch"
		r.Recipient = "ou_synthetic"
		r.ChatType = "personal"
		r.PayloadHMAC = strings.Repeat("3", 64)
		msg := model.Message{ID: r.JobID, Direction: model.DirectionOut, Content: `{"text":"synthetic"}`}
		if e = db.CommitExternalSendMessage(ctx, *r, msg); e != nil {
			t.Fatal(e)
		}
		if n > 1 {
			if _, fresh, e := db.BeginExternalSend(ctx, r.JobID, "synthetic-attempt"); e != nil || !fresh {
				t.Fatal(e)
			}
		}
		if n == 3 {
			if e = db.CompleteExternalSend(ctx, r.JobID, "synthetic-attempt", "om_persisted", time.Now().UnixMilli()); e != nil {
				t.Fatal(e)
			}
		}
	}
	if e = db.EnqueueMessage(ctx, model.Message{ID: "B-legacy-canary", Direction: model.DirectionOut, Content: `{"text":"legacy synthetic"}`}); e != nil {
		t.Fatal(e)
	}
	if n, e := db.PrepareExternalSendRollback(ctx); e != nil || n != 3 {
		t.Fatalf("offline rollback isolation=%d err=%v", n, e)
	}
}
func TestBRealMigrationFreshUpgradeRepeatAndFrozenCRollback(t *testing.T) {
	dsn := pgtest.DSN(t)
	base := os.Getenv("B_C_WORKTREE")
	candidate := os.Getenv("B_CANDIDATE_WORKTREE")
	if base == "" || candidate == "" {
		t.Fatal("explicit frozen C and candidate worktrees required")
	}
	path := filepath.Join(t.TempDir(), "upgrade.db")
	before := run(t, base, path, dsn, "baseline", 83)
	after := run(t, candidate, path, dsn, "upgrade", 84)
	if len(after.SQLite) != len(before.SQLite)+1 {
		t.Fatal("upgrade did not apply exactly one app migration")
	}
	for k, v := range before.SQLite {
		if after.SQLite[k] != v {
			t.Fatalf("old app migration rewritten: %s", k)
		}
	}
	if _, ok := after.SQLite["0085_external_send_result.sql"]; !ok {
		t.Fatal("0085 not actually applied")
	}
	if !reflect.DeepEqual(before.PG, after.PG) || !reflect.DeepEqual(before.History, after.History) || len(after.Applied) != 0 {
		t.Fatal("B unexpectedly changed PG/history migration")
	}
	repeated := run(t, candidate, path, dsn, "repeat", 84)
	if !reflect.DeepEqual(after, repeated) {
		t.Fatal("repeated migration changed ledger or application times")
	}
	isolateFixture(t, path)
	rollback := run(t, base, path, dsn, "rollback-old-engine", 84)
	if !reflect.DeepEqual(after, rollback) {
		t.Fatal("old C migration changed retained B ledger")
	}
	run(t, candidate, filepath.Join(t.TempDir(), "fresh.db"), pgtest.DSN(t), "fresh", 84)
}
