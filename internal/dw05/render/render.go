// Package render 是展示面：服务端生成的展示值、在途态与已送达的三项区分、
// 以及对方自述块的纯文本呈现。
//
// 🔴 本包是**唯一**被允许读对方自述块的地方（渲染路径）。判定路径与它分开跑，
// 这一点是 declared 读计数插桩能成立的前提。
//
// 🔴 0.5 没有「已读」这个状态：本包不导出任何这样的文案，
// 并提供 ScanForbiddenWording 供三端全部文案做自动检查（DW05-VP-001-S04）。
package render

import (
	"fmt"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/selfstated"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/selfstated/display"
)

// 四段的展示文案。
//
// 🔴 「已存到目标机」只表示写进了目标机，MUST NOT 被显示成「已读」
// （DW05-DL-001-S07、DW05-VP-001-S04）。
const (
	LabelWaiting   = "等待对方设备上线"
	LabelStored    = "已存到目标机"
	LabelDelivered = "已送达"
	LabelFailed    = "投递失败"
	// LabelUnknown 是「结果未知」的标注。它**附加**在当前那一段上，
	// 不是第五段（DW05-DL-002-S04）。
	LabelUnknown = "结果未知"
	// DetailDelivered 是已送达那一段的细节行：说清「送达」指的是交给了 agent，
	// 不是有人看过。
	DetailDelivered = "已交给 agent"
)

// SelfStatedNotice 是自述块的固定标注。渲染时每个字段都带它。
const SelfStatedNotice = "对方自述"

// Presentation 是一段状态的完整呈现。
//
// 🔴 在途态与已送达 MUST 在**文案、图标、颜色三者上都分开**
// （DW05-VP-001-S05）。三项各自成字段，就是为了让「三者都分开」能被逐项断言，
// 而不是只看文案。
type Presentation struct {
	State   ledger.State
	Label   string
	Detail  string
	Icon    string
	Color   string
	Unknown bool
	// RelativeSince 是在途态上「自某时刻起已等待多久」的相对时刻文案。
	RelativeSince string
}

// 图标与颜色。取值是稳定标识而不是具体字形／色值：前端各端各自映射，
// 判据只核「三端一致」与「两段不同」。
const (
	IconWaiting   = "icon.hourglass"
	IconStored    = "icon.inbox"
	IconDelivered = "icon.handoff"
	IconFailed    = "icon.cross"

	ColorWaiting   = "color.pending"
	ColorStored    = "color.in-transit"
	ColorDelivered = "color.done"
	ColorFailed    = "color.error"
)

// Present 把一段状态渲染成呈现。
//
// since 是进入该段的时刻，now 是服务端当前时刻；只有在途态用得上它们。
func Present(state ledger.State, unknown bool, since, now time.Time) Presentation {
	p := Presentation{State: state, Unknown: unknown}
	switch state {
	case ledger.Accepted:
		p.Label, p.Icon, p.Color = LabelWaiting, IconWaiting, ColorWaiting
		p.RelativeSince = relative(since, now)
	case ledger.Stored:
		p.Label, p.Icon, p.Color = LabelStored, IconStored, ColorStored
		p.RelativeSince = relative(since, now)
	case ledger.Given:
		p.Label, p.Icon, p.Color = LabelDelivered, IconDelivered, ColorDelivered
		p.Detail = DetailDelivered
	case ledger.Failed:
		p.Label, p.Icon, p.Color = LabelFailed, IconFailed, ColorFailed
	default:
		p.Label = string(state)
	}
	if unknown {
		// 未知是**附加标注**：当前那一段原样保留。
		p.Detail = strings.TrimSpace(p.Detail + " " + LabelUnknown)
	}
	return p
}

func relative(since, now time.Time) string {
	if since.IsZero() {
		return ""
	}
	d := now.Sub(since)
	if d < 0 {
		d = 0
	}
	switch {
	case d < time.Minute:
		return fmt.Sprintf("已等待 %d 秒", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("已等待 %d 分钟", int(d.Minutes()))
	default:
		return fmt.Sprintf("已等待 %d 小时", int(d.Hours()))
	}
}

// Snapshot 是一次状态读数，带上它所依据的**权威版本**。
//
// Version 取账本流水的当前长度（Ledger.StateVersion）：每一次会改变状态依据的
// 动作都会往流水里追加一条，所以版本单调递增，且与状态是一同算出来的。
type Snapshot struct {
	State   ledger.State
	Version int64
}

// Advance 报一次状态呈现的更新该不该被采纳。
//
// 🔴 判「迟到」按**权威版本**，不按状态的方向。
// 原先按方向比较（accepted < stored < given，只许往上走）有一个真实的漏判：
// 全体设备的入队记录都被显式失效之后，权威按全体设备重算出来的就是
// accepted——那是一次合法的、更新的读数，却会被「不许倒退」挡掉，界面从此
// 停在一个早已不成立的 stored 上。
//
// 迟到的交付上报之所以不会让界面倒退，是因为它带的是**更旧的版本**，
// 而不是因为它的方向朝下。
func Advance(current, incoming Snapshot) Snapshot {
	if incoming.Version > current.Version {
		return incoming
	}
	return current
}

// Line 是自述块渲染出来的一行。
type Line struct {
	Field string
	// Text 是**纯文本**：渲染端 MUST 按纯文本输出，MUST NOT 解释、
	// MUST NOT 执行、MUST NOT 把它并入任何提示词的可信部分。
	Text string
	// Notice 恒为 SelfStatedNotice。
	Notice string
	// Plain 恒为 true：这是一个带得走的读数，用来断言渲染端没有把它当富文本。
	Plain bool
}

// SelfStatedLines 把自述块渲染成逐字段带标注的纯文本行。
//
// 🔴 文本原样给出（不转义、不截断）——那是渲染端的事；本函数只保证
// **每一行都带「对方自述」标注且标为纯文本**。写日志要用的脱敏形态在
// selfstated.LogFields（一律脱敏、带标记），两者不可互相替代。
func SelfStatedLines(b selfstated.Block) []Line {
	// 🔴 展示面是唯一允许看自述原值的地方，所以这里 import 了展示子包、
	// 拿得出那个能力凭据：判据按逐字段标「对方自述」把原文给人看，那不是日志。
	// 日志那一侧走 selfstated 的 LogFields，一律脱敏，两者 MUST NOT 互相替代。
	fields := b.Fields(display.Pass{})
	out := make([]Line, 0, len(fields))
	for _, kv := range fields {
		out = append(out, Line{
			Field: kv[0], Text: kv[1],
			Notice: SelfStatedNotice, Plain: true,
		})
	}
	return out
}

// SenderDisplay 由服务端统一生成发送方展示值。
//
// 🔴 MUST NOT 采信客户端自报；命不中时退化为 open_id 前六位加省略号，
// 对信封里伪造或历史的完整 open_id 统一脱敏（DW05-AD-002-S13）。
//
// directory 是服务端侧的「已验证主体 → 显示名」目录；它只收服务端认定的值。
func SenderDisplay(directory map[string]string, verifiedOpenID string) string {
	if name, ok := directory[verifiedOpenID]; ok && name != "" {
		return name
	}
	return RedactOpenID(verifiedOpenID)
}

// RedactOpenID 把一个 open_id 脱敏成「前六位加省略号」。
//
// 不足六位的原样返回——它本来就不构成可识别信息；空串返回固定占位。
func RedactOpenID(openID string) string {
	if openID == "" {
		return "ou_…"
	}
	r := []rune(openID)
	if len(r) <= 6 {
		return openID
	}
	return string(r[:6]) + "…"
}

// ForbiddenWordings 是三端文案里一律不许出现的字样。
//
// 🔴 0.5 没有「已读」这个状态，所以连带任何暗示「有人或 agent 看过」的措辞
// 都不许出现（DW05-VP-001-S04）。
func ForbiddenWordings() []string {
	return []string{
		"已读", "未读", "对方已查看", "已查看", "对方已读", "已阅读", "已浏览",
		"已经看过", "对方已看", "read receipt", "seen by",
	}
}

// Hit 是一次命中。
type Hit struct {
	Source  string
	Wording string
	Line    int
	Excerpt string
}

// ScanForbiddenWording 扫一批文案，命中任一禁用字样即返回。
//
// sources 是「来源名 → 文案全文」，来源名用于定位是哪一端。
func ScanForbiddenWording(sources map[string]string) []Hit {
	var hits []Hit
	words := ForbiddenWordings()
	names := make([]string, 0, len(sources))
	for name := range sources {
		names = append(names, name)
	}
	// 结果要稳定可复现。
	sortStrings(names)
	for _, name := range names {
		for i, line := range strings.Split(sources[name], "\n") {
			for _, w := range words {
				if strings.Contains(line, w) {
					hits = append(hits, Hit{
						Source: name, Wording: w, Line: i + 1,
						Excerpt: strings.TrimSpace(line),
					})
				}
			}
		}
	}
	return hits
}

func sortStrings(in []string) {
	for i := 1; i < len(in); i++ {
		for j := i; j > 0 && in[j] < in[j-1]; j-- {
			in[j], in[j-1] = in[j-1], in[j]
		}
	}
}

// AllLabels 返回本包导出的全部状态文案，供「全程无已读」的自动检查拿去扫。
func AllLabels() []string {
	return []string{LabelWaiting, LabelStored, LabelDelivered, LabelFailed,
		LabelUnknown, DetailDelivered, SelfStatedNotice}
}
