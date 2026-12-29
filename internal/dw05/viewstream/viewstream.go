// Package viewstream 是 ViewPage 的每会话一条推送事件流。
//
// 四条判据的落点：
package viewstream

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtime"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/store"
)

// Event 是流上的一条事件。
type Event struct {
	SessionID string
	Seq       int64
	Kind      string
	Payload   string
	CreatedMS int64
}

// 客户端类型。三端读同一条流，这个值只用于取证与各自的 resume 位置。
const (
	ClientWeb    = "web"
	ClientCLI    = "cli"
	ClientMobile = "mobile-web"
	ClientBridge = "bridge"
)

// ErrNoCursor 是这个客户端还没确认过任何位置。
var ErrNoCursor = errors.New("dw05/viewstream: 该客户端尚无 resume 位置")

// Stream 是事件流。
type Stream struct {
	db  *store.DB
	clk dwtime.Clock
}

// New 造一条流的读写面。
func New(db *store.DB, clk dwtime.Clock) *Stream { return &Stream{db: db, clk: clk} }

// Append 往某个会话的流上追加一条事件，返回它的会话内序号。
func (s *Stream) Append(ctx context.Context, sessionID, kind, payload string) (int64, error) {
	if sessionID == "" || kind == "" {
		return 0, fmt.Errorf("dw05/viewstream: 会话与事件类型都不能为空")
	}
	var seq int64
	err := s.db.InTx(ctx, store.Normal, func(tx store.Tx) error {
		var maxSeq sql.NullInt64
		if err := tx.QueryRow(ctx,
			`SELECT max(seq) FROM dw05_stream_events WHERE session_id = ?`,
			sessionID).Scan(&maxSeq); err != nil {
			return err
		}
		seq = maxSeq.Int64 + 1
		_, err := tx.Exec(ctx, `
            INSERT INTO dw05_stream_events(session_id, seq, kind, payload, created_at_ms)
            VALUES (?, ?, ?, ?, ?)`,
			sessionID, seq, kind, payload, dwtime.Millis(s.clk.Now()))
		return err
	})
	if err != nil {
		return 0, err
	}
	return seq, nil
}

// since 从 afterSeq 之后读事件（不含 afterSeq 本身）。limit <= 0 表示不限。
//
// 这是**唯一**的取数口子：三端都走它，所以「三端读同一条流、事件集合与顺序
// 一致」不是靠约定，而是靠这里只有一条路。
func (s *Stream) since(ctx context.Context, sessionID string, afterSeq int64, limit int) ([]Event, error) {
	q := `SELECT seq, kind, payload, created_at_ms FROM dw05_stream_events
           WHERE session_id = ? AND seq > ? ORDER BY seq`
	args := []any{sessionID, afterSeq}
	if limit > 0 {
		q += " LIMIT ?"
		args = append(args, limit)
	}
	rows, err := s.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Event
	for rows.Next() {
		ev := Event{SessionID: sessionID}
		if err := rows.Scan(&ev.Seq, &ev.Kind, &ev.Payload, &ev.CreatedMS); err != nil {
			return nil, err
		}
		out = append(out, ev)
	}
	return out, rows.Err()
}

// ErrAckBeyondStream 是「确认到了一个还没发出去的位置」。
//
// 🔴 它必须是一次显式失败，不能被悄悄接受：接受了就等于让客户端自己决定
// resume 位置——它随后那一段事件会被整段跳过，而且这种漏事件在读数上
// 看起来和「本来就没有事件」一模一样。
var ErrAckBeyondStream = errors.New("dw05/viewstream: 确认位置超出已发出的事件")

// Ack 记下某个客户端确认到了哪一条。
//
// 🔴 两条约束，都在同一个事务里核：
//   - 位置只会前进：迟到的、更小的 ack MUST NOT 把它往回拨，否则重连时
//     就会重放已确认的部分；
//   - 位置不得越过**这个客户端实际被投到**的最后一条。
//
// 🔴 上界取的是「投给这个客户端的最后一条」，不是「这条流发出的最后一条」。
// 后者与某个客户端收没收到无关：一个只收到前两条的客户端可以确认到
// 第五条，它没收到的第三、四、五条就被整段跳过——而这种漏事件在读数上和
// 「本来就没有事件」一模一样。上界按客户端各算各的，且只由服务端推进。
func (s *Stream) Ack(ctx context.Context, sessionID, clientID string, seq int64) error {
	if seq < 0 {
		return fmt.Errorf("%w: 负的确认位置 %d", ErrAckBeyondStream, seq)
	}
	return s.db.InTx(ctx, store.Normal, func(tx store.Tx) error {
		var deliveredSeq sql.NullInt64
		if err := tx.QueryRow(ctx, `
            SELECT delivered_seq FROM dw05_stream_delivered
             WHERE session_id = ? AND client_id = ?`,
			sessionID, clientID).Scan(&deliveredSeq); err != nil &&
			!errors.Is(err, sql.ErrNoRows) {
			return err
		}
		delivered := deliveredSeq.Int64 // 没投过时为 0，而事件序号从 1 起
		if seq > delivered {
			return fmt.Errorf("%w: 客户端 %s 在会话 %s 上实际收到的是第 %d 条，却确认到 %d",
				ErrAckBeyondStream, clientID, sessionID, delivered, seq)
		}
		_, err := tx.Exec(ctx, `
            INSERT INTO dw05_stream_cursors(session_id, client_id, acked_seq, updated_at_ms)
            VALUES (?, ?, ?, ?)
            ON CONFLICT(session_id, client_id) DO UPDATE SET
                acked_seq     = max(dw05_stream_cursors.acked_seq, excluded.acked_seq),
                updated_at_ms = excluded.updated_at_ms`,
			sessionID, clientID, seq, dwtime.Millis(s.clk.Now()))
		return err
	})
}

// deliverTo 记下「投给这个客户端的最后一条」。只前进，不后退。
func (s *Stream) deliverTo(ctx context.Context, sessionID, clientID string, seq int64) error {
	if seq <= 0 {
		return nil
	}
	_, err := s.db.Exec(ctx, `
        INSERT INTO dw05_stream_delivered(session_id, client_id, delivered_seq, updated_at_ms)
        VALUES (?, ?, ?, ?)
        ON CONFLICT(session_id, client_id) DO UPDATE SET
            delivered_seq = max(dw05_stream_delivered.delivered_seq, excluded.delivered_seq),
            updated_at_ms = excluded.updated_at_ms`,
		sessionID, clientID, seq, dwtime.Millis(s.clk.Now()))
	return err
}

// Resume 返回某个客户端的 resume 位置。没有记录即返回 0 与 ErrNoCursor——
// 调用方按「从头读」处理，但要能区分「从头」与「确认到 0」。
func (s *Stream) Resume(ctx context.Context, sessionID, clientID string) (int64, error) {
	row, err := s.db.QueryRow(ctx,
		`SELECT acked_seq FROM dw05_stream_cursors WHERE session_id = ? AND client_id = ?`,
		sessionID, clientID)
	if err != nil {
		return 0, err
	}
	var seq int64
	if err := row.Scan(&seq); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrNoCursor
		}
		return 0, err
	}
	return seq, nil
}

// ReadFrom 是客户端重连时的标准动作：按**服务端那一份** resume 位置续读。
//
// 🔴 本函数不接受客户端自报的位置。bridge 重启后走的就是这条路
// （DW05-VP-001-S08）：它没有「以本地另存的位置为准」的入口可用。
func (s *Stream) ReadFrom(ctx context.Context, sessionID, clientID string, limit int) ([]Event, int64, error) {
	seq, err := s.Resume(ctx, sessionID, clientID)
	if err != nil && !errors.Is(err, ErrNoCursor) {
		return nil, 0, err
	}
	evs, err := s.since(ctx, sessionID, seq, limit)
	if err != nil {
		return nil, 0, err
	}
	// 🔴 真的把事件交出去了，上界才前进。Since 自己不推——它是取证
	// 用的只读口子，谁都能调，调一次不等于某个客户端收到了。
	if len(evs) > 0 {
		if err := s.deliverTo(ctx, sessionID, clientID, evs[len(evs)-1].Seq); err != nil {
			return nil, 0, err
		}
	}
	return evs, seq, nil
}

// Delivered 报某个客户端**实际被投到**的最后一条序号。
//
// 🔴 这是 ACK 的上界。它只由服务端在真的把事件交给那个客户端时推进，
// 客户端没有任何入口能自报这个数。
func (s *Stream) Delivered(ctx context.Context, sessionID, clientID string) (int64, error) {
	row, err := s.db.QueryRow(ctx, `
        SELECT delivered_seq FROM dw05_stream_delivered
         WHERE session_id = ? AND client_id = ?`, sessionID, clientID)
	if err != nil {
		return 0, err
	}
	var seq int64
	if err := row.Scan(&seq); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return 0, err
	}
	return seq, nil
}

// Count 报一个会话上有多少条事件。
func (s *Stream) Count(ctx context.Context, sessionID string) (int, error) {
	row, err := s.db.QueryRow(ctx,
		`SELECT count(*) FROM dw05_stream_events WHERE session_id = ?`, sessionID)
	if err != nil {
		return 0, err
	}
	var n int
	err = row.Scan(&n)
	return n, err
}
