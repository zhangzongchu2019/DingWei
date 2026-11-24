// Review-only migration executable. It imports each checkout's actual migration engines.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
	"github.com/zhangzongchu2019/dingwei/internal/store"
	"github.com/zhangzongchu2019/dingwei/internal/store/migrate"
	"os"
	"reflect"
	"time"
)

func must(e error) {
	if e != nil {
		panic(e)
	}
}
func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	path := os.Args[1]
	phase := os.Args[2]
	db, e := store.OpenSQLite(path)
	must(e)
	defer db.Close()
	must(db.Migrate(ctx))
	ac, e := repo.NewAccessCtx("r64bfixture", "migration")
	must(e)
	raw, e := repo.OpenSQLite(ctx, path)
	must(e)
	defer raw.Close()
	ledger := map[string]string{}
	rows, e := raw.Query(ctx, ac, "SELECT version,digest FROM schema_migrations ORDER BY version")
	must(e)
	for rows.Next() {
		var n, d string
		must(rows.Scan(&n, &d))
		ledger[n] = d
	}
	must(rows.Err())
	rows.Close()
	columns := map[string]bool{}
	rows, e = raw.Query(ctx, ac, "PRAGMA table_info(session_delivery)")
	must(e)
	for rows.Next() {
		var cid, nn, pk int
		var n, typ string
		var def any
		must(rows.Scan(&cid, &n, &typ, &nn, &def, &pk))
		columns[n] = true
	}
	must(rows.Err())
	rows.Close()
	d := model.SessionDelivery{ID: "r64b-probe-legacy", KeyID: "fixture-key", SessionName: "fixture-seat", Envelope: "{}", SourceAgentID: "fixture-source"}
	if phase == "fresh" || phase == "baseline" {
		must(db.EnqueueSessionDelivery(ctx, d))
	}
	got, e := db.GetSessionDelivery(ctx, d.ID)
	must(e)
	if got == nil || got.SourceAgentID != d.SourceAgentID {
		panic("legacy delivery was lost or rewritten")
	}
	if columns["fr1_operation_id"] && columns["target_agent_id"] {
		d.ID = "r64b-probe-both-fields"
		v := reflect.ValueOf(&d).Elem()
		for n, value := range map[string]string{"FR1OperationID": "fixture-operation", "TargetAgentID": "fixture-target"} {
			f := v.FieldByName(n)
			if !f.IsValid() {
				panic("integrated model missing " + n)
			}
			f.SetString(value)
		}
		must(db.EnqueueSessionDelivery(ctx, d))
		got, e = db.GetSessionDelivery(ctx, d.ID)
		must(e)
		v = reflect.ValueOf(got).Elem()
		for n, value := range map[string]string{"FR1OperationID": "fixture-operation", "TargetAgentID": "fixture-target"} {
			if v.FieldByName(n).String() != value {
				panic("integrated enqueue/scan lost " + n)
			}
		}
	}
	if phase == "fresh" || phase == "baseline" {
		must(db.UpsertAppConfig(ctx, "r64b-probe-canary", `{"preserve":"old-row"}`))
	}
	var canary string
	sqliteRow, e := raw.QueryRow(ctx, ac, "SELECT value_json FROM app_config WHERE key='r64b-probe-canary'")
	must(e)
	must(sqliteRow.Scan(&canary))
	if canary != `{"preserve":"old-row"}` {
		panic("sqlite canary changed")
	}
	pool, e := repo.OpenPG(ctx, os.Getenv("R64B_PROBE_DSN"))
	must(e)
	defer pool.Close()
	report, e := migrate.Migrate(ctx, pool, migrate.HubDomains())
	must(e)
	_, e = pool.Exec(ctx, ac, "CREATE TABLE IF NOT EXISTS r64b_probe_canary (id text primary key, value text not null)")
	must(e)
	if phase == "fresh" || phase == "baseline" {
		_, e = pool.Exec(ctx, ac, "INSERT INTO r64b_probe_canary(id,value) VALUES('one','old-row') ON CONFLICT DO NOTHING")
		must(e)
	}
	var pgcanary string
	row, e := pool.QueryRow(ctx, ac, "SELECT value FROM r64b_probe_canary WHERE id='one'")
	must(e)
	must(row.Scan(&pgcanary))
	if pgcanary != "old-row" {
		panic("pg canary changed")
	}
	pgledger := map[string]string{}
	pgrows, e := pool.Query(ctx, ac, "SELECT version,digest FROM schema_migrations ORDER BY version")
	must(e)
	for pgrows.Next() {
		var n, d string
		must(pgrows.Scan(&n, &d))
		pgledger[n] = d
	}
	must(pgrows.Err())
	pgrows.Close()
	result := map[string]any{"sqlite_ledger": ledger, "sqlite_count": len(ledger), "delivery_columns": columns, "pg_ledger": pgledger, "pg_count": len(pgledger), "pg_applied": report.Applied, "pg_skipped": report.Skipped, "both_fields_roundtrip": columns["fr1_operation_id"] && columns["target_agent_id"], "sqlite_canary": canary, "pg_canary": pgcanary}
	b, e := json.Marshal(result)
	must(e)
	fmt.Println(string(b))
}
