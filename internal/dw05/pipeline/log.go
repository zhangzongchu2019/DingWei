package pipeline

import (
	"crypto/sha256"
	"fmt"
	"strings"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/envelope"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/render"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/selfstated"
)

// logAdmission 把一次受理写进**实际的日志出口**。
//
// 🔴 这个函数存在的理由是：转义与脱敏只写在 selfstated 里、没接到任何出口上，
// 那两条判据（DW05-AD-002-S16／S17）验的就只是一个纯函数，而不是「系统把这条
// 消息写进日志时会发生什么」。要验的是后者，所以日志出口必须是真的。
//
// 三条约束：
//   - 整条记录**只占一行**：自述文本里的换行、回车、ANSI、分隔符一律转义；
//   - 完整 open_id 一律脱敏；
//   - 自述文本带长度上限、超出截断并标注。
//
// LogSink 为 nil 时不输出，但转义与截断照做——不让「没配出口」变成
// 「不转义也没事」。
func (n *Node) logAdmission(v envelope.Verified, block selfstated.Block, facts Admission) error {
	line := n.AdmissionLogLine(v, block, facts)
	if n.LogSink == nil {
		return nil
	}
	if _, err := n.LogSink.Write([]byte(line + "\n")); err != nil {
		return fmt.Errorf("dw05/pipeline: 写日志: %w", err)
	}
	return nil
}

// logFactsBestEffort 在**出错退出之前**尽力记一次事实位。
func (n *Node) logFactsBestEffort(v envelope.Verified, block selfstated.Block, facts Admission) {
	_ = n.logAdmission(v, block, facts)
}

// AdmissionLogLine 产出那一行日志的文本（不含结尾换行）。
//
// 单独导出它是为了让判据能直接核**将要写出去的那一行**，而不是去解析
// 一个缓冲区——两者差一次拼接，而缺陷恰恰出在拼接那一步。
func (n *Node) AdmissionLogLine(v envelope.Verified, block selfstated.Block, facts Admission) string {
	// enc 是**所有**字段值的统一编码口子：带引号或分隔符的值不得切开字段边界。
	enc := selfstated.EscapeFieldValue
	var sb strings.Builder
	sb.WriteString("level=info event=dw05.admit")
	fmt.Fprintf(&sb, " sender=\"%s\"", enc(render.RedactOpenID(v.Sender)))
	fmt.Fprintf(&sb, " recipient=\"%s\"", enc(render.RedactOpenID(v.Recipient)))
	fmt.Fprintf(&sb, " device=\"%s\"", enc(v.DeviceID))
	fmt.Fprintf(&sb, " msg_id=\"%s\"", enc(v.MessageID))
	fmt.Fprintf(&sb, " generation=%d", v.AuthGeneration)
	fmt.Fprintf(&sb, " accepted=%t may_enqueue=%t enqueued=%t may_handoff=%t",
		facts.Accepted, facts.MayEnqueue, facts.Enqueued, facts.MayHandoff)
	if facts.Reason != "" {
		fmt.Fprintf(&sb, " reason=\"%s\"", enc(facts.Reason))
	}
	// 🔴 自述字段走 selfstated 的脱敏出口：一律脱敏、带标记、字段边界字符转义。
	//
	// 🔴 这里**故意不用 %q**。用 %q 的话，格式化本身就会把换行变成 \n，
	// 于是「一行」这个性质是 fmt 给的、不是脱敏出口给的——把脱敏删掉也照样
	// 只有一行，那条判据就验不了了。原样拼接，让脱敏出口自己站住。
	//
	// 🔴 指纹密钥**按这条消息限定**：同一个值在不同消息里指纹不同，所以它不能
	// 被当成跨消息关联的键。密钥只在进程内存里，不落库、不进任何包。
	for _, kv := range block.LogFields(n.fingerprintKey(v.MessageID)) {
		fmt.Fprintf(&sb, " declared.%s=\"%s\"", kv[0], kv[1])
	}
	return sb.String()
}

// 🔴 按消息限定是判据：密钥若只按部署限定，同一部署内同一个值在不同消息里会
// 算出同一个指纹，那就成了可跨消息关联的标识。
//
// 🔴 它只在内存里。selfstated **不拿库句柄**（结构隔离那条判据的价值全在
// 「判定面与自述面在类型上够不着」），所以密钥由这一层派生好再传进去。
// 代价是进程重启后同一个值的指纹会变——排错靠的是标记、字段名与长度区间，
// 指纹只是辅助，这个代价认。
func (n *Node) fingerprintKey(msgID string) []byte {
	sum := sha256.Sum256(append(append([]byte{}, n.logFingerprintSeed...), msgID...))
	return sum[:]
}

// —— 归属：放行依据与自愈，两件事两条记录 ——

const (
	LocalBasisRegistry = "registry"
	LocalBasisHistory  = "history"
)

// 阶段：这条痕迹是在哪一步留下的。
const (
	PhaseWriteInbox  = "write_inbox"
	PhaseHandoffGate = "handoff_gate"
)

// 两个事件名。
const (
	EventLocalBasis    = "dw05.local_basis"
	EventLocalSelfHeal = "dw05.local_selfheal"
)

// localRecord 拼出一条归属记录。字段顺序固定，值一律经 enc 编码。
func (n *Node) localRecord(event, principal, device, msgID, phase, basis string,
	evidenceMS int64) string {
	enc := selfstated.EscapeFieldValue
	var sb strings.Builder
	fmt.Fprintf(&sb, "level=info event=%s", event)
	fmt.Fprintf(&sb, " machine=\"%s\"", enc(n.MachineID))
	fmt.Fprintf(&sb, " principal=\"%s\"", enc(render.RedactOpenID(principal)))
	fmt.Fprintf(&sb, " device=\"%s\"", enc(device))
	fmt.Fprintf(&sb, " msg_id=\"%s\"", enc(msgID))
	fmt.Fprintf(&sb, " phase=%s", phase)
	if basis != "" {
		fmt.Fprintf(&sb, " basis=%s", basis)
	}
	if evidenceMS > 0 {
		fmt.Fprintf(&sb, " evidence_ms=%d", evidenceMS)
	}
	return sb.String()
}

// 🔴 单独导出它的理由与 AdmissionLogLine 一样：判据要核**将要写出去的那一行**。
// 这一条的用处是运维面——册丢了之后靠历史凭据放行的那一路必须看得见，
// 否则「册为什么空了」这件事只能靠翻库发现。
func (n *Node) LocalBasisLogLine(principal, device, msgID, phase, basis string,
	evidenceMS int64) string {
	return n.localRecord(EventLocalBasis, principal, device, msgID, phase, basis,
		evidenceMS)
}

// LocalSelfHealLogLine 产出「册里缺的那一行是按哪条历史证据补上的」那一条记录。
func (n *Node) LocalSelfHealLogLine(principal, device, msgID, phase string,
	evidenceMS int64) string {
	return n.localRecord(EventLocalSelfHeal, principal, device, msgID, phase,
		LocalBasisHistory, evidenceMS)
}

// logLocalBasisBestEffort 记一次放行依据。与事实位那条一样**不回错**：
// 证据写不下来不能顶替原因。
func (n *Node) logLocalBasisBestEffort(principal, device, msgID, phase, basis string,
	evidenceMS int64) {
	if n.LogSink == nil || basis == "" {
		return
	}
	_, _ = n.LogSink.Write([]byte(
		n.LocalBasisLogLine(principal, device, msgID, phase, basis, evidenceMS) + "\n"))
}

// logSelfHealBestEffort 记一次自愈。
func (n *Node) logSelfHealBestEffort(principal, device, msgID, phase string,
	evidenceMS int64) {
	if n.LogSink == nil {
		return
	}
	_, _ = n.LogSink.Write([]byte(
		n.LocalSelfHealLogLine(principal, device, msgID, phase, evidenceMS) + "\n"))
}
