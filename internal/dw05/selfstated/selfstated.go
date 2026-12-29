// Package selfstated 是信封里「对方自述」那一块（规格里的 declared 块）。
//
// 🔴 包名不叫 declared 是有意的，而且这不是改名游戏：鉴权、关联、去重、路由、
// 审批五处判定包 MUST NOT import 本包——「不采信自述块」这条红线首先靠
// **结构**保证（判定包里根本没有这个类型），其次才靠行为不变性对照与读计数
// 插桩。包名独立只是让「谁 import 了它」一眼能查。
//
// 本包只做四件事：
//
//	Parse     只接受固定五字段并限长，超字段或超长即拒（不截断后继续）
//	Sanitize  写日志前把控制字符剥掉并限长，使它落不出自己那一个字段
//	Fields    按固定顺序列出字段，供渲染面逐条标注「对方自述」
//	Digest    只给排错用的稳定指纹；🔴 它 MUST NOT 进任何键或摘要的输入
package selfstated

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/selfstated/display"
)

// FieldMaxBytes 是单字段上限，BlockMaxBytes 是整块上限。
const (
	FieldMaxBytes = 256
	BlockMaxBytes = 1024
)

// LogFieldMaxBytes 是**最终序列化出来**的单字段上限。
const LogFieldMaxBytes = 128

// 固定字段名。字段集是契约：多一个键即拒。
const (
	FieldIntent        = "intent"
	FieldPeerProject   = "peer_project"
	FieldReplyDeadline = "reply_deadline"
	FieldThreadRef     = "thread_ref"
	FieldSuggestedSeat = "suggested_seat"
)

// fieldOrder 是渲染与序列化的固定顺序。
var fieldOrder = []string{
	FieldIntent, FieldPeerProject, FieldReplyDeadline,
	FieldThreadRef, FieldSuggestedSeat,
}

// FieldNames 返回固定字段集（副本，调用方改不动内部状态）。
func FieldNames() []string {
	out := make([]string, len(fieldOrder))
	copy(out, fieldOrder)
	return out
}

// 拒绝原因。回告发送方时要能区分是哪一类，不能只回「失败」。
var (
	// ErrUnknownField 是出现了固定字段集以外的键。
	ErrUnknownField = errors.New("dw05/selfstated: 固定字段集以外的键")
	// ErrFieldTooLong 是单字段超长。
	ErrFieldTooLong = errors.New("dw05/selfstated: 单字段超长")
	// ErrBlockTooLong 是整块超长。
	ErrBlockTooLong = errors.New("dw05/selfstated: 整块超长")
)

// Block 是解析后的自述块。零值表示整块缺席——缺席是合法的。
type Block struct {
	values  map[string]string
	present bool
}

// Parse 把调用方自填的键值对解析成 Block。
//
// raw 为 nil 表示整块缺席，返回缺席的 Block 且不报错。
// 超字段、单字段超长、整块超长三类各自返回可区分的错误，
// 🔴 MUST NOT 截断后继续投递。
func Parse(raw map[string]string) (Block, error) {
	if raw == nil {
		return Block{}, nil
	}
	allowed := make(map[string]struct{}, len(fieldOrder))
	for _, f := range fieldOrder {
		allowed[f] = struct{}{}
	}
	keys := make([]string, 0, len(raw))
	for k := range raw {
		keys = append(keys, k)
	}
	sort.Strings(keys) // 错误要稳定可复现，不随 map 迭代顺序变
	total := 0
	values := make(map[string]string, len(fieldOrder))
	for _, k := range keys {
		if _, ok := allowed[k]; !ok {
			return Block{}, fmt.Errorf("%w: %q", ErrUnknownField, k)
		}
		v := raw[k]
		if len(v) > FieldMaxBytes {
			return Block{}, fmt.Errorf("%w: %s 为 %d 字节，上限 %d",
				ErrFieldTooLong, k, len(v), FieldMaxBytes)
		}
		total += len(k) + len(v)
		values[k] = v
	}
	if total > BlockMaxBytes {
		return Block{}, fmt.Errorf("%w: %d 字节，上限 %d",
			ErrBlockTooLong, total, BlockMaxBytes)
	}
	return Block{values: values, present: true}, nil
}

// Present 报整块在不在。
func (b Block) Present() bool { return b.present }

// Field 取一个字段的**原值**。未知字段或整块缺席都返回空串与 false。
//
// 🔴 要调它就得先 import 展示子包（那个参数的类型在那里）。这是「除展示面外
// 任何包不得取自述原值」那条结构判据的落点：判据查的是 import，与 S18 同形。
// 日志那一侧 MUST 走 LogFields，不得走这里。
func (b Block) Field(_ display.Pass, name string) (string, bool) {
	if !b.present {
		return "", false
	}
	v, ok := b.values[name]
	return v, ok
}

// Fields 按固定顺序返回「字段名 → **原值**」，供渲染面逐条标注。
//
// 🔴 同 Field：要调它就得先 import 展示子包。
func (b Block) Fields(_ display.Pass) [][2]string {
	if !b.present {
		return nil
	}
	out := make([][2]string, 0, len(fieldOrder))
	for _, f := range fieldOrder {
		if v, ok := b.values[f]; ok {
			out = append(out, [2]string{f, v})
		}
	}
	return out
}

// Digest 是整块的稳定指纹，只给排错与日志关联用。
//
// 🔴 它 MUST NOT 被当作内容摘要、MUST NOT 进入任何幂等键或去重键的输入。
// 入队幂等键的字段集恰为「收件主体 + 消息 ID + 设备」三项，自述块不在其中。
func (b Block) Digest() string {
	if !b.present {
		return ""
	}
	h := sha256.New()
	for _, f := range fieldOrder {
		h.Write([]byte(f))
		h.Write([]byte{0})
		h.Write([]byte(b.values[f]))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// logEscape 列出必须被处理掉的字符类。
//
// 判据 DW05-AD-002-S17：自述文本里的换行、回车、ANSI 控制序列、日志分隔符
// MUST NOT 让它产生额外的日志行、改变字段边界或伪造出另一条记录的时间戳与
// 级别。做法是把它们转义成可见的两字符序列而不是删掉——删掉会让「对方写了
// 什么」在排错时不可还原，转义既保住一行一字段，又保住原文可读。
func logEscape(r rune) (string, bool) {
	switch r {
	case '\n':
		return `\n`, true
	case '\r':
		return `\r`, true
	case '\t':
		return `\t`, true
	case 0x1b: // ESC：ANSI 控制序列的引子
		return `\e`, true
	case '|':
		return `\|`, true // 本仓日志的字段分隔符
	case '"':
		// 🔴 双引号是字段边界（日志写的是 declared.x="…"）。不转义它，
		// 一个值就能把自己那一个字段提前收尾，后面的文本冒充成别的字段。
		return `\"`, true
	case '=':
		return `\=`, true // 键值分隔符
	case '\\':
		return `\\`, true // 转义符本身要先转义，否则 \n 与字面 \n 分不开
	}
	if r < 0x20 || r == 0x7f {
		return fmt.Sprintf(`\x%02x`, r), true
	}
	if unicode.Is(unicode.Cf, r) { // 零宽与双向覆写一类的格式字符
		return fmt.Sprintf(`\u%04x`, r), true
	}
	return "", false
}

// PreviewMaxRunes 是**预览上限**：给预览时最多露出原值开头这么多个字符。
//
// 🔴 它是上限，不是「固定保留开头六位」。原值在这个量级以内时照样输出全文，
// 等于泄露原始全文；而敏感值的开头本身也可能泄露 token 或标识信息。所以能不能
// 给预览由长度判（见 MaskForLog），不是一律截前几位。
const PreviewMaxRunes = 6

// previewMultiple 是「长到什么程度才给预览」的倍数。
//
// 🔴 判准与内容无关，只按长度：值长超过预览上限的**两倍**才给预览，否则一律
// 完全遮蔽。取两倍不取「上限加一个小余量」，是因为预览上限只有六位这种量级，
// 余量给小了预览会占到原值的一多半；两倍意味着预览最多露出原值的一半。
//
// 🔴 MUST NOT 按内容判（「它像不像标识」）：前缀表天生不完备，表外前缀照样原样
// 进日志，而且每加一种标识就要改一次表。那条路已经废掉。
const previewMultiple = 2

// 两种标记，MUST 能分辨：完全遮蔽与「截了尾巴」不是一回事。
//
// 🔴 承担告知职责的是**标记**，指纹只是可选的辅助排错信息；MUST NOT 以指纹
// 替代标记——读日志的人看见一串十六进制，无从判断那是截过的还是原值就长这样。
const (
	// MaskedMarker 表示这个值被**完全遮蔽**，没有预览。
	MaskedMarker = "<已脱敏>"
	// TruncatedMarker 表示这个值**给了预览、省略了后缀**。
	TruncatedMarker = "<已截断>"
)

// Fingerprint 按**消息限定的密钥**算一个短指纹，只作排错辅助。
//
// 🔴 密钥按消息限定（不是按部署加盐）：稳定指纹会变成可跨消息关联的键，
// 同一部署内就能把同一个值在不同消息之间串起来。按消息限定之后，跨消息与跨部署
// 两种关联一起被挡掉。key 为空时不出指纹——标记已经把该告知的告知了。
//
// 🔴 这个指纹 MUST NOT 进入任何键或摘要的输入。入队幂等键的字段集恰为
// 「收件主体 + 消息 ID + 设备」三项，自述块与它的任何派生物都不在其中。
// 它与 Block.Digest() 也不是一回事：那个是整块的，语义不同，MUST NOT 混用。
func Fingerprint(value string, key []byte) string {
	if len(key) == 0 {
		return ""
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(value))
	return hex.EncodeToString(mac.Sum(nil))[:8]
}

// MaskForLog 把一个自述字段值整理成可以写进日志的形状。
//
// 判准只看长度，不看内容：
//
//	值长 > PreviewMaxRunes * previewMultiple → 露出前 PreviewMaxRunes 个字符，
//	                                           带 TruncatedMarker
//	其余（含短值）                            → 完全遮蔽，带 MaskedMarker
//
// 🔴 「原文不出现」是两句并列：完整原值不得作为子串出现，且输出里属于原值的
// 部分不得超过预览上限。短值全遮蔽是它的推论（属于原值的部分为零），不是另一
// 条规则。
func MaskForLog(value string, key []byte) string {
	if value == "" {
		return ""
	}
	fp := Fingerprint(value, key)
	suffix := ""
	if fp != "" {
		suffix = " fp=" + fp
	}
	r := []rune(value)
	if len(r) <= PreviewMaxRunes*previewMultiple {
		return MaskedMarker + suffix
	}
	// 预览本身也要过一遍结构化转义：它是原值的前缀，照样可能带换行或分隔符。
	return escapeForLog(string(r[:PreviewMaxRunes])) + TruncatedMarker + suffix
}

// EscapeFieldValue 是结构化字段值的统一编码口子。
func EscapeFieldValue(s string) string { return escapeForLog(s) }

// escapeForLog 做结构化转义：控制字符、ANSI 引子与**字段边界字符**转义成可见的
// 两字符序列，使这段文本落不出自己那一个字段、产生不了额外的日志行。
func escapeForLog(s string) string {
	var sb strings.Builder
	for _, r := range s {
		if esc, ok := logEscape(r); ok {
			sb.WriteString(esc)
			continue
		}
		sb.WriteRune(r)
	}
	return sb.String()
}

// LogFields 返回可以直接写进日志的「字段名 → 脱敏值」。
//
// key 是**按消息限定**的指纹密钥，由调用方从那条消息的处理上下文里取；
// 传 nil 表示不出指纹（标记照出）。
//
// 🔴 本函数是自述值进日志的**唯一出口**：每一个实际输出的非空字段都带标记、
// 原文不出现、最终长度在 LogFieldMaxBytes 之内。最后那条由构造保证——预览至多
// PreviewMaxRunes 个字符、标记与指纹都是定长，三者相加恒不超上限；这里再自检
// 一次，免得将来有人把标记或指纹改长了却没人发现。
func (b Block) LogFields(key []byte) [][2]string {
	if !b.present {
		return nil
	}
	out := make([][2]string, 0, len(fieldOrder))
	for _, f := range fieldOrder {
		v, ok := b.values[f]
		if !ok || v == "" {
			continue
		}
		masked := MaskForLog(v, key)
		if len(masked) > LogFieldMaxBytes {
			// 构造上不该发生；真发生了就宁可少说，也不越过上限。
			masked = MaskedMarker
		}
		out = append(out, [2]string{f, masked})
	}
	return out
}
