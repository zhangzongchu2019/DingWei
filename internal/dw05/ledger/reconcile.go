package ledger

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtime"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/store"
)

// Authority 是最终交接凭据的**权威**查询面。
//
// 🔴 它把「查不到」和「查不成」分成了两件事，这正是对账三分支的前提：
//   - 查到    → (rec, true, nil)
//   - 确认未交接 → (零值, false, nil)
//   - 查询不可达 → (零值, false, err)
//
// 把后两者合并，必然在其中一侧出错：合成「查不到」会把一条已交接的消息再交
// 一次，合成「不可达」会把消息永远卡在 stored。
type Authority interface {
	LookupHandoff(ctx context.Context, recipient, msgID string) (HandoffReceipt, bool, error)
}

// LocalAuthority 把本账本当权威用（单进程单库起步形态）。
type LocalAuthority struct{ l *Ledger }

// NewLocalAuthority 包一个账本。
func NewLocalAuthority(l *Ledger) LocalAuthority { return LocalAuthority{l: l} }

// LookupHandoff 实现 Authority。
func (a LocalAuthority) LookupHandoff(ctx context.Context, recipient, msgID string) (HandoffReceipt, bool, error) {
	rec, err := a.l.HandoffReceiptOf(ctx, recipient, msgID)
	switch {
	case err == nil:
		return rec, true, nil
	case errors.Is(err, ErrNoHandoffReceipt):
		return HandoffReceipt{}, false, nil // 确认未交接
	default:
		return HandoffReceipt{}, false, err // 查询不可达
	}
}

// QueueProbe 报一台设备上那条消息的**物理队列**还在不在。
//
// 入队凭据说「登记过」，这个探针说「东西还在不在」。两者不是一回事：
// bridge 本地队列连同状态目录被整体丢失时，凭据还在、队列没了。
type QueueProbe interface {
	QueueUsable(ctx context.Context, recipient, msgID, device string) (bool, error)
}

// AllQueuesUsable 是默认探针：认为所有已登记且未失效的队列都还在。
type AllQueuesUsable struct{}

// QueueUsable 实现 QueueProbe。
func (AllQueuesUsable) QueueUsable(context.Context, string, string, string) (bool, error) {
	return true, nil
}

// HandoffGate 回答「此刻可不可以把这条消息交给这台设备上的 agent」。
//
// 🔴 它是对账**不得绕过在线资格与可信路由**那条判据的落点。
// 路由规则只存在收信方本地，账本看不到它；所以这件事必须由上层（持有路由表与
// 设备资格的那一层）回答，账本只负责**不放行就不交接**。
//
// 传 nil 即「没有闸门」——那不是默认放行，是拒绝交接。
type HandoffGate interface {
	MayHandoff(ctx context.Context, recipient, msgID, device string) (agent string, ok bool, reason string, err error)
}

// closedGate 是没传闸门时的默认：一律不放行。
type closedGate struct{}

func (closedGate) MayHandoff(context.Context, string, string, string) (string, bool, string, error) {
	return "", false, "没有交接闸门", nil
}

// Outcome 是一次对账的结果类别。三种，各走各的处置，MUST NOT 混为一谈。
type Outcome string

const (
	// OutcomeAuthorityUnreachable 是结果一：权威查询不可达。
	// 处置＝保持未知、保留当前那一段状态，不续投、不补队列、不改判。
	OutcomeAuthorityUnreachable Outcome = "authority_unreachable"
	// OutcomeHandoffFound 是结果二：查到最终交接凭据。
	// 处置＝判 given 并只更新状态，不再做任何投递动作。
	OutcomeHandoffFound Outcome = "handoff_found"
	// OutcomeHandedOnExistingQueue 是结果三之一：确认未交接且原队列可用。
	// 处置＝用**原队列**做幂等交接，不补队列、不重发。
	OutcomeHandedOnExistingQueue Outcome = "handed_on_existing_queue"
	// OutcomeRequeuedAfterInvalidation 是结果三之二：确认未交接且队列已丢。
	// 处置＝先失效旧入队记录，再按原消息 ID 与原幂等键补一次队列。
	OutcomeRequeuedAfterInvalidation Outcome = "requeued_after_invalidation"
	// OutcomeNothingToDo 是结果三之三：确认未交接，且这条消息压根还没入队到
	// 任何设备。它仍停在 accepted，等设备上线再投；这不是未知，也不是失败。
	OutcomeNothingToDo Outcome = "nothing_to_do"
	// OutcomeHandoffNotPermitted 是结果三之四：确认未交接、原队列也还在，
	// 但此刻**不允许**交接——在线资格或可信路由其中之一不成立。
	//
	// 🔴 处置＝什么都不做，保留当前那一段状态。它 MUST NOT 被当成「交接成功」，
	// 也 MUST NOT 被当成失败：资格与路由随时可能恢复，下一轮对账再判。
	OutcomeHandoffNotPermitted Outcome = "handoff_not_permitted"
)

// ReconcileResult 是一次对账的完整读数。
type ReconcileResult struct {
	Outcome Outcome
	// Segment 是处置之后按全体设备重算出来的那一段。
	Segment Segment
	// Unknown 为真表示这条消息当前被标为「结果未知」。
	Unknown bool
	// Handoff 在结果二与结果三之一时带上那份最终交接凭据。
	Handoff HandoffReceipt
	// InvalidatedDevices 列出本次被显式失效的入队记录所在设备。
	InvalidatedDevices []string
	// RequeuedDevice 是本次补队列落到的设备。
	RequeuedDevice string
	// IdemKeyUnchanged 在补队列时断言幂等键没变。
	IdemKeyUnchanged bool
	// NotPermittedReason 在结果三之四时说明闸门为什么不放行。
	NotPermittedReason string
}

// Reconcile 对一条结果未回的消息做对账。
//
// 判据 DW05-DL-003-S02 的四个 AND 分支逐条落在这里：
//
//	结果一 权威查询不可达 → 标未知、保段、什么都不做
//	结果二 查到最终交接凭据 → 判 given、不再投递
//	结果三 确认未交接 → 再看入队记录是否可用：
//	         可用 → 用原队列做幂等交接
//	         已丢 → 先失效旧记录，再按原消息 ID 与原幂等键补一次队列
//
// 🔴 在任何一种结果下，MUST NOT 把入队凭据当作已交接的依据。本函数从头到尾
// 没有任何一处读入队凭据来判 given：given 只来自 Authority 查到的最终交接
// 凭据，或本次幂等交接自己登记的那一份。
func (l *Ledger) Reconcile(ctx context.Context, recipient, msgID, agent string, auth Authority, probe QueueProbe, sink AgentSink, gate HandoffGate) (res ReconcileResult, err error) {
	if probe == nil {
		probe = AllQueuesUsable{}
	}
	if sink == nil {
		// 🔴 没有 sink 就做不成交接：宁可在这里明说，也不要悄悄走到
		// 「只写凭据、没真投」那条老路上去。
		sink = refusingSink{}
	}
	if gate == nil {
		gate = closedGate{}
	}
	// unknownWanted 记这一次对账要把未知标记**落上**还是**清掉**。
	//
	// 🔴 未知的升降**不推状态版本**。Snapshot 现在只带（那一段，版本）这一对，
	// 展示面只比版本；推了就会把未知的升降误记成段态变化。取「不推」是因为
	// 导出面每次都全量重读 Unknown，所以不推是自洽的——支撑点就是那一次重读，
	// 它有专门的读数盯着。将来若要推，必须同时把 Unknown 纳进 Snapshot 并改成
	// 三元比较，那是另一件事。
	unknownWanted := false
	attemptID, idErr := l.newAttemptID()
	if idErr != nil {
		return ReconcileResult{}, idErr
	}
	if startErr := l.record(ctx, Event{
		Recipient: recipient, MessageID: msgID, Kind: EventReconcileStart,
		AgentID: agent, AttemptID: attemptID,
	}); startErr != nil {
		return ReconcileResult{}, startErr
	}
	defer func() {
		// 🔴 结局落账**不复用已取消的上下文**：请求取消之后这一笔照样要记下来，
		// 否则取消那一路看起来就像没跑过。
		rc := context.WithoutCancel(ctx)
		nowMS := dwtime.Millis(l.clk.Now())
		if err != nil {
			// 这一次以错误收场：记下来，别让它看起来像没跑过。
			if recErr := l.record(rc, Event{
				Recipient: recipient, MessageID: msgID, Kind: EventReconcile,
				AgentID: agent, Outcome: ReconcileFailed, Reason: err.Error(),
				AttemptID: attemptID,
			}); recErr != nil {
				// 🔴 两件都要记：原错误说明业务上出了什么事，这一条说明
				// 「那条结局没写进去」。
				if secondErr := l.record(rc, Event{
					Recipient: recipient, MessageID: msgID, Kind: EventReconcile,
					AgentID: agent, Outcome: ReconcileOutcomeWriteFailed,
					Reason: recErr.Error(), AttemptID: attemptID,
				}); secondErr != nil {
					err = fmt.Errorf("%w（结局落账也失败: %v；补记也失败: %v）",
						err, recErr, secondErr)
				}
			}
			return
		}
		if res.Outcome == "" {
			return
		}
		err = l.db.InTx(ctx, store.Normal, func(tx store.Tx) error {
			if unknownWanted {
				if e := markUnknownTx(ctx, tx, recipient, msgID, nowMS); e != nil {
					return e
				}
			} else if e := clearUnknownTx(ctx, tx, recipient, msgID); e != nil {
				return e
			}
			return recordTx(ctx, tx, Event{
				Recipient: recipient, MessageID: msgID, Kind: EventReconcile,
				DeviceID: res.RequeuedDevice, AgentID: agent,
				Outcome: string(res.Outcome), Detail: string(res.Segment.State),
				Reason: res.NotPermittedReason, AttemptID: attemptID,
			}, nowMS)
		})
		if err != nil {
			// 结局落账这一步自己失败了：另记一条，别让这一次看起来像没跑过。
			if noteErr := l.record(context.WithoutCancel(ctx), Event{
				Recipient: recipient, MessageID: msgID, Kind: EventReconcile,
				AgentID: agent, Outcome: ReconcileOutcomeWriteFailed,
				Reason: err.Error(), AttemptID: attemptID,
			}); noteErr != nil {
				err = fmt.Errorf("%w（补记也失败: %w）", err, noteErr)
			}
		}
	}()
	rec, found, lookupErr := auth.LookupHandoff(ctx, recipient, msgID)
	if lookupErr != nil {
		// —— 结果一：权威查询不可达 ——
		unknownWanted = true
		seg, segErr := l.Segment(ctx, recipient, msgID)
		if segErr != nil {
			return ReconcileResult{}, segErr
		}
		return ReconcileResult{
			Outcome: OutcomeAuthorityUnreachable, Segment: seg, Unknown: true,
		}, nil
	}
	// 查询可达：无论结果二还是结果三，未知态都该退出了（见上面那个 defer，
	// 清未知与这一次对账的流水在同一个提交里）。
	// 🔴 「查询可达而确认未交接」MUST NOT 被算作未知（DW05-DL-003-S20）。

	if found {
		// —— 结果二：查到最终交接凭据 ——
		//
		// 🔴 权威说「已交」而本地没有那份凭据时，不能直接宣布 given 就走人：
		// 本地三段是按本地凭据算的，不同步的话状态与结论会一直对不上。
		// 先校验权威回来的那一份确实是这条消息的，再落到本地，然后才退出未知。
		if err := l.syncAuthoritativeHandoff(ctx, recipient, msgID, rec); err != nil {
			return ReconcileResult{}, err
		}
		seg, err := l.Segment(ctx, recipient, msgID)
		if err != nil {
			return ReconcileResult{}, err
		}
		if seg.State != Given {
			return ReconcileResult{}, fmt.Errorf(
				"dw05/ledger: 查到交接凭据但重算出 %s，三段判定与凭据不一致", seg.State)
		}
		return ReconcileResult{Outcome: OutcomeHandoffFound, Segment: seg, Handoff: rec}, nil
	}

	// —— 结果三：确认未交接 ——
	receipts, err := l.EnqueueReceipts(ctx, recipient, msgID)
	if err != nil {
		return ReconcileResult{}, err
	}
	intents, err := l.OpenRequeueIntents(ctx, recipient, msgID)
	if err != nil {
		return ReconcileResult{}, err
	}
	owed := make(map[string]int64, len(intents))
	for _, it := range intents {
		if prev, ok := owed[it.DeviceID]; !ok || it.Attempt > prev {
			owed[it.DeviceID] = it.Attempt
		}
	}
	var (
		usable      []string
		lost        []string
		invalidated []string
	)
	for _, r := range receipts {
		if r.Invalidated {
			continue
		}
		// 🔴 意图按**最新 attempt** 关联：欠的是哪一次就只抵那一次。
		// 补件之后记录另起一次 attempt，旧意图于是不再压住新的那一条。
		if at, ok := owed[r.DeviceID]; ok && at >= r.Attempt {
			lost = append(lost, r.DeviceID)
			continue
		}
		ok, err := probe.QueueUsable(ctx, recipient, msgID, r.DeviceID)
		if err != nil {
			return ReconcileResult{}, err
		}
		if ok {
			usable = append(usable, r.DeviceID)
		} else {
			lost = append(lost, r.DeviceID)
		}
	}

	// 🔴 失效先于一切，**不**因为「还有别的队列能用」就提前返回。
	// 好坏混合时提前返回会把坏队列那条记录留成可用，于是它继续撑着 stored，
	// 而且下一轮对账又会把它当成「可用」再试一次。
	//
	// 🔴 次序是「先落意图、再失效」。反过来的话，崩在两步之间就只剩一条
	// 失效记录、没有任何「还欠一次补队列」的痕迹。
	for _, dev := range lost {
		rec, err := l.EnqueueReceiptOf(ctx, recipient, msgID, dev)
		if err != nil {
			return ReconcileResult{}, err
		}
		if err := l.openIntentAt(ctx, recipient, msgID, dev, rec.IdemKey, rec.Attempt); err != nil {
			return ReconcileResult{}, err
		}
		if _, err := l.InvalidateEnqueue(ctx, recipient, msgID, dev, ReasonQueueLost); err != nil {
			return ReconcileResult{}, err
		}
		invalidated = append(invalidated, dev)
	}

	if len(usable) > 0 {
		// 🔴 交接之前先过闸门：在线资格与可信路由都要成立。
		// 对账 MUST NOT 自己开一条绕过它们直接进 given 的路——路由规则只存在
		// 收信方本地，账本看不到；不放行就不交接，不是默认放行。
		var (
			chosen      string
			chosenAgent string
			refusals    []string
		)
		for _, dev := range usable {
			gatedAgent, permitted, reason, err := gate.MayHandoff(ctx, recipient, msgID, dev)
			if err != nil {
				return ReconcileResult{}, err
			}
			if !permitted {
				refusals = append(refusals, dev+"："+reason)
				continue
			}
			// 🔴 放行却没给出 agent 等于「不知道交给谁」：凭据上的 agent 是
			// 对外说法的一部分，不能写个空串充数。
			if gatedAgent == "" {
				refusals = append(refusals, dev+"：闸门放行却没有给出 agent")
				continue
			}
			chosen, chosenAgent = dev, gatedAgent
			break
		}
		if chosen == "" {
			seg, err := l.Segment(ctx, recipient, msgID)
			if err != nil {
				return ReconcileResult{}, err
			}
			return ReconcileResult{
				Outcome: OutcomeHandoffNotPermitted, Segment: seg,
				InvalidatedDevices: invalidated,
				NotPermittedReason: strings.Join(refusals, "；"),
			}, nil
		}
		// 🔴 闸门与投递面绑在**同一台设备**上：放行的是哪一台，投出去的就得是
		// 哪一台。两者错开等于拿甲机的资格去投乙机。
		device := chosen
		agent = chosenAgent
		// 队列可用：用**原队列**做幂等交接。不补队列、不重发。
		h, _, err := l.handoffOnExistingQueue(ctx, recipient, msgID, device, agent, sink)
		if err != nil {
			return ReconcileResult{}, err
		}
		seg, err := l.Segment(ctx, recipient, msgID)
		if err != nil {
			return ReconcileResult{}, err
		}
		return ReconcileResult{
			Outcome: OutcomeHandedOnExistingQueue, Segment: seg, Handoff: h,
			InvalidatedDevices: invalidated,
		}, nil
	}

	target, intentKey, hasIntent, err := l.openRequeueIntent(ctx, recipient, msgID)
	if err != nil {
		return ReconcileResult{}, err
	}
	if !hasIntent {
		// 兜底：意图本身也可能丢（崩在落意图之前，或者失效是别处做的）。
		// 这时按**已失效且原因是队列丢失**的那些记录接着做完——
		// 🔴 只认 queue-lost：绑定被撤销那一路不补队列（见下面的资格判定）。
		dev, key, ok, err := l.resumableFromInvalidated(ctx, recipient, msgID)
		if err != nil {
			return ReconcileResult{}, err
		}
		if ok {
			target, intentKey, hasIntent = dev, key, true
			if err := l.openIntentAt(ctx, recipient, msgID, dev, key, 0); err != nil {
				return ReconcileResult{}, err
			}
		}
	}
	if !hasIntent {
		if len(lost) == 0 {
			// 第四种事实情形：确认未交接，且从未入队到任何设备。
			// 🔴 它仍停 accepted，等设备上线再投；不动作、不判未知。
			seg, err := l.Segment(ctx, recipient, msgID)
			if err != nil {
				return ReconcileResult{}, err
			}
			return ReconcileResult{Outcome: OutcomeNothingToDo, Segment: seg}, nil
		}
		target = lost[0]
		rec, err := l.EnqueueReceiptOf(ctx, recipient, msgID, target)
		if err != nil {
			return ReconcileResult{}, err
		}
		intentKey = rec.IdemKey
		if err := l.openIntentAt(ctx, recipient, msgID, target, intentKey, rec.Attempt); err != nil {
			return ReconcileResult{}, err
		}
	}

	// 🔴 只有「队列丢失」才补队列。设备绑定被撤销那一路 MUST NOT 补：
	// 那台设备已经没资格收件，补过去等于往一个不该收件的设备上再放一份。
	eligible, err := l.deviceEligible(ctx, recipient, target)
	if err != nil {
		return ReconcileResult{}, err
	}
	if !eligible {
		if err := l.settleIntent(ctx, recipient, msgID, target); err != nil {
			return ReconcileResult{}, err
		}
		seg, err := l.Segment(ctx, recipient, msgID)
		if err != nil {
			return ReconcileResult{}, err
		}
		return ReconcileResult{
			Outcome: OutcomeNothingToDo, Segment: seg,
			InvalidatedDevices: invalidated,
		}, nil
	}

	after, seg, err := l.Requeue(ctx, recipient, msgID, target)
	if err != nil {
		return ReconcileResult{}, err
	}
	if err := l.settleIntent(ctx, recipient, msgID, target); err != nil {
		return ReconcileResult{}, err
	}
	return ReconcileResult{
		Outcome:            OutcomeRequeuedAfterInvalidation,
		Segment:            seg,
		InvalidatedDevices: invalidated,
		RequeuedDevice:     target,
		IdemKeyUnchanged:   after.IdemKey == intentKey,
	}, nil
}

// syncAuthoritativeHandoff 原子地核验并同步权威凭据，并一并清掉未知标记。
func (l *Ledger) syncAuthoritativeHandoff(ctx context.Context, recipient, msgID string, rec HandoffReceipt) error {
	if rec.Recipient != recipient || rec.MessageID != msgID {
		return fmt.Errorf(
			"dw05/ledger: 权威回来的凭据键是 (%s,%s)，本次对账的键是 (%s,%s)，拒绝采信",
			rec.Recipient, rec.MessageID, recipient, msgID)
	}
	if rec.Proof == "" {
		return fmt.Errorf("%w: 权威回来的凭据没有成功证据", ErrNoDeliveryProof)
	}
	if rec.DeviceID == "" || rec.AgentID == "" {
		return fmt.Errorf("dw05/ledger: 权威回来的凭据缺设备或 agent，拒绝采信")
	}
	handedAt := rec.HandedAt
	if handedAt.IsZero() {
		handedAt = l.clk.Now()
	}

	var conflict string
	err := l.db.InTx(ctx, store.Full, func(tx store.Tx) error {
		var (
			dev, ag, pf string
			ms          int64
		)
		scanErr := tx.QueryRow(ctx, `
            SELECT device_id, agent_id, handed_at_ms, proof FROM dw05_handoff_receipts
             WHERE recipient_principal = ? AND msg_id = ?`, recipient, msgID).
			Scan(&dev, &ag, &ms, &pf)
		switch {
		case scanErr == nil:
			if dev != rec.DeviceID || ag != rec.AgentID || pf != rec.Proof {
				conflict = fmt.Sprintf(
					"本地 device=%s agent=%s proof=%s ／ 权威 device=%s agent=%s proof=%s",
					dev, ag, pf, rec.DeviceID, rec.AgentID, rec.Proof)
				return ErrAuthorityConflict
			}
			// 一模一样：不重复写，只把未知清掉。
		case errors.Is(scanErr, sql.ErrNoRows):
			if _, e := tx.Exec(ctx, `
                INSERT INTO dw05_handoff_receipts(recipient_principal, msg_id,
                    device_id, agent_id, handed_at_ms, proof)
                VALUES (?, ?, ?, ?, ?, ?)`,
				recipient, msgID, rec.DeviceID, rec.AgentID,
				dwtime.Millis(handedAt), rec.Proof); e != nil {
				return e
			}
			// 凭据在手，认领随之结清。
			if _, e := tx.Exec(ctx,
				`DELETE FROM dw05_handoff_claims
                  WHERE recipient_principal = ? AND msg_id = ?`,
				recipient, msgID); e != nil {
				return e
			}
		default:
			return scanErr
		}
		// 🔴 与落凭据同一个事务：采信权威的那一刻，未知就不该再挂着。
		if _, e := tx.Exec(ctx,
			`DELETE FROM dw05_unknown_marks WHERE recipient_principal = ? AND msg_id = ?`,
			recipient, msgID); e != nil {
			return e
		}
		// 🔴 状态版本也在这个事务里递增。
		return bumpStateVersionTx(ctx, tx, recipient, msgID, dwtime.Millis(handedAt))
	})
	if conflict != "" {
		// 🔴 冲突证据写在事务**之外**：那个事务已经回滚了，证据要留得下来。
		if recErr := l.record(ctx, Event{
			Recipient: recipient, MessageID: msgID, Kind: EventAuthorityConflict,
			DeviceID: rec.DeviceID, AgentID: rec.AgentID,
			Outcome: "halted", Detail: conflict,
		}); recErr != nil {
			return recErr
		}
		return fmt.Errorf("%w: %s", ErrAuthorityConflict, conflict)
	}
	return err
}

// openIntentAt 落一条「还欠一次补队列」的意图，并记下它关联的那次 attempt。
func (l *Ledger) openIntentAt(ctx context.Context, recipient, msgID, device, idemKey string, attempt int64) error {
	_, err := l.db.Exec(ctx, `
        INSERT INTO dw05_requeue_intents(recipient_principal, msg_id, device_id,
            idem_key, attempt, created_ms, settled)
        VALUES (?, ?, ?, ?, ?, ?, 0)
        ON CONFLICT(recipient_principal, msg_id, device_id)
        DO UPDATE SET settled = 0, idem_key = excluded.idem_key,
                      attempt = excluded.attempt`,
		recipient, msgID, device, idemKey, attempt, dwtime.Millis(l.clk.Now()))
	return err
}

// OpenRequeueIntent 显式落一条补队列意图（演练与测试用）。
func (l *Ledger) OpenRequeueIntent(ctx context.Context, recipient, msgID, device string) error {
	rec, err := l.EnqueueReceiptOf(ctx, recipient, msgID, device)
	if err != nil {
		return err
	}
	return l.openIntentAt(ctx, recipient, msgID, device, rec.IdemKey, rec.Attempt)
}

// RequeueIntent 是一条补队列意图。
type RequeueIntent struct {
	Recipient string
	MessageID string
	DeviceID  string
	IdemKey   string
	// Attempt 是落这条意图时那台设备上的**最新 attempt**。
	//
	// 🔴 按最新 attempt 关联，意图才说得清「要补的是哪一次」：
	// 不带它的话，补完一次之后那条意图看起来仍然适用于新的 attempt。
	Attempt int64
}

// OpenRequeueIntents 列出未了结的补队列意图。
func (l *Ledger) OpenRequeueIntents(ctx context.Context, recipient, msgID string) ([]RequeueIntent, error) {
	rows, err := l.db.Query(ctx, `
        SELECT device_id, idem_key, attempt FROM dw05_requeue_intents
         WHERE recipient_principal = ? AND msg_id = ? AND settled = 0
         ORDER BY device_id`, recipient, msgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RequeueIntent
	for rows.Next() {
		it := RequeueIntent{Recipient: recipient, MessageID: msgID}
		if err := rows.Scan(&it.DeviceID, &it.IdemKey, &it.Attempt); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// openRequeueIntent 查未了结的补队列意图。
func (l *Ledger) openRequeueIntent(ctx context.Context, recipient, msgID string) (device, idemKey string, found bool, err error) {
	row, err := l.db.QueryRow(ctx, `
        SELECT device_id, idem_key FROM dw05_requeue_intents
         WHERE recipient_principal = ? AND msg_id = ? AND settled = 0
         ORDER BY device_id LIMIT 1`, recipient, msgID)
	if err != nil {
		return "", "", false, err
	}
	if err := row.Scan(&device, &idemKey); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", "", false, nil
		}
		return "", "", false, err
	}
	return device, idemKey, true, nil
}

// resumableFromInvalidated 从已失效的入队记录里找一条可以接着补的。
//
// 🔴 只挑原因为「队列丢失」的那些。设备绑定被撤销留下的失效记录 MUST NOT
// 被当成待补项——那台设备已经没资格收件了。
func (l *Ledger) resumableFromInvalidated(ctx context.Context, recipient, msgID string) (device, idemKey string, found bool, err error) {
	row, err := l.db.QueryRow(ctx, `
        SELECT device_id, idem_key FROM dw05_enqueue_receipts
         WHERE recipient_principal = ? AND msg_id = ? AND invalidated = 1
           AND invalidated_reason = ?
         ORDER BY device_id, attempt DESC LIMIT 1`,
		recipient, msgID, ReasonQueueLost)
	if err != nil {
		return "", "", false, err
	}
	if err := row.Scan(&device, &idemKey); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", "", false, nil
		}
		return "", "", false, err
	}
	return device, idemKey, true, nil
}

// newAttemptID 给一次对账尝试生成一个稳定标识。
func (l *Ledger) newAttemptID() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("dw05/ledger: 取对账尝试标识的随机数失败: %w", err)
	}
	return "rc-" + hex.EncodeToString(b[:]), nil
}

// settleIntent 了结一条补队列意图。
func (l *Ledger) settleIntent(ctx context.Context, recipient, msgID, device string) error {
	_, err := l.db.Exec(ctx, `
        UPDATE dw05_requeue_intents SET settled = 1
         WHERE recipient_principal = ? AND msg_id = ? AND device_id = ?`,
		recipient, msgID, device)
	return err
}

// handoffOnExistingQueue 在原队列上做一次幂等交接。
func (l *Ledger) handoffOnExistingQueue(ctx context.Context, recipient, msgID, device, agent string, sink AgentSink) (HandoffReceipt, bool, error) {
	return l.HandoffWithProof(ctx, recipient, msgID, device, agent, sink)
}

func receiptKeyOf(receipts []EnqueueReceipt, device string) string {
	for _, r := range receipts {
		if r.DeviceID == device {
			return r.IdemKey
		}
	}
	return ""
}

// markUnknown 标「结果未知」。
//
// 🔴 未知态**只由权威查询不可达构成**（DW05-DL-003-S20）。它保留当前那一段
// 状态、不自动重发，只能由「查询恢复可达并给出结果二或结果三」收敛。
// 🔴 MUST NOT 把「停在 stored」写成未知态的固定出口——那样权威恢复后就没有
// 退出未知的路径了。本实现的出口在 Reconcile 开头那一句 clearUnknown。
func (l *Ledger) markUnknown(ctx context.Context, recipient, msgID string) error {
	return l.db.InTx(ctx, store.Normal, func(tx store.Tx) error {
		return markUnknownTx(ctx, tx, recipient, msgID, dwtime.Millis(l.clk.Now()))
	})
}

// markUnknownTx 在调用方的事务里落未知标记。
func markUnknownTx(ctx context.Context, tx store.Tx, recipient, msgID string, nowMS int64) error {
	_, err := tx.Exec(ctx, `
        INSERT INTO dw05_unknown_marks(recipient_principal, msg_id, marked_at_ms)
        VALUES (?, ?, ?)
        ON CONFLICT(recipient_principal, msg_id) DO NOTHING`,
		recipient, msgID, nowMS)
	return err
}

// clearUnknownTx 在调用方的事务里清未知标记。
func clearUnknownTx(ctx context.Context, tx store.Tx, recipient, msgID string) error {
	_, err := tx.Exec(ctx,
		`DELETE FROM dw05_unknown_marks WHERE recipient_principal = ? AND msg_id = ?`,
		recipient, msgID)
	return err
}

// Unknown 报这条消息当前是不是「结果未知」。
//
// 🔴 这个标记只进展示（DW05-DL-002-S04）。Segment MUST NOT 读它：未知态
// **保留**当前那一段状态，它不是第五段。
func (l *Ledger) Unknown(ctx context.Context, recipient, msgID string) (bool, error) {
	row, err := l.db.QueryRow(ctx, `
        SELECT count(*) FROM dw05_unknown_marks
         WHERE recipient_principal = ? AND msg_id = ?`, recipient, msgID)
	if err != nil {
		return false, err
	}
	var n int
	if err := row.Scan(&n); err != nil {
		return false, err
	}
	return n > 0, nil
}

// MarkUnknown 是给「权威查询不可达」那条路径的显式入口（演练与测试用）。
func (l *Ledger) MarkUnknown(ctx context.Context, recipient, msgID string) error {
	return l.markUnknown(ctx, recipient, msgID)
}

// UnreachableAuthority 是一个恒「查询不可达」的权威，用来造未知态。
type UnreachableAuthority struct{ Err error }

// LookupHandoff 实现 Authority，恒返回错误。
func (u UnreachableAuthority) LookupHandoff(context.Context, string, string) (HandoffReceipt, bool, error) {
	if u.Err != nil {
		return HandoffReceipt{}, false, u.Err
	}
	return HandoffReceipt{}, false, store.ErrNotFound
}

// LostQueues 是一个把指定设备报成「队列已丢」的探针。
type LostQueues struct{ Devices map[string]bool }

// QueueUsable 实现 QueueProbe。
func (p LostQueues) QueueUsable(_ context.Context, _, _, device string) (bool, error) {
	return !p.Devices[device], nil
}

// refusingSink 是 Reconcile 没拿到 sink 时的占位：它只会拒绝。
//
// 🔴 它存在的意义是让「忘了传 sink」变成一次显式失败，而不是变成
// 「写了凭据却没真投」。
type refusingSink struct{}

func (refusingSink) DeliverToAgent(context.Context, AgentDelivery) (string, error) {
	return "", fmt.Errorf("%w: 对账没有拿到 agent 投递面", ErrNoDeliveryProof)
}

// LookupDelivery 实现 AgentSink：没有投递面就查不了下游。
func (refusingSink) LookupDelivery(context.Context, string, string) (string, bool, error) {
	return "", false, fmt.Errorf("%w: 对账没有拿到 agent 投递面", ErrNoDeliveryProof)
}
