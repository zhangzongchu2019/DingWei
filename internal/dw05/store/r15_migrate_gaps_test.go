package store_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/store"
)

// 🔴 这两条原先只在全量变异里顺带覆盖，没有专属用例。

// migratedColumns 回出这张表上那几列在不在。
func migratedColumns(t *testing.T, ctx context.Context, db *store.DB,
	table string, cols ...string) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	for _, c := range cols {
		rows, err := db.Query(ctx, `SELECT `+c+` FROM `+table+` LIMIT 0`)
		if err != nil {
			out[c] = false
			continue
		}
		_ = rows.Close()
		out[c] = true
	}
	return out
}

// TestR15_InterruptedMigrationRecoversOnReopen 核第 15 条：
// 迁移**跑到一半被打断**之后重开，必须补齐，而且旧数据一行不丢。
//
// 做法：先造一个旧库、把版本号写成 1（表示「迁移还没跑完」），再手工只补上
// v2 那批列里的**一列**——这就是一次被打断的迁移留下的现场。
func TestR15_InterruptedMigrationRecoversOnReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "interrupted-hub.db")

	old, err := store.OpenRaw(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := old.Exec(ctx, oldHubSchema); err != nil {
		t.Fatal(err)
	}
	if _, err := old.Exec(ctx, `
        INSERT INTO dw05_ledger_events(recipient_principal, msg_id, seq, kind, at_ms)
        VALUES ('ou_mid', 'm-mid', 1, 'submission', 7)`); err != nil {
		t.Fatal(err)
	}
	// 半截现场：reason 补上了、attempt_id 还没补，版本号停在 1。
	if _, err := old.Exec(ctx,
		`ALTER TABLE dw05_ledger_events ADD COLUMN reason TEXT NOT NULL DEFAULT ''`); err != nil {
		t.Fatal(err)
	}
	if _, err := old.Exec(ctx, `
        CREATE TABLE IF NOT EXISTS dw05_schema_version (
            id INTEGER PRIMARY KEY CHECK (id = 1), version INTEGER NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	if _, err := old.Exec(ctx,
		`INSERT INTO dw05_schema_version(id, version) VALUES (1, 1)`); err != nil {
		t.Fatal(err)
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}

	db, err := store.OpenRole(ctx, path, store.RoleHub)
	if err != nil {
		t.Fatalf("[DW05-MUT-T-R15Mb] 目标断言失败: 迁移中断之后重开失败: %v", err)
	}
	defer func() { _ = db.Close() }()

	have := migratedColumns(t, ctx, db, "dw05_ledger_events", "reason", "attempt_id")
	for col, ok := range have {
		if !ok {
			t.Fatalf("[DW05-MUT-T-R15M] 目标断言失败: 重开之后 %s 这一列仍然缺着——"+
				"被打断的迁移没有接着补完", col)
		}
	}
	var v int
	row, err := db.QueryRow(ctx, `SELECT version FROM dw05_schema_version WHERE id = 1`)
	if err != nil {
		t.Fatal(err)
	}
	if err := row.Scan(&v); err != nil {
		t.Fatal(err)
	}
	if v != store.SchemaVersion {
		t.Fatalf("目标断言失败: 补完之后版本号应为 %d，实为 %d", store.SchemaVersion, v)
	}
	// 旧数据一行不丢。
	var n int
	row, err = db.QueryRow(ctx,
		`SELECT count(*) FROM dw05_ledger_events WHERE msg_id = 'm-mid'`)
	if err != nil {
		t.Fatal(err)
	}
	if err := row.Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("目标断言失败: 迁移把旧数据弄丢了（剩 %d 行）", n)
	}
}

// TestR15_HalfAppliedV3DatabaseIsCompleted 核第 17 条：
// **v2 半库**——v3 那批补丁只跑了一半的库——重开之后要补齐，数据不丢。
func TestR15_HalfAppliedV3DatabaseIsCompleted(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "half-v3-bridge.db")

	// 先按当前这一版开一次，拿到完整结构，再退回「v2 半库」的现场。
	full, err := store.OpenRole(ctx, path, store.RoleBridge)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := full.Exec(ctx, `
        INSERT INTO dw05_local_devices(machine_id, principal, device_id,
            basis, evidence_ms, registered_ms)
        VALUES ('machine-1', 'ou_half', 'dev-half', 'history', 11, 12)`); err != nil {
		t.Fatal(err)
	}
	if err := full.Close(); err != nil {
		t.Fatal(err)
	}

	// 造半库：版本号退回 2，并把 v3 那批列里的两列删掉（只留 basis）。
	raw, err := store.OpenRaw(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		`ALTER TABLE dw05_local_devices DROP COLUMN evidence_ms`,
		`ALTER TABLE dw05_local_devices DROP COLUMN registered_ms`,
		`UPDATE dw05_schema_version SET version = 2 WHERE id = 1`,
	} {
		if _, err := raw.Exec(ctx, stmt); err != nil {
			t.Fatalf("造半库现场失败（%s）: %v", stmt, err)
		}
	}
	if err := raw.Close(); err != nil {
		t.Fatal(err)
	}

	db, err := store.OpenRole(ctx, path, store.RoleBridge)
	if err != nil {
		t.Fatalf("[DW05-MUT-T-R15Vb] 目标断言失败: v2 半库重开失败: %v", err)
	}
	defer func() { _ = db.Close() }()

	have := migratedColumns(t, ctx, db, "dw05_local_devices",
		"basis", "evidence_ms", "registered_ms")
	for col, ok := range have {
		if !ok {
			t.Fatalf("[DW05-MUT-T-R15V] 目标断言失败: v2 半库重开之后 %s 仍然缺着", col)
		}
	}
	// 半库里原有的那一行不丢，basis 也还在。
	row, err := db.QueryRow(ctx, `
        SELECT basis FROM dw05_local_devices WHERE device_id = 'dev-half'`)
	if err != nil {
		t.Fatal(err)
	}
	var basis string
	if err := row.Scan(&basis); err != nil {
		t.Fatalf("目标断言失败: 半库里原有的那一行丢了: %v", err)
	}
	if basis != "history" {
		t.Fatalf("目标断言失败: 原有那一行的 basis 被改写成了 %q", basis)
	}
}
