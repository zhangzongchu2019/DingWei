package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/externalsend"
)

// Explicit capacity experiment: -benchtime=1000000x. This fills only the exact
// two-column tombstone table in an owned synthetic DB, not one million bodies
// and not a production quota override.
func BenchmarkExternalTombstoneFootprint(b *testing.B) {
	path := filepath.Join(b.TempDir(), "footprint.db")
	s, e := OpenSQLite(path)
	if e != nil {
		b.Fatal(e)
	}
	defer s.Close()
	ctx := context.Background()
	if e = s.Migrate(ctx); e != nil {
		b.Fatal(e)
	}
	if _, e = s.db.Exec("PRAGMA wal_checkpoint(TRUNCATE)"); e != nil {
		b.Fatal(e)
	}
	var before, pages, size, free int64
	if e = s.db.QueryRow("PRAGMA page_count").Scan(&before); e != nil {
		b.Fatal(e)
	}
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		b.Fatal(e)
	}
	defer tx.Rollback()
	stmt, e := tx.PrepareContext(ctx, "INSERT INTO external_send_tombstone(key_hash,state) VALUES(?,?)")
	if e != nil {
		b.Fatal(e)
	}
	defer stmt.Close()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := externalsend.Key{Sender: "synthetic-agent", Owner: "synthetic-owner", Source: fmt.Sprintf("%032x", i)}
		if _, e = stmt.ExecContext(ctx, key.Hash(), externalsend.Sent); e != nil {
			b.Fatal(e)
		}
	}
	if e = tx.Commit(); e != nil {
		b.Fatal(e)
	}
	b.StopTimer()
	if _, e = s.db.Exec("PRAGMA wal_checkpoint(TRUNCATE)"); e != nil {
		b.Fatal(e)
	}
	if e = s.db.QueryRow("PRAGMA page_count").Scan(&pages); e != nil {
		b.Fatal(e)
	}
	if e = s.db.QueryRow("PRAGMA page_size").Scan(&size); e != nil {
		b.Fatal(e)
	}
	if e = s.db.QueryRow("PRAGMA freelist_count").Scan(&free); e != nil {
		b.Fatal(e)
	}
	var n, logical int64
	if e = s.db.QueryRow("SELECT count(*),coalesce(sum(length(key_hash)+length(CAST(state AS BLOB))),0) FROM external_send_tombstone").Scan(&n, &logical); e != nil || n != int64(b.N) {
		b.Fatal(n, e)
	}
	tableBytes := (pages - before + 1) * size
	method := "page-growth plus existing empty root page"
	var statBytes int64
	if e = s.db.QueryRow("SELECT sum(pgsize) FROM dbstat WHERE name='external_send_tombstone'").Scan(&statBytes); e == nil && statBytes > 0 {
		tableBytes = statBytes
		method = "dbstat exact table pages"
	}
	var version string
	if e = s.db.QueryRow("SELECT sqlite_version()").Scan(&version); e != nil {
		b.Fatal(e)
	}
	sql, e := migrationFS.ReadFile("migrations/0085_external_send_result.sql")
	if e != nil {
		b.Fatal(e)
	}
	digest := sha256.Sum256(sql)
	out := map[string]any{"entries": n, "columns": []string{"key_hash", "state"}, "key_sha256_bytes": 32, "largest_terminal_utf8_bytes": len(externalsend.Sent), "logical_payload_bytes": logical, "logical_payload_bytes_per_entry": float64(logical) / float64(n), "table_bytes": tableBytes, "table_bytes_per_entry": float64(tableBytes) / float64(n), "million_estimate_bytes": float64(tableBytes) * 1000000 / float64(n), "page_size": size, "page_count_before": before, "page_count_after": pages, "freelist_after": free, "method": method, "sqlite_version": version, "migration_sha256": hex.EncodeToString(digest[:]), "default_capacity": externalsend.DefaultLimits().Total, "live_database": false, "full_application_size_claimed": false}
	if report := os.Getenv("DW_EXTERNAL_SEND_FOOTPRINT_REPORT"); report != "" {
		raw, _ := json.MarshalIndent(out, "", "  ")
		if e = os.WriteFile(report, append(raw, '\n'), 0o600); e != nil {
			b.Fatal(e)
		}
	}
	b.ReportMetric(float64(tableBytes)/float64(n), "bytes/tombstone")
	b.Logf("entries=%d logical=%dB table=%dB sqlite=%s method=%s; no plaintext identities", n, logical, tableBytes, version, method)
}
