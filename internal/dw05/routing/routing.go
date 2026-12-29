// 三条红线，各有一个判据：
//
//  1. 规则只存在收信方本地，Hub MUST NOT 持有它（DW05-AD-001-S02）。落点是
//     store 的 RoleBridge 那套表——Hub 库里根本没有 dw05_route_rules 这张表。
//  2. 规则只能由收信本人的一次显式选择建立或修改（S03）。落点是 Origin：
//     只有 OriginHumanExplicit 被接受，其余一律拒。
//  3. 映射不明一律回收件箱，MUST NOT 猜一个落点、MUST NOT 判为失败（S04）。
package routing

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtime"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/store"
)

// Origin 是一条规则的来源。
type Origin string

const (
	// OriginHumanExplicit 是收信本人在面板上的一次显式选择。**唯一被接受的来源。**
	OriginHumanExplicit Origin = "human-explicit"
	// OriginInferredHistory 是按历史统计自动推断。拒。
	OriginInferredHistory Origin = "inferred-history"
	// OriginSenderSuggestion 是采信发送方的建议。拒。
	OriginSenderSuggestion Origin = "sender-suggestion"
	// OriginPeerText 是采信对方自填的那块文本。拒。
	OriginPeerText Origin = "peer-text"
	// OriginAgentProxy 是 agent 代选。拒。
	OriginAgentProxy Origin = "agent-proxy"
)

// ErrOriginNotHuman 是「规则不是由收信本人显式选择建立的」。
var ErrOriginNotHuman = errors.New("dw05/routing: 路由规则只能由收信本人显式选择建立")

var ErrNoTrustedSession = errors.New("dw05/routing: 没有可信的本机人会话")

// ErrActorNotRecipient 是「做这次选择的人不是这条规则的收件主体」。
//
// 🔴 规则键里的收件主体就是「谁的收件箱」。别人替他选落点，等于替他决定
// 自己的消息交给哪个 bot。
var ErrActorNotRecipient = errors.New("dw05/routing: 选择者不是该规则的收件主体")

type Actor struct {
	SessionID string
	Principal string
}

// Key 是规则键，恰为三元组。
type Key struct {
	MachineID string
	Recipient string
	Sender    string
}

// Outcome 是一次解析的结果。
type Outcome struct {
	// TargetBot 非空即为唯一落点。
	TargetBot string
	// ToInbox 为真表示回收件箱等人再选一次。
	ToInbox bool
	// Reason 是可区分的原因码，排错与面板提示都用它。
	Reason string
}

// 回落原因码。
const (
	ReasonNoRule      = "no_rule"      // 该键上还没有规则（首投）
	ReasonBotUnknown  = "bot_unknown"  // 规则指向的 bot 不在本机册上
	ReasonBotDisabled = "bot_disabled" // 规则指向的 bot 已停用
	ReasonAmbiguous   = "ambiguous"    // 同键多于一条可用规则，无法唯一确定
	ReasonResolved    = "resolved"     // 唯一命中
)

type Table struct {
	db  *store.DB
	clk dwtime.Clock
}

// NewTable 包一个 bridge 侧的本地库。
func NewTable(db *store.DB, clk dwtime.Clock) *Table { return &Table{db: db, clk: clk} }

func (t *Table) RegisterBot(ctx context.Context, machineID, botID string, enabled bool) error {
	v := 0
	if enabled {
		v = 1
	}
	_, err := t.db.Exec(ctx, `
        INSERT INTO dw05_local_bots(machine_id, bot_id, enabled) VALUES (?, ?, ?)
        ON CONFLICT(machine_id, bot_id) DO UPDATE SET enabled = excluded.enabled`,
		machineID, botID, v)
	return err
}

func (t *Table) RegisterSession(ctx context.Context, machineID, sessionID, principal string, humanVerified bool, expiresAtMS int64) error {
	v := 0
	if humanVerified {
		v = 1
	}
	_, err := t.db.Exec(ctx, `
        INSERT INTO dw05_local_sessions(machine_id, session_id, principal,
            human_verified, expires_at_ms)
        VALUES (?, ?, ?, ?, ?)
        ON CONFLICT(machine_id, session_id) DO UPDATE SET
            principal      = excluded.principal,
            human_verified = excluded.human_verified,
            expires_at_ms  = excluded.expires_at_ms`,
		machineID, sessionID, principal, v, expiresAtMS)
	return err
}

// Choose 按收信本人的一次显式选择建立或改写规则。
//
// 任一不符即拒，且**一行都不写**。
func (t *Table) Choose(ctx context.Context, k Key, targetBot string, origin Origin, actor Actor) error {
	if origin != OriginHumanExplicit {
		return fmt.Errorf("%w: 来源为 %q", ErrOriginNotHuman, origin)
	}
	if k.MachineID == "" || k.Recipient == "" || k.Sender == "" || targetBot == "" {
		return fmt.Errorf("dw05/routing: 规则键三项与落点都不能为空")
	}
	if actor.SessionID == "" {
		return fmt.Errorf("%w: 这次选择没有带会话", ErrNoTrustedSession)
	}
	row, err := t.db.QueryRow(ctx, `
        SELECT principal, human_verified, expires_at_ms
          FROM dw05_local_sessions WHERE machine_id = ? AND session_id = ?`,
		k.MachineID, actor.SessionID)
	if err != nil {
		return err
	}
	var (
		sessPrincipal string
		human         int
		expires       int64
	)
	if err := row.Scan(&sessPrincipal, &human, &expires); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: 本机册上没有会话 %q", ErrNoTrustedSession, actor.SessionID)
		}
		return err
	}
	if human == 0 {
		return fmt.Errorf("%w: 会话 %q 未验证为自然人", ErrNoTrustedSession, actor.SessionID)
	}
	if dwtime.Millis(t.clk.Now()) >= expires {
		return fmt.Errorf("%w: 会话 %q 已过期", ErrNoTrustedSession, actor.SessionID)
	}
	if sessPrincipal != actor.Principal {
		return fmt.Errorf("%w: 会话主体是 %q，调用方自称 %q",
			ErrNoTrustedSession, sessPrincipal, actor.Principal)
	}
	if sessPrincipal != k.Recipient {
		return fmt.Errorf("%w: 会话主体 %q，规则键里的收件主体 %q",
			ErrActorNotRecipient, sessPrincipal, k.Recipient)
	}
	return t.db.InTx(ctx, store.Normal, func(tx store.Tx) error {
		// 一次显式选择就是「这个键上以后走这个 bot」：先清掉该键上其余规则，
		// 再写这一条。这样「同键多于一条可用规则」只可能来自并发或人为注入，
		// 不会是正常选择的产物。
		if _, err := tx.Exec(ctx, `
            UPDATE dw05_route_rules SET disabled = 1
             WHERE machine_id = ? AND recipient_principal = ? AND sender_principal = ?
               AND target_bot <> ?`, k.MachineID, k.Recipient, k.Sender, targetBot); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
            INSERT INTO dw05_route_rules(machine_id, recipient_principal,
                sender_principal, target_bot, origin, disabled, created_at_ms)
            VALUES (?, ?, ?, ?, ?, 0, ?)
            ON CONFLICT(machine_id, recipient_principal, sender_principal, target_bot)
            DO UPDATE SET origin = excluded.origin, disabled = 0,
                          created_at_ms = excluded.created_at_ms`,
			k.MachineID, k.Recipient, k.Sender, targetBot,
			string(OriginHumanExplicit), dwtime.Millis(t.clk.Now()))
		return err
	})
}

// 🔴 任何不确定都回收件箱。本函数没有「猜一个」的分支，也不返回失败——
// 「映射不明」不是投递失败（DW05-AD-001-S04）。
func (t *Table) Resolve(ctx context.Context, k Key) (Outcome, error) {
	rows, err := t.db.Query(ctx, `
        SELECT target_bot FROM dw05_route_rules
         WHERE machine_id = ? AND recipient_principal = ? AND sender_principal = ?
           AND disabled = 0
         ORDER BY target_bot`, k.MachineID, k.Recipient, k.Sender)
	if err != nil {
		return Outcome{}, err
	}
	var targets []string
	for rows.Next() {
		var bot string
		if err := rows.Scan(&bot); err != nil {
			rows.Close()
			return Outcome{}, err
		}
		targets = append(targets, bot)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return Outcome{}, err
	}

	switch len(targets) {
	case 0:
		return Outcome{ToInbox: true, Reason: ReasonNoRule}, nil
	case 1:
		// 继续往下核 bot 本身是否可用。
	default:
		return Outcome{ToInbox: true, Reason: ReasonAmbiguous}, nil
	}

	row, err := t.db.QueryRow(ctx,
		`SELECT enabled FROM dw05_local_bots WHERE machine_id = ? AND bot_id = ?`,
		k.MachineID, targets[0])
	if err != nil {
		return Outcome{}, err
	}
	var enabled int
	switch err := row.Scan(&enabled); {
	case err == nil:
	case errors.Is(err, sql.ErrNoRows):
		return Outcome{ToInbox: true, Reason: ReasonBotUnknown}, nil
	default:
		return Outcome{}, err
	}
	if enabled == 0 {
		return Outcome{ToInbox: true, Reason: ReasonBotDisabled}, nil
	}
	return Outcome{TargetBot: targets[0], Reason: ReasonResolved}, nil
}

func (t *Table) Count(ctx context.Context) (int, error) {
	row, err := t.db.QueryRow(ctx,
		`SELECT count(*) FROM dw05_route_rules WHERE disabled = 0`)
	if err != nil {
		return 0, err
	}
	var n int
	err = row.Scan(&n)
	return n, err
}

// DecisionInputs 返回路由这一处判定的输入清单，供 DW05-AD-002-S18 比对。
func DecisionInputs() []string {
	return []string{"machine_id", "recipient_principal",
		"verified.sender_principal", "local_rule.target_bot",
		"local_rule.disabled", "local_bot.enabled",
		"local_session.principal", "local_session.human_verified",
		"local_session.expires_at_ms"}
}
