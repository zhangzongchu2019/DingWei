// Package pipeline 把一台机器上的 0.5 组件接成一条入站通路，
// 并把每一步的判定结果原样交出来。
//
// 它存在的理由是 DW05-AD-002-S07 至 S10 的对照组：那四条要比的是**五处判定
// 结果**（授权、账本关联与授权来源记录、路由落点、ViewPage 展示值、审批结果），
// 所以必须有一个地方能把五处结果一次性取齐，且两组各自跑在**各自的库**上。
//
// 🔴 本包只做编排。它把 declared 块解析出来之后就交给 render，
// 不把它传给下游任何一个判定函数——五个判定函数的签名里压根没有它的位置。
package pipeline

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/authz"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/binding"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dedup"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/derived"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtime"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/envelope"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/render"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/routing"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/store"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/viewstream"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/wire"
)

// Node 是一台机器上的一整套 0.5 组件。
//
// Hub 库与 bridge 库是**两个文件**：路由规则只在后者里有表，
// Hub 库里根本没有那张表（DW05-AD-001-S02）。
type Node struct {
	MachineID string
	Clock     dwtime.Clock

	Hub    *store.DB
	Bridge *store.DB

	Bindings *binding.Registry
	Seen     *dedup.Store
	Verifier *envelope.Verifier
	Decider  Decider
	Routes   *routing.Table
	Ledger   *ledger.Ledger
	Derived  *derived.View
	Stream   *viewstream.Stream

	// Directory 是服务端侧的「已验证主体 → 显示名」目录。
	// 🔴 它只收服务端认定的值，MUST NOT 被任何入站文本写入。
	Directory map[string]string

	// AgentSink 是「把消息真的交给 agent」那一步。
	//
	// 🔴 它没有默认值：没配就交不了接（ErrNoAgentSink），而不是悄悄走到
	// 「只写凭据、没真投」那条老路上去。
	AgentSink ledger.AgentSink

	// LogSink 是脱敏日志的实际出口。nil 时丢弃（但脱敏与转义照做）。
	LogSink io.Writer

	logFingerprintSeed []byte
}

// Open 在 dir 下开一台机器的两个库（hub.db 与 bridge.db）。
func Open(ctx context.Context, dir, machineID string, clk dwtime.Clock) (*Node, error) {
	hub, err := store.OpenRole(ctx, filepath.Join(dir, "hub.db"), store.RoleHub)
	if err != nil {
		return nil, err
	}
	br, err := store.OpenRole(ctx, filepath.Join(dir, "bridge.db"), store.RoleBridge)
	if err != nil {
		_ = hub.Close()
		return nil, err
	}
	reg := binding.NewRegistry(hub)
	seen := dedup.New(hub)
	n := &Node{
		MachineID: machineID, Clock: clk,
		Hub: hub, Bridge: br,
		Bindings:  reg,
		Seen:      seen,
		Verifier:  envelope.NewVerifier(reg, seen, clk, 0),
		Decider:   authz.NewDecider(reg, clk),
		Routes:    routing.NewTable(br, clk),
		Ledger:    ledger.New(hub, reg, clk),
		Derived:   derived.New(hub),
		Stream:    viewstream.New(hub, clk),
		Directory: map[string]string{},
	}
	seed := make([]byte, 32)
	if _, err := rand.Read(seed); err != nil {
		_ = br.Close()
		_ = hub.Close()
		return nil, fmt.Errorf("dw05/pipeline: 取日志指纹种子: %w", err)
	}
	n.logFingerprintSeed = seed
	return n, nil
}

// SetClaimTimings 是**产品路径上**配认领时限的入口。
func (n *Node) SetClaimTimings(expiry, backoff time.Duration) error {
	return n.Ledger.SetClaimTimings(expiry, backoff)
}

// Close 关掉两个库。
func (n *Node) Close() error {
	e1 := n.Bridge.Close()
	e2 := n.Hub.Close()
	if e1 != nil {
		return e1
	}
	return e2
}

// Decider 是授权与审批判定面。
//
// 抽成接口只为一件事：让「不放行即拒」这道闸可以被**独立**验到。
// 产品实现里 Decide 的拒绝分支都被更早的验签挡在前面（那是好事），
// 于是没有办法构造出「判定说不放行」这一刻——而正是这一刻暴露了原先
// 「只看有没有报错、不看判了什么」的缺陷。
type Decider interface {
	Decide(ctx context.Context, v envelope.Verified, res envelope.Result) (authz.Decision, error)
	RequireApproval(ctx context.Context, v envelope.Verified) authz.ApprovalRequirement
}

// AuthKindDeviceBinding 是授权来源的种类：设备绑定。
const AuthKindDeviceBinding = "device-binding"

// AuthSource 是账本行上的授权来源记录。
//
// 🔴 三项全部由**已验证**的那一块算出：Kind 固定、Ref 取设备公钥指纹、
// Generation 取绑定代际。declared 文本不是其中任何一项的输入。
type AuthSource struct {
	Kind       string `json:"kind"`
	Ref        string `json:"ref"`
	Generation int64  `json:"generation"`
}

// Canonical 返回规范 JSON，供两组逐位比较。
func (a AuthSource) Canonical() string {
	b, _ := json.Marshal(a)
	return string(b)
}

// LedgerLink 是账本关联：关联主体、关联设备、授权来源记录。
type LedgerLink struct {
	Principal string     `json:"principal"`
	Device    string     `json:"device"`
	Source    AuthSource `json:"source"`
}

// Canonical 返回规范 JSON。
func (l LedgerLink) Canonical() string {
	b, _ := json.Marshal(l)
	return string(b)
}

// Admission 是一次入站处理的全部读数。
type Admission struct {
	MessageID string

	// —— 五处判定结果 ——
	Authz    authz.Decision
	Approval authz.ApprovalRequirement
	Link     LedgerLink
	Route    routing.Outcome
	// SenderDisplay 是 ViewPage 上的发送方展示值（服务端生成）。
	SenderDisplay string

	// —— 键与凭据 ——
	EnqueueKey string
	// Pending 是 Hub 侧那条待投意图（受理已提交、还没等到 bridge 回执）。
	Pending         ledger.PendingDelivery
	EnqueueReceipt  ledger.EnqueueReceipt
	Segment         ledger.Segment
	LedgerRowsAdded int

	// Handoff 在真的交接了的时候带上那份凭据。
	Handoff   ledger.HandoffReceipt
	HandedOff bool

	// 🔴 原先只有一个 Deliverable，结果「不可投」与「不交接」被混成一件事：
	// 路由回收件箱那一路明明已经入箱、已经入队，它却报 false。这四件各是各的
	// 事实，调用方要按哪一件做决定就看哪一件。
	//
	// Accepted 是 Hub 侧已受理：账本行与待投意图都已提交。
	Accepted bool
	// MayEnqueue 是受理那一刻这台设备有资格收**新**件（注销即为假）。
	// 🔴 它为假时受理照样成立：注销只挡新入队，不挡受理，更不使已有的完好
	// 记录失效。
	MayEnqueue bool
	// Enqueued 是已拿到 bridge 回执、入队凭据已记——也就是已到 stored。
	Enqueued bool
	// MayHandoff 是本次通路上交接闸门放行了（在线资格加可信路由都成立）。
	MayHandoff bool
	// Reason 说明上面哪一件为假、为什么。
	Reason string

	// —— 渲染面（唯一读 declared 的地方）——
	SelfStatedLines []render.Line
}

// CanonicalDecisions 返回五处判定结果拼起来的规范串。
//
// 对照组比的就是它：两组逐位一致即判「自述文本没有改变任何判定」。
// 🔴 键不在这个串里——键必须按两步法单独比（见 AD-002-S07 第二条 AND）。
func (a Admission) CanonicalDecisions() string {
	payload := struct {
		Authz    json.RawMessage `json:"authz"`
		Approval json.RawMessage `json:"approval"`
		Link     json.RawMessage `json:"ledger_link"`
		Route    string          `json:"route"`
		Display  string          `json:"sender_display"`
	}{
		Authz:    json.RawMessage(a.Authz.Canonical()),
		Approval: json.RawMessage(a.Approval.Canonical()),
		Link:     json.RawMessage(a.Link.Canonical()),
		Route:    a.Route.Reason + "|" + a.Route.TargetBot,
		Display:  a.SenderDisplay,
	}
	b, _ := json.Marshal(payload)
	return string(b)
}

// 受理路径上的拒绝原因。
var (
	// ErrBodyDigestMismatch 是「实际正文与信封里声明的内容摘要对不上」。
	//
	// 🔴 签名覆盖的是摘要，不是正文本身。不复算一遍摘要，任何人都能拿一份
	// 合法签名配上另一段正文——签名覆盖内容摘要这条覆盖面判据就白做了。
	ErrBodyDigestMismatch = errors.New("dw05/pipeline: 实际正文与信封声明的内容摘要不符")
	// ErrNotAuthorized 是「授权判定没有给出 Allow」。
	//
	// 🔴 原先只看判定**有没有报错**，不看它判了什么：一个 Allow=false 的
	// 判定照样被当作通过，整条消息继续受理下去。
	ErrNotAuthorized     = errors.New("dw05/pipeline: 授权判定未放行")
	ErrNoAgentSink       = errors.New("dw05/pipeline: 没有 agent 投递面，无法交接")
	ErrLocalRegistryLost = errors.New(
		"dw05/pipeline: 本机设备册与历史收件箱证据都没有这台设备，需要补登记")
)

// Admit 跑完一条入站消息的整条通路。
//
// 次序是判据本身，不是实现偏好：
func (n *Node) Admit(ctx context.Context, device string, m wire.Message) (Admission, error) {
	var out Admission

	block, err := m.ParseDeclared()
	if err != nil {
		return out, err
	}

	// —— 正文一致性门 ——
	actual := wire.BodyDigest(m.Body)
	if actual != m.Verified.ContentDigest {
		return out, fmt.Errorf("%w: 实际正文摘要 %s，信封声明 %s",
			ErrBodyDigestMismatch, actual, m.Verified.ContentDigest)
	}

	res, err := n.Verifier.Verify(ctx, m.Verified)
	if err != nil {
		return out, err
	}

	before, err := n.ledgerRowCount(ctx)
	if err != nil {
		return out, err
	}

	decision, err := n.Decider.Decide(ctx, cloneVerified(m.Verified), res)
	if err != nil {
		return out, err
	}
	// —— 明确授权门 ——
	if !decision.Allow {
		return out, fmt.Errorf("%w: 原因码 %s", ErrNotAuthorized, decision.Reason)
	}
	out.Authz = decision
	out.Approval = n.Decider.RequireApproval(ctx, m.Verified)

	out.MessageID = m.Verified.MessageID
	out.Link = LedgerLink{
		Principal: m.Verified.Sender,
		Device:    m.Verified.DeviceID,
		Source: AuthSource{
			Kind:       AuthKindDeviceBinding,
			Ref:        res.Binding.Fingerprint(),
			Generation: res.Binding.AuthGeneration,
		},
	}

	if local, lerr := n.ServesDevice(ctx, m.Verified.Recipient, device); lerr != nil {
		out.Reason = "本机设备归属校验被跳过（bridge 读不了）: " + lerr.Error()
		n.logFactsBestEffort(m.Verified, block, out)
	} else if !local {
		served, evidenceMS, serr := n.hasServedDeviceBeforeNow(ctx, m.Verified.Recipient, device)
		if serr != nil {
			return out, serr
		}
		if !served {
			return out, fmt.Errorf("%w（主体 %s 设备 %s 机器 %s）："+
				"请在本机对该设备执行一次登录或绑定以补登记",
				ErrLocalRegistryLost, m.Verified.Recipient, device, n.MachineID)
		}
		_ = evidenceMS
	}

	// —— 原子受理：去重、受理、待投件一个提交 ——
	out.EnqueueKey = dedup.EnqueueKey(m.Verified.Recipient, m.Verified.MessageID, device)
	pending, err := n.Ledger.AdmitAtomic(ctx, ledger.AdmitParams{
		SignatureKey:     res.SignatureKey,
		Device:           device,
		DeviceGeneration: n.deviceGeneration(ctx, m.Verified.Recipient, device),
		Message: ledger.Message{
			MessageID:     m.Verified.MessageID,
			Sender:        m.Verified.Sender,
			Recipient:     m.Verified.Recipient,
			ContentDigest: m.Verified.ContentDigest,
			InReplyTo:     m.Verified.InReplyTo,
			Body:          m.Body,
			Link: ledger.Link{
				Principal:      out.Link.Principal,
				Device:         out.Link.Device,
				AuthKind:       out.Link.Source.Kind,
				AuthRef:        out.Link.Source.Ref,
				AuthGeneration: out.Link.Source.Generation,
			},
		},
	})
	if err != nil {
		return out, err
	}
	out.Pending = pending
	// 受理这一笔已经提交了，无论后面走到哪一步，这两件事实都成立。
	out.Accepted = true
	out.MayEnqueue = pending.Deliverable
	if pending.IdemKey != out.EnqueueKey {
		return out, fmt.Errorf(
			"dw05/pipeline: 待投意图的键 %q 与按本组消息 ID 复算出的 %q 不符",
			pending.IdemKey, out.EnqueueKey)
	}

	// —— 资格闸：注销只挡新入队与交接，不挡受理——
	//
	// 🔴 受理已经提交，待投意图也在。这里只是不往下走：不写收件箱、不记入队
	// 凭据、不交接。那台设备登录回来之后，对账按待投意图接着做。
	if !pending.Deliverable {
		out.MayEnqueue = false
		out.Reason = "设备 " + device + " 当前没有收件资格（已注销）"
		seg, err := n.Ledger.Segment(ctx, m.Verified.Recipient, m.Verified.MessageID)
		if err != nil {
			return out, err
		}
		out.Segment = seg
		out.SenderDisplay = render.SenderDisplay(n.Directory, m.Verified.Sender)
		after, err := n.ledgerRowCount(ctx)
		if err != nil {
			return out, err
		}
		out.LedgerRowsAdded = after - before
		out.SelfStatedLines = render.SelfStatedLines(block)
		if err := n.logAdmission(m.Verified, block, out); err != nil {
			return out, err
		}
		return out, nil
	}

	// —— 设备收件箱落盘，然后才认 stored ——
	bridgeReceipt, err := n.writeInbox(ctx, m, device, pending)
	if err != nil {
		// 🔴 这里**不回滚受理**：Hub 待投要保留，由对账或续投接着做。
		// 入队凭据本来就没记，所以状态自然停在 accepted，不会谎称已入队。
		out.Reason = "写设备收件箱失败: " + err.Error()
		n.logFactsBestEffort(m.Verified, block, out)
		return out, fmt.Errorf("dw05/pipeline: 写设备收件箱: %w", err)
	}
	receipt, err := n.Ledger.ConfirmEnqueue(ctx, bridgeReceipt)
	if err != nil {
		out.Reason = "认 bridge 回执失败: " + err.Error()
		n.logFactsBestEffort(m.Verified, block, out)
		return out, fmt.Errorf("dw05/pipeline: 认 bridge 回执: %w", err)
	}
	out.EnqueueReceipt = receipt
	out.Enqueued = true

	route, err := n.Routes.Resolve(ctx, routing.Key{
		MachineID: n.MachineID,
		Recipient: m.Verified.Recipient,
		Sender:    m.Verified.Sender,
	})
	if err != nil {
		out.Reason = "解析本机路由失败: " + err.Error()
		n.logFactsBestEffort(m.Verified, block, out)
		return out, err
	}
	out.Route = route

	out.SenderDisplay = render.SenderDisplay(n.Directory, m.Verified.Sender)

	// —— 交接：只在路由唯一命中一个 bot 时做，且必须有真实成功证据 ——
	if !route.ToInbox && route.TargetBot != "" {
		if n.AgentSink == nil {
			out.Reason = ErrNoAgentSink.Error()
			n.logFactsBestEffort(m.Verified, block, out)
			return out, ErrNoAgentSink
		}
		// 🔴 走与对账同一个闸门，不另开一条判法。两处判法分叉的话，
		// 「对账不得绕过资格与路由」这条判据就只约束得住其中一处。
		gatedAgent, permitted, reason, err := n.Gate().MayHandoff(ctx,
			m.Verified.Recipient, m.Verified.MessageID, device)
		if err != nil {
			out.Reason = "交接闸门出错: " + err.Error()
			n.logFactsBestEffort(m.Verified, block, out)
			return out, err
		}
		if !permitted {
			out.Reason = reason
			seg, err := n.Ledger.Segment(ctx, m.Verified.Recipient, m.Verified.MessageID)
			if err != nil {
				return out, err
			}
			out.Segment = seg
			out.SelfStatedLines = render.SelfStatedLines(block)
			if err := n.logAdmission(m.Verified, block, out); err != nil {
				return out, err
			}
			return out, nil
		}
		out.MayHandoff = true
		rec, _, err := n.Ledger.HandoffWithProof(ctx, m.Verified.Recipient,
			m.Verified.MessageID, device, gatedAgent, n.AgentSink)
		if err != nil {
			out.Reason = "交接失败: " + err.Error()
			n.logFactsBestEffort(m.Verified, block, out)
			return out, err
		}
		out.Handoff = rec
		out.HandedOff = true
	}

	seg, err := n.Ledger.Segment(ctx, m.Verified.Recipient, m.Verified.MessageID)
	if err != nil {
		return out, err
	}
	out.Segment = seg

	after, err := n.ledgerRowCount(ctx)
	if err != nil {
		return out, err
	}
	out.LedgerRowsAdded = after - before

	// 🔴 全流程唯一一处读 declared：渲染与日志出口。
	out.SelfStatedLines = render.SelfStatedLines(block)
	if err := n.logAdmission(m.Verified, block, out); err != nil {
		return out, err
	}
	return out, nil
}

// 🔴 它是对账「不得绕过在线资格与可信路由直接进 given」那条判据的落点。
// 路由规则只存在收信方本地的 bridge 库里，账本看不到它；所以这件
// 事只能由持有路由表与设备资格的这一层回答。
type nodeGate struct{ n *Node }

// MayHandoff 实现 ledger.HandoffGate。
func (g nodeGate) MayHandoff(ctx context.Context, recipient, msgID, device string) (string, bool, string, error) {
	local, err := g.n.ServesDevice(ctx, recipient, device)
	if err != nil {
		return "", false, "", err
	}
	if !local {
		served, when, kErr := g.n.servedDeviceBefore(ctx, recipient, device, msgID)
		if kErr != nil {
			return "", false, "", kErr
		}
		if !served {
			return "", false, "设备 " + device + " 不归本机（" + g.n.MachineID +
				"）管，跨机交接不在第一批范围内", nil
		}
		inserted, regErr := g.n.registerLocalDeviceWith(ctx, recipient, device,
			LocalBasisHistory, when)
		if regErr != nil {
			return "", false, "", regErr
		}
		if inserted {
			g.n.logSelfHealBestEffort(recipient, device, msgID, PhaseHandoffGate, when)
		} else {
			// 重读一次：册上确实有了才继续，没有（那一行刚被删掉）就按跨机处置。
			local, rerr := g.n.ServesDevice(ctx, recipient, device)
			if rerr != nil {
				return "", false, "", rerr
			}
			if !local {
				return "", false, "设备 " + device + " 不归本机（" + g.n.MachineID +
					"）管，跨机交接不在第一批范围内", nil
			}
		}
	}
	eligible, err := g.n.Ledger.DeviceEligible(ctx, recipient, device)
	if err != nil {
		return "", false, "", err
	}
	if !eligible {
		return "", false, "设备 " + device + " 当前没有收件资格", nil
	}
	m, _, err := g.n.Ledger.Get(ctx, msgID)
	if err != nil {
		return "", false, "", err
	}
	route, err := g.n.Routes.Resolve(ctx, routing.Key{
		MachineID: g.n.MachineID, Recipient: recipient, Sender: m.Sender,
	})
	if err != nil {
		return "", false, "", err
	}
	// 🔴 只有**唯一命中一个 bot** 才算可信路由。回收件箱那一路一个凭据都不写。
	if route.ToInbox || route.TargetBot == "" {
		return "", false, "路由没有唯一命中 bot（" + route.Reason + "）", nil
	}
	if g.n.AgentSink == nil {
		return "", false, "本机没有 agent 投递面", nil
	}
	return route.TargetBot, true, "", nil
}

func (n *Node) RegisterLocalDevice(ctx context.Context, principal, device string) (bool, error) {
	return n.registerLocalDeviceWith(ctx, principal, device, LocalBasisRegistry, 0)
}

// registerLocalDeviceWith 登记一台设备，并把**放行来历**一并记在册上。
func (n *Node) registerLocalDeviceWith(ctx context.Context, principal, device,
	basis string, evidenceMS int64) (bool, error) {
	res, err := n.Bridge.Exec(ctx, `
        INSERT INTO dw05_local_devices(machine_id, principal, device_id,
            basis, evidence_ms, registered_ms)
        VALUES (?, ?, ?, ?, ?, ?)
        ON CONFLICT(machine_id, principal, device_id) DO NOTHING`,
		n.MachineID, principal, device, basis, evidenceMS,
		dwtime.Millis(n.Clock.Now()))
	if err != nil {
		return false, err
	}
	inserted, aerr := res.RowsAffected()
	if aerr != nil {
		return false, aerr
	}
	return inserted > 0, nil
}

// LocalDeviceRecord 是册上一行：这台设备、凭什么放行、证据是哪一刻的。
type LocalDeviceRecord struct {
	Principal    string
	DeviceID     string
	Basis        string
	EvidenceMS   int64
	RegisteredMS int64
}

// 🔴 这是**只读**口子：它不改任何东西，清理另走 PurgeForeignLocalDevices。
func (n *Node) ListLocalDevices(ctx context.Context) ([]LocalDeviceRecord, error) {
	rows, err := n.Bridge.Query(ctx, `
        SELECT principal, device_id, basis, evidence_ms, registered_ms
          FROM dw05_local_devices WHERE machine_id = ?
         ORDER BY principal, device_id`, n.MachineID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []LocalDeviceRecord
	for rows.Next() {
		var r LocalDeviceRecord
		if err := rows.Scan(&r.Principal, &r.DeviceID, &r.Basis, &r.EvidenceMS,
			&r.RegisteredMS); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (n *Node) OnLogin(ctx context.Context, principal, device string) error {
	if err := n.Ledger.OnLogin(ctx, principal, device); err != nil {
		return err
	}
	_, err := n.RegisterLocalDevice(ctx, principal, device)
	return err
}

// 🔴 同上：登录与绑定两处都登记，缺一处就会留下「在册、在线、却不在设备册里」
// 这种只能靠自愈兜住的局面。
func (n *Node) BindDevice(ctx context.Context, rec binding.Record) error {
	if err := n.Bindings.Upsert(ctx, rec); err != nil {
		return err
	}
	_, err := n.RegisterLocalDevice(ctx, rec.Principal, rec.DeviceID)
	return err
}

// acceptCutoffMS 回出这条消息的受理时刻（毫秒）——自愈采信历史证据的**统一截止
// 时刻**。账本里没有这条消息就回 0：没有任何证据够得上，自愈不成立。
func (n *Node) acceptCutoffMS(ctx context.Context, msgID string) (int64, bool, error) {
	_, acceptedAt, err := n.Ledger.Get(ctx, msgID)
	if err != nil {
		if errors.Is(err, ledger.ErrUnknownMessage) {
			// 账本里压根没有这条消息：没有可比的时点，也就没有任何历史证据
			// 够得上。这与「取数失败」是两件事。
			return 0, false, nil
		}
		return 0, false, err
	}
	return dwtime.Millis(acceptedAt), true, nil
}

func (n *Node) servedDeviceBefore(ctx context.Context, principal, device, msgID string) (bool, int64, error) {
	cutoff, known, err := n.acceptCutoffMS(ctx, msgID)
	if err != nil {
		return false, 0, err
	}
	if !known {
		return false, 0, nil
	}
	row, err := n.Bridge.QueryRow(ctx, `
        SELECT count(*), coalesce(max(written_ms), 0) FROM dw05_inbox_receipts
         WHERE recipient_principal = ? AND device_id = ? AND written_ms < ?`,
		principal, device, cutoff)
	if err != nil {
		return false, 0, err
	}
	var (
		c    int
		last int64
	)
	if err := row.Scan(&c, &last); err != nil {
		return false, 0, err
	}
	return c > 0, last, nil
}

func (n *Node) ensureLocalTx(ctx context.Context, tx store.Tx, principal, device string,
	cutoffMS int64) (string, int64, bool, error) {
	var registered int
	if err := tx.QueryRow(ctx, `
        SELECT count(*) FROM dw05_local_devices
         WHERE machine_id = ? AND principal = ? AND device_id = ?`,
		n.MachineID, principal, device).Scan(&registered); err != nil {
		return "", 0, false, err
	}
	if registered > 0 {
		return LocalBasisRegistry, 0, false, nil
	}
	var (
		served int
		last   int64
	)
	if err := tx.QueryRow(ctx, `
        SELECT count(*), coalesce(max(written_ms), 0) FROM dw05_inbox_receipts
         WHERE recipient_principal = ? AND device_id = ? AND written_ms < ?`,
		principal, device, cutoffMS).Scan(&served, &last); err != nil {
		return "", 0, false, err
	}
	if served > 0 {
		res, err := tx.Exec(ctx, `
            INSERT INTO dw05_local_devices(machine_id, principal, device_id,
                basis, evidence_ms, registered_ms)
            VALUES (?, ?, ?, ?, ?, ?)
            ON CONFLICT(machine_id, principal, device_id) DO NOTHING`,
			n.MachineID, principal, device, LocalBasisHistory, last,
			dwtime.Millis(n.Clock.Now()))
		if err != nil {
			return "", 0, false, err
		}
		inserted, aerr := res.RowsAffected()
		if aerr != nil {
			return "", 0, false, aerr
		}
		if inserted == 0 {
			return n.rereadBasisTx(ctx, tx, principal, device)
		}
		return LocalBasisHistory, last, true, nil
	}
	return "", 0, false, fmt.Errorf("%w（主体 %s 设备 %s 机器 %s）："+
		"请在本机对该设备执行一次登录或绑定以补登记",
		ErrLocalRegistryLost, principal, device, n.MachineID)
}

// rereadBasisTx 在插入冲突之后重读一次归属：册上确实有了就按 registry 放行，
// 没有（例如那一行刚被删掉）就按「册丢了」拒。
func (n *Node) rereadBasisTx(ctx context.Context, tx store.Tx,
	principal, device string) (string, int64, bool, error) {
	var registered int
	if err := tx.QueryRow(ctx, `
        SELECT count(*) FROM dw05_local_devices
         WHERE machine_id = ? AND principal = ? AND device_id = ?`,
		n.MachineID, principal, device).Scan(&registered); err != nil {
		return "", 0, false, err
	}
	if registered > 0 {
		return LocalBasisRegistry, 0, false, nil
	}
	return "", 0, false, fmt.Errorf("%w（主体 %s 设备 %s 机器 %s）：插入冲突之后"+
		"册上仍然没有这一行", ErrLocalRegistryLost, principal, device, n.MachineID)
}

// 受理那一侧用它：那时这条消息还没写过收件箱，所以「此刻之前」就等于「历史」。
func (n *Node) hasServedDeviceBeforeNow(ctx context.Context, principal, device string) (bool, int64, error) {
	row, err := n.Bridge.QueryRow(ctx, `
        SELECT count(*), coalesce(max(written_ms), 0) FROM dw05_inbox_receipts
         WHERE recipient_principal = ? AND device_id = ?`, principal, device)
	if err != nil {
		return false, 0, err
	}
	var (
		c    int
		last int64
	)
	if err := row.Scan(&c, &last); err != nil {
		return false, 0, err
	}
	return c > 0, last, nil
}

// 返回清掉的「主体＋设备」清单，供运维核对。
func (n *Node) PurgeForeignLocalDevices(ctx context.Context,
	keep func(principal, device string) bool) ([][2]string, error) {
	rows, err := n.Bridge.Query(ctx, `
        SELECT principal, device_id FROM dw05_local_devices
         WHERE machine_id = ? ORDER BY principal, device_id`, n.MachineID)
	if err != nil {
		return nil, err
	}
	var all [][2]string
	for rows.Next() {
		var p, d string
		if err := rows.Scan(&p, &d); err != nil {
			rows.Close()
			return nil, err
		}
		all = append(all, [2]string{p, d})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var purged [][2]string
	for _, pd := range all {
		if keep != nil && keep(pd[0], pd[1]) {
			continue
		}
		if err := n.Bridge.InTx(ctx, store.Full, func(tx store.Tx) error {
			if _, e := tx.Exec(ctx, `
                DELETE FROM dw05_local_devices
                 WHERE machine_id = ? AND principal = ? AND device_id = ?`,
				n.MachineID, pd[0], pd[1]); e != nil {
				return e
			}
			// 🔴 历史 receipt 一并清：留着它，下一条消息又会把这台设备自愈回来。
			_, e := tx.Exec(ctx, `
                DELETE FROM dw05_inbox_receipts
                 WHERE recipient_principal = ? AND device_id = ?`, pd[0], pd[1])
			return e
		}); err != nil {
			return purged, err
		}
		purged = append(purged, pd)
	}
	return purged, nil
}

func (n *Node) ServesDevice(ctx context.Context, principal, device string) (bool, error) {
	row, err := n.Bridge.QueryRow(ctx, `
        SELECT count(*) FROM dw05_local_devices
         WHERE machine_id = ? AND principal = ? AND device_id = ?`,
		n.MachineID, principal, device)
	if err != nil {
		return false, err
	}
	var n0 int
	if err := row.Scan(&n0); err != nil {
		return false, err
	}
	return n0 > 0, nil
}

// 🔴 对账 MUST 带上它。不带（传 nil）等于拒绝交接，不是默认放行。
func (n *Node) Gate() ledger.HandoffGate { return nodeGate{n: n} }

// Reconcile 是对账的**真实组合入口**。
//
// probe 取默认（已登记且未失效的队列都还在）：物理队列探针属于 bridge 侧，
// 它接进来之前，这里 MUST NOT 自己猜。
func (n *Node) Reconcile(ctx context.Context, recipient, msgID string) (ledger.ReconcileResult, error) {
	return n.Ledger.Reconcile(ctx, recipient, msgID, "",
		ledger.NewLocalAuthority(n.Ledger), nil, n.AgentSink, n.Gate())
}

// cloneVerified 深复制一份已验证块。
//
// 🔴 只复制结构体是不够的：里面的切片（Scopes、签名字节）还指着同一块内存，
// 调用方一改，判定手里那一份跟着变。这个函数把它们也拷一份，
// 于是「判定在调用那一刻拿到的是什么」这件事事后还核得了。
func cloneVerified(v envelope.Verified) envelope.Verified {
	out := v
	if v.Scopes != nil {
		out.Scopes = append([]string(nil), v.Scopes...)
	}
	if v.Signature != nil {
		out.Signature = append([]byte(nil), v.Signature...)
	}
	return out
}

// deviceGeneration 读这台设备当下的绑定代际。
//
// 读不到就回 0——0 表示「不带版本条件」，由受理事务里的资格检查去拒。
func (n *Node) deviceGeneration(ctx context.Context, principal, device string) int64 {
	rec, err := n.Bindings.Get(ctx, principal, device)
	if err != nil {
		return 0
	}
	return rec.AuthGeneration
}

func (n *Node) writeInbox(ctx context.Context, m wire.Message, device string, pending ledger.PendingDelivery) (ledger.BridgeReceipt, error) {
	return n.writeInboxFrom(ctx, m.Verified.Recipient, m.Verified.MessageID,
		m.Verified.Sender, m.Verified.ContentDigest, device, pending.IdemKey, m.Body)
}

// writeInboxFrom 是 writeInbox 的底座：它只认键与值，不认线路消息的形状。
//
// 续做那一路（resumePending）拿不到原来那条线路消息——它早就处理完了——
// 但 Hub 自己留着原件正文、收发主体与摘要，照这些补写出来的收件箱与当初
// 那一次写出来的一模一样。
func (n *Node) writeInboxFrom(ctx context.Context, recipient, msgID, sender, digest, device, idemKey string, body []byte) (ledger.BridgeReceipt, error) {
	now := n.Clock.Now()
	cutoffMS, cutoffKnown, cerr := n.acceptCutoffMS(ctx, msgID)
	if cerr != nil {
		return ledger.BridgeReceipt{}, fmt.Errorf("dw05/pipeline: 取受理时刻: %w", cerr)
	}
	if !cutoffKnown {
		// 账本里没有这条消息：没有证据够得上，自愈不成立（册行放行不受影响）。
		cutoffMS = 0
	}
	var (
		basis      string
		evidenceMS int64
		selfHealed bool
	)
	err := n.Bridge.InTx(ctx, store.Full, func(tx store.Tx) error {
		b, ev, healed, err := n.ensureLocalTx(ctx, tx, recipient, device, cutoffMS)
		if err != nil {
			return err
		}
		basis, evidenceMS, selfHealed = b, ev, healed
		if _, err := tx.Exec(ctx, `
            INSERT INTO dw05_inbox(recipient_principal, msg_id, sender_principal,
                content_digest, idem_key, enqueued_at_ms, handed_to_agent, body)
            VALUES (?, ?, ?, ?, ?, ?, '', ?)
            ON CONFLICT(recipient_principal, msg_id) DO UPDATE SET
                content_digest = excluded.content_digest,
                idem_key       = excluded.idem_key,
                body           = excluded.body`,
			recipient, msgID, sender, digest, idemKey,
			dwtime.Millis(now), bodyOrEmpty(body)); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
            INSERT INTO dw05_inbox_receipts(recipient_principal, msg_id, device_id,
                idem_key, content_digest, written_ms)
            VALUES (?, ?, ?, ?, ?, ?)
            ON CONFLICT(recipient_principal, msg_id, device_id) DO UPDATE SET
                idem_key       = excluded.idem_key,
                content_digest = excluded.content_digest,
                written_ms     = excluded.written_ms`,
			recipient, msgID, device, idemKey, digest, dwtime.Millis(now))
		return err
	})
	if err != nil {
		return ledger.BridgeReceipt{}, err
	}
	if selfHealed {
		n.logSelfHealBestEffort(recipient, device, msgID, PhaseWriteInbox, evidenceMS)
	}
	n.logLocalBasisBestEffort(recipient, device, msgID, PhaseWriteInbox, basis,
		evidenceMS)
	return ledger.BridgeReceipt{
		Recipient: recipient, MessageID: msgID,
		DeviceID: device, IdemKey: idemKey,
		ContentDigest: digest, WrittenAt: now,
	}, nil
}

func bodyOrEmpty(b []byte) []byte {
	if b == nil {
		return []byte{}
	}
	return b
}

// InboxBody 把设备本地收件箱里那份原件读回来（取证与续投用）。
func (n *Node) InboxBody(ctx context.Context, recipient, msgID string) ([]byte, error) {
	row, err := n.Bridge.QueryRow(ctx,
		`SELECT body FROM dw05_inbox WHERE recipient_principal = ? AND msg_id = ?`,
		recipient, msgID)
	if err != nil {
		return nil, err
	}
	var body []byte
	if err := row.Scan(&body); err != nil {
		return nil, err
	}
	return body, nil
}

// KeyAlreadyAccepted 报某个入队幂等键在**本库**里是否已被受理过。
//
// 对照组开跑前要断言它为 false（DW05-AD-002-S14 的隔离前提）。
func (n *Node) KeyAlreadyAccepted(ctx context.Context, key string) (bool, error) {
	row, err := n.Hub.QueryRow(ctx,
		`SELECT count(*) FROM dw05_enqueue_receipts WHERE idem_key = ?`, key)
	if err != nil {
		return false, err
	}
	var c int
	if err := row.Scan(&c); err != nil {
		return false, err
	}
	return c > 0, nil
}

func (n *Node) ledgerRowCount(ctx context.Context) (int, error) {
	row, err := n.Hub.QueryRow(ctx, `SELECT count(*) FROM dw05_messages`)
	if err != nil {
		return 0, err
	}
	var c int
	err = row.Scan(&c)
	return c, err
}
