package migrate

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/store/pgtest"
)

func TestL03Migration0126IsAdditiveAndOldLedgerReadable(t *testing.T) {
	ctx := context.Background()
	pool := testSchema(t, pgtest.DSN(t))
	entries, err := LedgerInDomains(HubDomains())
	if err != nil {
		t.Fatal(err)
	}
	var previous []Entry
	var ddl string
	for _, entry := range entries {
		if entry.Name == "0126_extconsole_session.sql" {
			ddl = entry.Body
		} else {
			previous = append(previous, entry)
		}
	}
	if ddl == "" || len(previous) != 27 {
		t.Fatal("L03_MIGRATION_LEDGER_EXPLICIT_ENTRY")
	}
	if _, err = MigrateEntries(ctx, pool, previous, nil); err != nil {
		t.Fatal(err)
	}
	before := ledgerRows(t, pool)
	oldTables := baseTables(t, pool, schemaOf(t, pool))
	only := map[string]bool{}
	for _, name := range oldTables {
		only[name] = true
	}
	oldShape := shapeDump(t, pool, schemaOf(t, pool), only)
	report, err := Migrate(ctx, pool, HubDomains())
	if err != nil || len(report.Applied) != 1 || report.Applied[0] != "0126_extconsole_session.sql" {
		t.Fatal("L03_ONLY_NEW_MIGRATION_APPLIED", report, err)
	}
	after := ledgerRows(t, pool)
	for name, entry := range before {
		if after[name].digest != entry.digest || !after[name].appliedAt.Equal(entry.appliedAt) {
			t.Fatal("L03_PRIOR_LEDGER_BYTES_IMMUTABLE", name)
		}
	}
	if shapeDump(t, pool, schemaOf(t, pool), only) != oldShape {
		t.Fatal("L03_EXISTING_TABLES_UNCHANGED")
	}
	newTables := baseTables(t, pool, schemaOf(t, pool))
	if len(newTables) != len(oldTables)+1 {
		t.Fatal("L03_ONLY_ONE_NEW_TABLE")
	}
	clean := ""
	for _, line := range strings.Split(ddl, "\n") {
		clean += strings.SplitN(line, "--", 2)[0] + "\n"
	}
	for _, statement := range strings.Split(clean, ";") {
		statement = strings.TrimSpace(statement)
		if statement != "" && !strings.HasPrefix(statement, "CREATE TABLE np_extconsole_session (") && !strings.HasPrefix(statement, "CREATE INDEX np_extconsole_session_") {
			t.Fatal("L03_DDL_CREATE_ONLY", statement)
		}
	}
	// The ledger implementation itself is unchanged from the parent binary. Feed
	// exactly the prior binary's embedded set: it must not drop/rewrite the new row.
	oldReport, err := MigrateEntries(ctx, pool, previous, nil)
	if err != nil || len(oldReport.Applied) != 0 || len(oldReport.Skipped) != 27 {
		t.Fatal("L03_OLD_LEDGER_READABLE_AFTER_ADDITIVE_MIGRATION", oldReport, err)
	}
	if ledgerRows(t, pool)["0126_extconsole_session.sql"].digest != after["0126_extconsole_session.sql"].digest {
		t.Fatal("L03_OLD_LEDGER_MUST_KEEP_NEW_ENTRY")
	}
}

func TestL03Migration0126TTLAndRevocationShape(t *testing.T) {
	ctx := context.Background()
	pool := testSchema(t, pgtest.DSN(t))
	if _, err := Migrate(ctx, pool, HubDomains()); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	for _, q := range []string{
		`INSERT INTO np_user(user_id_lc,user_id,short_name,short_name_lc,type,state,created_at) VALUES('owner','owner','owner','owner','member','active',$1)`,
		`INSERT INTO np_external_principal(id,provider,tenant_key,issuer,subject,display_name,owner_lc,created_at) VALUES('p','feishu','team','app','subject','Test','owner',$1)`,
		`INSERT INTO np_agent(id,owner_lc,name,name_lc,origin,state,created_at) VALUES('s','owner','lite','lite','external','active',$1)`,
		`INSERT INTO np_extseat(agent_id,principal_id,short_name,ag_code,ag_generation,created_at) VALUES('s','p','lite',NULL,NULL,$1)`,
	} {
		if _, err := pool.Exec(ctx, testCtx(t), q, now); err != nil {
			t.Fatal(err)
		}
	}
	query := `INSERT INTO np_extconsole_session(session_hash,principal_id,seat_id,auth_generation,ag_generation,created_at,expires_at,revoked_at) VALUES($1,'p','s',1,0,$2,$3,$4)`
	if _, err := pool.Exec(ctx, testCtx(t), query, strings.Repeat("a", 64), now, now.Add(12*time.Hour), nil); err != nil {
		t.Fatal("valid 12h session", err)
	}
	for _, item := range []struct {
		name    string
		expiry  time.Time
		revoked any
	}{{"over12h", now.Add(12*time.Hour + time.Microsecond), nil}, {"zeroTTL", now, nil}, {"earlyRevocation", now.Add(time.Hour), now.Add(-time.Microsecond)}} {
		t.Run(item.name, func(t *testing.T) {
			_, err := pool.Exec(ctx, testCtx(t), query, strings.Repeat("b", 64), now, item.expiry, item.revoked)
			if err == nil || !strings.Contains(err.Error(), "23514") {
				t.Fatal("L03_TTL_AND_REVOCATION_DATABASE_CONSTRAINT", err)
			}
		})
	}
	var tokenColumns int
	row, err := pool.QueryRow(ctx, testCtx(t), `SELECT count(*) FROM information_schema.columns WHERE table_schema=current_schema() AND table_name='np_extconsole_session' AND column_name IN ('token','access_token','bearer','refresh_token')`)
	if err != nil {
		t.Fatal(err)
	}
	if err = row.Scan(&tokenColumns); err != nil || tokenColumns != 0 {
		t.Fatal("L03_SESSION_TABLE_HAS_NO_BEARER", err)
	}
}
