package migrate

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/store/pgtest"
)

// Temporary r72 integration probe (not part of the candidate): real PG
// sequential-upgrade runs. Empty DB gets the full candidate ledger; main-shape
// DB is built from main c3423c47 frozen migration bytes (runner unchanged in
// r72, verified by diff) and then upgraded with the candidate ledger.
// Env: R72_PG_MAIN_DIR = directory holding main's migrations/*.sql.
func TestR72PGUpgradeProbe(t *testing.T) {
	mainDir := os.Getenv("R72_PG_MAIN_DIR")
	if mainDir == "" {
		t.Skip("R72_PG_MAIN_DIR not set")
	}
	ctx := context.Background()
	dsn := pgtest.DSN(t)
	entries, err := Ledger()
	if err != nil {
		t.Fatal(err)
	}

	empty := testSchema(t, dsn)
	rep, err := MigrateEntries(ctx, empty, entries, nil)
	if err != nil {
		t.Fatalf("empty migrate: %v", err)
	}
	if len(rep.Applied) != len(entries) || len(rep.Skipped) != 0 {
		t.Fatalf("R72_PG_EMPTY applied=%d skipped=%d want=%d", len(rep.Applied), len(rep.Skipped), len(entries))
	}
	t.Logf("R72_PG_EMPTY applied=%d order=ledger-sorted", len(rep.Applied))

	files, err := os.ReadDir(mainDir)
	if err != nil {
		t.Fatal(err)
	}
	var mainEntries []Entry
	for _, f := range files {
		if f.IsDir() || filepath.Ext(f.Name()) != ".sql" {
			continue
		}
		body, err := os.ReadFile(filepath.Join(mainDir, f.Name()))
		if err != nil {
			t.Fatal(err)
		}
		mainEntries = append(mainEntries, Entry{Name: f.Name(), Body: string(body)})
	}
	sort.Slice(mainEntries, func(i, j int) bool { return mainEntries[i].Name < mainEntries[j].Name })
	shaped := testSchema(t, dsn)
	if _, err := MigrateEntries(ctx, shaped, mainEntries, nil); err != nil {
		t.Fatalf("main-shape migrate: %v", err)
	}
	before := ledgerRows(t, shaped)
	rep2, err := MigrateEntries(ctx, shaped, entries, nil)
	if err != nil {
		t.Fatalf("upgrade migrate: %v", err)
	}
	mainSet := map[string]bool{}
	for _, e := range mainEntries {
		mainSet[e.Name] = true
	}
	var want []string
	for _, e := range entries {
		if !mainSet[e.Name] {
			want = append(want, e.Name)
		}
	}
	if !reflect.DeepEqual(rep2.Applied, want) {
		t.Fatalf("R72_PG_UPGRADE_DELTA applied=%v want=%v", rep2.Applied, want)
	}
	after := ledgerRows(t, shaped)
	for name, old := range before {
		got := after[name]
		if got.digest != old.digest || !got.appliedAt.Equal(old.appliedAt) {
			t.Fatalf("R72_PG_OLD_LEDGER_CHANGED %s", name)
		}
	}
	t.Logf("R72_PG_SHAPE main=%d candidate=%d applied=%v", len(mainEntries), len(entries), rep2.Applied)
}
