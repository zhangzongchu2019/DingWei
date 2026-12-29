package store_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/store"
)

// oldHubSchema 是「加那些列之前」的 Hub 表结构（只留这条读数用得上的几张表）。
const oldHubSchema = `
CREATE TABLE IF NOT EXISTS dw05_messages (
    msg_id              TEXT PRIMARY KEY,
    sender_principal    TEXT NOT NULL,
    recipient_principal TEXT NOT NULL,
    content_digest      TEXT NOT NULL,
    in_reply_to         TEXT NOT NULL DEFAULT '',
    accepted_at_ms      INTEGER NOT NULL,
    link_principal      TEXT NOT NULL DEFAULT '',
    link_device         TEXT NOT NULL DEFAULT '',
    auth_kind           TEXT NOT NULL DEFAULT '',
    auth_ref            TEXT NOT NULL DEFAULT '',
    auth_generation     INTEGER NOT NULL DEFAULT 0,
    frozen_digest       TEXT NOT NULL DEFAULT '',
    body                BLOB NOT NULL DEFAULT x'',
    failed              INTEGER NOT NULL DEFAULT 0,
    fail_reason         TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS dw05_ledger_events (
    recipient_principal TEXT NOT NULL,
    msg_id              TEXT NOT NULL,
    seq                 INTEGER NOT NULL,
    kind                TEXT NOT NULL,
    device_id           TEXT NOT NULL DEFAULT '',
    agent_id            TEXT NOT NULL DEFAULT '',
    outcome             TEXT NOT NULL DEFAULT '',
    detail              TEXT NOT NULL DEFAULT '',
    at_ms               INTEGER NOT NULL,
    PRIMARY KEY (recipient_principal, msg_id, seq)
);
CREATE TABLE IF NOT EXISTS dw05_handoff_claims (
    recipient_principal TEXT NOT NULL,
    msg_id              TEXT NOT NULL,
    device_id           TEXT NOT NULL,
    claimed_ms          INTEGER NOT NULL,
    PRIMARY KEY (recipient_principal, msg_id)
);
`

// TestR11_OldDatabaseGetsMigrated 核要害：
// 旧库重开之后，那些后来加上去的**列**必须补齐，受理那一路不能因此失败。
func TestR11_OldDatabaseGetsMigrated(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "old-hub.db")

	// 先造一个「旧版」库：表在，但新列都没有。
	old, err := store.OpenRaw(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := old.Exec(ctx, oldHubSchema); err != nil {
		t.Fatal(err)
	}
	// 旧库里本来就有数据——迁移不得把它丢掉。
	if _, err := old.Exec(ctx, `
        INSERT INTO dw05_ledger_events(recipient_principal, msg_id, seq, kind, at_ms)
        VALUES ('ou_old', 'm-old', 1, 'submission', 1)`); err != nil {
		t.Fatal(err)
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}

	// 按当前这一版重开：应当自动补列。
	db, err := store.OpenRole(ctx, path, store.RoleHub)
	if err != nil {
		t.Fatalf("目标断言失败: 旧库重开失败: %v", err)
	}
	defer db.Close()

	// 那几列必须在，而且写得进去。
	if _, err := db.Exec(ctx, `
        INSERT INTO dw05_ledger_events(recipient_principal, msg_id, seq, kind,
            outcome, detail, reason, attempt_id, at_ms)
        VALUES ('ou_new', 'm-new', 1, 'submission', 'pending', 'd', 'r', 'rc-1', 2)`); err != nil {
		t.Fatalf("目标断言失败: 旧库补列之后仍然写不进 attempt_id／reason: %v", err)
	}
	// 旧数据还在。
	row, err := db.QueryRow(ctx,
		`SELECT count(*) FROM dw05_ledger_events WHERE msg_id = 'm-old'`)
	if err != nil {
		t.Fatal(err)
	}
	var n int
	if err := row.Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("目标断言失败: 迁移把旧数据弄丢了（剩 %d 行）", n)
	}
	// 版本号写上了。
	row, err = db.QueryRow(ctx, `SELECT version FROM dw05_schema_version WHERE id = 1`)
	if err != nil {
		t.Fatal(err)
	}
	var v int
	if err := row.Scan(&v); err != nil {
		t.Fatal(err)
	}
	if v != store.SchemaVersion {
		t.Fatalf("版本号应为 %d，实为 %d", store.SchemaVersion, v)
	}
}

// TestR11_MigrationIsIdempotent 核幂等：同一个库连开两次不出错。
func TestR11_MigrationIsIdempotent(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "twice.db")
	for i := 0; i < 2; i++ {
		db, err := store.OpenRole(ctx, path, store.RoleHub)
		if err != nil {
			t.Fatalf("第 %d 次开库失败: %v", i+1, err)
		}
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

// TestR12_NewerDatabaseIsNotDowngraded 核那条新发现：
// 比本版更新的库，版本号**不得被写回**。
//
// 🔴 这是降级标记，比漏迁移更坏：写回之后下一次打开会按「从 2 往上补」再跑一遍，
// 而 3 到 7 之间那些迁移这一版压根不认识，于是库被当成旧库反复处置。
func TestR12_NewerDatabaseIsNotDowngraded(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "newer.db")

	// 先按当前这一版建好，再把版本号手工推到 7（模拟一个更新的版本写过它）。
	db, err := store.OpenRole(ctx, path, store.RoleHub)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx,
		`UPDATE dw05_schema_version SET version = 7 WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	// 本版再打开：要么拒绝、要么保留原版本，**不许写回**。
	again, err := store.OpenRole(ctx, path, store.RoleHub)
	if err == nil {
		defer again.Close()
		row, qerr := again.QueryRow(ctx,
			`SELECT version FROM dw05_schema_version WHERE id = 1`)
		if qerr != nil {
			t.Fatal(qerr)
		}
		var v int
		if serr := row.Scan(&v); serr != nil {
			t.Fatal(serr)
		}
		if v < 7 {
			t.Fatalf("目标断言失败: version=7 被写回了 %d——那是降级标记", v)
		}
		return
	}
	// 拒绝打开这一路同样可以，但原因要说清楚，而且**库里的版本号不许被动过**。
	if !errors.Is(err, store.ErrSchemaTooNew) {
		t.Fatalf("拒绝打开时要给出可排查的原因，实为 %v", err)
	}
	probe, perr := store.OpenRaw(ctx, path)
	if perr != nil {
		t.Fatal(perr)
	}
	defer probe.Close()
	row, qerr := probe.QueryRow(ctx, `SELECT version FROM dw05_schema_version WHERE id = 1`)
	if qerr != nil {
		t.Fatal(qerr)
	}
	var v int
	if serr := row.Scan(&v); serr != nil {
		t.Fatal(serr)
	}
	if v != 7 {
		t.Fatalf("目标断言失败: 拒绝打开之后版本号仍被改成了 %d", v)
	}
}

// TestR13_RefusalLeavesSchemaAndVersionUntouched 核那条要害：
// 「拒绝打开」之后，**schema 与版本都不得被动过**。
func TestR13_RefusalLeavesSchemaAndVersionUntouched(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "too-new.db")

	// 造一个**只有版本表**的更新库：version=7，别的表一张都没有。
	raw, err := store.OpenRaw(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(ctx, `
        CREATE TABLE dw05_schema_version (
            id INTEGER PRIMARY KEY CHECK (id = 1), version INTEGER NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(ctx,
		`INSERT INTO dw05_schema_version(id, version) VALUES (1, 7)`); err != nil {
		t.Fatal(err)
	}
	before := tableNames(t, ctx, raw)
	if err := raw.Close(); err != nil {
		t.Fatal(err)
	}

	// 本版打开：必须拒，而且**一张表都不许新建**。
	db, err := store.OpenRole(ctx, path, store.RoleHub)
	if err == nil {
		db.Close()
		t.Fatal("目标断言失败: 比本版新的库竟被打开了")
	}
	if !errors.Is(err, store.ErrSchemaTooNew) {
		t.Fatalf("拒绝原因要可排查，实为 %v", err)
	}

	probe, err := store.OpenRaw(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer probe.Close()
	after := tableNames(t, ctx, probe)
	if len(after) != len(before) {
		t.Fatalf("目标断言失败: 拒绝之前已经跑过 DDL——表从 %v 变成了 %v",
			before, after)
	}
	row, err := probe.QueryRow(ctx, `SELECT version FROM dw05_schema_version WHERE id = 1`)
	if err != nil {
		t.Fatal(err)
	}
	var v int
	if err := row.Scan(&v); err != nil {
		t.Fatal(err)
	}
	if v != 7 {
		t.Fatalf("目标断言失败: 拒绝之后版本号被改成了 %d", v)
	}
}

// tableNames 列出库里现有的表名。
func tableNames(t *testing.T, ctx context.Context, db *store.DB) []string {
	t.Helper()
	rows, err := db.Query(ctx,
		`SELECT name FROM sqlite_master WHERE type='table' ORDER BY name`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatal(err)
		}
		out = append(out, n)
	}
	return out
}
