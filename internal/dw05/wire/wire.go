// Package wire 是信封在线路上的形态：verified 与 declared 两块放在一起。
//
// 🔴 本包是两块**唯一**共存的地方。往下游走的时候它们就分家了：
// 验签、鉴权、路由、去重、账本只收 envelope.Verified；declared 块只往
// render 那一侧走。所以「declared 永不参与鉴权」这条红线的第一道保证是
// **谁能拿到它**——而不是「拿到了但没用」。
package wire

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/envelope"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/selfstated"
)

// Message 是一条线路上的消息。
type Message struct {
	Verified envelope.Verified
	// Declared 是调用方（LLM）自填的那一块。它只接受固定字段并限长，
	// 永远标为「对方自述」、纯文本渲染，MUST NOT 参与任何权限、关联、去重、
	// 路由或审批判定。
	Declared map[string]string
	// Body 是正文。内容摘要由它算出，并进签名覆盖面。
	Body []byte
}

// BodyDigest 由正文算内容摘要。
//
// 🔴 摘要的输入**只有正文**：declared 文本 MUST NOT 作为内容摘要的输入
// （DW05-AD-002-S08 末条）。
func BodyDigest(body []byte) string {
	sum := sha256.Sum256(body)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// ParseDeclared 解析自述块，超字段或超长即拒。
//
// 这里是 declared 这个名字在非渲染路径上出现的最后一处：解析完之后它就是
// selfstated.Block，再往下只有 render 收。
func (m Message) ParseDeclared() (selfstated.Block, error) {
	return selfstated.Parse(m.Declared)
}
