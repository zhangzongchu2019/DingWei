// Package ledger 是 0.5 的投递账本：四态、三段判定、两种凭据、幂等交接、
// 先对账后续投。
//
// 🔴 本包 MUST NOT 读 answered。answered 是「有一条回信引用了原消息 ID」的
// 派生视图，它住在 derived 子包里，本包不 import 它——这条反面判据
// （DW05-DL-001-S04）靠结构与一道自动检查共同保证，而不是靠自觉。
//
// 🔴 本包也 MUST NOT 读「设备在不在线」。三段只看两件事实，
// 设备在线与否、使用者是否注销、ACK 是否收到都不改变归属。
package ledger

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/binding"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dedup"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtime"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/store"
)

// Message 是一条被受理的消息在账本里的身份。
type Message struct {
	MessageID     string
	Sender        string
	Recipient     string
	ContentDigest string
	// InReplyTo 为空表示不是回信。
	InReplyTo string
	// Body 是原件正文。Hub 侧留一份，续投与补队列都从这里取
	// （DW05-DL-003-S07／S11）。
	Body []byte
	// Link 是账本关联与授权来源，三项全由已验证块算出。
	Link Link
}

// Link 是一条消息在账本上的关联与授权来源记录。
//
// 🔴 它**真实落账**：DW05-AD-002-S08 要比的是两组账本行上的关联字段，
// 只在返回值里构造一遍、库里什么都没有的话，那条判据比的就是一个临时结构体。
type Link struct {
	Principal      string
	Device         string
	AuthKind       string
	AuthRef        string
	AuthGeneration int64
}

// EnqueueReceipt 是**入队凭据**。
//
// 🔴 它只表示已持久入队到这台设备的收件箱，MUST NOT 被当作已交给 agent 的
// 证明（DW05-DL-003-S01）。字段 OnlyMeansEnqueued 不是装饰：它让「只表示已
// 入队」变成一个带得走的读数，对账与排错都能据它核对自己有没有读错凭据。
type EnqueueReceipt struct {
	Recipient string
	MessageID string
	DeviceID  string
	// Attempt 是这台设备上的第几次入队。
	//
	// 🔴 它不是重试计数器，而是 DW05-DL-003-S11 的留档位：被显式失效的那一次
	// 原样留下，补队列另起一次。末态因此能分辨「失效过再补」与「压根没失效」。
	Attempt           int64
	IdemKey           string
	ContentDigest     string
	EnqueuedAt        time.Time
	Invalidated       bool
	InvalidatedReason string
	OnlyMeansEnqueued bool
}

// HandoffReceipt 是**最终交接凭据**。键里没有设备：全局至多一份。
type HandoffReceipt struct {
	Recipient string
	MessageID string
	DeviceID  string
	AgentID   string
	HandedAt  time.Time
	// Proof 是 agent 侧回出的真实成功证据。空证据即不成交接。
	Proof string
}

// AgentDelivery 是一次真实投递的入参。
type AgentDelivery struct {
	Recipient string
	MessageID string
	DeviceID  string
	AgentID   string
	// Body 是从设备收件箱里取出来的原件正文。
	Body []byte
}

// AgentSink 是「把消息真的交给 agent」这一步。
//
// 🔴 两件事都要有，缺一不可：
//
//   - DeliverToAgent 必须回出一条非空的成功证据。本包不替它编造证据：
//     没有证据就没有 given（DW05-DL-001-S01 的 ACK 锚点）。
//   - LookupDelivery 必须能按「收件主体 + 消息 ID」查出**下游自己**有没有
//     执行过这一条。这是「只交一次」真正的落点：认领只是协调，不是保证。
//     下游已接收而确认在回程丢失时，只有问下游才知道那一次到底算不算数；
//     不问就重试，就是重复交接。
//
// 下游 MUST 按「收件主体 + 消息 ID」做持久幂等：同一条消息被投第二次时
// 回出同一份证据、不再执行。
type AgentSink interface {
	DeliverToAgent(ctx context.Context, d AgentDelivery) (proof string, err error)
	LookupDelivery(ctx context.Context, recipient, msgID string) (proof string, done bool, err error)
}

// 可区分的错误。
var (
	// ErrUnknownMessage 是账本里没有这条消息。
	ErrUnknownMessage = errors.New("dw05/ledger: 消息不在账本里")
	// ErrSameKeyOtherContent 是同键异内容。回报冲突，MUST NOT 覆盖原件、
	// MUST NOT 当作重复静默丢弃（DW05-DL-003-S05）。
	ErrSameKeyOtherContent = fmt.Errorf("%w: 同键异内容", store.ErrConflict)
	// ErrNoEnqueueReceipt 是按键查不到入队凭据。
	ErrNoEnqueueReceipt = errors.New("dw05/ledger: 入队凭据不存在")
	// ErrNoHandoffReceipt 是按键查不到最终交接凭据。
	// 🔴 它表示「确认未交接」，与「权威查询不可达」是两件事。
	ErrNoHandoffReceipt = errors.New("dw05/ledger: 最终交接凭据不存在")
	// ErrNoUsableQueue 是「这台设备上没有可用入队记录」。
	//
	// 🔴 它是交接的前提：入队凭据与交接凭据的分工，只有在「没入队就不能交接」
	// 成立时才有意义。否则 given 变成一个不需要任何前提的状态。
	ErrNoUsableQueue = errors.New("dw05/ledger: 该设备上没有可用入队记录，不得交接")
	// ErrNoDeliveryProof 是 agent 侧没有回出真实成功证据。
	ErrNoDeliveryProof = errors.New("dw05/ledger: 缺少 agent 侧的真实成功证据")
	// ErrTerminalGiven 是「这条消息已经是 given，不接受改判」。
	//
	// 🔴 责任止于 given：它若还能被后续写入翻掉，就不是终态。
	ErrTerminalGiven = errors.New("dw05/ledger: 已交接的消息不接受改判")
	// ErrDeviceNotEligible 是这台设备当前没有资格接收新入队件
	// （注销、绑定被撤销或绑定已过期）。
	ErrDeviceNotEligible = errors.New("dw05/ledger: 该设备当前无资格新入队")
	// ErrReplay 是这条签名之前已被受理过。
	ErrReplay = errors.New("dw05/ledger: 签名重放")
	// ErrTerminalFailed 是「这条消息已被明确判为失败，不接受交接」。
	//
	// 🔴 失败与认领互斥：先判失败再交接也能写出最终凭据的话，
	// 账本上就会出现 failed 与最终凭据并存——那两件事互相否认。
	ErrTerminalFailed = errors.New("dw05/ledger: 已判失败的消息不接受交接")
	// ErrClaimInFlight 是「这条消息正被交接，此刻不接受判失败」。
	ErrClaimInFlight = errors.New("dw05/ledger: 交接进行中，不接受判失败")
	// ErrBindingVersionChanged 是「验签那一刻读到的绑定版本，到提交时已经变了」。
	ErrBindingVersionChanged = errors.New("dw05/ledger: 设备绑定版本已变")
	// ErrFrozenFieldChanged 是「同一条消息 ID 的再次受理，冻结项对不上」。
	ErrFrozenFieldChanged = errors.New("dw05/ledger: 与受理时冻结的字段不符")
	// ErrNotRequeueable 是「这条入队记录不该被补件复活」。
	//
	// 🔴 队列丢失与绑定撤销要分开处置：前者补件，后者不补——那台设备已经
	// 没资格收件了，补过去等于往一个不该收件的设备上再放一份。
	ErrNotRequeueable = errors.New("dw05/ledger: 该入队记录不可补件")
	// ErrAuthorityConflict 是「权威回来的凭据与本地那一份对不上」。
	ErrAuthorityConflict = errors.New("dw05/ledger: 权威凭据与本地凭据冲突")
)

// 入队记录失效的原因码。
//
// 🔴 区分它们是必需的：队列丢失要补队列，设备绑定被撤销**不补**——
// 那台设备已经没资格收件了，补过去等于往一个不该收件的设备上再放一份。
const (
	// ReasonQueueLost 是 bridge 本地队列连同状态目录整体丢失。
	ReasonQueueLost = "queue-lost"
	// ReasonBindingRevoked 是设备绑定被撤销。
	ReasonBindingRevoked = "device-binding-revoked"
)

// Ledger 是账本。
type Ledger struct {
	db  *store.DB
	reg *binding.Registry
	clk dwtime.Clock
	// claimExpiry 与 lookupBackoff 为 0 时用各自的默认值。
	claimExpiry   time.Duration
	lookupBackoff time.Duration
}

// New 造一个账本。
func New(db *store.DB, reg *binding.Registry, clk dwtime.Clock) *Ledger {
	return &Ledger{db: db, reg: reg, clk: clk}
}

// Accept 受理一条消息。
//
// 调用立即返回；账本上写下 accepted 行与受理时刻。
// 🔴 协议层没有请求／响应、没有阻塞等待（DW05-DL-001-S05）：本包没有也
// MUST NOT 有任何「等待对方回复」的方法。
func (l *Ledger) Accept(ctx context.Context, m Message) (time.Time, error) {
	if m.MessageID == "" || m.Recipient == "" || m.Sender == "" {
		return time.Time{}, fmt.Errorf("dw05/ledger: 消息 ID、收发双方都不能为空")
	}
	now := l.clk.Now()
	// nil 与空正文在库里是两回事：BLOB NOT NULL 不收 nil。统一成空切片，
	// 「有没有正文」由摘要与 pipeline 的正文一致性门去管，不在这里兼职。
	body := m.Body
	if body == nil {
		body = []byte{}
	}
	err := l.db.InTx(ctx, store.Normal, func(tx store.Tx) error {
		// 🔴 状态版本在**这个事务里**递增。
		if err := bumpStateVersionTx(ctx, tx, m.Recipient, m.MessageID, dwtime.Millis(now)); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
            INSERT INTO dw05_messages(msg_id, sender_principal, recipient_principal,
                content_digest, in_reply_to, accepted_at_ms,
                link_principal, link_device, auth_kind, auth_ref, auth_generation,
                frozen_digest, body)
            VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			m.MessageID, m.Sender, m.Recipient, m.ContentDigest, m.InReplyTo,
			dwtime.Millis(now),
			m.Link.Principal, m.Link.Device, m.Link.AuthKind, m.Link.AuthRef,
			m.Link.AuthGeneration, m.ContentDigest, body)
		return err
	})
	if err != nil {
		return time.Time{}, err
	}
	return now, nil
}

// Get 取一条消息。
func (l *Ledger) Get(ctx context.Context, msgID string) (Message, time.Time, error) {
	var (
		m  Message
		at time.Time
	)
	err := l.db.InReadTx(ctx, func(q store.Queryer) error {
		var e error
		m, at, e = l.getWith(ctx, q, msgID)
		return e
	})
	return m, at, err
}

// getWith 是 Get 的唯一实现，查询面由调用方给（一致快照要用）。
func (l *Ledger) getWith(ctx context.Context, qr store.Queryer, msgID string) (Message, time.Time, error) {
	row := qr.QueryRow(ctx, `
        SELECT msg_id, sender_principal, recipient_principal, content_digest,
               in_reply_to, accepted_at_ms
          FROM dw05_messages WHERE msg_id = ?`, msgID)
	var (
		m  Message
		ms int64
	)
	if err := row.Scan(&m.MessageID, &m.Sender, &m.Recipient, &m.ContentDigest,
		&m.InReplyTo, &ms); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Message{}, time.Time{}, ErrUnknownMessage
		}
		return Message{}, time.Time{}, err
	}
	return m, dwtime.FromMillis(ms), nil
}

// AdmitParams 是一次**原子受理**的入参。
type AdmitParams struct {
	// SignatureKey 是这条签名在重放去重表里的键。
	SignatureKey string
	// Message 是要受理的消息（含原件正文与账本关联）。
	Message Message
	// Device 是这一次要落的待投设备。
	Device string
	// DeviceGeneration 是**验签那一刻**读到的该设备绑定代际。
	//
	// 🔴 提交事务里要拿它和库里当下的值对一次：对不上说明绑定在这两步之间
	// 被动过（撤销或代际推进），这一笔就不能提交。
	DeviceGeneration int64
}

// PendingDelivery 是一条待投意图。
type PendingDelivery struct {
	Recipient     string
	MessageID     string
	DeviceID      string
	IdemKey       string
	ContentDigest string
	CreatedAt     time.Time
	Confirmed     bool
	ConfirmedAt   time.Time
	// Deliverable 报受理提交的那一刻这台设备有没有资格收**新**件。
	//
	// 🔴 它只在 AdmitAtomic 的返回值上有意义，不落库：资格随时会变，存下来的
	// 那一份转眼就是旧读数。真要投之前得再查一次（见 DeviceEligible 与
	// pipeline 的交接闸门）。
	Deliverable bool
}

// 🔴 Hub 认 stored 只认它。Hub 自己那一侧写的任何东西都不算「到了目标机」——
// 那正是原先次序的毛病。
type BridgeReceipt struct {
	Recipient     string
	MessageID     string
	DeviceID      string
	IdemKey       string
	ContentDigest string
	WrittenAt     time.Time
}

// AdmitAtomic 把**去重登记、受理、待投件**三件做成一个原子提交。
//
// 🔴 这三件必须同成同败。原先去重记录是在受理之前单独提交的，
// 于是存在一个窗口：去重已登记、受理却失败——这条消息此后既投不出去，
// 重发又会被去重挡掉，等于凭空消失。
//
// 返回 ErrReplay 表示这条签名之前已被受理过；返回 ErrSameKeyOtherContent
// 表示同一条消息 ID 之前以另一份正文受理过。
func (l *Ledger) AdmitAtomic(ctx context.Context, p AdmitParams) (PendingDelivery, error) {
	m := p.Message
	if p.SignatureKey == "" {
		return PendingDelivery{}, fmt.Errorf("dw05/ledger: 原子受理必须带签名去重键")
	}
	if m.MessageID == "" || m.Recipient == "" || m.Sender == "" || p.Device == "" {
		return PendingDelivery{}, fmt.Errorf(
			"dw05/ledger: 消息 ID、收发双方与待投设备都不能为空")
	}

	now := l.clk.Now()
	nowMS := dwtime.Millis(now)
	key := dedup.EnqueueKey(m.Recipient, m.MessageID, p.Device)
	body := m.Body
	if body == nil {
		body = []byte{}
	}
	var (
		out         PendingDelivery
		deliverable bool
	)
	err := l.db.InTx(ctx, store.Full, func(tx store.Tx) error {
		// 🔴 状态版本在**这个事务里**递增。
		if err := bumpStateVersionTx(ctx, tx, m.Recipient, m.MessageID, nowMS); err != nil {
			return err
		}
		// 一、去重登记。这才是重放那道闸。
		if err := dedup.MarkSeenTx(ctx, tx, p.SignatureKey, nowMS); err != nil {
			if errors.Is(err, dedup.ErrReplay) {
				return fmt.Errorf("%w: %v", ErrReplay, err)
			}
			return err
		}
		on, err := checkDeviceAdmissibleTx(ctx, tx, m.Recipient, p.Device,
			p.DeviceGeneration, nowMS)
		if err != nil {
			return err
		}
		// 🔴 注销不挡受理，只挡**新入队与交接**。所以这里不回错误，
		// 只把判定结果带出去：Hub 侧照样提交受理与待投意图，由上层按资格与
		// 路由决定要不要真的投。
		deliverable = on
		// 三、受理。同一条消息 ID 已在册时不重复写，但要核**全部冻结项**。
		if _, err := tx.Exec(ctx, `
            INSERT INTO dw05_messages(msg_id, sender_principal, recipient_principal,
                content_digest, in_reply_to, accepted_at_ms,
                link_principal, link_device, auth_kind, auth_ref, auth_generation,
                frozen_digest, body)
            VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
            ON CONFLICT(msg_id) DO NOTHING`,
			m.MessageID, m.Sender, m.Recipient, m.ContentDigest, m.InReplyTo, nowMS,
			m.Link.Principal, m.Link.Device, m.Link.AuthKind, m.Link.AuthRef,
			m.Link.AuthGeneration, m.ContentDigest, body); err != nil {
			return err
		}
		var (
			frozenSender, frozenRecipient, frozenDigest, frozenReply string
		)
		if err := tx.QueryRow(ctx, `
            SELECT sender_principal, recipient_principal, frozen_digest, in_reply_to
              FROM dw05_messages WHERE msg_id = ?`, m.MessageID).
			Scan(&frozenSender, &frozenRecipient, &frozenDigest, &frozenReply); err != nil {
			return err
		}
		// 🔴 冻结四项逐一核：收件主体、发件主体、内容摘要、回复关联。
		// 只核摘要是不够的——同一个消息 ID 换个发件人或换条回复关联再受理一次，
		// 账本上那一行就被另一条消息借壳用了。
		for _, c := range []struct {
			name, frozen, got string
		}{
			{"发件主体", frozenSender, m.Sender},
			{"收件主体", frozenRecipient, m.Recipient},
			{"内容摘要", frozenDigest, m.ContentDigest},
			{"回复关联", frozenReply, m.InReplyTo},
		} {
			if c.frozen != c.got {
				if c.name == "内容摘要" {
					return fmt.Errorf("%w: 该消息 ID 已以摘要 %q 受理过，本次是 %q",
						ErrSameKeyOtherContent, c.frozen, c.got)
				}
				return fmt.Errorf("%w: %s 受理时冻结为 %q，本次是 %q",
					ErrFrozenFieldChanged, c.name, c.frozen, c.got)
			}
		}
		if _, err := tx.Exec(ctx, `
            INSERT INTO dw05_pending_deliveries(recipient_principal, msg_id, device_id,
                idem_key, content_digest, created_ms, confirmed, confirmed_ms)
            VALUES (?, ?, ?, ?, ?, ?, 0, 0)
            ON CONFLICT(recipient_principal, msg_id, device_id) DO UPDATE SET
                confirmed = 0, confirmed_ms = 0, created_ms = excluded.created_ms`,
			m.Recipient, m.MessageID, p.Device, key, m.ContentDigest, nowMS); err != nil {
			return err
		}
		out = PendingDelivery{
			Recipient: m.Recipient, MessageID: m.MessageID, DeviceID: p.Device,
			IdemKey: key, ContentDigest: m.ContentDigest, CreatedAt: now,
		}
		return recordTx(ctx, tx, Event{
			Recipient: m.Recipient, MessageID: m.MessageID, Kind: EventSubmission,
			DeviceID: p.Device, Outcome: SubmissionPending, Detail: m.ContentDigest,
		}, nowMS)
	})
	out.Deliverable = deliverable
	if err != nil {
		return PendingDelivery{}, err
	}
	return out, nil
}

// checkDeviceAdmissibleTx 在**调用方的事务里**核绑定完好性，并回出登录状态。
//
// 🔴 两件事在这里被分开：
//   - **绑定完好性**（在册、未撤销、未过期、代际一致）不成立 → 回错误。
//     受理本身就不该成立：这一笔的授权依据已经不作数了。
//   - **登录状态**只作为 loggedIn 回出，不构成错误。注销只决定「有没有资格
//     收**新**件」；Hub 侧的受理与待投意图照样要留下来，否则那台设备一登录
//     回来，这条消息无从接上。
func checkDeviceAdmissibleTx(ctx context.Context, tx store.Tx, principal, device string, wantGeneration, nowMS int64) (loggedIn bool, err error) {
	var (
		gen     int64
		expires int64
		revoked int
	)
	if err := tx.QueryRow(ctx, `
        SELECT auth_generation, expires_at_ms, revoked FROM dw05_device_bindings
         WHERE principal = ? AND device_id = ?`, principal, device).
		Scan(&gen, &expires, &revoked); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, fmt.Errorf("%w: 设备 %s 不在册", ErrDeviceNotEligible, device)
		}
		return false, err
	}
	if revoked != 0 {
		return false, fmt.Errorf("%w: 设备 %s 的绑定已撤销", ErrDeviceNotEligible, device)
	}
	if nowMS >= expires {
		return false, fmt.Errorf("%w: 设备 %s 的绑定已过期", ErrDeviceNotEligible, device)
	}
	if wantGeneration != 0 && gen != wantGeneration {
		return false, fmt.Errorf("%w: 验签那一刻代际 %d，提交时库里是 %d",
			ErrBindingVersionChanged, wantGeneration, gen)
	}
	var on int
	switch err := tx.QueryRow(ctx,
		`SELECT logged_in FROM dw05_device_sessions WHERE principal = ? AND device_id = ?`,
		principal, device).Scan(&on); {
	case err == nil:
	case errors.Is(err, sql.ErrNoRows):
		on = 1 // 还没注销过
	default:
		return false, err
	}
	return on != 0, nil
}

// ConfirmEnqueue 凭 bridge 交回来的那份回执，把 Hub 侧的入队凭据记上。
//
// 🔴 这是 stored 唯一的入口。回执必须对得上待投意图里的设备、幂等键与摘要；
// 对不上就不记——不然「到了目标机」这句话又成了 Hub 自说自话。
func (l *Ledger) ConfirmEnqueue(ctx context.Context, r BridgeReceipt) (EnqueueReceipt, error) {
	if r.Recipient == "" || r.MessageID == "" || r.DeviceID == "" {
		return EnqueueReceipt{}, fmt.Errorf("dw05/ledger: bridge 回执缺键")
	}
	row, err := l.db.QueryRow(ctx, `
        SELECT idem_key, content_digest FROM dw05_pending_deliveries
         WHERE recipient_principal = ? AND msg_id = ? AND device_id = ?`,
		r.Recipient, r.MessageID, r.DeviceID)
	if err != nil {
		return EnqueueReceipt{}, err
	}
	var wantKey, wantDigest string
	if err := row.Scan(&wantKey, &wantDigest); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return EnqueueReceipt{}, fmt.Errorf(
				"dw05/ledger: 没有这条待投意图（%s/%s/%s），拒绝记入队凭据",
				r.Recipient, r.MessageID, r.DeviceID)
		}
		return EnqueueReceipt{}, err
	}
	if r.IdemKey != wantKey {
		return EnqueueReceipt{}, fmt.Errorf(
			"dw05/ledger: bridge 回执的幂等键 %q 与待投意图里的 %q 不符", r.IdemKey, wantKey)
	}
	if r.ContentDigest != wantDigest {
		return EnqueueReceipt{}, fmt.Errorf(
			"%w: bridge 回执的摘要 %q 与待投意图里的 %q 不符",
			ErrSameKeyOtherContent, r.ContentDigest, wantDigest)
	}
	// 同键续投就落在这里：失效历史之下它会另起一次 attempt，键不变。
	rec, err := l.enqueueWithDigest(ctx, r.Recipient, r.MessageID, r.DeviceID, r.ContentDigest)
	if err != nil {
		return EnqueueReceipt{}, err
	}
	if _, err := l.db.Exec(ctx, `
        UPDATE dw05_pending_deliveries SET confirmed = 1, confirmed_ms = ?
         WHERE recipient_principal = ? AND msg_id = ? AND device_id = ?`,
		dwtime.Millis(l.clk.Now()), r.Recipient, r.MessageID, r.DeviceID); err != nil {
		return EnqueueReceipt{}, err
	}
	return rec, nil
}

// PendingBacklog 列出某个收件主体名下**未确认**的待投意图，最老的在最前。
func (l *Ledger) PendingBacklog(ctx context.Context, recipient string) ([]PendingDelivery, error) {
	rows, err := l.db.Query(ctx, `
        SELECT msg_id, device_id, idem_key, content_digest, created_ms
          FROM dw05_pending_deliveries
         WHERE recipient_principal = ? AND confirmed = 0
         ORDER BY created_ms, msg_id`, recipient)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PendingDelivery
	for rows.Next() {
		p := PendingDelivery{Recipient: recipient}
		var created int64
		if err := rows.Scan(&p.MessageID, &p.DeviceID, &p.IdemKey,
			&p.ContentDigest, &created); err != nil {
			return nil, err
		}
		p.CreatedAt = dwtime.FromMillis(created)
		out = append(out, p)
	}
	return out, rows.Err()
}

// PendingDeliveries 列出一条消息的待投意图。
func (l *Ledger) PendingDeliveries(ctx context.Context, recipient, msgID string) ([]PendingDelivery, error) {
	rows, err := l.db.Query(ctx, `
        SELECT device_id, idem_key, content_digest, created_ms, confirmed, confirmed_ms
          FROM dw05_pending_deliveries
         WHERE recipient_principal = ? AND msg_id = ?
         ORDER BY device_id`, recipient, msgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PendingDelivery
	for rows.Next() {
		var (
			p           PendingDelivery
			createdMS   int64
			confirmed   int
			confirmedMS int64
		)
		if err := rows.Scan(&p.DeviceID, &p.IdemKey, &p.ContentDigest,
			&createdMS, &confirmed, &confirmedMS); err != nil {
			return nil, err
		}
		p.Recipient, p.MessageID = recipient, msgID
		p.CreatedAt = dwtime.FromMillis(createdMS)
		p.Confirmed = confirmed != 0
		if confirmedMS != 0 {
			p.ConfirmedAt = dwtime.FromMillis(confirmedMS)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// Body 取一条消息的原件正文。
func (l *Ledger) Body(ctx context.Context, msgID string) ([]byte, error) {
	row, err := l.db.QueryRow(ctx, `SELECT body FROM dw05_messages WHERE msg_id = ?`, msgID)
	if err != nil {
		return nil, err
	}
	var body []byte
	if err := row.Scan(&body); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUnknownMessage
		}
		return nil, err
	}
	return body, nil
}

// LinkOf 把落账的关联与授权来源读回来。
//
// 🔴 判据要比的是**库里这一行**，不是调用方手上那个结构体。
func (l *Ledger) LinkOf(ctx context.Context, msgID string) (Link, error) {
	row, err := l.db.QueryRow(ctx, `
        SELECT link_principal, link_device, auth_kind, auth_ref, auth_generation
          FROM dw05_messages WHERE msg_id = ?`, msgID)
	if err != nil {
		return Link{}, err
	}
	var lk Link
	if err := row.Scan(&lk.Principal, &lk.Device, &lk.AuthKind, &lk.AuthRef,
		&lk.AuthGeneration); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Link{}, ErrUnknownMessage
		}
		return Link{}, err
	}
	return lk, nil
}

// FrozenDigest 返回受理时冻结的那个正文摘要。
func (l *Ledger) FrozenDigest(ctx context.Context, msgID string) (string, error) {
	row, err := l.db.QueryRow(ctx,
		`SELECT frozen_digest FROM dw05_messages WHERE msg_id = ?`, msgID)
	if err != nil {
		return "", err
	}
	var d string
	if err := row.Scan(&d); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrUnknownMessage
		}
		return "", err
	}
	return d, nil
}

// Enqueue 把一条消息入队到某台设备，并在**同一个原子操作**里完成三件事：
// 写入队列、登记入队幂等键、生成入队凭据（DW05-DL-003-S01）。
//
// 幂等：同键同内容摘要重复提交返回已存在的那一份凭据；
// 同键异内容返回 ErrSameKeyOtherContent。
//
// 🔴 入队**允许多份**：每台设备各一份是多机可见性成立的前提
// （DW05-DL-003-S21）。幂等的粒度是交接，不是入队。
func (l *Ledger) Enqueue(ctx context.Context, recipient, msgID, device string) (EnqueueReceipt, error) {
	m, _, err := l.Get(ctx, msgID)
	if err != nil {
		return EnqueueReceipt{}, err
	}
	if m.Recipient != recipient {
		return EnqueueReceipt{}, fmt.Errorf(
			"dw05/ledger: 消息 %s 的收件主体是 %s，不是 %s", msgID, m.Recipient, recipient)
	}
	return l.enqueueWithDigest(ctx, recipient, msgID, device, m.ContentDigest)
}

// EnqueueWithDigest 用调用方给出的内容摘要入队。
//
// 它存在的唯一理由是让「同键异内容」这条判据可被测到：正常路径上摘要来自
// 账本里那条消息，不会与键对不上。
func (l *Ledger) EnqueueWithDigest(ctx context.Context, recipient, msgID, device, digest string) (EnqueueReceipt, error) {
	return l.enqueueWithDigest(ctx, recipient, msgID, device, digest)
}

// deviceEligible 报这台设备当前有没有资格接收**新**入队件。
//
// 三条缺一不可：绑定在册、未撤销未过期，且当前处于登录状态。
// 🔴 注销只决定「有没有资格收**新**件」，它 MUST NOT 使已有的完好入队记录
// 失效（DW05-DL-002-S03）——两件事分开，这个函数只管前者。
func (l *Ledger) deviceEligible(ctx context.Context, principal, device string) (bool, error) {
	nowMS := dwtime.Millis(l.clk.Now())
	if _, err := l.reg.CheckUsable(ctx, principal, device, nowMS); err != nil {
		if errors.Is(err, binding.ErrNoBinding) || errors.Is(err, binding.ErrRevoked) ||
			errors.Is(err, binding.ErrExpired) || errors.Is(err, binding.ErrGenerationStale) ||
			errors.Is(err, binding.ErrNoPrincipal) {
			return false, nil
		}
		return false, err
	}
	on, err := l.reg.LoggedIn(ctx, principal, device)
	if err != nil {
		return false, err
	}
	return on, nil
}

// DeviceEligible 是 deviceEligible 的导出形态，供编排层在投递前先核一次。
func (l *Ledger) DeviceEligible(ctx context.Context, principal, device string) (bool, error) {
	return l.deviceEligible(ctx, principal, device)
}

func (l *Ledger) enqueueWithDigest(ctx context.Context, recipient, msgID, device, digest string) (EnqueueReceipt, error) {
	key := dedup.EnqueueKey(recipient, msgID, device)
	now := l.clk.Now()
	// 🔴 摘要冻结：按**受理时**那个摘要校验，而不是只看当前这条活跃记录。
	// 只看活跃记录的话，记录一旦被失效，同键异内容就能生成一个新 attempt——
	// 「同键异内容必拒」这条判据会在失效之后整条失守。
	frozen, err := l.FrozenDigest(ctx, msgID)
	if err != nil {
		return EnqueueReceipt{}, err
	}
	if frozen != "" && frozen != digest {
		if recErr := l.record(ctx, Event{
			Recipient: recipient, MessageID: msgID, Kind: EventSubmission,
			DeviceID: device, Outcome: SubmissionConflict, Detail: digest,
		}); recErr != nil {
			return EnqueueReceipt{}, recErr
		}
		return EnqueueReceipt{}, fmt.Errorf(
			"%w: 受理时冻结的摘要是 %q，本次提交的是 %q",
			ErrSameKeyOtherContent, frozen, digest)
	}
	var (
		out       EnqueueReceipt
		duplicate bool
	)
	// 🔴 新入队要核设备资格；已有可用记录上的幂等重复提交不核——那不是新入队，
	// 拒掉它会把「同键同内容重试」这条正例一并打掉。
	// 先探一次「有没有可用记录」，据此决定要不要核资格。
	hasLive, err := l.hasLiveReceipt(ctx, recipient, msgID, device)
	if err != nil {
		return EnqueueReceipt{}, err
	}
	if !hasLive {
		eligible, err := l.deviceEligible(ctx, recipient, device)
		if err != nil {
			return EnqueueReceipt{}, err
		}
		if !eligible {
			return EnqueueReceipt{}, fmt.Errorf(
				"%w: 收件主体 %s 设备 %s", ErrDeviceNotEligible, recipient, device)
		}
	}
	err = l.db.InTx(ctx, store.Normal, func(tx store.Tx) error {
		// 🔴 状态版本在**这个事务里**递增。
		if err := bumpStateVersionTx(ctx, tx, recipient, msgID, dwtime.Millis(now)); err != nil {
			return err
		}
		var (
			existingDigest string
			existingKey    string
			existingMS     int64
			attempt        int64
			invalidated    int
			reason         string
		)
		// 只看**最后一次** attempt：之前被显式失效的那些是留档，不参与判定。
		err := tx.QueryRow(ctx, `
            SELECT attempt, idem_key, content_digest, enqueued_at_ms,
                   invalidated, invalidated_reason
              FROM dw05_enqueue_receipts
             WHERE recipient_principal = ? AND msg_id = ? AND device_id = ?
             ORDER BY attempt DESC LIMIT 1`,
			recipient, msgID, device).
			Scan(&attempt, &existingKey, &existingDigest, &existingMS,
				&invalidated, &reason)
		switch {
		case err == nil && invalidated == 0:
			// 🔴 同键异内容只比「键相同而内容摘要不同」这一件事。
			// 内容摘要相同的正常重试 MUST NOT 被拒。
			if existingDigest != digest {
				return ErrSameKeyOtherContent
			}
			out = EnqueueReceipt{
				Recipient: recipient, MessageID: msgID, DeviceID: device,
				Attempt: attempt,
				IdemKey: existingKey, ContentDigest: existingDigest,
				EnqueuedAt:  dwtime.FromMillis(existingMS),
				Invalidated: false, InvalidatedReason: reason,
				OnlyMeansEnqueued: true,
			}
			duplicate = true
			return nil
		case err == nil:
			// 最后一次已被失效：这就是补队列那一路，另起一次 attempt。
			attempt++
		case errors.Is(err, sql.ErrNoRows):
			attempt = 1
		default:
			return err
		}
		if _, err := tx.Exec(ctx, `
            INSERT INTO dw05_enqueue_receipts(recipient_principal, msg_id, device_id,
                attempt, idem_key, content_digest, enqueued_at_ms,
                invalidated, invalidated_reason)
            VALUES (?, ?, ?, ?, ?, ?, ?, 0, '')`,
			recipient, msgID, device, attempt, key, digest,
			dwtime.Millis(now)); err != nil {
			return err
		}
		out = EnqueueReceipt{
			Recipient: recipient, MessageID: msgID, DeviceID: device,
			Attempt: attempt,
			IdemKey: key, ContentDigest: digest, EnqueuedAt: now,
			OnlyMeansEnqueued: true,
		}
		return nil
	})
	// 🔴 流水在事务**之外**记：单连接的 SQLite 不许事务里再开事务，
	// 而把流水塞进同一个事务又会让「写流水失败」把一次合法入队一起回滚。
	if err != nil {
		outcome := SubmissionConflict
		if !errors.Is(err, ErrSameKeyOtherContent) {
			return EnqueueReceipt{}, err
		}
		if recErr := l.record(ctx, Event{
			Recipient: recipient, MessageID: msgID, Kind: EventSubmission,
			DeviceID: device, Outcome: outcome, Detail: digest,
		}); recErr != nil {
			return EnqueueReceipt{}, recErr
		}
		return EnqueueReceipt{}, err
	}
	outcome := SubmissionAccepted
	if duplicate {
		outcome = SubmissionDuplicate
	}
	if err := l.record(ctx, Event{
		Recipient: recipient, MessageID: msgID, Kind: EventSubmission,
		DeviceID: device, Outcome: outcome, Detail: digest,
	}); err != nil {
		return EnqueueReceipt{}, err
	}
	return out, nil
}

// hasLiveReceipt 报这台设备上有没有一条**可用**入队记录。
func (l *Ledger) hasLiveReceipt(ctx context.Context, recipient, msgID, device string) (bool, error) {
	row, err := l.db.QueryRow(ctx, `
        SELECT count(*) FROM dw05_enqueue_receipts
         WHERE recipient_principal = ? AND msg_id = ? AND device_id = ?
           AND invalidated = 0`, recipient, msgID, device)
	if err != nil {
		return false, err
	}
	var n int
	if err := row.Scan(&n); err != nil {
		return false, err
	}
	return n > 0, nil
}

// EnqueueReceiptOf 按「收件主体 + 消息 ID + 设备」取入队凭据。
func (l *Ledger) EnqueueReceiptOf(ctx context.Context, recipient, msgID, device string) (EnqueueReceipt, error) {
	row, err := l.db.QueryRow(ctx, `
        SELECT attempt, idem_key, content_digest, enqueued_at_ms,
               invalidated, invalidated_reason
          FROM dw05_enqueue_receipts
         WHERE recipient_principal = ? AND msg_id = ? AND device_id = ?
         ORDER BY attempt DESC LIMIT 1`,
		recipient, msgID, device)
	if err != nil {
		return EnqueueReceipt{}, err
	}
	var (
		rec         EnqueueReceipt
		ms          int64
		invalidated int
	)
	if err := row.Scan(&rec.Attempt, &rec.IdemKey, &rec.ContentDigest, &ms,
		&invalidated, &rec.InvalidatedReason); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return EnqueueReceipt{}, ErrNoEnqueueReceipt
		}
		return EnqueueReceipt{}, err
	}
	rec.Recipient, rec.MessageID, rec.DeviceID = recipient, msgID, device
	rec.EnqueuedAt = dwtime.FromMillis(ms)
	rec.Invalidated = invalidated != 0
	rec.OnlyMeansEnqueued = true
	return rec, nil
}

// EnqueueReceipts 列出这条消息在**全体设备**上的入队凭据（含已失效的）。
func (l *Ledger) EnqueueReceipts(ctx context.Context, recipient, msgID string) ([]EnqueueReceipt, error) {
	var out []EnqueueReceipt
	err := l.db.InReadTx(ctx, func(q store.Queryer) error {
		var e error
		out, e = l.enqueueReceiptsWith(ctx, q, recipient, msgID)
		return e
	})
	return out, err
}

// enqueueReceiptsWith 是 EnqueueReceipts 的唯一实现，查询面由调用方给。
func (l *Ledger) enqueueReceiptsWith(ctx context.Context, qr store.Queryer, recipient, msgID string) ([]EnqueueReceipt, error) {
	rows, err := qr.Query(ctx, `
        SELECT device_id, attempt, idem_key, content_digest, enqueued_at_ms,
               invalidated, invalidated_reason
          FROM dw05_enqueue_receipts
         WHERE recipient_principal = ? AND msg_id = ?
         ORDER BY device_id, attempt`, recipient, msgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []EnqueueReceipt
	for rows.Next() {
		var (
			rec         EnqueueReceipt
			ms          int64
			invalidated int
		)
		if err := rows.Scan(&rec.DeviceID, &rec.Attempt, &rec.IdemKey,
			&rec.ContentDigest, &ms,
			&invalidated, &rec.InvalidatedReason); err != nil {
			return nil, err
		}
		rec.Recipient, rec.MessageID = recipient, msgID
		rec.EnqueuedAt = dwtime.FromMillis(ms)
		rec.Invalidated = invalidated != 0
		rec.OnlyMeansEnqueued = true
		out = append(out, rec)
	}
	return out, rows.Err()
}

// Handoff 把消息交给某个 agent 并登记最终交接凭据。幂等键是
// 「收件主体 + 消息 ID」——🔴 键里没有设备。
//
// 第二次尝试（同一台或另一台设备）返回**已存在的那一份**凭据，
// existed 为 true；MUST NOT 再交给 agent 一次、MUST NOT 新建第二份凭据。
func (l *Ledger) Handoff(ctx context.Context, recipient, msgID, device, agent, proof string) (HandoffReceipt, bool, error) {
	return l.commitHandoff(ctx, recipient, msgID, device, agent, proof, "")
}

// handoffTx 是提交最终凭据那一个事务。
//
// 同一个事务里做四件事，少一件都留窗口：
//  1. 已有凭据就原样返回（幂等，键里没有设备）；
//  2. 🔴 核「这条消息没被判失败」——失败与最终凭据不得并存；
//  3. 核「这台设备上有可用入队记录」；
//  4. 写凭据，并把交接认领一并清掉（凭据在手，认领就没有意义了）。
func (l *Ledger) handoffTx(ctx context.Context, recipient, msgID, device, agent, proof, claimToken string) (rec HandoffReceipt, existed bool, err error) {
	if proof == "" {
		return HandoffReceipt{}, false, ErrNoDeliveryProof
	}
	// 🔴 外发结果事务走专用 FULL 连接：交接凭据一旦登记就对外声称
	// 「已交给 agent」，它必须先真的落到盘上。
	err = l.db.InTx(ctx, store.Full, func(tx store.Tx) error {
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
			rec = HandoffReceipt{Recipient: recipient, MessageID: msgID,
				DeviceID: dev, AgentID: ag, HandedAt: dwtime.FromMillis(ms), Proof: pf}
			existed = true
			return nil
		case errors.Is(scanErr, sql.ErrNoRows):
		default:
			return scanErr
		}
		// 🔴 失败与最终凭据互斥，在同一个事务里核。
		var failed int
		if e := tx.QueryRow(ctx,
			`SELECT failed FROM dw05_messages WHERE msg_id = ?`, msgID).Scan(&failed); e != nil {
			if errors.Is(e, sql.ErrNoRows) {
				return ErrUnknownMessage
			}
			return e
		}
		if failed != 0 {
			return fmt.Errorf("%w: %s", ErrTerminalFailed, msgID)
		}
		// 🔴 前提：这台设备上必须有一份**可用**入队记录。
		var live int
		if e := tx.QueryRow(ctx, `
            SELECT count(*) FROM dw05_enqueue_receipts
             WHERE recipient_principal = ? AND msg_id = ? AND device_id = ?
               AND invalidated = 0`, recipient, msgID, device).Scan(&live); e != nil {
			return e
		}
		if live == 0 {
			return fmt.Errorf("%w: 收件主体 %s 消息 %s 设备 %s",
				ErrNoUsableQueue, recipient, msgID, device)
		}
		now := l.clk.Now()
		if _, e := tx.Exec(ctx, `
            INSERT INTO dw05_handoff_receipts(recipient_principal, msg_id,
                device_id, agent_id, handed_at_ms, proof)
            VALUES (?, ?, ?, ?, ?, ?)`,
			recipient, msgID, device, agent, dwtime.Millis(now), proof); e != nil {
			return e
		}
		// 凭据落了地，认领就该随它一起结清——同一个事务，不留窗口。
		if _, e := tx.Exec(ctx,
			`DELETE FROM dw05_handoff_claims WHERE recipient_principal = ? AND msg_id = ?`,
			recipient, msgID); e != nil {
			return e
		}
		// 🔴 状态版本在**这个事务里**递增。
		if e := bumpStateVersionTx(ctx, tx, recipient, msgID,
			dwtime.Millis(now)); e != nil {
			return e
		}
		rec = HandoffReceipt{Recipient: recipient, MessageID: msgID,
			DeviceID: device, AgentID: agent, HandedAt: now, Proof: proof}
		return nil
	})
	if err != nil {
		return HandoffReceipt{}, false, err
	}
	_ = claimToken // 认领按主键清，令牌只用于释放那一路
	return rec, existed, nil
}

// HandoffWithProof 做一次**带真实成功证据**的交接。
//
// 次序是判据本身，不是实现偏好：
//  1. 先核这台设备上有可用入队记录，并把原件正文取出来；
//  2. 再按可信路由把它真的交给 agent；
//  3. 只有拿到非空的成功证据，才提交最终交接凭据。
//
// 🔴 agent 侧失败或回出空证据时，本函数**不写任何凭据**，状态原样停在
// stored——「交过了」这句话必须有对方的回执撑着。
func (l *Ledger) HandoffWithProof(ctx context.Context, recipient, msgID, device, agent string, sink AgentSink) (HandoffReceipt, bool, error) {
	if sink == nil {
		return HandoffReceipt{}, false, ErrNoDeliveryProof
	}
	// 已有凭据就直接返回那一份：第二次尝试 MUST NOT 再投一次（S18）。
	if existing, err := l.HandoffReceiptOf(ctx, recipient, msgID); err == nil {
		return existing, true, nil
	} else if !errors.Is(err, ErrNoHandoffReceipt) {
		return HandoffReceipt{}, false, err
	}
	// 🔴 失败与交接互斥：已判失败的消息不接受交接。
	failed, reason, err := l.failure(ctx, msgID)
	if err != nil {
		return HandoffReceipt{}, false, err
	}
	if failed {
		return HandoffReceipt{}, false, fmt.Errorf("%w: %s（原因 %s）",
			ErrTerminalFailed, msgID, reason)
	}
	rec, err := l.EnqueueReceiptOf(ctx, recipient, msgID, device)
	if err != nil {
		if errors.Is(err, ErrNoEnqueueReceipt) {
			return HandoffReceipt{}, false, fmt.Errorf(
				"%w: 收件主体 %s 消息 %s 设备 %s", ErrNoUsableQueue, recipient, msgID, device)
		}
		return HandoffReceipt{}, false, err
	}
	if rec.Invalidated {
		return HandoffReceipt{}, false, fmt.Errorf(
			"%w: 该设备上那条入队记录已失效（%s）", ErrNoUsableQueue, rec.InvalidatedReason)
	}

	// —— 认领 ——
	token, err := l.newClaimToken()
	if err != nil {
		return HandoffReceipt{}, false, err
	}
	won, holder, err := l.claimHandoff(ctx, recipient, msgID, device, token)
	if err != nil {
		return HandoffReceipt{}, false, err
	}
	if !won {
		// 先等在手的那一位把凭据写出来。
		existing, awaitErr := l.awaitHandoffReceipt(ctx, recipient, msgID)
		if awaitErr == nil {
			return existing, true, nil
		}
		if !errors.Is(awaitErr, ErrNoHandoffReceipt) {
			return HandoffReceipt{}, false, awaitErr
		}
		// 🔴 退避是必须的：下游不可达那一路会被重试打成忙等。距上次问过还不到
		// LookupBackoff 的，这一次直接回「还在等」，不再去敲下游。
		// 🔴 名额与时刻一句话抢完：抢到才去问，抢不到就等下一个窗口。
		// 问之前就把时刻记上，问不着时也留痕——否则运维面看到的卡住认领
		// 只有「从没问过」这一种读数，分不出「问过但问不着」。
		slot, slotErr := l.claimLookupSlot(ctx, recipient, msgID)
		if slotErr != nil {
			return HandoffReceipt{}, false, slotErr
		}
		if !slot {
			return HandoffReceipt{}, false, fmt.Errorf(
				"%w: 距上次查下游不足 %s，按退避等下一轮（收件主体 %s 消息 %s）",
				ErrNoHandoffReceipt, l.LookupBackoff(), recipient, msgID)
		}
		proof, done, lookErr := l.lookupDownstream(ctx, sink, recipient, msgID)
		if lookErr != nil {
			return HandoffReceipt{}, false, lookErr
		}
		if done {
			// 下游执行过：采信它那份证据，不再投。
			return l.commitHandoff(ctx, recipient, msgID, device, agent, proof, "")
		}
		if relErr := l.releaseHandoffClaim(ctx, recipient, msgID, holder); relErr != nil {
			return HandoffReceipt{}, false, relErr
		}
		won, _, err = l.claimHandoff(ctx, recipient, msgID, device, token)
		if err != nil {
			return HandoffReceipt{}, false, err
		}
		if !won {
			return HandoffReceipt{}, false, fmt.Errorf(
				"%w: 认领已被别人接手（收件主体 %s 消息 %s）",
				ErrNoHandoffReceipt, recipient, msgID)
		}
	}

	body, err := l.Body(ctx, msgID)
	if err != nil {
		return HandoffReceipt{}, false, err
	}
	proof, err := sink.DeliverToAgent(ctx, AgentDelivery{
		Recipient: recipient, MessageID: msgID, DeviceID: device,
		AgentID: agent, Body: body,
	})
	if err != nil || proof == "" {
		// 🔴 投递报错或回出空证据时**不释放认领**。
		// 「报错」不等于「没执行」——下游可能已经收了，只是确认在回程丢了。
		// 释放并重试会让下游再执行一次，那就是重复交接。认领留着，
		// 下一次尝试会先问下游，确认未执行才释放。
		if err == nil {
			err = ErrNoDeliveryProof
		}
		return HandoffReceipt{}, false, err
	}
	return l.commitHandoff(ctx, recipient, msgID, device, agent, proof, token)
}

// newClaimToken 造一个认领所有权令牌。
//
// 它是**包私有变量**，普通构建里不导出任何东西，所以不触犯「读数口子不许留在普通
// 构建里」那条规矩（见 dwcheck 的 TestR16_NoForTestSymbolsInNormalBuild）。
var randRead = rand.Read

func (l *Ledger) newClaimToken() (string, error) {
	var b [16]byte
	if _, err := randRead(b[:]); err != nil {
		// 🔴 **不给回退**：回退到带毫秒的确定值理论上会跨机撞令牌，而令牌一撞，
		// 两台都会以为自己持有——那比「这一次拿不到令牌」严重得多。
		return "", fmt.Errorf("dw05/ledger: 取认领令牌的随机数失败: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}

// DefaultClaimExpiry 是认领有效期的默认值。
//
// 🔴 它不是 TTL。到点之后认领**不会**被自动放掉，只是从此以后每一次尝试都
// 必须先去问下游（见 HandoffWithProof），并且这条认领会出现在 StuckClaims 里。
const DefaultClaimExpiry = 2 * time.Minute

// DefaultLookupBackoff 是「超期之后重查下游」退避间隔的默认值。
const DefaultLookupBackoff = 30 * time.Second

// ClaimExpiry 与 LookupBackoff 回出当前生效的值。
func (l *Ledger) ClaimExpiry() time.Duration {
	if l.claimExpiry > 0 {
		return l.claimExpiry
	}
	return DefaultClaimExpiry
}

// LookupBackoff 回出当前生效的重查退避间隔。
func (l *Ledger) LookupBackoff() time.Duration {
	if l.lookupBackoff > 0 {
		return l.lookupBackoff
	}
	return DefaultLookupBackoff
}

// ErrBadClaimTimings 是「给的认领时限不可用」。
var ErrBadClaimTimings = errors.New("dw05/ledger: 认领时限取值不可用")

// maxClaimTiming 是时限的上限。
const maxClaimTiming = 365 * 24 * time.Hour

// SetClaimTimings 配这两个数。传 0 表示用默认值。
func (l *Ledger) SetClaimTimings(expiry, backoff time.Duration) error {
	for name, v := range map[string]time.Duration{"expiry": expiry, "backoff": backoff} {
		if v < 0 {
			return fmt.Errorf("%w: %s 为负（%s）", ErrBadClaimTimings, name, v)
		}
		if v > maxClaimTiming {
			return fmt.Errorf("%w: %s 超过上限 %s（%s）——"+
				"再大就会在加法上溢出，卡住的认领反而看不见",
				ErrBadClaimTimings, name, maxClaimTiming, v)
		}
	}
	l.claimExpiry, l.lookupBackoff = expiry, backoff
	return nil
}

// StuckClaim 是一条**超期**的交接认领，给运维面看的。
//
// 🔴 下游长期问不着时，末态是「卡着并且看得见」，不是「卡着且没人知道」。
type StuckClaim struct {
	Recipient string
	MessageID string
	DeviceID  string
	// HolderFingerprint 是持有者那个令牌的**指纹**，不是令牌本身。
	HolderFingerprint string
	ClaimedAt         time.Time
	ExpiresAt         time.Time
	// LastLookupAt 是上一次真的去问过下游的时刻；零值表示从没问过。
	LastLookupAt time.Time
}

// StuckClaims 列出当前已经超期的那些认领。只读。
func (l *Ledger) StuckClaims(ctx context.Context) ([]StuckClaim, error) {
	nowMS := dwtime.Millis(l.clk.Now())
	rows, err := l.db.Query(ctx, `
        SELECT recipient_principal, msg_id, device_id, claim_token,
               claimed_ms, expires_ms, last_lookup_ms
          FROM dw05_handoff_claims
         WHERE expires_ms > 0 AND expires_ms <= ?
         ORDER BY recipient_principal, msg_id`, nowMS)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StuckClaim
	for rows.Next() {
		var (
			c                          StuckClaim
			claimed, expires, lastLook int64
		)
		var token string
		if err := rows.Scan(&c.Recipient, &c.MessageID, &c.DeviceID, &token,
			&claimed, &expires, &lastLook); err != nil {
			return nil, err
		}
		c.HolderFingerprint = fingerprintOf(token)
		c.ClaimedAt = dwtime.FromMillis(claimed)
		c.ExpiresAt = dwtime.FromMillis(expires)
		if lastLook > 0 {
			c.LastLookupAt = dwtime.FromMillis(lastLook)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// claimLookupSlot 原子地抢一次「去问下游」的名额。
//
// 返回 true 表示这一次该去问，并且**已经把时刻记上了**；返回 false 表示还在
// 退避窗口里，不该问。
func (l *Ledger) claimLookupSlot(ctx context.Context, recipient, msgID string) (bool, error) {
	nowMS := dwtime.Millis(l.clk.Now())
	cutoff := nowMS - l.LookupBackoff().Milliseconds()
	// 🔴 名额在**问之前**就占到「这一刻」，判定用的是「上次占用是否已过窗口」。
	res, err := l.db.Exec(ctx, `
        UPDATE dw05_handoff_claims SET last_lookup_ms = ?
         WHERE recipient_principal = ? AND msg_id = ?
           AND (last_lookup_ms = 0 OR last_lookup_ms <= ?)`,
		nowMS, recipient, msgID, cutoff)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	if n > 0 {
		return true, nil
	}
	// 一行都没动：要么认领压根不在（那就该去问），要么还在退避窗口里。
	row, err := l.db.QueryRow(ctx, `
        SELECT count(*) FROM dw05_handoff_claims
         WHERE recipient_principal = ? AND msg_id = ?`, recipient, msgID)
	if err != nil {
		return false, err
	}
	var c int
	if err := row.Scan(&c); err != nil {
		return false, err
	}
	return c == 0, nil
}

// fingerprintOf 把令牌压成一个**不可还原**的短指纹，只用来区分 holder。
func fingerprintOf(token string) string {
	if token == "" {
		return ""
	}
	sum := sha256.Sum256([]byte("dw05-claim-holder\x00" + token))
	return hex.EncodeToString(sum[:])[:12]
}

// lookupDownstream 问一次下游，并把这次查询写成持久证据。
func (l *Ledger) lookupDownstream(ctx context.Context, sink AgentSink, recipient, msgID string) (string, bool, error) {
	proof, done, err := sink.LookupDelivery(ctx, recipient, msgID)
	if err != nil {
		return "", false, fmt.Errorf("dw05/ledger: 查下游结果: %w", err)
	}
	outcome := "not_executed"
	if done {
		outcome = "executed"
	}
	if recErr := l.record(ctx, Event{
		Recipient: recipient, MessageID: msgID, Kind: EventDownstreamLookup,
		Outcome: outcome,
	}); recErr != nil {
		return "", false, recErr
	}
	if done && proof == "" {
		return "", false, fmt.Errorf(
			"%w: 下游说执行过，却没有给出证据", ErrNoDeliveryProof)
	}
	return proof, done, nil
}

// commitHandoff 提交最终凭据，并在**同一个事务里**把认领清掉。
//
// claimToken 为空表示这一份是采信下游既有结果写下的（认领可能在别人手上）。
func (l *Ledger) commitHandoff(ctx context.Context, recipient, msgID, device, agent, proof, claimToken string) (HandoffReceipt, bool, error) {
	rec, existed, err := l.handoffTx(ctx, recipient, msgID, device, agent, proof, claimToken)
	if err != nil {
		return HandoffReceipt{}, false, err
	}
	outcome := OutcomeRegisteredNew
	if existed {
		outcome = OutcomeExisting
	}
	if err := l.record(ctx, Event{
		Recipient: recipient, MessageID: msgID, Kind: EventHandoffAttempt,
		DeviceID: device, AgentID: agent, Outcome: outcome,
	}); err != nil {
		return HandoffReceipt{}, false, err
	}
	return rec, existed, nil
}

// claimHandoff 抢一次交接认领。
//
// won 为 false 时 holder 是**当前在手那个令牌**，供「确认未执行后按所有权
// 释放」使用。
func (l *Ledger) claimHandoff(ctx context.Context, recipient, msgID, device, token string) (won bool, holder string, err error) {
	err = l.db.InTx(ctx, store.Normal, func(tx store.Tx) error {
		// 🔴 失败与认领互斥，而且要在同一个事务里核：先查后写留窗口。
		var failed int
		if e := tx.QueryRow(ctx,
			`SELECT failed FROM dw05_messages WHERE msg_id = ?`, msgID).Scan(&failed); e != nil {
			if errors.Is(e, sql.ErrNoRows) {
				return ErrUnknownMessage
			}
			return e
		}
		if failed != 0 {
			return fmt.Errorf("%w: %s", ErrTerminalFailed, msgID)
		}
		nowMS := dwtime.Millis(l.clk.Now())
		res, e := tx.Exec(ctx, `
            INSERT OR IGNORE INTO dw05_handoff_claims(recipient_principal, msg_id,
                device_id, claim_token, claimed_ms, expires_ms)
            VALUES (?, ?, ?, ?, ?, ?)`,
			recipient, msgID, device, token, nowMS,
			nowMS+l.ClaimExpiry().Milliseconds())
		if e != nil {
			return e
		}
		n, e := res.RowsAffected()
		if e != nil {
			return e
		}
		if n == 1 {
			won = true
			holder = token
			return nil
		}
		return tx.QueryRow(ctx,
			`SELECT claim_token FROM dw05_handoff_claims
              WHERE recipient_principal = ? AND msg_id = ?`,
			recipient, msgID).Scan(&holder)
	})
	if err != nil {
		return false, "", err
	}
	if won {
		if err := l.record(ctx, Event{
			Recipient: recipient, MessageID: msgID, Kind: EventClaim,
			DeviceID: device, Outcome: "claimed",
		}); err != nil {
			return false, "", err
		}
	}
	return won, holder, nil
}

// releaseHandoffClaim 按**所有权**释放认领。
//
// 🔴 两点都要紧：
//   - 用 context.WithoutCancel：请求取消之后释放照样要能做完。沿用已取消的
//     上下文去释放，释放本身会失败，这条消息就被自己的认领卡死了。
//   - 带令牌：只删自己那一个，不碰别人在手的。
//
// 调用它的前提是**已经确认下游未执行**；否则不许释放。
func (l *Ledger) releaseHandoffClaim(ctx context.Context, recipient, msgID, token string) error {
	if token == "" {
		return fmt.Errorf("dw05/ledger: 释放认领必须带所有权令牌")
	}
	rc := context.WithoutCancel(ctx)
	err := l.db.InTx(rc, store.Normal, func(tx store.Tx) error {
		_, e := tx.Exec(rc,
			`DELETE FROM dw05_handoff_claims
              WHERE recipient_principal = ? AND msg_id = ? AND claim_token = ?
                AND NOT EXISTS (SELECT 1 FROM dw05_handoff_receipts
                                 WHERE recipient_principal = ? AND msg_id = ?)`,
			recipient, msgID, token, recipient, msgID)
		return e
	})
	if err != nil {
		return err
	}
	return l.record(rc, Event{
		Recipient: recipient, MessageID: msgID, Kind: EventClaim,
		Outcome: "released",
	})
}

// awaitHandoffReceipt 等认领方把凭据写出来。
//
// 单进程单库起步形态下，认领方与本方在同一个进程里，等待窗口是微秒级。
// 🔴 这里只等有限次：等不到就如实回 ErrNoHandoffReceipt，由调用方去问下游，
// 不编一份凭据出来、也不干等。
func (l *Ledger) awaitHandoffReceipt(ctx context.Context, recipient, msgID string) (HandoffReceipt, error) {
	const attempts = 50
	for i := 0; i < attempts; i++ {
		rec, err := l.HandoffReceiptOf(ctx, recipient, msgID)
		if err == nil {
			return rec, nil
		}
		if !errors.Is(err, ErrNoHandoffReceipt) {
			return HandoffReceipt{}, err
		}
		select {
		case <-ctx.Done():
			return HandoffReceipt{}, ctx.Err()
		case <-time.After(time.Millisecond):
		}
	}
	return HandoffReceipt{}, fmt.Errorf(
		"%w: 等不到认领方写出凭据（收件主体 %s 消息 %s）",
		ErrNoHandoffReceipt, recipient, msgID)
}

// HandoffReceiptOf 按「收件主体 + 消息 ID」重取最终交接凭据。
//
// 这就是「可恢复的 ACK」（DW05-DL-003-S19）用的那个重取：交接已完成但 ACK
// 丢失时，设备按同键重取，重取结果即视为该次交接的 ACK。
// 🔴 重取 MUST NOT 触发第二次交接，也 MUST NOT 要求重新投递——本函数是
// 只读的，这一点是结构保证的。
func (l *Ledger) HandoffReceiptOf(ctx context.Context, recipient, msgID string) (HandoffReceipt, error) {
	var rec HandoffReceipt
	err := l.db.InReadTx(ctx, func(q store.Queryer) error {
		var e error
		rec, e = l.handoffReceiptWith(ctx, q, recipient, msgID)
		return e
	})
	return rec, err
}

// handoffReceiptWith 是 HandoffReceiptOf 的唯一实现，查询面由调用方给。
func (l *Ledger) handoffReceiptWith(ctx context.Context, qr store.Queryer, recipient, msgID string) (HandoffReceipt, error) {
	row := qr.QueryRow(ctx, `
        SELECT device_id, agent_id, handed_at_ms, proof FROM dw05_handoff_receipts
         WHERE recipient_principal = ? AND msg_id = ?`, recipient, msgID)
	var (
		rec HandoffReceipt
		ms  int64
	)
	if err := row.Scan(&rec.DeviceID, &rec.AgentID, &ms, &rec.Proof); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return HandoffReceipt{}, ErrNoHandoffReceipt
		}
		return HandoffReceipt{}, err
	}
	rec.Recipient, rec.MessageID = recipient, msgID
	rec.HandedAt = dwtime.FromMillis(ms)
	return rec, nil
}

// HandoffCount 报这条消息上有几份最终交接凭据。判据要的「实际交接次数恰好
// 为 1」就核它（连同 agent 侧实收条数两个计数）。
func (l *Ledger) HandoffCount(ctx context.Context, recipient, msgID string) (int, error) {
	row, err := l.db.QueryRow(ctx, `
        SELECT count(*) FROM dw05_handoff_receipts
         WHERE recipient_principal = ? AND msg_id = ?`, recipient, msgID)
	if err != nil {
		return 0, err
	}
	var n int
	err = row.Scan(&n)
	return n, err
}

// Segment 按三段规则重算一条消息当前该显示哪一段。
//
// 🔴 判定范围是该收件主体名下的**全体设备**，不限哪一台；
// 任何一份入队记录失效之后都从这里重算，MUST NOT 只看出事的那一台。
func (l *Ledger) Segment(ctx context.Context, recipient, msgID string) (Segment, error) {
	var seg Segment
	err := l.db.InReadTx(ctx, func(q store.Queryer) error {
		var e error
		seg, e = l.SegmentWith(ctx, q, recipient, msgID)
		return e
	})
	return seg, err
}

// SegmentWith 是三段重算的**唯一实现**，查询面由调用方给。
func (l *Ledger) SegmentWith(ctx context.Context, q store.Queryer, recipient, msgID string) (Segment, error) {
	m, _, err := l.getWith(ctx, q, msgID)
	if err != nil {
		return Segment{}, err
	}
	if m.Recipient != recipient {
		return Segment{}, fmt.Errorf(
			"dw05/ledger: 消息 %s 的收件主体是 %s，不是 %s", msgID, m.Recipient, recipient)
	}
	failed, _, err := l.failureWith(ctx, q, msgID)
	if err != nil {
		return Segment{}, err
	}

	hasHandoff := true
	if _, err := l.handoffReceiptWith(ctx, q, recipient, msgID); err != nil {
		if !errors.Is(err, ErrNoHandoffReceipt) {
			return Segment{}, err
		}
		hasHandoff = false
	}

	// 扫全体设备：以设备绑定册为准，再补上账本里出现过但已不在册的设备
	// （绑定可以被删，入队记录还在）。
	devices, err := l.reg.DevicesWith(ctx, q, recipient)
	if err != nil {
		return Segment{}, err
	}
	scanned := make(map[string]struct{}, len(devices))
	for _, d := range devices {
		scanned[d.DeviceID] = struct{}{}
	}
	receipts, err := l.enqueueReceiptsWith(ctx, q, recipient, msgID)
	if err != nil {
		return Segment{}, err
	}
	var available []string
	for _, r := range receipts {
		scanned[r.DeviceID] = struct{}{}
		if !r.Invalidated {
			available = append(available, r.DeviceID)
		}
	}

	seg := Segment{
		HasHandoffReceipt:       hasHandoff,
		AvailableEnqueueDevices: available,
		ScannedDevices:          len(scanned),
	}
	if failed {
		// failed 只给被明确判定失败的消息。它不是三段的兜底，所以它
		// **先于**三段返回，而不是在三段算不出来时顶上。
		// 失败原因不进 Segment：三段是**对外说法**，原因属于账本与日志那一面。
		seg.State = Failed
		return seg, nil
	}
	seg.State = classify(hasHandoff, available)
	return seg, nil
}

// State 是 Segment 的薄包装，只要那一段。
func (l *Ledger) State(ctx context.Context, recipient, msgID string) (State, error) {
	seg, err := l.Segment(ctx, recipient, msgID)
	if err != nil {
		return "", err
	}
	return seg.State, nil
}

// InvalidateEnqueue 显式失效一条入队记录，然后按全体设备重算三段。
//
// 🔴 失效之后它 MUST NOT 再被当作「有可用入队记录」而把状态撑在 stored
// （DW05-DL-003-S11）。
func (l *Ledger) InvalidateEnqueue(ctx context.Context, recipient, msgID, device, reason string) (Segment, error) {
	err := l.db.InTx(ctx, store.Normal, func(tx store.Tx) error {
		res, err := tx.Exec(ctx, `
            UPDATE dw05_enqueue_receipts SET invalidated = 1, invalidated_reason = ?
             WHERE recipient_principal = ? AND msg_id = ? AND device_id = ?
               AND invalidated = 0`,
			reason, recipient, msgID, device)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNoEnqueueReceipt
		}
		// 🔴 状态版本在**这个事务里**递增。
		return bumpStateVersionTx(ctx, tx, recipient, msgID,
			dwtime.Millis(l.clk.Now()))
	})
	if err != nil {
		return Segment{}, err
	}
	if err := l.record(ctx, Event{
		Recipient: recipient, MessageID: msgID, Kind: EventInvalidate,
		DeviceID: device, Outcome: reason,
	}); err != nil {
		return Segment{}, err
	}
	return l.Segment(ctx, recipient, msgID)
}

// Requeue 按**原消息 ID 与原幂等键**把一条已失效的入队记录重新置为可用。
//
// 🔴 补队列 MUST NOT 生成新消息 ID、MUST NOT 换幂等键。因为幂等键由
// 「收件主体 + 消息 ID + 设备」算出，补到同一台设备上时它天然不变；
// 本函数会核一遍这件事，而不是假定它成立。
func (l *Ledger) Requeue(ctx context.Context, recipient, msgID, device string) (EnqueueReceipt, Segment, error) {
	before, err := l.EnqueueReceiptOf(ctx, recipient, msgID, device)
	if err != nil {
		return EnqueueReceipt{}, Segment{}, err
	}
	want := dedup.EnqueueKey(recipient, msgID, device)
	if before.IdemKey != want {
		return EnqueueReceipt{}, Segment{}, fmt.Errorf(
			"dw05/ledger: 原幂等键 %q 与按原消息 ID 复算出的 %q 不符，拒绝补队列",
			before.IdemKey, want)
	}
	if !before.Invalidated {
		return EnqueueReceipt{}, Segment{}, fmt.Errorf(
			"dw05/ledger: 设备 %s 上那条入队记录还没被显式失效，拒绝补队列"+
				"（S11 要求先失效再补，次序反了会留下两份可用记录）", device)
	}
	// 🔴 补队列只认「队列丢失」这一个失效原因。
	// 队列丢失与绑定撤销本该分开处置：前者是那份件没了、该再放一份；后者是那台
	// 设备已经没资格收件。直调本函数若不在这里分开，就把撤销那条路绕开了——
	// 对账里的资格判定拦得住对账自己，拦不住直调。
	if before.InvalidatedReason != ReasonQueueLost {
		return EnqueueReceipt{}, Segment{}, fmt.Errorf(
			"%w: 设备 %s 上那条记录的失效原因是 %q，不是 %q；"+
				"撤销那一路不补队列", ErrNotRequeueable, device,
			before.InvalidatedReason, ReasonQueueLost)
	}
	// 🔴 还要现查一次设备资格：失效原因写的是队列丢失，但绑定可能在那之后才被
	// 撤销。按「最后读到的那一刻」判，不按失效时留下的那句话判。
	eligible, err := l.deviceEligible(ctx, recipient, device)
	if err != nil {
		return EnqueueReceipt{}, Segment{}, err
	}
	if !eligible {
		return EnqueueReceipt{}, Segment{}, fmt.Errorf(
			"%w: 设备 %s 当前没有收件资格", ErrNotRequeueable, device)
	}
	now := l.clk.Now()
	err = l.db.InTx(ctx, store.Normal, func(tx store.Tx) error {
		if _, e := tx.Exec(ctx, `
            INSERT INTO dw05_enqueue_receipts(recipient_principal, msg_id, device_id,
                attempt, idem_key, content_digest, enqueued_at_ms,
                invalidated, invalidated_reason)
            VALUES (?, ?, ?, ?, ?, ?, ?, 0, '')`,
			recipient, msgID, device, before.Attempt+1, before.IdemKey,
			before.ContentDigest, dwtime.Millis(now)); e != nil {
			return e
		}
		// 🔴 状态版本在**这个事务里**递增。
		return bumpStateVersionTx(ctx, tx, recipient, msgID, dwtime.Millis(now))
	})
	if err != nil {
		return EnqueueReceipt{}, Segment{}, err
	}
	after, err := l.EnqueueReceiptOf(ctx, recipient, msgID, device)
	if err != nil {
		return EnqueueReceipt{}, Segment{}, err
	}
	if err := l.record(ctx, Event{
		Recipient: recipient, MessageID: msgID, Kind: EventRequeue,
		DeviceID: device, Outcome: after.IdemKey,
	}); err != nil {
		return EnqueueReceipt{}, Segment{}, err
	}
	seg, err := l.Segment(ctx, recipient, msgID)
	if err != nil {
		return EnqueueReceipt{}, Segment{}, err
	}
	return after, seg, nil
}

// OnDeviceBindingRevoked 处置「某台设备的绑定被撤销」。
//
// 🔴 只失效**那台受影响设备**的入队记录，再按该主体**全体设备**重算三段。
// MUST NOT 因为撤了一台设备的绑定就直接把消息退到 accepted，也 MUST NOT 去
// 失效其他设备上完好的入队记录（DW05-DL-003-S08）。
func (l *Ledger) OnDeviceBindingRevoked(ctx context.Context, principal, device string) (map[string]Segment, error) {
	rows, err := l.db.Query(ctx, `
        SELECT msg_id FROM dw05_enqueue_receipts
         WHERE recipient_principal = ? AND device_id = ? AND invalidated = 0
         ORDER BY msg_id`, principal, device)
	if err != nil {
		return nil, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make(map[string]Segment, len(ids))
	for _, id := range ids {
		seg, err := l.InvalidateEnqueue(ctx, principal, id, device, "device-binding-revoked")
		if err != nil {
			return nil, err
		}
		out[id] = seg
	}
	return out, nil
}

// OnLogout 记一台设备注销。
//
// 🔴 本函数**不碰任何入队记录**。常驻体停了，队列还在，那份记录仍然算作
// 可用入队记录——注销只让那台设备暂时取不走件，不让它的入队记录作废
// （DW05-DL-002-S03）。这里**没有**调用 InvalidateEnqueue
// 的分支，这是本判据的实现形态。
func (l *Ledger) OnLogout(ctx context.Context, principal, device string) error {
	return l.reg.SetLoginState(ctx, principal, device, false, l.clk)
}

// OnLogin 记一台设备重新登录。
func (l *Ledger) OnLogin(ctx context.Context, principal, device string) error {
	return l.reg.SetLoginState(ctx, principal, device, true, l.clk)
}

// Fail 把一条消息明确判为失败。
func (l *Ledger) Fail(ctx context.Context, msgID, reason string) error {
	if reason == "" {
		return fmt.Errorf("dw05/ledger: failed 必须带明确原因")
	}
	return l.db.InTx(ctx, store.Normal, func(tx store.Tx) error {
		// 🔴 终态条件更新：已有最终交接凭据的消息不接受改判。
		// 条件写在 SQL 的 WHERE 里而不是先查后写——先查后写留窗口。
		var handed int
		if e := tx.QueryRow(ctx, `
            SELECT count(*) FROM dw05_handoff_receipts h
              JOIN dw05_messages m ON m.msg_id = h.msg_id
                 AND m.recipient_principal = h.recipient_principal
             WHERE h.msg_id = ?`, msgID).Scan(&handed); e != nil {
			return e
		}
		if handed > 0 {
			return fmt.Errorf("%w: 消息 %s 已有最终交接凭据", ErrTerminalGiven, msgID)
		}
		// 🔴 失败与认领互斥：交接正在进行时不接受判失败。
		// 否则「投递途中判了失败」会让 failed 与随后落地的最终凭据并存。
		var claimed int
		if e := tx.QueryRow(ctx, `
            SELECT count(*) FROM dw05_handoff_claims
             WHERE recipient_principal = (SELECT recipient_principal FROM dw05_messages
                                           WHERE msg_id = ?)
               AND msg_id = ?`, msgID, msgID).Scan(&claimed); e != nil {
			return e
		}
		if claimed > 0 {
			return fmt.Errorf("%w: 消息 %s 的交接正在进行", ErrClaimInFlight, msgID)
		}
		res, err := tx.Exec(ctx,
			`UPDATE dw05_messages SET failed = 1, fail_reason = ?
              WHERE msg_id = ?
                AND NOT EXISTS (SELECT 1 FROM dw05_handoff_receipts
                                 WHERE msg_id = dw05_messages.msg_id
                                   AND recipient_principal = dw05_messages.recipient_principal)`,
			reason, msgID)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrUnknownMessage
		}
		// 🔴 判失败是一次真实的状态变化，版本必须跟着变。
		// 不变的话 stored 与 failed 同号，展示面会把这条 failed 当迟到丢掉。
		return bumpStateVersionByMsgTx(ctx, tx, msgID, dwtime.Millis(l.clk.Now()))
	})
}

func (l *Ledger) failure(ctx context.Context, msgID string) (bool, string, error) {
	var (
		failed bool
		reason string
	)
	err := l.db.InReadTx(ctx, func(q store.Queryer) error {
		var e error
		failed, reason, e = l.failureWith(ctx, q, msgID)
		return e
	})
	return failed, reason, err
}

// failureWith 是 failure 的唯一实现，查询面由调用方给。
func (l *Ledger) failureWith(ctx context.Context, qr store.Queryer, msgID string) (bool, string, error) {
	row := qr.QueryRow(ctx,
		`SELECT failed, fail_reason FROM dw05_messages WHERE msg_id = ?`, msgID)
	var (
		failed int
		reason string
	)
	if err := row.Scan(&failed, &reason); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, "", ErrUnknownMessage
		}
		return false, "", err
	}
	return failed != 0, reason, nil
}

// Notice 是一次不可投递回告。
type Notice struct {
	MessageID string
	Text      string
	State     State
	NotifyAt  time.Time
	ElapsedMS int64
}

// UndeliverableNotice 判断该不该回告「对方设备当前不在线、消息已受理待投」。
//
// 判据 DW05-DL-002-S02 的三个前提缺一不可：目标人的所有 bridge 都不在线、
// 该消息**尚未入队到任何设备**、受理后已满 UndeliverableNoticeBudget。
// 🔴 回告之后消息仍停在 accepted，MUST NOT 被判为 failed、也 MUST NOT 被判为
// stored。
func (l *Ledger) UndeliverableNotice(ctx context.Context, recipient, msgID string) (Notice, bool, error) {
	m, acceptedAt, err := l.Get(ctx, msgID)
	if err != nil {
		return Notice{}, false, err
	}
	if m.Recipient != recipient {
		return Notice{}, false, fmt.Errorf(
			"dw05/ledger: 消息 %s 的收件主体是 %s，不是 %s", msgID, m.Recipient, recipient)
	}
	seg, err := l.Segment(ctx, recipient, msgID)
	if err != nil {
		return Notice{}, false, err
	}
	if seg.State != Accepted {
		// 已入队或已交接的消息不走这条回告——前提不成立。
		return Notice{}, false, nil
	}
	now := l.clk.Now()
	elapsed := now.Sub(acceptedAt)
	if elapsed < UndeliverableNoticeBudget {
		return Notice{}, false, nil
	}
	online, err := l.anyDeviceOnline(ctx, recipient)
	if err != nil {
		return Notice{}, false, err
	}
	if online {
		return Notice{}, false, nil
	}
	return Notice{
		MessageID: msgID,
		Text:      UndeliverableNoticeText,
		State:     Accepted,
		NotifyAt:  now,
		ElapsedMS: elapsed.Milliseconds(),
	}, true, nil
}

// anyDeviceOnline 只给回告用。
//
// 🔴 它 MUST NOT 被 Segment 调用：设备在线与否不改变三段的归属。
func (l *Ledger) anyDeviceOnline(ctx context.Context, principal string) (bool, error) {
	devices, err := l.reg.Devices(ctx, principal)
	if err != nil {
		return false, err
	}
	for _, d := range devices {
		on, err := l.reg.LoggedIn(ctx, principal, d.DeviceID)
		if err != nil {
			return false, err
		}
		if on {
			return true, nil
		}
	}
	return false, nil
}

// DeviceOfflineIsNotAnAlert 是一条写进代码的声明：Hub 把设备长时间离线当作
// 正常状态处理，MUST NOT 据此发出故障告警（DW05-DL-002-S05）。
//
// 它恒为 true，存在的意义是让「本包里没有任何据离线发告警的分支」这件事有一个
// 可被引用的锚点——真要加那种分支，这个常量旁边的注释就对不上了。
const DeviceOfflineIsNotAnAlert = true

// DecisionInputs 返回三段判定这一处的输入清单。
//
// 🔴 清单里**只有两件事实**。设备在线与否、是否注销、ACK 是否收到、
// 以及调用方自填的任何文本都不在其中。
func DecisionInputs() []string {
	return []string{"handoff_receipt.exists", "enqueue_receipt.available_devices"}
}
