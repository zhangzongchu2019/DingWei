package kbpoc

import (
	"context"
	"encoding/json"
	"github.com/zhangzongchu2019/dingwei/internal/datad"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

func TestK2AuditDedicatedPostgres(t *testing.T) {
	dsn, setup := os.Getenv("DATAD_TEST_PG_DSN"), os.Getenv("DATAD_TEST_PG_SETUP_DSN")
	if dsn == "" || setup == "" {
		t.Skip("dedicated K2 ephemeral PostgreSQL gate required")
	}
	for _, value := range []string{dsn, setup} {
		u, e := url.Parse(value)
		if e != nil || u.Hostname() != "127.0.0.1" || strings.TrimPrefix(u.Path, "/") != "dingwei_test_kb_k2" {
			t.Fatal("refuse non-dedicated PostgreSQL")
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	writer, e := datad.OpenPG(ctx, dsn)
	if e != nil {
		t.Fatal("dedicated audit writer unavailable")
	}
	defer writer.Close()
	reader, e := datad.OpenPG(ctx, setup)
	if e != nil {
		t.Fatal("dedicated audit verifier unavailable")
	}
	defer reader.Close()
	f := k2Setup(t)
	f.p.audit = DatadAudit{Store: writer}
	hits, e := f.p.Query(f.alpha, "needle", 5)
	if e != nil || len(hits) != 2 {
		t.Fatal("reliable query audit failed")
	}
	body, e := f.p.Fetch(f.alpha, hits[0].Source)
	if e != nil || body.Text == "" {
		t.Fatal("reliable fetch audit failed")
	}
	_, e = f.p.Fetch(f.beta, hits[0].Source)
	hidden(t, e)
	entries, e := reader.ListAudit(ctx, time.Time{}, 1000)
	if e != nil {
		t.Fatal("dedicated audit read failed")
	}
	counts := map[string]int{}
	for _, row := range entries {
		if row.Op != "kb.query" && row.Op != "kb.fetch" {
			continue
		}
		var a QueryAudit
		if json.Unmarshal(row.Detail, &a) != nil || a.QueryID == "" || a.Generation == "" || a.Enterprise != "fixture-enterprise" {
			t.Fatal("missing committed typed audit")
		}
		counts[a.Outcome]++
	}
	if counts["allowed"] != 2 || counts["denied"] != 1 {
		t.Fatal("query/fetch/denied audit not reliably committed")
	}
	if writer.Close() != nil {
		t.Fatal("audit fixture close")
	}
	result, e := f.p.Query(f.alpha, "needle", 5)
	hidden(t, e)
	if result != nil {
		t.Fatal("failed PostgreSQL audit returned content")
	}
	t.Log("K2_AUDIT_POSTGRES_COMMIT_AND_FAILURE_CLOSED; no credential values logged")
}
