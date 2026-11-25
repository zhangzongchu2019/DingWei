## internal/m8/feishu_return_address.go
1: package m8
2:
3: import (
4: 	"encoding/json"
5: 	"regexp"
6: 	"strings"
7: 	"unicode"
8: 	"unicode/utf8"
9:
10: 	"github.com/zhangzongchu2019/dingwei/internal/model"
11: )
12:
13: // This is a lexical literal, not an authorization or destination resolver.
14: // Do not widen it to arbitrary '#' text: that would hide genuine selectors.
15: var feishuReturnLiteral = regexp.MustCompile(`(?:ou_|oc_)[A-Za-z0-9_-]+#[A-Za-z0-9_][A-Za-z0-9_.-]*#[A-Za-z0-9_][A-Za-z0-9_.-]*`)
16:
17: func strictFeishuReturnAddress(value string) bool {
18: 	loc := feishuReturnLiteral.FindStringIndex(value)
19: 	return len(value) <= 512 && loc != nil && loc[0] == 0 && loc[1] == len(value)
20: }
21:
22: const feishuReturnHeader = "【飞书来信回发地址】（仅作发送工具目标；不代表外发已确认）\n```text\n"
23:
24: func (h *Hub) feishuReturnBody(msg model.Message, keyID, body string) string {
25: 	// Only an authenticated native personal text event may assert its sender.
26: 	// In particular, an FCS relay or a forwarded/merged message is not a DM proof.
27: 	if !feishuStickyInProcess() || !trustedViewUnlockIngress(msg.IngressProvenance) || msg.ChatType != model.ChatPersonal ||
28: 		msg.SenderOpenID == "" || !strings.HasPrefix(msg.SenderOpenID, "ou_") || msg.BotChannelID == "" ||
29: 		msg.ChatEntityID != msg.BotChannelID+":personal:"+msg.SenderOpenID || keyID == "" {
30: 		return body
31: 	}
32: 	var content map[string]json.RawMessage
33: 	var text string
34: 	if json.Unmarshal([]byte(msg.Content), &content) != nil || len(content) != 1 || json.Unmarshal(content["text"], &text) != nil {
35: 		return body
36: 	}
37: 	if msg.FeishuReply != nil && msg.FeishuReply.MessageType != "text" {
38: 		return body
39: 	}
40: 	addr := feishuAddress(msg.SenderOpenID, keyID, h.botName(msg.BotChannelID))
41: 	if !strictFeishuReturnAddress(addr) {
42: 		return body
43: 	}
44: 	prefix := feishuReturnHeader + addr + "\n```\n\n"
45: 	if strings.HasPrefix(body, prefix) {
46: 		return body
47: 	}
48: 	return prefix + body
49: }
50:
51: // Call only after the route's authorization/selector resolution, before the
52: // envelope is claimed or persisted. FR1 calls the same renderer before HMAC.
53: func (h *Hub) addFeishuReturnAddress(msg model.Message, env *model.Envelope) {
54: 	if metaBool(env.Meta, "system") || metaString(env.Meta, "system_route") != "" {
55: 		return
56: 	}
57: 	target, err := parseAddress(env.To)
58: 	if err != nil || target.Kind != addressSession {
59: 		return
60: 	}
61: 	source, err := parseAddress(env.From)
62: 	if err != nil || source.Kind != addressFeishu || source.KeyID != target.KeyID || source.OpenID != msg.SenderOpenID || source.BotName != h.botName(msg.BotChannelID) {
63: 		return
64: 	}
65: 	env.Body = h.feishuReturnBody(msg, target.KeyID, env.Body)
66: }
67:
68: func feishuLiteralBoundary(r rune) bool {
69: 	return unicode.IsSpace(r) || strings.ContainsRune("([{<`\"':;,，。！？、：；（【", r)
70: }
71:
72: // Preserve byte offsets and the actual delivered body. Mask only delimiters
73: // inside a whole literal; a fourth '#' or an embedded email/name is ambiguous.
74: func amrLiteralScanLine(line string) string {
75: 	var masked []byte
76: 	for _, span := range feishuReturnLiteral.FindAllStringIndex(line, -1) {
77: 		if span[0] > 0 {
78: 			before, _ := utf8.DecodeLastRuneInString(line[:span[0]])
79: 			if !feishuLiteralBoundary(before) {
80: 				continue
81: 			}
82: 		}
83: 		if span[1] < len(line) {
84: 			after, _ := utf8.DecodeRuneInString(line[span[1]:])
85: 			if after == '#' || after == '_' || after == '-' || after == '.' || unicode.IsLetter(after) || unicode.IsDigit(after) {
86: 				continue
87: 			}
88: 		}
89: 		if !strictFeishuReturnAddress(line[span[0]:span[1]]) {
90: 			continue
91: 		}
92: 		if masked == nil {
93: 			masked = []byte(line)
94: 		}
95: 		for i := span[0]; i < span[1]; i++ {
96: 			if masked[i] == '#' {
97: 				masked[i] = ' '
98: 			}
99: 		}
100: 	}
101: 	if masked == nil {
102: 		return line
103: 	}
104: 	return string(masked)
105: }
## internal/m8/feishu_reply_route.go
121: 	// operation freezes its old body: only its exact old signature can select
122: 	// the legacy representation, never a transport/meta hint from a helper.
123: 	originalText := text
124: 	text = h.feishuReturnBody(msg, AgentKeyID(u.UserIDLC()), text)
125: 	old, readErr := c.Journal.GetOperation(ctx, feishureply.OperationID(s, r.MessageID))
126: 	if readErr != nil && !errors.Is(readErr, feishureply.ErrMissing) {
127: 		return deny()
128: 	}
129: 	if readErr == nil {
130: 		legacyMAC := feishureply.Signature(c.Key, s, msg.SenderOpenID, u.UserIDLC(), feishureply.Payload{Channel: msg.BotChannelID, ToID: r.ParentID, ToType: "reply", Text: originalText + "\x00" + r.ContentSHA})
131: 		if hmac.Equal([]byte(old.HMAC), []byte(legacyMAC)) {
133: 		}
134: 	}
135: 	mac := feishureply.Signature(c.Key, s, msg.SenderOpenID, u.UserIDLC(), feishureply.Payload{Channel: msg.BotChannelID, ToID: r.ParentID, ToType: "reply", Text: text + "\x00" + r.ContentSHA})
136: 	operation := feishureply.Operation{Scope: s, InboundID: r.MessageID, PrincipalLC: u.UserIDLC(), HMAC: mac, CreatedAt: created, Decision: "miss"}
137: 	in, e := c.Journal.Lookup(ctx, s, r.ParentID)
138: 	if e == nil {
139: 		if in.Recipient != msg.SenderOpenID || in.ChatID != msg.BotChannelID+":personal:"+msg.SenderOpenID || in.RecipientUserLC != u.UserIDLC() || in.OwnerLC != u.UserIDLC() {
140: 			return deny()
141: 		}
367: 	}
368: 	r := m.FeishuReply
369: 	mac := feishureply.Signature(c.Key, o.Scope, m.SenderOpenID, o.PrincipalLC, feishureply.Payload{Channel: m.BotChannelID, ToID: r.ParentID, ToType: "reply", Text: env.Body + "\x00" + r.ContentSHA})
370: 	if !hmac.Equal([]byte(mac), []byte(o.HMAC)) {
371: 		return feishureply.ErrConflict
372: 	}
373: 	return nil
374: }
## internal/m8/amr.go
1485: 		}
1486: 		line := lines[i]
1487: 		scanLine := amrLiteralScanLine(line)
1488: 		for offset := 0; offset < len(line); {
1489: 			rel := strings.IndexAny(scanLine[offset:], "@#")
1490: 			if rel < 0 {
1491: 				break
1492: 			}
1493: 			start := offset + rel
1518: 	fenced := pairedMarkdownFenceLines(lines)
1519: 	for i, line := range lines {
1520: 		if !fenced[i] && strings.ContainsAny(amrLiteralScanLine(line), "@#") {
1521: 			return true
1522: 		}
1523: 	}
1524: 	return false
1525: }
1526:
## internal/feishureply/types.go
144:
145: // OperationID keeps lookup and Decide on the same immutable domain key.
146: func OperationID(scope Scope, inboundID string) string {
147: 	return Digest(scope.Bot + "\x00" + scope.App + "\x00" + scope.Tenant + "\x00" + inboundID)
148: }
149: func Signature(key []byte, scope Scope, sender, owner string, p Payload) string {
150: 	// Fixed struct field order and JSON escaping produce a single canonical wire.
151: 	raw, _ := json.Marshal(struct {
152: 		Purpose       string
