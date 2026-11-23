package m8

import (
	"context"
	"strings"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/model"
)

// 新平台 N3 的飞书指令（spec N3 第二节 4、5；设计件 3.3）：
//
//	登录：沿用旧登录指令的动词，码换成新平台的 8 位登录码
//	注册：newPlatformRegisterVerb ＋ 8 位注册码
//
// 身份一律取自信道给出的发信人（SenderOpenID＋BotChannelID），不取正文里任何自称 —— 与旧登录的硬门③相同。
const newPlatformRegisterVerb = "#register"

// AgentNameAllowed 供 identity.Service.NameAllowed：渠道保留字不得用作 Agent 名（审批时就拦）。
func AgentNameAllowed(name string) bool { return !isReservedForNaming(name) }

// untrustedIngressReply 新平台三条飞书指令遇不可信入站时的答复（不做任何身份动作）。
const untrustedIngressReply = "拒绝：消息来源未通过可信入站认证。"

func parseNewPlatformCommand(text string) (verb, code string, ok bool) {
	fields := strings.Fields(strings.TrimSpace(text))
	if len(fields) != 2 || (fields[0] != consoleLoginVerb && fields[0] != newPlatformRegisterVerb && fields[0] != "#pair") {
		return "", "", false
	}
	c := identity.NormalizeCode(fields[1])
	if fields[0] == "#pair" {
		return fields[0], c, identity.ValidClaimCode(c)
	}
	if len(c) != 8 {
		return "", "", false
	}
	for _, r := range c {
		if !(r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			return "", "", false
		}
	}
	return fields[0], c, true
}

func (h *Hub) dispatchNewPlatformCommand(ctx context.Context, msg model.Message, text string) (model.PrefixDispatchResult, bool, error) {
	verb, code, ok := parseNewPlatformCommand(text)
	if !ok {
		return model.PrefixDispatchResult{}, false, nil
	}
	// 🔴 只认可信入站（组长裁定，板 6c90284e；与 V2 解锁 trustedViewUnlockIngress 同口径）：
	//    身份取自信道给的发信人，而 POST /webhook/{channel} 公网可达、管道未配 token／key 时接受未签名明文 ——
	//    不拦的话，知道某人 open_id 与管道 id 就能伪造一条回调替他登录、绑定。
	if !trustedViewUnlockIngress(msg.IngressProvenance) {
		return model.PrefixDispatchResult{Matched: true, Reply: untrustedIngressReply}, true, nil
	}
	sender := identity.Identity{Provider: "feishu", Issuer: strings.TrimSpace(msg.BotChannelID), Subject: strings.TrimSpace(msg.SenderOpenID)}
	ctx = h.accountProofContext(ctx, msg)
	var reply string
	if verb == "#pair" {
		if msg.ChatType != model.ChatPersonal || sender.Issuer == "" || sender.Subject == "" {
			reply = "请通过官方飞书机器人的私聊完成配对。"
		} else {
			reply = h.Onboarding.HandleDeviceClaim(ctx, sender, code)
		}
	} else if verb == newPlatformRegisterVerb {
		reply = h.Onboarding.HandleRegister(ctx, sender, code)
	} else if sender.Subject == "" {
		reply = "无法确认发送者身份，登录被拒绝。"
	} else {
		reply = h.Onboarding.HandleLogin(ctx, sender, code)
	}
	return model.PrefixDispatchResult{Matched: true, Reply: reply}, true, nil
}
