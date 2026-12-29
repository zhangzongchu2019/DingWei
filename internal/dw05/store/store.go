// Package store 是 0.5 的嵌入式 SQLite 底座。
//
// 只做三件事：开库（WAL、synchronous 常态 NORMAL）、建表、把事务分成常态与
// 「外发结果」两档。两档各走各的连接，档位钉在 DSN 里，不在运行时切换。
// 它不认识任何业务语义。
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"sync/atomic"

	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

// Durability 是一次写事务的持久化档位。
type Durability int

const (
	Normal Durability = iota
	// Full 给「外发结果」用：走 synchronous=FULL 的专用连接。
	// 外发结果一旦回给了对端就收不回来，所以它必须先真的落到盘上。
	Full
)

// accessOrg 与 accessPrincipal 是 0.5 在 internal/repo 双轴上下文里的取值。
//
// 0.5 的隔离轴是「人」（收件主体），不是企业；但 repo.NewAccessCtx 要求两轴
// 都非空。这里给一个固定的库级取值：它只是让仓储包的闸口过得去，
// 🔴 MUST NOT 被读成「0.5 已做租户隔离」——0.5 的 schema 里没有租户列。
const (
	accessOrg       = "dw05"
	accessPrincipal = "dw05-hub"
)

// DB 是 0.5 的库句柄。裸 *sql.DB 不在这里，也不从这里出去。
//
// 两条连接，不是一条：
//
//   - pool 是常态连接，DSN 里钉死 synchronous=NORMAL；
//   - fullPool 是**外发结果专用**连接，DSN 里钉死 synchronous=FULL。
type DB struct {
	pool     *repo.Pool
	fullPool *repo.Pool
	acc      repo.AccessCtx
	path     string

	// —— 用量计数（产品侧的度量面，不是测试钩子）——
	readTxN  atomic.Int64
	writeTxN atomic.Int64
	plainQ   atomic.Int64
}

// ReadTxCount 是开过多少次只读事务。
func (d *DB) ReadTxCount() int64 { return d.readTxN.Load() }

// WriteTxCount 是开过多少次写事务（含外发结果那一档）。
func (d *DB) WriteTxCount() int64 { return d.writeTxN.Load() }

// PlainQueryCount 是**不在事务里**的那些读写次数（含 PRAGMA 这类诊断查询）。
//
// 🔴 一次取快照期间它必须纹丝不动：动了就说明有一处读落在了别的快照上。
func (d *DB) PlainQueryCount() int64 { return d.plainQ.Load() }

//  1. 计的是**尝试次数，不是成功次数**——一个回滚掉的事务照样被计一次；
//  2. 它们是**这个库实例的全局量**，不按消息、不按调用方分。多并发下
//     MUST NOT 把差值解读成「某一条消息用了几个事务」：别人同时在跑的事务
//     也落在同一个计数里。单条消息的证据只有在「这段时间里只有这一条在跑」
//     时才成立（判据用例都是这么构造的）。

// Open 打开（必要时创建）0.5 的 Hub 库并建 Hub 那套表。
// 要开 bridge 侧的本地库用 OpenRole。
func Open(ctx context.Context, path string) (*DB, error) {
	return OpenRole(ctx, path, RoleHub)
}

// openRaw 只开库、不建任何表。
//
// path 是库文件路径。开两条连接：常态档一条、外发结果专用 FULL 一条，
// 各自都是单连接上限。0.5 起步形态就是单进程单库，按用途分连接既省掉了
// 运行时切档的窗口，也让「哪一笔走了哪一档」在连接层面就是确定的。
func openRaw(ctx context.Context, path string) (*DB, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("dw05/store: 解析库路径: %w", err)
	}
	acc, err := repo.NewAccessCtx(accessOrg, accessPrincipal)
	if err != nil {
		return nil, fmt.Errorf("dw05/store: 构造访问上下文: %w", err)
	}
	dsn := func(sync string) string {
		return fmt.Sprintf(
			"file:%s?_pragma=journal_mode(WAL)&_pragma=synchronous(%s)"+
				"&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)",
			filepath.ToSlash(abs), sync)
	}
	pool, err := repo.OpenSQLite(ctx, dsn("NORMAL"),
		repo.MaxOpenConns(1), repo.MaxIdleConns(1))
	if err != nil {
		return nil, fmt.Errorf("dw05/store: 开库: %w", err)
	}
	// 🔴 专用 FULL 连接：档位写在 DSN 里，谁也改不动它。
	// 单连接上限保证同一时刻只有一个外发结果事务在跑，次序清楚。
	fullPool, err := repo.OpenSQLite(ctx, dsn("FULL"),
		repo.MaxOpenConns(1), repo.MaxIdleConns(1))
	if err != nil {
		_ = pool.Close()
		return nil, fmt.Errorf("dw05/store: 开外发结果专用连接: %w", err)
	}
	return &DB{pool: pool, fullPool: fullPool, acc: acc, path: abs}, nil
}

// Path 返回库文件的绝对路径（排错与证据用）。
func (d *DB) Path() string { return d.path }

// Close 关闭库的两条连接。
func (d *DB) Close() error {
	e1 := d.fullPool.Close()
	e2 := d.pool.Close()
	if e2 != nil {
		return e2
	}
	return e1
}

// JournalMode 读回当前的 journal 模式，供判据断言 WAL 真的生效。
func (d *DB) JournalMode(ctx context.Context) (string, error) {
	return d.scalar(ctx, "PRAGMA journal_mode")
}

// Synchronous 读回当前的 synchronous 档位（0=OFF 1=NORMAL 2=FULL 3=EXTRA）。
func (d *DB) Synchronous(ctx context.Context) (string, error) {
	return d.scalar(ctx, "PRAGMA synchronous")
}

func (d *DB) scalar(ctx context.Context, query string) (string, error) {
	d.plainQ.Add(1)
	row, err := d.pool.QueryRow(ctx, d.acc, query)
	if err != nil {
		return "", err
	}
	var out string
	if err := row.Scan(&out); err != nil {
		return "", err
	}
	return out, nil
}

// Query 是只读查询面。
func (d *DB) Query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	d.plainQ.Add(1)
	return d.pool.Query(ctx, d.acc, query, args...)
}

// QueryRow 是单行只读查询面。
func (d *DB) QueryRow(ctx context.Context, query string, args ...any) (*sql.Row, error) {
	d.plainQ.Add(1)
	return d.pool.QueryRow(ctx, d.acc, query, args...)
}

// Exec 是不带事务的单句写面。只给建表与一次性维护用。
func (d *DB) Exec(ctx context.Context, query string, args ...any) (sql.Result, error) {
	d.plainQ.Add(1)
	return d.pool.Exec(ctx, d.acc, query, args...)
}

// Tx 是事务句柄的薄包装。
type Tx struct{ inner repo.Tx }

// Exec 在事务里执行一句写。
func (t Tx) Exec(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return t.inner.Exec(ctx, query, args...)
}

// Query 在事务里查多行。
func (t Tx) Query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return t.inner.Query(ctx, query, args...)
}

// QueryRow 在事务里查单行。
func (t Tx) QueryRow(ctx context.Context, query string, args ...any) *sql.Row {
	return t.inner.QueryRow(ctx, query, args...)
}

// Queryer 是「一次读要落在哪个查询面上」这件事的抽象。
//
// store.Tx 实现它。测试可以装饰真实的事务查询面（例如在首次 Scan 之后暂停），
// 观察到的仍是产品那一份实现。
type Queryer interface {
	Query(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRow(ctx context.Context, query string, args ...any) *sql.Row
}

// 断言 Tx 满足 Queryer。
var _ Queryer = Tx{}

// InReadTx 在一个**只读事务**里跑 fn，fn 看到的是一个一致的库快照。
//
// WAL 下读事务与写事务互不阻塞：这里要的不是互斥，而是「这几处读看到的是
// 同一个时间点」。
func (d *DB) InReadTx(ctx context.Context, fn func(Queryer) error) error {
	d.readTxN.Add(1)
	return d.pool.InTx(ctx, d.acc, &sql.TxOptions{ReadOnly: true}, func(x repo.Tx) error {
		return fn(Tx{inner: x})
	})
}

// InTx 以回调形态跑一个事务。fn 返回错误即回滚。
//
// dur 为 Full 时走外发结果专用连接，那条连接的 synchronous 从开库起就是 FULL、
// 到关库为止不变。所以这里**没有**升档与恢复这两步——它们正是并发下兑现不了
// FULL 承诺的那个窗口。
func (d *DB) InTx(ctx context.Context, dur Durability, fn func(Tx) error) error {
	d.writeTxN.Add(1)
	pool := d.pool
	if dur == Full {
		// 🔴 走专用连接，不做任何 PRAGMA 切换。切换那条路在并发下兑现不了
		// （见 DB 的注释与 r7_full_test.go 的 320 并发读数）。
		pool = d.fullPool
	}
	return pool.InTx(ctx, d.acc, nil, func(x repo.Tx) error { return fn(Tx{inner: x}) })
}

// FullSynchronous 读回**外发结果专用连接**上的 synchronous 档位。
//
// 判据要的是「那条连接上确实是 FULL」，所以这个读数必须从它身上取，
// 不能从常态连接上取。
func (d *DB) FullSynchronous(ctx context.Context) (string, error) {
	d.plainQ.Add(1)
	row, err := d.fullPool.QueryRow(ctx, d.acc, "PRAGMA synchronous")
	if err != nil {
		return "", err
	}
	var out string
	if err := row.Scan(&out); err != nil {
		return "", err
	}
	return out, nil
}

// ErrConflict 是「同键异内容」一类的冲突，调用方要把它回报给发送方而不是
// 当成重复静默丢弃。
var ErrConflict = errors.New("dw05: 同键异内容冲突")

// ErrNotFound 表示按键查不到记录。它与「查询不可达」是两件事，
// 🔴 调用方 MUST NOT 把两者混为一谈（见 ledger 的对账三分支）。
var ErrNotFound = errors.New("dw05: 记录不存在")
