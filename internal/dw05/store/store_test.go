package store_test

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/store"
)

func open(t *testing.T, role store.Role) *store.DB {
	t.Helper()
	db, err := store.OpenRole(context.Background(),
		filepath.Join(t.TempDir(), role.String()+".db"), role)
	if err != nil {
		t.Fatalf("开库: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestWALAndSynchronousBaseline(t *testing.T) {
	ctx := context.Background()
	db := open(t, store.RoleHub)

	mode, err := db.JournalMode(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.EqualFold(mode, "wal") {
		t.Fatalf("journal 模式应为 WAL，实为 %q", mode)
	}
	sync, err := db.Synchronous(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if sync != "1" { // 1 == NORMAL
		t.Fatalf("synchronous 常态应为 NORMAL(1)，实为 %q", sync)
	}
}

// TestFullDurabilityIsScopedToTheTransaction 核「外发结果事务升 FULL，
// 事务结束后恢复 NORMAL」。
//
// 🔴 恢复这一步不得依赖回调的返回值：一次失败的外发事务会把整个库永久留在
// FULL 档上。所以成功与失败两条路径都要核。
func TestFullDurabilityIsScopedToTheTransaction(t *testing.T) {
	ctx := context.Background()
	db := open(t, store.RoleHub)

	var inside string
	if err := db.InTx(ctx, store.Full, func(tx store.Tx) error {
		return tx.QueryRow(ctx, "PRAGMA synchronous").Scan(&inside)
	}); err != nil {
		t.Fatal(err)
	}
	if inside != "2" { // 2 == FULL
		t.Fatalf("外发结果事务期间应为 FULL(2)，实为 %q", inside)
	}
	// 常态连接自始至终都是 NORMAL：外发结果走的是另一条连接，
	// 常态档压根没被动过（这正是去掉「升档—恢复」两步之后的性质）。
	after, err := db.Synchronous(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if after != "1" {
		t.Fatalf("常态连接应始终是 NORMAL(1)，实为 %q", after)
	}
	full, err := db.FullSynchronous(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if full != "2" {
		t.Fatalf("外发结果专用连接应始终是 FULL(2)，实为 %q", full)
	}

	// 失败的那一条路径同样要恢复。
	boom := errors.New("故意失败")
	if err := db.InTx(ctx, store.Full, func(store.Tx) error { return boom }); !errors.Is(err, boom) {
		t.Fatalf("回调的错误应原样传出: %v", err)
	}
	after, err = db.Synchronous(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if after != "1" {
		t.Fatalf("失败的外发事务之后常态连接仍应是 NORMAL(1)，实为 %q", after)
	}
	full, err = db.FullSynchronous(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if full != "2" {
		t.Fatalf("失败的外发事务之后专用连接仍应是 FULL(2)，实为 %q", full)
	}
}

// TestRoleTablesAreDisjoint 核 DW05-AD-001-S02 的落点：
// Hub 库里**根本没有**路由规则表，bridge 库里没有投递账本。
func TestRoleTablesAreDisjoint(t *testing.T) {
	ctx := context.Background()
	hub := open(t, store.RoleHub)
	br := open(t, store.RoleBridge)

	cases := []struct {
		db    *store.DB
		table string
		want  bool
	}{
		{hub, "dw05_messages", true},
		{hub, "dw05_enqueue_receipts", true},
		{hub, "dw05_handoff_receipts", true},
		{hub, "dw05_route_rules", false},
		{hub, "dw05_inbox", false},
		{br, "dw05_route_rules", true},
		{br, "dw05_inbox", true},
		{br, "dw05_messages", false},
		{br, "dw05_handoff_receipts", false},
	}
	for _, c := range cases {
		got, err := c.db.HasTable(ctx, c.table)
		if err != nil {
			t.Fatal(err)
		}
		if got != c.want {
			t.Fatalf("表 %s 在 %s 库里应 present=%v，实为 %v",
				c.table, c.db.Path(), c.want, got)
		}
	}
}

// TestNoProductionTablesTouched 核隔离约定：0.5 的库里只有 dw05_ 前缀的表。
func TestNoProductionTablesTouched(t *testing.T) {
	ctx := context.Background()
	for _, role := range []store.Role{store.RoleHub, store.RoleBridge} {
		db := open(t, role)
		rows, err := db.Query(ctx,
			`SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'`)
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		for rows.Next() {
			var n string
			if err := rows.Scan(&n); err != nil {
				rows.Close()
				t.Fatal(err)
			}
			names = append(names, n)
		}
		rows.Close()
		if len(names) == 0 {
			t.Fatalf("%s 库里一张表都没有", role)
		}
		for _, n := range names {
			if !strings.HasPrefix(n, "dw05_") {
				t.Fatalf("%s 库里出现了非 dw05_ 前缀的表: %q", role, n)
			}
		}
	}
}

// TestOpenRejectsBadPath 核开库的错误路径。
func TestOpenRejectsBadPath(t *testing.T) {
	ctx := context.Background()
	_, err := store.OpenRole(ctx, filepath.Join(t.TempDir(), "nope", "deep", "x.db"),
		store.RoleHub)
	if err == nil {
		t.Fatal("父目录不存在时应报错而不是默默建目录")
	}
}
