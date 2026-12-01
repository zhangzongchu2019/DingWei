package m8

import (
	"encoding/json"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/zhangzongchu2019/dingwei/internal/model"
)

// This is a lexical literal, not an authorization or destination resolver.
// Do not widen it to arbitrary '#' text: that would hide genuine selectors.
var feishuReturnLiteral = regexp.MustCompile(`(?:ou_|oc_)[A-Za-z0-9_-]+#[A-Za-z0-9_][A-Za-z0-9_.-]*#[A-Za-z0-9_][A-Za-z0-9_.-]*`)

func strictFeishuReturnAddress(value string) bool {
	loc := feishuReturnLiteral.FindStringIndex(value)
	return len(value) <= 512 && loc != nil && loc[0] == 0 && loc[1] == len(value)
}

const feishuReturnHeader = "【飞书来信回发地址】（仅作发送工具目标；不代表外发已确认）\n```text\n"

func (h *Hub) feishuReturnBody(msg model.Message, keyID, body string) string {
	// Only an authenticated native personal text event may assert its sender.
	// In particular, an FCS relay or a forwarded/merged message is not a DM proof.
	if !feishuStickyInProcess() || !trustedViewUnlockIngress(msg.IngressProvenance) || msg.ChatType != model.ChatPersonal ||
		msg.SenderOpenID == "" || !strings.HasPrefix(msg.SenderOpenID, "ou_") || msg.BotChannelID == "" ||
		msg.ChatEntityID != msg.BotChannelID+":personal:"+msg.SenderOpenID || keyID == "" {
		return body
	}
	var content map[string]json.RawMessage
	var text string
	if json.Unmarshal([]byte(msg.Content), &content) != nil || len(content) != 1 || json.Unmarshal(content["text"], &text) != nil {
		return body
	}
	if msg.FeishuReply != nil && msg.FeishuReply.MessageType != "text" {
		return body
	}
	addr := feishuAddress(msg.SenderOpenID, keyID, h.botName(msg.BotChannelID))
	if !strictFeishuReturnAddress(addr) {
		return body
	}
	prefix := feishuReturnHeader + addr + "\n```\n\n"
	if strings.HasPrefix(body, prefix) {
		return body
	}
	return prefix + body
}

// Call only after the route's authorization/selector resolution, before the
// envelope is claimed or persisted. FR1 calls the same renderer before HMAC.
func (h *Hub) addFeishuReturnAddress(msg model.Message, env *model.Envelope) {
	if helperControlCommand(env.Body) != "" && metaString(env.Meta, hubIngressMetaKey) == hubIngressFeishu {
		return // Native owner controls must reach the final authorization boundary unwrapped.
	}
	if metaBool(env.Meta, "system") || metaString(env.Meta, "system_route") != "" {
		return
	}
	target, err := parseAddress(env.To)
	if err != nil || target.Kind != addressSession {
		return
	}
	source, err := parseAddress(env.From)
	if err != nil || source.Kind != addressFeishu || source.KeyID != target.KeyID || source.OpenID != msg.SenderOpenID || source.BotName != h.botName(msg.BotChannelID) {
		return
	}
	env.Body = h.feishuReturnBody(msg, target.KeyID, env.Body)
}

func feishuLiteralBoundary(r rune) bool {
	return unicode.IsSpace(r) || strings.ContainsRune("([{<`\"':;,，。！？、：；（【", r)
}

// Preserve byte offsets and the actual delivered body. Mask only delimiters
// inside a whole literal; a fourth '#' or an embedded email/name is ambiguous.
func amrLiteralScanLine(line string) string {
	var masked []byte
	for _, span := range feishuReturnLiteral.FindAllStringIndex(line, -1) {
		if span[0] > 0 {
			before, _ := utf8.DecodeLastRuneInString(line[:span[0]])
			if !feishuLiteralBoundary(before) {
				continue
			}
		}
		if span[1] < len(line) {
			after, _ := utf8.DecodeRuneInString(line[span[1]:])
			if after == '#' || after == '_' || after == '-' || after == '.' || unicode.IsLetter(after) || unicode.IsDigit(after) {
				continue
			}
		}
		if !strictFeishuReturnAddress(line[span[0]:span[1]]) {
			continue
		}
		if masked == nil {
			masked = []byte(line)
		}
		for i := span[0]; i < span[1]; i++ {
			if masked[i] == '#' {
				masked[i] = ' '
			}
		}
	}
	if masked == nil {
		return line
	}
	return string(masked)
}
