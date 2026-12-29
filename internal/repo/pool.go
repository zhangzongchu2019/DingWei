package repo

import (
	"context"
	"database/sql"
	"errors"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // pgx database/sql 驱动
	_ "modernc.org/sqlite"             // sqlite database/sql 驱动
)

// Pool 持有裸库句柄。
//
// 🔴 db 字段未导出,且本包【没有任何函数返回 *sql.DB / *sql.Tx】。
type Pool struct {
	db *sql.DB
}

// OpenPG 是本仓【唯一】允许出现 sql.Open 的地方之一(另见同包其它 Open*)。
//
// opts 与 OpenSQLite 同一套(Option／PoolTuner),故收编与并发语义的表达能力两侧一致。
func OpenPG(ctx context.Context, dsn string, opts ...Option) (*Pool, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	for _, o := range opts {
		o(tuner{db: db})
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Pool{db: db}, nil
}

// Close 关闭池。
func (p *Pool) Close() error { return p.db.Close() }

// Ping 健康检查:本就无租户语义,故要求显式 SystemCtx,不接受零值。
func (p *Pool) Ping(ctx context.Context, t AccessCtx) error {
	if err := t.check(); err != nil {
		return err
	}
	return p.db.PingContext(ctx)
}

// Exec / Query / QueryRow 是受控查询面。
func (p *Pool) Exec(ctx context.Context, t AccessCtx, query string, args ...any) (sql.Result, error) {
	if err := t.check(); err != nil {
		return nil, err
	}
	return p.db.ExecContext(ctx, query, args...)
}

func (p *Pool) Query(ctx context.Context, t AccessCtx, query string, args ...any) (*sql.Rows, error) {
	if err := t.check(); err != nil {
		return nil, err
	}
	return p.db.QueryContext(ctx, query, args...)
}

func (p *Pool) QueryRow(ctx context.Context, t AccessCtx, query string, args ...any) (*sql.Row, error) {
	if err := t.check(); err != nil {
		return nil, err
	}
	return p.db.QueryRowContext(ctx, query, args...), nil
}

// Tx 事务包装:同样不把 *sql.Tx 交出去。
type Tx struct {
	tx *sql.Tx
	t  AccessCtx
}

func (x Tx) Exec(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return x.tx.ExecContext(ctx, query, args...)
}

func (x Tx) Query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return x.tx.QueryContext(ctx, query, args...)
}

func (x Tx) QueryRow(ctx context.Context, query string, args ...any) *sql.Row {
	return x.tx.QueryRowContext(ctx, query, args...)
}

// InTx 以回调形态提供事务 —— 回调式而非「返回一个 Tx 让你自己 Commit」,
// 是为了让 *sql.Tx 无从逃出本包。fn 返回错误即回滚。
func (p *Pool) InTx(ctx context.Context, t AccessCtx, opts *sql.TxOptions, fn func(Tx) error) error {
	if err := t.check(); err != nil {
		return err
	}
	tx, err := p.db.BeginTx(ctx, opts)
	if err != nil {
		return err
	}
	if err := fn(Tx{tx: tx, t: t}); err != nil {
		// 回调可用 *CommitErr 要求「提交后仍把错误交回」——见 CommitErr 注释。
		var ce *CommitErr
		if errors.As(err, &ce) {
			if cerr := tx.Commit(); cerr != nil {
				return &CommitFailed{Err: cerr}
			}
			return ce.Err
		}
		_ = tx.Rollback()
		return err
	}
	if cerr := tx.Commit(); cerr != nil {
		return &CommitFailed{Err: cerr}
	}
	return nil
}

// CommitErr 让回调表达「**提交这个事务,但把 Err 交回调用方**」。
//
// 有些调用方要「审计行照样写入并提交,同时把业务错误交回」,普通的「出错即回滚」表达不了。
type CommitErr struct{ Err error }

func (c *CommitErr) Error() string { return c.Err.Error() }
func (c *CommitErr) Unwrap() error { return c.Err }

// CommitFailed 表示提交本身失败(区别于「业务错误」),便于调用方按 fail-closed 单独处置。
type CommitFailed struct{ Err error }

func (c *CommitFailed) Error() string { return "commit failed: " + c.Err.Error() }
func (c *CommitFailed) Unwrap() error { return c.Err }

// Option 是建池选项。
//
// 各调用方的连接层语义不同，用选项表达，不在本包里写死。
type Option func(PoolTuner)

// PoolTuner 是 Option 能碰到的【全部】能力面：只调池参数,不交出裸句柄。
//
//	若把裸句柄交给包外的回调,调用方一句 `func(d *sql.DB){ stolen = d }`
//	就把句柄搬出了包。传进 Option 的具体类型是本包【未导出】的 tuner,不是 *sql.DB,
//	故包外 `func(t repo.PoolTuner){ d := t.(*sql.DB) }` 断言必失败:
//	这条收口靠类型系统成立,不靠自觉。
//	保证范围:不含 reflect / unsafe。
type PoolTuner interface {
	SetMaxOpenConns(n int)
	SetMaxIdleConns(n int)
	SetConnMaxLifetime(d time.Duration)
	SetConnMaxIdleTime(d time.Duration)
}

// tuner 未导出:包外拿到的是它的接口值,断不回 *sql.DB。
type tuner struct{ db *sql.DB }

func (t tuner) SetMaxOpenConns(n int)              { t.db.SetMaxOpenConns(n) }
func (t tuner) SetMaxIdleConns(n int)              { t.db.SetMaxIdleConns(n) }
func (t tuner) SetConnMaxLifetime(d time.Duration) { t.db.SetConnMaxLifetime(d) }
func (t tuner) SetConnMaxIdleTime(d time.Duration) { t.db.SetConnMaxIdleTime(d) }

// MaxOpenConns 固定池上限。n=1 即单连接串行。
func MaxOpenConns(n int) Option { return func(t PoolTuner) { t.SetMaxOpenConns(n) } }

// MaxIdleConns 固定【空闲】连接上限。
//
// 🔴 不设就是 database/sql 的默认 2,不是 0(见 OpenPG 注:这正是并发用例造不出并发的成因)。
// 要 N 条连接同时在场,MaxOpenConns 与 MaxIdleConns 得【一起】抬到 N:只抬前者,
// 用完的连接会被关掉,下一轮又得现建。
func MaxIdleConns(n int) Option { return func(t PoolTuner) { t.SetMaxIdleConns(n) } }

// ConnMaxLifetime 一条连接的最长寿命(到点即关,零值＝不限)。
func ConnMaxLifetime(d time.Duration) Option {
	return func(t PoolTuner) { t.SetConnMaxLifetime(d) }
}

// ConnMaxIdleTime 一条连接最长空闲多久(到点即关,零值＝不限)。
func ConnMaxIdleTime(d time.Duration) Option {
	return func(t PoolTuner) { t.SetConnMaxIdleTime(d) }
}

// OpenSQLite 打开 SQLite 池。dsn 由调用方给全（含 pragma），本包不代为拼装 ——
// pragma 属被收编包的既有行为，代拼即改语义。
func OpenSQLite(ctx context.Context, dsn string, opts ...Option) (*Pool, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	for _, o := range opts {
		o(tuner{db: db})
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Pool{db: db}, nil
}
