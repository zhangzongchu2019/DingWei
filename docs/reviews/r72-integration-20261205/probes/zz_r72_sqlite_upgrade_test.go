package store

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// Temporary r72 integration probe (not part of the candidate): real SQLite
// sequential-upgrade runs on an empty DB and on a main-shape DB created by the
// main c3423c47 runner. Env: R72_SQLITE_SHAPE = path to main-shape DB file.
func TestR72SQLiteUpgradeProbe(t *testing.T) {
	shape := os.Getenv("R72_SQLITE_SHAPE")
	if shape == "" {
		t.Skip("R72_SQLITE_SHAPE not set")
	}
	ctx := context.Background()
	versions := func(s *SQLite) map[string]string {
		rows, err := s.db.QueryContext(ctx, `SELECT version,digest FROM schema_migrations`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		out := map[string]string{}
		for rows.Next() {
			var v, d string
			if err := rows.Scan(&v, &d); err != nil {
				t.Fatal(err)
			}
			out[v] = d
		}
		return out
	}
	empty, err := OpenSQLite(filepath.Join(t.TempDir(), "empty.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer empty.Close()
	if err := empty.Migrate(ctx); err != nil {
		t.Fatalf("empty migrate: %v", err)
	}
	ev := versions(empty)
	if _, ok := ev["0086_delivery_withdraw.sql"]; !ok {
		t.Fatalf("R72_SQLITE_EMPTY_MISSING_0086 count=%d", len(ev))
	}
	t.Logf("R72_SQLITE_EMPTY ledger=%d has0086=true", len(ev))

	copyPath := filepath.Join(t.TempDir(), "shape.db")
	src, err := os.Open(shape)
	if err != nil {
		t.Fatal(err)
	}
	dst, err := os.Create(copyPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(dst, src); err != nil {
		t.Fatal(err)
	}
	src.Close()
	dst.Close()
	shaped, err := OpenSQLite(copyPath)
	if err != nil {
		t.Fatal(err)
	}
	defer shaped.Close()
	before := versions(shaped)
	if _, ok := before["0086_delivery_withdraw.sql"]; ok {
		t.Fatalf("R72_SQLITE_SHAPE_ALREADY_HAS_0086")
	}
	if err := shaped.Migrate(ctx); err != nil {
		t.Fatalf("shape migrate: %v", err)
	}
	after := versions(shaped)
	var added []string
	for v, d := range after {
		old, ok := before[v]
		if !ok {
			added = append(added, v)
		} else if old != d {
			t.Fatalf("R72_SQLITE_OLD_DIGEST_CHANGED %s", v)
		}
	}
	if !reflect.DeepEqual(added, []string{"0086_delivery_withdraw.sql"}) {
		t.Fatalf("R72_SQLITE_UPGRADE_DELTA %v (before=%d after=%d)", added, len(before), len(after))
	}
	t.Logf("R72_SQLITE_SHAPE before=%d after=%d added=%v", len(before), len(after), added)
}
