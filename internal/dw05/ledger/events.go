package ledger

import (
	"context"
	"database/sql"
	"errors"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtime"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/store"
)

// 事件种类。
const (
	// EventSubmission 是一次入队提交（含被拒的）。
	EventSubmission = "submission"
	// EventHandoffAttempt 是一次交接尝试。
	EventHandoffAttempt = "handoff_attempt"
	// EventAckRefetch 是设备按同键重取那份最终交接凭据（可恢复的 ACK）。
	EventAckRefetch = "ack_refetch"
	// EventReconcile 是一次对账的结论。
	EventReconcile = "reconcile"
	// EventReconcileStart 是一次对账的**开始**。
	EventReconcileStart = "reconcile_start"
	// EventInvalidate 是一次入队记录失效。
	EventInvalidate = "invalidate"
	// EventRequeue 是一次按原键补队列。
	EventRequeue = "requeue"
	// EventAuthorityConflict 是「权威凭据与本地凭据对不上」的持久证据。
	EventAuthorityConflict = "authority_conflict"
	// EventClaim 是一次交接认领的落与放。
	EventClaim = "handoff_claim"
	// EventDownstreamLookup 是一次「先查下游结果」。
	EventDownstreamLookup = "downstream_lookup"
)

// 交接尝试的结局。
const (
	// OutcomeRegisteredNew 表示本次尝试**新登记**了一份最终交接凭据。
	// 🔴 它在一条消息上至多出现一次，这就是「实际交接次数恰好为 1」的读数。
	OutcomeRegisteredNew = "registered_new"
	// OutcomeExisting 表示本次尝试拿到的是已存在的那一份。
	OutcomeExisting = "existing"
	// OutcomeAckRefetched 表示这是一次凭据重取，不是第二次交接。
	OutcomeAckRefetched = "ack_refetched"
)

// 入队提交的结局。
const (
	// SubmissionAccepted 受理。
	SubmissionAccepted = "accepted"
	// SubmissionDuplicate 同键同摘要的重复提交，只受理一次。
	SubmissionDuplicate = "duplicate"
	// SubmissionConflict 同键异内容，拒并回报冲突。
	SubmissionConflict = "same_key_diff_content"
	// SubmissionPending 受理已提交、待投意图已落，但还没等到 bridge 的回执。
	SubmissionPending = "pending"
)

// 对账这一次尝试的结局（记在 EventReconcile 的 outcome 上）。
const (
	// ReconcileFailed 表示这一次对账以错误收场。它与「没跑过」是两件事。
	ReconcileFailed = "failed"
	// ReconcileOutcomeWriteFailed 表示**结局落账这一步**自己失败了。
	//
	// 🔴 它与「这一次以错误收场」是两件事，两件都要记：原错误说明业务上出了
	// 什么事，这一条说明「那条结局没写进去」——不记的话，缺结局的那一次看起来
	// 就像没跑过。
	ReconcileOutcomeWriteFailed = "outcome_write_failed"
)

// Event 是账本流水上的一条。
type Event struct {
	Recipient string
	MessageID string
	Seq       int64
	Kind      string
	DeviceID  string
	AgentID   string
	Outcome   string
	Detail    string
	// Reason 是这一次的原因说明（例如闸门为什么不放行）。
	Reason    string
	AttemptID string
	AtMS      int64
}

// record 追加一条流水。
//
// 🔴 它绝不参与任何判定：三段只看两件事实，对账只看权威查询结果。
// 流水是证据面，写失败要能被发现，所以错误照样往上传。
func (l *Ledger) record(ctx context.Context, ev Event) error {
	return l.db.InTx(ctx, store.Normal, func(tx store.Tx) error {
		return recordTx(ctx, tx, ev, dwtime.Millis(l.clk.Now()))
	})
}

// recordTx 在**调用方的事务里**追加一条流水。
func recordTx(ctx context.Context, tx store.Tx, ev Event, nowMS int64) error {
	{
		var maxSeq sql.NullInt64
		if err := tx.QueryRow(ctx,
			`SELECT max(seq) FROM dw05_ledger_events
              WHERE recipient_principal = ? AND msg_id = ?`,
			ev.Recipient, ev.MessageID).Scan(&maxSeq); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
            INSERT INTO dw05_ledger_events(recipient_principal, msg_id, seq, kind,
                device_id, agent_id, outcome, detail, reason, attempt_id, at_ms)
            VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			ev.Recipient, ev.MessageID, maxSeq.Int64+1, ev.Kind,
			ev.DeviceID, ev.AgentID, ev.Outcome, ev.Detail, ev.Reason,
			ev.AttemptID, nowMS)
		return err
	}
}

// Events 按时间顺序列出一条消息的全部流水。
func (l *Ledger) Events(ctx context.Context, recipient, msgID string) ([]Event, error) {
	rows, err := l.db.Query(ctx, `
        SELECT seq, kind, device_id, agent_id, outcome, detail, reason,
               attempt_id, at_ms
          FROM dw05_ledger_events
         WHERE recipient_principal = ? AND msg_id = ?
         ORDER BY seq`, recipient, msgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Event
	for rows.Next() {
		ev := Event{Recipient: recipient, MessageID: msgID}
		if err := rows.Scan(&ev.Seq, &ev.Kind, &ev.DeviceID, &ev.AgentID,
			&ev.Outcome, &ev.Detail, &ev.Reason, &ev.AttemptID,
			&ev.AtMS); err != nil {
			return nil, err
		}
		out = append(out, ev)
	}
	return out, rows.Err()
}

// RegisteredNewCount 报这条消息上「新登记交接」发生过几次。
//
// 判据要的两个计数之一（另一个是最终交接凭据条数）。两者都必须恰好为 1。
func (l *Ledger) RegisteredNewCount(ctx context.Context, recipient, msgID string) (int, error) {
	row, err := l.db.QueryRow(ctx, `
        SELECT count(*) FROM dw05_ledger_events
         WHERE recipient_principal = ? AND msg_id = ? AND kind = ? AND outcome = ?`,
		recipient, msgID, EventHandoffAttempt, OutcomeRegisteredNew)
	if err != nil {
		return 0, err
	}
	var n int
	err = row.Scan(&n)
	return n, err
}

// RefetchAck 是设备侧「ACK 丢了，按同键重取那份凭据」的入口。
//
// 🔴 它只读凭据、只记一条 ack_refetched 流水：重取 MUST NOT 触发第二次交接，
// 也 MUST NOT 要求重新投递（DW05-DL-003-S19）。本函数里没有任何调用 Handoff
// 的分支，这是结构保证。
func (l *Ledger) RefetchAck(ctx context.Context, recipient, msgID string) (HandoffReceipt, error) {
	rec, err := l.HandoffReceiptOf(ctx, recipient, msgID)
	if err != nil {
		return HandoffReceipt{}, err
	}
	if err := l.record(ctx, Event{
		Recipient: recipient, MessageID: msgID, Kind: EventAckRefetch,
		DeviceID: rec.DeviceID, AgentID: rec.AgentID,
		Outcome: OutcomeAckRefetched,
	}); err != nil {
		return HandoffReceipt{}, err
	}
	return rec, nil
}

// bumpStateVersionTx 在**调用方的状态事务里**把版本推进一格。
//
// 🔴 必须在状态事务里。放在事务外面另写一次的话，状态已改、版本还没
// 改的那一瞬间，读到的就是「新状态 + 旧版本」；随后真正的新读数带着同一个
// 版本号过来，就被当成迟到丢掉了。
func bumpStateVersionTx(ctx context.Context, tx store.Tx, recipient, msgID string, nowMS int64) error {
	_, err := tx.Exec(ctx, `
        INSERT INTO dw05_state_versions(recipient_principal, msg_id, version, updated_at_ms)
        VALUES (?, ?, 1, ?)
        ON CONFLICT(recipient_principal, msg_id) DO UPDATE SET
            version       = dw05_state_versions.version + 1,
            updated_at_ms = excluded.updated_at_ms`,
		recipient, msgID, nowMS)
	return err
}

// bumpStateVersionByMsgTx 与上一个同义，只是收件主体从账本行里取。
//
// 判失败那一路只拿得到消息 ID（Fail 的签名里没有收件主体），而判失败恰恰是
// 一次真实的状态变化——stored → failed 若不推版本，展示面会把它当迟到丢掉。
func bumpStateVersionByMsgTx(ctx context.Context, tx store.Tx, msgID string, nowMS int64) error {
	_, err := tx.Exec(ctx, `
        INSERT INTO dw05_state_versions(recipient_principal, msg_id, version, updated_at_ms)
        SELECT recipient_principal, msg_id, 1, ? FROM dw05_messages WHERE msg_id = ?
        ON CONFLICT(recipient_principal, msg_id) DO UPDATE SET
            version       = dw05_state_versions.version + 1,
            updated_at_ms = excluded.updated_at_ms`,
		nowMS, msgID)
	return err
}

// StateVersion 是这条消息当前状态读数的**权威版本**。
//
// 🔴 它取的是**在状态事务里递增**的那个计数器，不是账本流水的条数。
// 流水条数当版本有两个洞：判失败压根不写流水，于是 stored 与 failed 同号；
// 而流水是在状态事务**之外**另写的，中间那一瞬间状态已改、版本还没改。
//
// 🔴 展示面判「迟到」靠它，不靠状态的方向（见 render.Advance）：
// 「全体设备的队列都失效了，权威重算出 accepted」是一次合法的新读数，
// 按方向判会把它当成倒退挡掉。
func (l *Ledger) StateVersion(ctx context.Context, recipient, msgID string) (int64, error) {
	var n int64
	err := l.db.InReadTx(ctx, func(q store.Queryer) error {
		var e error
		n, e = l.stateVersionWith(ctx, q, recipient, msgID)
		return e
	})
	return n, err
}

// stateVersionWith 是 StateVersion 的唯一实现，查询面由调用方给。
func (l *Ledger) stateVersionWith(ctx context.Context, q store.Queryer, recipient, msgID string) (int64, error) {
	row := q.QueryRow(ctx, `
        SELECT version FROM dw05_state_versions
         WHERE recipient_principal = ? AND msg_id = ?`, recipient, msgID)
	var n int64
	if err := row.Scan(&n); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return 0, err
	}
	return n, nil
}

// SnapshotOf 一次取齐「哪一段」与「版本」。
//
// 🔴 次序是判据本身：**先读版本，再读那一段**。
// 反过来读会出现「旧的那一段 + 新的版本号」这种配对——随后真正的新读数带着
// 同一个版本号过来，就被当成迟到整条丢掉，那一段再也更新不了。按这个次序读，
// 最坏情况只是「新的那一段配一个旧版本号」，下一次读数的版本更大，照样更新
// 得了；少显示一会儿，不会卡住不动。
func (l *Ledger) SnapshotOf(ctx context.Context, recipient, msgID string) (State, int64, error) {
	var (
		st  State
		ver int64
	)
	err := l.db.InReadTx(ctx, func(q store.Queryer) error {
		var e error
		st, ver, e = l.SnapshotWith(ctx, q, recipient, msgID)
		return e
	})
	return st, ver, err
}

// SnapshotWith 是取快照的**唯一实现**，查询面由调用方给。
//
// 🔴 产品入口（SnapshotOf）开一个只读事务再委托到这里，所以那一段与版本是从
// **同一个库快照**上读出来的，不存在「旧版本配新状态」那种配对。
//
// 🔴 这个参数不是测试钩子：它就是实现本身的查询面。测试要观察读取次序，装饰
// 这个查询面即可（例如在首次 Scan 之后暂停、用另一条连接提交，再看同一份实现
// 读出什么），MUST NOT 在产品代码里另开一个只在测试时才活的口子，也 MUST NOT
// 让测试自己另写一份次序。
func (l *Ledger) SnapshotWith(ctx context.Context, q store.Queryer, recipient, msgID string) (State, int64, error) {
	ver, err := l.stateVersionWith(ctx, q, recipient, msgID)
	if err != nil {
		return "", 0, err
	}
	seg, err := l.SegmentWith(ctx, q, recipient, msgID)
	if err != nil {
		return "", 0, err
	}
	return seg.State, ver, nil
}
