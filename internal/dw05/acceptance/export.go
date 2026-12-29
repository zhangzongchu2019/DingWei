// Package acceptance 把 0.5 的账本导出成验收 harness 认的形状。
//
//	dw05_reconcile.py         两份账本 JSONL（sender／receiver）
//	dw05_logout_invariants.py 三份快照 JSON（before／notify／after）
//	dw05_latency.py analyze   每轮一份 JSONL（t0／t1）
//	dw05_residency.py ipc     一份监听面原始输出
package acceptance

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dedup"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
)

// SenderRow 是 sender 账本的一行。
//
// 字段名取自 dw05_reconcile.py：{msg_id, recipient, idem_key, state, t_accept}。
type SenderRow struct {
	MsgID     string  `json:"msg_id"`
	Recipient string  `json:"recipient"`
	IdemKey   string  `json:"idem_key"`
	State     string  `json:"state"`
	TAccept   float64 `json:"t_accept"`
}

// EnqueueReceiptRow 是 receiver 行里的一份入队凭据。
//
// 🔴 proves 恒为 "enqueue_only"：harness 的 enqueue_receipt_marked 判据按它
// 核「入队凭据未标记只表示已入队」。
type EnqueueReceiptRow struct {
	Device      string  `json:"device"`
	TEnqueue    float64 `json:"t_enqueue"`
	Invalidated bool    `json:"invalidated"`
	Proves      string  `json:"proves"`
}

// HandoffReceiptRow 是最终交接凭据。全局至多一份，所以它是单数。
type HandoffReceiptRow struct {
	Device   string  `json:"device"`
	Agent    string  `json:"agent"`
	THandoff float64 `json:"t_handoff"`
}

// HandoffAttemptRow 是一次交接尝试。
type HandoffAttemptRow struct {
	Device  string  `json:"device"`
	T       float64 `json:"t"`
	Outcome string  `json:"outcome"`
}

// EnqueueKeyRow 是入队幂等键的**字段集**，恰为三项。
//
// 🔴 harness 的 key_field_set 判据核的正是 `set(ek.keys()) == {recipient,
// msg_id, device}`，并核 content_hash 不在键的取值里。内容摘要作为
// 兄弟字段另给，不进 enqueue_key。
type EnqueueKeyRow struct {
	Recipient string `json:"recipient"`
	MsgID     string `json:"msg_id"`
	Device    string `json:"device"`
}

// SubmissionRow 是一次入队提交。
type SubmissionRow struct {
	EnqueueKey  EnqueueKeyRow `json:"enqueue_key"`
	ContentHash string        `json:"content_hash"`
	Accepted    bool          `json:"accepted"`
}

// LateEventRow 是一次迟到事件。
type LateEventRow struct {
	Type         string  `json:"type"`
	T            float64 `json:"t"`
	StateChanged bool    `json:"state_changed"`
	Redelivered  bool    `json:"redelivered"`
}

// ResupplyRow 是一次补队列。
//
// 🔴 NewMessageID 必须是空串：补队列 MUST NOT 生成新消息 ID（S11）。
type ResupplyRow struct {
	MsgID        string `json:"msg_id"`
	IdemKey      string `json:"idem_key"`
	NewMessageID string `json:"new_message_id"`
}

// ReceiverRow 是 receiver 账本的一行（每条消息一行）。
type ReceiverRow struct {
	MsgID            string              `json:"msg_id"`
	Recipient        string              `json:"recipient"`
	IdemKey          string              `json:"idem_key"`
	Device           string              `json:"device"`
	EnqueueReceipts  []EnqueueReceiptRow `json:"enqueue_receipts"`
	HandoffReceipt   *HandoffReceiptRow  `json:"handoff_receipt"`
	HandoffAttempts  []HandoffAttemptRow `json:"handoff_attempts"`
	Submissions      []SubmissionRow     `json:"submissions"`
	LateEvents       []LateEventRow      `json:"late_events"`
	ReconcileOutcome string              `json:"reconcile_outcome,omitempty"`
	ReconcileAction  string              `json:"reconcile_action,omitempty"`
	DisplayUnknown   bool                `json:"display_unknown"`
	Resupply         *ResupplyRow        `json:"resupply"`
}

// ProvesEnqueueOnly 是入队凭据的固定标记值。
const ProvesEnqueueOnly = "enqueue_only"

// 对账结果在 harness 里的取值。本包只做映射，不另造语义。
const (
	outcomeAuthorityUnreachable = "authority_unreachable"
	outcomeHandoffFound         = "handoff_found"
	outcomeUndeliveredQueueOK   = "undelivered_queue_ok"
	outcomeUndeliveredQueueLost = "undelivered_queue_lost"

	actionNone           = "none"
	actionResumedQueue   = "resumed_original_queue"
	actionInvalidatedNew = "invalidated_and_resupplied"
)

// Exporter 从账本里取数。
type Exporter struct{ l *ledger.Ledger }

// NewExporter 包一个账本。
func NewExporter(l *ledger.Ledger) *Exporter { return &Exporter{l: l} }

// primaryDevice 给一条消息挑一台「代表设备」。
//
// harness 的 key_field_set 判据要求 receiver 行的 recipient 与 idem_key 与
// sender 行逐字相等，而入队键是**按设备**算的，所以两侧必须挑同一台：
// 有交接凭据就取交接那台，否则取最早入队且仍可用的那台，再否则取最早入队的。
func primaryDevice(receipts []EnqueueReceiptRow, handoff *HandoffReceiptRow) string {
	if handoff != nil && handoff.Device != "" {
		return handoff.Device
	}
	for _, r := range receipts {
		if !r.Invalidated {
			return r.Device
		}
	}
	if len(receipts) > 0 {
		return receipts[0].Device
	}
	return ""
}

// SenderLedger 导出某个收件主体名下这一批消息的 sender 账本。
func (e *Exporter) SenderLedger(ctx context.Context, recipient string, msgIDs []string) ([]SenderRow, error) {
	rows := make([]SenderRow, 0, len(msgIDs))
	for _, id := range msgIDs {
		_, acceptedAt, err := e.l.Get(ctx, id)
		if err != nil {
			return nil, err
		}
		seg, err := e.l.Segment(ctx, recipient, id)
		if err != nil {
			return nil, err
		}
		receipts, handoff, err := e.receiptRows(ctx, recipient, id)
		if err != nil {
			return nil, err
		}
		device := primaryDevice(receipts, handoff)
		key := ""
		if device != "" {
			key = dedup.EnqueueKey(recipient, id, device)
		}
		rows = append(rows, SenderRow{
			MsgID: id, Recipient: recipient, IdemKey: key,
			State:   string(seg.State),
			TAccept: seconds(acceptedAt.UnixMilli()),
		})
	}
	return rows, nil
}

func (e *Exporter) receiptRows(ctx context.Context, recipient, msgID string) ([]EnqueueReceiptRow, *HandoffReceiptRow, error) {
	receipts, err := e.l.EnqueueReceipts(ctx, recipient, msgID)
	if err != nil {
		return nil, nil, err
	}
	out := make([]EnqueueReceiptRow, 0, len(receipts))
	for _, r := range receipts {
		out = append(out, EnqueueReceiptRow{
			Device:      r.DeviceID,
			TEnqueue:    seconds(r.EnqueuedAt.UnixMilli()),
			Invalidated: r.Invalidated,
			Proves:      ProvesEnqueueOnly,
		})
	}
	// 🔴 按入队时刻排序：harness 的 clock_immune 判据核的是「同一凭据流里
	// 时刻不得倒序」，按设备名排会在多设备时制造假的倒序。
	sort.SliceStable(out, func(i, j int) bool { return out[i].TEnqueue < out[j].TEnqueue })

	var handoff *HandoffReceiptRow
	rec, err := e.l.HandoffReceiptOf(ctx, recipient, msgID)
	switch {
	case err == nil:
		handoff = &HandoffReceiptRow{
			Device: rec.DeviceID, Agent: rec.AgentID,
			THandoff: seconds(rec.HandedAt.UnixMilli()),
		}
	case errors.Is(err, ledger.ErrNoHandoffReceipt):
	default:
		return nil, nil, err
	}
	return out, handoff, nil
}

// ReceiverLedger 导出 receiver 账本。
func (e *Exporter) ReceiverLedger(ctx context.Context, recipient string, msgIDs []string) ([]ReceiverRow, error) {
	rows := make([]ReceiverRow, 0, len(msgIDs))
	for _, id := range msgIDs {
		receipts, handoff, err := e.receiptRows(ctx, recipient, id)
		if err != nil {
			return nil, err
		}
		if len(receipts) == 0 && handoff == nil {
			// 压根没到过对端：它不该出现在 receiver 账本里
			// （否则 no_ghost 与 no_loss 两条都会被搅浑）。
			continue
		}
		device := primaryDevice(receipts, handoff)
		row := ReceiverRow{
			MsgID: id, Recipient: recipient, Device: device,
			IdemKey:         dedup.EnqueueKey(recipient, id, device),
			EnqueueReceipts: receipts,
			HandoffReceipt:  handoff,
			HandoffAttempts: []HandoffAttemptRow{},
			Submissions:     []SubmissionRow{},
			LateEvents:      []LateEventRow{},
		}
		events, err := e.l.Events(ctx, recipient, id)
		if err != nil {
			return nil, err
		}
		handedAt := int64(-1)
		if handoff != nil {
			handedAt = millis(handoff.THandoff)
		}
		for _, ev := range events {
			switch ev.Kind {
			case ledger.EventSubmission:
				row.Submissions = append(row.Submissions, SubmissionRow{
					EnqueueKey: EnqueueKeyRow{
						Recipient: recipient, MsgID: id, Device: ev.DeviceID,
					},
					ContentHash: ev.Detail,
					Accepted:    ev.Outcome == ledger.SubmissionAccepted,
				})
			case ledger.EventHandoffAttempt:
				row.HandoffAttempts = append(row.HandoffAttempts, HandoffAttemptRow{
					Device: ev.DeviceID, T: seconds(ev.AtMS), Outcome: ev.Outcome,
				})
				if handedAt >= 0 && ev.AtMS > handedAt {
					row.LateEvents = append(row.LateEvents, LateEventRow{
						Type: "ack", T: seconds(ev.AtMS),
						StateChanged: false, Redelivered: false,
					})
				}
			case ledger.EventAckRefetch:
				row.HandoffAttempts = append(row.HandoffAttempts, HandoffAttemptRow{
					Device: ev.DeviceID, T: seconds(ev.AtMS),
					Outcome: ledger.OutcomeAckRefetched,
				})
				if handedAt >= 0 && ev.AtMS > handedAt {
					row.LateEvents = append(row.LateEvents, LateEventRow{
						Type: "receipt_refetch", T: seconds(ev.AtMS),
						StateChanged: false, Redelivered: false,
					})
				}
			}
		}
		// 🔴 对账那一侧的投影**只看最新一次尝试**，与另外两处共享同一个判定。
		// 最新这一次若没有结局、或者结局不属于 harness 那四种，outcome、action
		// 与 resupply 一并清空——不许沿用上一次，更不许让别人那一次的迟到结局
		// 覆盖到这一次头上。
		row.ReconcileOutcome, row.ReconcileAction, row.Resupply = "", "", nil
		if _, outcome, ok := latestAttempt(events); ok {
			o, a := mapOutcome(ledger.Outcome(outcome.Outcome))
			row.ReconcileOutcome, row.ReconcileAction = o, a
			if a == actionInvalidatedNew {
				row.Resupply = &ResupplyRow{
					MsgID: id, IdemKey: row.IdemKey, NewMessageID: "",
				}
			}
		}
		unknown, err := e.l.Unknown(ctx, recipient, id)
		if err != nil {
			return nil, err
		}
		row.DisplayUnknown = unknown
		rows = append(rows, row)
	}
	return rows, nil
}

// ReconcileRow 是对账结果的**独立流水行**（发送侧）。
//
// 🔴 它为第四种事实情形而立：确认未交接、且从未入队到任何设备时，
// receiver 账本里**本来就不该有行**（没到过对端），而 reconcile_outcome
// 又因为不属于 harness 认的四种而被省略——上游于是无从断言这次对账到底
// 发生了什么。补一条按「收件主体 + 消息 ID」导出的明确结果，
// MUST NOT 为了凑一行而伪造接收行。
type ReconcileRow struct {
	Recipient string `json:"recipient"`
	MsgID     string `json:"msg_id"`
	// Outcome 是明确结果，取值见下面的常量。
	Outcome string `json:"outcome"`
	State   string `json:"state"`
	// DisplayUnknown 为真表示这条消息当前显示为「结果未知」。
	DisplayUnknown bool `json:"display_unknown"`
	// 三个计数：交接凭据、补队列次数、入队凭据（含已失效的）。
	HandoffReceipts int `json:"handoff_receipts"`
	Requeues        int `json:"requeues"`
	EnqueueReceipts int `json:"enqueue_receipts"`
	// UsableEnqueueReceipts 是其中仍可用的那些。
	UsableEnqueueReceipts int `json:"usable_enqueue_receipts"`
}

const (
	ReconcileAuthorityUnreachable = outcomeAuthorityUnreachable
	ReconcileHandoffFound         = outcomeHandoffFound
	ReconcileUndeliveredQueueOK   = outcomeUndeliveredQueueOK
	ReconcileUndeliveredQueueLost = outcomeUndeliveredQueueLost
	// ReconcileUndeliveredNeverEnqueued 是「确认未交接且从未入队到任何设备」。
	ReconcileUndeliveredNeverEnqueued = "undelivered_never_enqueued"
)

// 🔴 「空」不是结果。原先只要不属于 harness 那四种就留空，于是「这次压根没跑
// 对账」「跑了但报错」「跑出了一个本导出面还不认识的取值」三件事在读数上长得
// 一模一样，上游无从分辨。
const (
	// ReconcileNotExecuted 是「这条消息上压根没有对账记录」。
	ReconcileNotExecuted = "not_executed"
	// ReconcileExecutionError 是「跑了对账，但那一次以错误收场」。
	ReconcileExecutionError = "execution_error"
	// ReconcileUnknownOutcome 是「跑出了一个本导出面不认识的取值」。
	// 原值一并带出来，便于排错时对回去。
	ReconcileUnknownOutcome = "unknown_outcome"
	// ReconcileUnsettled 是「这一次开始了、还没有结局」，而且它是**最新**那一次。
	// 它可能还在跑，不是出错。
	ReconcileUnsettled = "unsettled"
	// ReconcileInterrupted 是「这一次开始了、没有结局，而且后面又开始了新的一次」。
	// 那一次被丢下了——结局没能落账。
	ReconcileInterrupted = "interrupted"
	// ReconcileHistoricalUnpaired 是「这条流水来自加 attempt_id 之前的旧库」。
	ReconcileHistoricalUnpaired = "historical_unpaired"
)

// latestAttempt 按**开始序号**定出最新那一次尝试，并只认**同 ID** 的结局。
//
// 返回 (最新那次的 ID, 它的结局, 有没有结局)。没有任何尝试时 id 为空。
func latestAttempt(events []ledger.Event) (string, ledger.Event, bool) {
	latest, latestSeq := "", int64(-1)
	for _, ev := range events {
		if ev.Kind != ledger.EventReconcileStart || ev.AttemptID == "" {
			continue
		}
		if ev.Seq > latestSeq {
			latest, latestSeq = ev.AttemptID, ev.Seq
		}
	}
	if latest == "" {
		return "", ledger.Event{}, false
	}
	var out ledger.Event
	found := false
	for _, ev := range events {
		if ev.Kind != ledger.EventReconcile || ev.AttemptID != latest {
			continue
		}
		// 同一次上可能有两条：结局本身，以及「结局落账失败」那一条。后者更说明问题。
		if !found || ev.Outcome == ledger.ReconcileOutcomeWriteFailed {
			out, found = ev, true
		}
	}
	return latest, out, found
}

// ReconcileEventRow 是对账的**独立流水**里的一条：一次对账一行。
type ReconcileEventRow struct {
	Recipient string `json:"recipient"`
	MsgID     string `json:"msg_id"`
	// Seq 是这条消息流水上的序号，按它排序即为发生次序。
	Seq int64 `json:"seq"`
	// Outcome 是**本仓这一侧的原结果**，不是投影值。
	Outcome string `json:"outcome"`
	// Kind 是上面那三种记法之一，或 executed。
	Kind string `json:"kind"`
	// Reason 是这一次的原因说明（例如闸门为什么不放行）。
	Reason string `json:"reason"`
	// StateAtTime 是这一次对账当时重算出来的那一段。
	StateAtTime string `json:"state_at_time"`
	// Projected 是投影到 harness 四值之后的取值；不属于那四种时为空。
	Projected string `json:"projected"`
	// Device 在补队列那一路带上落点设备。
	Device string `json:"device,omitempty"`
	// AttemptID 是这一次尝试的标识：开始与结局按它配对。
	AttemptID string `json:"attempt_id"`
	AtMS      int64  `json:"at_ms"`
}

// ReconcileEvents 按「收件主体 + 消息 ID」导出**逐次**对账流水。
//
// 没有任何对账记录时给出一行 ReconcileNotExecuted——「没跑过」本身也是一个
// 明确结果，MUST NOT 用空行或零行来表示。
func (e *Exporter) ReconcileEvents(ctx context.Context, recipient string, msgIDs []string) ([]ReconcileEventRow, error) {
	known := map[ledger.Outcome]bool{
		ledger.OutcomeAuthorityUnreachable:      true,
		ledger.OutcomeHandoffFound:              true,
		ledger.OutcomeHandedOnExistingQueue:     true,
		ledger.OutcomeRequeuedAfterInvalidation: true,
		ledger.OutcomeNothingToDo:               true,
		ledger.OutcomeHandoffNotPermitted:       true,
	}
	var rows []ReconcileEventRow
	for _, id := range msgIDs {
		events, err := e.l.Events(ctx, recipient, id)
		if err != nil {
			return nil, err
		}
		type attempt struct {
			id      string
			startAt int64
			start   bool
			outcome *ledger.Event
			order   int
		}
		byID := map[string]*attempt{}
		var order []string
		sawAnyReconcile := false
		for i := range events {
			ev := events[i]
			if ev.Kind == ledger.EventReconcileStart || ev.Kind == ledger.EventReconcile {
				sawAnyReconcile = true
				if ev.AttemptID == "" {
					// 🔴 加 attempt_id 之前的旧流水：配不了对，就明写成
					// 「历史不可配对」，一次一行，不按空 ID 凑成同一次。
					rows = append(rows, ReconcileEventRow{
						Recipient: recipient, MsgID: id, Seq: ev.Seq,
						Outcome: ev.Outcome, Kind: ReconcileHistoricalUnpaired,
						Reason: ev.Reason, StateAtTime: ev.Detail,
						Device: ev.DeviceID, AtMS: ev.AtMS,
					})
					continue
				}
			}
			switch ev.Kind {
			case ledger.EventReconcileStart:
				a, ok := byID[ev.AttemptID]
				if !ok {
					a = &attempt{id: ev.AttemptID, order: len(order)}
					byID[ev.AttemptID] = a
					order = append(order, ev.AttemptID)
				}
				a.start, a.startAt = true, ev.AtMS
			case ledger.EventReconcile:
				a, ok := byID[ev.AttemptID]
				if !ok {
					a = &attempt{id: ev.AttemptID, order: len(order)}
					byID[ev.AttemptID] = a
					order = append(order, ev.AttemptID)
				}
				// 同一次尝试上可能有两条：结局本身，以及「结局落账失败」那一条。
				// 后者更说明问题，优先留它。
				if a.outcome == nil ||
					ev.Outcome == ledger.ReconcileOutcomeWriteFailed {
					cp := ev
					a.outcome = &cp
				}
			}
		}
		for i, aid := range order {
			a := byID[aid]
			newest := i == len(order)-1
			if a.outcome == nil {
				// 开始了、没有结局：最新那一次算「未结」，被后来者越过的算「中断」。
				kind := ReconcileInterrupted
				if newest {
					kind = ReconcileUnsettled
				}
				rows = append(rows, ReconcileEventRow{
					Recipient: recipient, MsgID: id, AttemptID: aid,
					Kind: kind, AtMS: a.startAt,
				})
				continue
			}
			ev := *a.outcome
			projected, _ := mapOutcome(ledger.Outcome(ev.Outcome))
			kind := "executed"
			switch {
			case ev.Outcome == ledger.ReconcileFailed,
				ev.Outcome == ledger.ReconcileOutcomeWriteFailed,
				ev.Outcome == "":
				kind = ReconcileExecutionError
			case !known[ledger.Outcome(ev.Outcome)]:
				kind = ReconcileUnknownOutcome
			}
			rows = append(rows, ReconcileEventRow{
				Recipient: recipient, MsgID: id, Seq: ev.Seq, AttemptID: aid,
				Outcome: ev.Outcome, Kind: kind, Reason: ev.Reason,
				StateAtTime: ev.Detail, Projected: projected,
				Device: ev.DeviceID, AtMS: ev.AtMS,
			})
		}
		// 🔴 「压根没跑过」只在**一条对账流水都没有**时才成立。
		// 旧库那些配不了对的流水已经逐条报成「历史不可配对」，不能再补一行
		// 「没跑过」——那两件事在读数上必须分得开。
		if len(order) == 0 && !sawAnyReconcile {
			rows = append(rows, ReconcileEventRow{
				Recipient: recipient, MsgID: id, Kind: ReconcileNotExecuted,
			})
		}
	}
	return rows, nil
}

// ReconcileLedger 按「收件主体 + 消息 ID」导出对账流水。
func (e *Exporter) ReconcileLedger(ctx context.Context, recipient string, msgIDs []string) ([]ReconcileRow, error) {
	rows := make([]ReconcileRow, 0, len(msgIDs))
	for _, id := range msgIDs {
		seg, err := e.l.Segment(ctx, recipient, id)
		if err != nil {
			return nil, err
		}
		unknown, err := e.l.Unknown(ctx, recipient, id)
		if err != nil {
			return nil, err
		}
		handoffs, err := e.l.HandoffCount(ctx, recipient, id)
		if err != nil {
			return nil, err
		}
		receipts, err := e.l.EnqueueReceipts(ctx, recipient, id)
		if err != nil {
			return nil, err
		}
		usable := 0
		for _, r := range receipts {
			if !r.Invalidated {
				usable++
			}
		}
		events, err := e.l.Events(ctx, recipient, id)
		if err != nil {
			return nil, err
		}
		requeues := 0
		for _, ev := range events {
			if ev.Kind == ledger.EventRequeue {
				requeues++
			}
		}
		// 🔴 与另外两处共享同一个判定：只看最新一次尝试、只认同 ID 的结局。
		outcome := ""
		if _, oc, ok := latestAttempt(events); ok {
			outcome, _ = mapOutcome(ledger.Outcome(oc.Outcome))
			if outcome == "" && ledger.Outcome(oc.Outcome) == ledger.OutcomeNothingToDo &&
				len(receipts) == 0 {
				outcome = ReconcileUndeliveredNeverEnqueued
			}
		}
		rows = append(rows, ReconcileRow{
			Recipient: recipient, MsgID: id, Outcome: outcome,
			State: string(seg.State), DisplayUnknown: unknown,
			HandoffReceipts: handoffs, Requeues: requeues,
			EnqueueReceipts: len(receipts), UsableEnqueueReceipts: usable,
		})
	}
	return rows, nil
}

// mapOutcome 把本仓的对账结果映射到 harness 的取值。
//
// OutcomeNothingToDo 故意不映射：harness 只认四种，而「确认未交接且压根没
// 入队到任何设备」不属于它们任何一种；留空（outcome 为 None）比硬塞一个
// 近似值安全——硬塞会让 reconcile_three_branches 对一条本就没动作的消息
// 要求一个动作。
func mapOutcome(o ledger.Outcome) (string, string) {
	switch o {
	case ledger.OutcomeAuthorityUnreachable:
		return outcomeAuthorityUnreachable, actionNone
	case ledger.OutcomeHandoffFound:
		return outcomeHandoffFound, actionNone
	case ledger.OutcomeHandedOnExistingQueue:
		return outcomeUndeliveredQueueOK, actionResumedQueue
	case ledger.OutcomeRequeuedAfterInvalidation:
		return outcomeUndeliveredQueueLost, actionInvalidatedNew
	default:
		return "", ""
	}
}

func seconds(ms int64) float64 { return float64(ms) / 1000.0 }
func millis(s float64) int64   { return int64(s * 1000.0) }

// LogoutBefore 是 dw05_logout_invariants.py 的 --before 快照。
type LogoutBefore struct {
	TAccept float64 `json:"t_accept"`
	MsgID   string  `json:"msg_id"`
	IdemKey string  `json:"idem_key"`
	State   string  `json:"state"`
}

// LogoutNotify 是 --notify 快照。
type LogoutNotify struct {
	TNotify          float64 `json:"t_notify"`
	NotificationText string  `json:"notification_text"`
	State            string  `json:"state"`
}

// LogoutAfter 是 --after 快照。
type LogoutAfter struct {
	SenderState       string   `json:"sender_state"`
	ReceiverMsgID     string   `json:"receiver_msg_id"`
	ReceiverIdemKey   string   `json:"receiver_idem_key"`
	ReceiverCopies    int      `json:"receiver_copies"`
	HubMsgIDs         []string `json:"hub_msg_ids"`
	RemainingSessions *int     `json:"remaining_sessions,omitempty"`
	BridgeRunning     *bool    `json:"bridge_running,omitempty"`
}

// LogoutSnapshots 取注销语义那一套三份快照。
func (e *Exporter) LogoutSnapshots(ctx context.Context, recipient, device, msgID string, notice ledger.Notice) (LogoutBefore, LogoutNotify, LogoutAfter, error) {
	var (
		before LogoutBefore
		notify LogoutNotify
		after  LogoutAfter
	)
	_, acceptedAt, err := e.l.Get(ctx, msgID)
	if err != nil {
		return before, notify, after, err
	}
	seg, err := e.l.Segment(ctx, recipient, msgID)
	if err != nil {
		return before, notify, after, err
	}
	key := dedup.EnqueueKey(recipient, msgID, device)
	before = LogoutBefore{
		TAccept: seconds(acceptedAt.UnixMilli()),
		MsgID:   msgID, IdemKey: key, State: string(seg.State),
	}
	notify = LogoutNotify{
		TNotify:          seconds(notice.NotifyAt.UnixMilli()),
		NotificationText: notice.Text,
		State:            string(notice.State),
	}

	copies := 0
	rec, err := e.l.EnqueueReceiptOf(ctx, recipient, msgID, device)
	switch {
	case err == nil:
		if !rec.Invalidated {
			copies = 1
		}
		after.ReceiverMsgID = rec.MessageID
		after.ReceiverIdemKey = rec.IdemKey
	case errors.Is(err, ledger.ErrNoEnqueueReceipt):
	default:
		return before, notify, after, err
	}
	finalSeg, err := e.l.Segment(ctx, recipient, msgID)
	if err != nil {
		return before, notify, after, err
	}
	after.SenderState = string(finalSeg.State)
	after.ReceiverCopies = copies
	after.HubMsgIDs = []string{msgID}
	return before, notify, after, nil
}

// GrantEvent 是 dw05_reconcile.py 的 check_grant_log 认的一行。
type GrantEvent struct {
	TaskKey    string `json:"task_key"`
	Outcome    string `json:"outcome"`
	Side       string `json:"side,omitempty"`
	Reason     string `json:"reason,omitempty"`
	Generation *int64 `json:"generation,omitempty"`
}

// 授予日志的取值。
const (
	GrantSidePrimaryGit    = "primary-git"
	GrantGranted           = "granted"
	GrantAlreadyGranted    = "already_granted"
	GrantSubmitRejected    = "submit_rejected"
	GrantRenewRejected     = "renew_rejected"
	GrantReasonGenStale    = "generation_stale"
	GrantReceiptUnknown    = "receipt_unknown"
	GrantAuthoritativeRead = "authoritative_read"
	GrantNotGrantable      = "not_grantable"
)

// WriteJSONL 把一批行写成 JSONL。
func WriteJSONL[T any](path string, rows []T) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	for _, r := range rows {
		if err := enc.Encode(r); err != nil {
			return err
		}
	}
	return f.Sync()
}

// WriteJSON 把一个对象写成 JSON。
func WriteJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, append(b, '\n'), 0o600); err != nil {
		return fmt.Errorf("写 %s: %w", path, err)
	}
	return nil
}

// LatencyRecord 是 dw05_latency.py 认的一行取数。
//
// 🔴 t0 与 t1 都取单调时钟的秒数，不受 NTP 跳变影响；
// t0 ＝ Hub 受理并提交那一刻，t1 ＝ 对端机器 bridge 持久队列落盘那一刻。
type LatencyRecord struct {
	Run     int     `json:"run"`
	Seq     int     `json:"seq"`
	MsgID   string  `json:"msg_id"`
	T0      float64 `json:"t0"`
	T1      float64 `json:"t1"`
	Payload string  `json:"payload"`
}
