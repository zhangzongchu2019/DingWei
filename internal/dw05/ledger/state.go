package ledger

import "time"

// State 是一条消息的可见状态。取值**只有**这四个。
type State string

const (
	// Accepted ＝ Hub 已受理、尚未入队到任何设备。
	Accepted State = "accepted"
	// Stored ＝ 该收件主体名下**任一**设备存在可用入队记录，且无最终交接凭据。
	Stored State = "stored"
	// Given ＝ 存在最终交接凭据。责任到此为止。
	Given State = "given"
	// Failed ＝ 被**明确判定**失败。
	//
	// 🔴 它 MUST NOT 用作三段的兜底：三段判不出来是 bug，不是 failed。
	Failed State = "failed"
)

// Valid 报 s 是不是四个合法取值之一。
func (s State) Valid() bool {
	switch s {
	case Accepted, Stored, Given, Failed:
		return true
	}
	return false
}

// AllStates 返回全部合法状态，供「状态集合不越界」一类的断言用。
func AllStates() []State { return []State{Accepted, Stored, Given, Failed} }

// 两条时限。计时一律以服务端时刻为准。
const (
	// ArrivalBudget 是「双方在线时到达对端机器」的时限。
	// 测量点取「写入对端机器 bridge 的持久队列并落盘」那一刻，
	// 🔴 不是「交给 agent」（DW05-DL-002 正文）。
	ArrivalBudget = 5 * time.Second
	// ArrivalPercentileSample 与 ArrivalPercentileRequired 是分位判据：
	// 连续 100 条中至少 95 条落在 ArrivalBudget 内。
	// 🔴 MUST NOT 以平均值代替分位。
	ArrivalPercentileSample   = 100
	ArrivalPercentileRequired = 95

	// UndeliverableNoticeBudget 是不可投递回告的时限，
	// 计时起点取 Hub 受理（accepted）那一刻。
	UndeliverableNoticeBudget = 60 * time.Second
)

// UndeliverableNoticeText 是不可投递回告的**规范串**。
//
// 🔴 逐字固定：验收 harness（dw05_logout_invariants.py 的 notification_text
// 判据）按逐字相等核它。改这个串就是改判据，不是改文案。
const UndeliverableNoticeText = "对方设备当前不在线、消息已受理待投"

// Segment 是一次三段判定的完整读数，带上判定依据。
type Segment struct {
	State State
	// HasHandoffReceipt 是事实一：有没有最终交接凭据。
	HasHandoffReceipt bool
	// AvailableEnqueueDevices 是事实二：哪些设备上存在**可用**入队记录。
	// 范围是该收件主体名下的全体设备，不限哪一台。
	AvailableEnqueueDevices []string
	// ScannedDevices 是本次重算实际扫过的设备数，供「按全体设备重算」取证。
	ScannedDevices int
}

// classify 由两件事实算出三段。这是全仓**唯一**一处三段判定。
//
// 🔴 队列丢失、设备绑定被撤销、注销三者都从这一个入口出状态，
// MUST NOT 各写各的退段逻辑。三者的区别在**输入**：
// 前两者让那一台设备的入队记录变为不可用，注销**不使完好的入队记录失效**。
func classify(hasHandoff bool, availableDevices []string) State {
	switch {
	case hasHandoff:
		return Given
	case len(availableDevices) > 0:
		return Stored
	default:
		return Accepted
	}
}
