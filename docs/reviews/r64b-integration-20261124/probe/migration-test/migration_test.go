package migration_test

import (
	"context"
	"encoding/json"
	"github.com/zhangzongchu2019/dingwei/internal/store/pgtest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

type readback struct {
	SQLite      map[string]string `json:"sqlite_ledger"`
	PG          map[string]string `json:"pg_ledger"`
	SQLiteCount int               `json:"sqlite_count"`
	PGCount     int               `json:"pg_count"`
	Applied     []string          `json:"pg_applied"`
	Both        bool              `json:"both_fields_roundtrip"`
}

func run(t *testing.T, root, path, dsn, phase string) readback {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 240*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, "go", "run", "./docs/reviews/r64b-integration-20261124/probe/migration-tool", path, phase)
	c.Dir = root
	c.Env = append(os.Environ(), "R64B_PROBE_DSN="+dsn)
	out, e := c.CombinedOutput()
	safe := strings.ReplaceAll(string(out), dsn, "REDACTED_EPHEMERAL_DSN")
	if e != nil {
		t.Fatalf("phase %s failed: %v\n%s", phase, e, safe)
	}
	lines := strings.Split(strings.TrimSpace(safe), "\n")
	var x readback
	if e = json.Unmarshal([]byte(lines[len(lines)-1]), &x); e != nil {
		t.Fatalf("decode %s: %v\n%s", phase, e, safe)
	}
	t.Logf("PHASE %s sqlite=%d pg=%d pg_applied=%v both_fields_roundtrip=%v", phase, x.SQLiteCount, x.PGCount, x.Applied, x.Both)
	if p := os.Getenv("R64B_MIGRATION_EVIDENCE"); p != "" {
		e = os.WriteFile(filepath.Join(p, t.Name()[strings.LastIndex(t.Name(), "/")+1:]+"-"+phase+".json"), []byte(lines[len(lines)-1]+"\n"), 0600)
		if e != nil {
			t.Fatal(e)
		}
	}
	return x
}
func newState(t *testing.T, x readback) {
	t.Helper()
	if x.SQLiteCount != 83 || x.PGCount != 23 || !x.Both {
		t.Fatalf("r64b ledger/roundtrip: %+v", x)
	}
	for _, n := range []string{"0083_feishu_reply_route_refs.sql", "0084_unknown_delivery_operations.sql"} {
		if x.SQLite[n] == "" {
			t.Fatalf("missing SQLite %s", n)
		}
	}
	for _, n := range []string{"0118_feishu_reply_route_phase1.sql", "0119_feishu_account_observation.sql"} {
		if x.PG[n] == "" {
			t.Fatalf("missing PG %s", n)
		}
	}
}
func TestR64BMigrationFreshAndR64AUpgrade(t *testing.T) {
	root := os.Getenv("R64B_CANDIDATE_WS")
	old := os.Getenv("R64B_BASELINE_WS")
	if root == "" || old == "" {
		t.Fatal("explicit isolated checkout paths required")
	}
	t.Run("fresh", func(t *testing.T) {
		dsn := pgtest.DSN(t)
		path := filepath.Join(t.TempDir(), "app.db")
		x := run(t, root, path, dsn, "fresh")
		newState(t, x)
		again := run(t, root, path, dsn, "repeat")
		if !reflect.DeepEqual(x.SQLite, again.SQLite) || !reflect.DeepEqual(x.PG, again.PG) || len(again.Applied) != 0 {
			t.Fatal("fresh restart rewrote ledgers")
		}
	})
	t.Run("upgrade", func(t *testing.T) {
		dsn := pgtest.DSN(t)
		path := filepath.Join(t.TempDir(), "app.db")
		before := run(t, old, path, dsn, "baseline")
		if before.SQLiteCount != 81 || before.PGCount != 21 || before.Both {
			t.Fatal("baseline is not real r64a 81/21")
		}
		after := run(t, root, path, dsn, "upgrade")
		newState(t, after)
		for n, d := range before.SQLite {
			if after.SQLite[n] != d {
				t.Fatalf("old SQLite digest changed: %s", n)
			}
		}
		for n, d := range before.PG {
			if after.PG[n] != d {
				t.Fatalf("old PG digest changed: %s", n)
			}
		}
		if len(after.Applied) != 2 {
			t.Fatalf("upgrade PG applied %v", after.Applied)
		}
		again := run(t, root, path, dsn, "repeat")
		if !reflect.DeepEqual(after.SQLite, again.SQLite) || !reflect.DeepEqual(after.PG, again.PG) || len(again.Applied) != 0 {
			t.Fatal("upgrade restart rewrote ledgers")
		}
	})
}
