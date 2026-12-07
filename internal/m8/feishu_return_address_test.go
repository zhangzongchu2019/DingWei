package m8

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/feishureply"
	"github.com/zhangzongchu2019/dingwei/internal/model"
)

func expectedFeishuReturnBody(addr, body string) string {
	return "【飞书来信回发地址】（仅作发送工具目标；不代表外发已确认）\n```text\n" + addr + "\n```\n\n" + body
}

func TestFeishuReturnAddressTrustedBody(t *testing.T) {
	h := &Hub{botNames: map[string]string{"devplatform": "ExampleBot_FAKE_TEST_ONLY"}}
	msg := feishuInboundMessage("test", "#alpha original")
	env := model.Envelope{From: "ou_FAKE4#u_owner#ExampleBot_FAKE_TEST_ONLY", To: "alpha#u_owner", Body: "original"}
	h.addFeishuReturnAddress(msg, &env)
	want := expectedFeishuReturnBody("ou_FAKE4#u_owner#ExampleBot_FAKE_TEST_ONLY", "original")
	if env.Body != want {
		t.Fatalf("FRA-001 visible address/body mismatch %q", env.Body)
	}
	h.addFeishuReturnAddress(msg, &env)
	if env.Body != want {
		t.Fatal("FRA-001 address header duplicated")
	}
	if strings.Contains(env.Body, "#alpha original") {
		t.Fatal("FRA-001 selector reintroduced")
	}
	for _, tc := range []struct {
		name   string
		mutate func(*model.Message, *model.Envelope)
	}{
		{"group", func(m *model.Message, e *model.Envelope) { m.ChatType = model.ChatGroup }},
		{"untrusted", func(m *model.Message, e *model.Envelope) { m.IngressProvenance = model.IngressUntrusted }},
		{"missing-sender", func(m *model.Message, e *model.Envelope) { m.SenderOpenID = "" }},
		{"different-chat", func(m *model.Message, e *model.Envelope) { m.ChatEntityID = "devplatform:personal:ou_FAKE5" }},
		{"different-bot-domain", func(m *model.Message, e *model.Envelope) { m.BotChannelID = "other" }},
		{"missing-owner", func(m *model.Message, e *model.Envelope) {
			e.From = "ou_FAKE4##ExampleBot_FAKE_TEST_ONLY"
			e.To = "alpha#"
		}},
		{"owner-mismatch", func(m *model.Message, e *model.Envelope) { e.To = "alpha#other" }},
		{"spoofed-from", func(m *model.Message, e *model.Envelope) { e.From = "ou_FAKE5#u_owner#ExampleBot_FAKE_TEST_ONLY" }},
		{"spoofed-bot", func(m *model.Message, e *model.Envelope) { e.From = "ou_FAKE4#u_owner#Evil" }},
		{"extra-forward-fields", func(m *model.Message, e *model.Envelope) { m.Content = `{"text":"forward","messages":[]}` }},
		{"nontext-forward", func(m *model.Message, e *model.Envelope) { m.Content = `{"messages":[{"sender":"ou_FAKE0001"}]}` }},
		{"forward-metadata", func(m *model.Message, e *model.Envelope) {
			m.FeishuReply = &model.FeishuReplyMetadata{MessageType: "merge_forward"}
		}},
		{"body-address-not-proof", func(m *model.Message, e *model.Envelope) {
			m.SenderOpenID = "ou_FFG#owner#Bot"
			e.Body = "ou_FFFB#owner#Bot"
		}},
		{"system", func(m *model.Message, e *model.Envelope) { e.Meta = map[string]any{"system": true} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := msg
			e := model.Envelope{From: "ou_FAKE4#u_owner#ExampleBot_FAKE_TEST_ONLY", To: "alpha#u_owner", Body: "original"}
			tc.mutate(&m, &e)
			before := e.Body
			h.addFeishuReturnAddress(m, &e)
			if e.Body != before {
				t.Fatalf("FRA-002 untrusted header %s", tc.name)
			}
		})
	}
	t.Run("FCS-relay", func(t *testing.T) {
		t.Setenv("FCS_RPC_URL", "http://dw123.ai")
		e := model.Envelope{From: "ou_FAKE4#u_owner#ExampleBot_FAKE_TEST_ONLY", To: "alpha#u_owner", Body: "original"}
		h.addFeishuReturnAddress(msg, &e)
		if e.Body != "original" {
			t.Fatal("FRA-002 relay asserted private identity")
		}
	})
	t.Run("oversize-preserves-content", func(t *testing.T) {
		body := strings.Repeat("字", 100000)
		got := h.feishuReturnBody(msg, "u_owner", body)
		if got != expectedFeishuReturnBody("ou_FAKE4#u_owner#ExampleBot_FAKE_TEST_ONLY", body) {
			t.Fatal("FRA-001 body truncated")
		}
	})
}

func TestFeishuReturnAMRLiterals(t *testing.T) {
	for _, tc := range []struct {
		name, text, selector string
		looked               bool
	}{
		{"raw", "ou_FAKE4#u_owner#ExampleBot_FAKE_TEST_ONLY 正文", "", false},
		{"inline", "`ou_FAKE4#u_owner#ExampleBot_FAKE_TEST_ONLY` 正文", "", false},
		{"fenced", "```text\nou_alice#u_owner#ExampleBot_FAKE_TEST_ONLY\n```\n正文", "", false},
		{"after", "ou_FAKE4#u_owner#ExampleBot_FAKE_TEST_ONLY\n@alpha 执行", "#alpha", true},
		{"adjacent", "ou_FAKE4#u_owner#ExampleBot_FAKE_TEST_ONLY@alpha 执行", "#alpha", true},
		{"select-after", "ou_FAKE4#u_owner#ExampleBot_FAKE_TEST_ONLY #alpha 执行", "#alpha", true},
		{"before", "@alpha 执行 ou_FAKE4#u_owner#ExampleBot_FAKE_TEST_ONLY", "#alpha", true},
		{"group-literal", "oc_FFFA#u_owner#ExampleBot_FAKE_TEST_ONLY @alpha 执行", "#alpha", true},
		{"markdown", "## 标题\n@alpha 执行", "#alpha", true},

		{"four-parts", "ou_FAKE4#u_owner#ExampleBot_FAKE_TEST_ONLY#extra @alpha 执行", "", true},
		{"embedded-name", "xou_alice#u_owner#ExampleBot_FAKE_TEST_ONLY @alpha 执行", "", true},
		{"email-embedded", "mail@ou_FAKE4#u_owner#ExampleBot_FAKE_TEST_ONLY @alpha 执行", "#alpha", true},
		{"missing-part", "ou_FAKE4##ExampleBot_FAKE_TEST_ONLY @alpha 执行", "#ExampleBot_FAKE_TEST_ONLY", true},
		{"fullwidth", "ou_FAKE4＃u_owner＃ExampleBot_FAKE_TEST_ONLY @alpha 执行", "#alpha", true},
		{"selector", "#alpha 执行", "#alpha", true},
		{"markdown-link", "[地址](ou_FAKE4#u_owner#ExampleBot_FAKE_TEST_ONLY) @alpha 执行", "#alpha", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cs, looked := parseAMRCandidatesDetailed(tc.text, "source", 4)
			if looked != tc.looked {
				t.Fatalf("FRA-004/005 looked=%t want=%t", looked, tc.looked)
			}
			if tc.selector == "" {
				if len(cs) != 0 {
					t.Fatalf("FRA-005 unexpected routing %#v", cs)
				}
			} else if len(cs) != 1 || cs[0].selector != tc.selector {
				t.Fatalf("FRA-004 real mention lost %#v", cs)
			}
			if !looked && amrParseFeedback(tc.text, cs, looked, 4) != "" {
				t.Fatal("FRA-004 literal produced spurious notice")
			}
		})
	}
	text := "ou_FAKE4#u_owner#ExampleBot_FAKE_TEST_ONLY @alpha 执行 ou_FFA#u_owner#ExampleBot_FAKE_TEST_ONLY"
	cs, _ := parseAMRCandidatesDetailed(text, "source", 4)
	if len(cs) != 1 || cs[0].body != "执行 ou_FFA#u_owner#ExampleBot_FAKE_TEST_ONLY" {
		t.Fatal("FRA-004 delivered body changed")
	}
}

func TestFeishuReturnFR1CanonicalAndLegacy(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		name := "new"
		if legacy {
			name = "legacy"
		}
		t.Run(name, func(t *testing.T) {
			r, j := fr1HubFixture(t)
			msg := fr1Inbound(r, "addr-"+name, "question")
			s, _ := r.hub.FeishuReplies.Scope(msg.BotChannelID)
			if legacy {
				mac := feishureply.Signature(r.hub.FeishuReplies.Key, s, msg.SenderOpenID, "zzc", feishureply.Payload{Channel: msg.BotChannelID, ToID: msg.FeishuReply.ParentID, ToType: "reply", Text: "question\x00" + msg.FeishuReply.ContentSHA})
				_, err := j.Decide(r.ctx, feishureply.Operation{Scope: s, InboundID: msg.FeishuMsgID, PrincipalLC: "zzc", HMAC: mac, CreatedAt: r.now(), Decision: "hit", TargetAgentID: r.agID, IntentID: j.mapping.ID})
				if err != nil {
					t.Fatal(err)
				}
			}
			res, handled, err := r.hub.dispatchFeishuReply(r.ctx, msg, "question")
			if err != nil || !handled || res.Reply != "" {
				t.Fatalf("FRA-003 initial %v %v", res, err)
			}
			op, err := j.GetOperation(r.ctx, feishureply.OperationID(s, msg.FeishuMsgID))
			if err != nil {
				t.Fatal(err)
			}
			d, err := r.repo.GetFR1Delivery(r.ctx, op.ID)
			if err != nil || d == nil {
				t.Fatalf("FRA-003 missing stored envelope %v", err)
			}
			var env model.Envelope
			if json.Unmarshal([]byte(d.Envelope), &env) != nil {
				t.Fatal("decode")
			}
			want := expectedFeishuReturnBody(env.From, "question")
			if legacy {
				want = "question"
			}
			if env.Body != want {
				t.Fatalf("FRA-003 body representation %q", env.Body)
			}
			mac := feishureply.Signature(r.hub.FeishuReplies.Key, s, msg.SenderOpenID, "zzc", feishureply.Payload{Channel: msg.BotChannelID, ToID: msg.FeishuReply.ParentID, ToType: "reply", Text: env.Body + "\x00" + msg.FeishuReply.ContentSHA})
			if mac != op.HMAC {
				t.Fatal("FRA-003 HMAC omits visible body")
			}
			if err := r.hub.fr1StoredDecision(op, *d, &msg); err != nil {
				t.Fatalf("FRA-003 reconcile denied %v", err)
			}
			raw := d.Envelope
			res, _, err = r.hub.dispatchFeishuReply(r.ctx, msg, "question")
			if err != nil || res.Reply != "" {
				t.Fatalf("FRA-003 replay rejected %v %v", res, err)
			}
			again, _ := r.repo.GetFR1Delivery(r.ctx, op.ID)
			if again == nil || again.Envelope != raw || r.repo.count() != 1 {
				t.Fatal("FRA-003 replay changed or duplicated envelope")
			}
			env.Body += "tampered"
			b, _ := json.Marshal(env)
			bad := *d
			bad.Envelope = string(b)
			if r.hub.fr1StoredDecision(op, bad, &msg) == nil {
				t.Fatal("FRA-003 tampered HMAC accepted")
			}
			msg.Content = `{"text":"changed"}`
			digest := sha256.Sum256([]byte(msg.Content))
			msg.FeishuReply.ContentSHA = hex.EncodeToString(digest[:])
			res, _, _ = r.hub.dispatchFeishuReply(r.ctx, msg, "changed")
			if res.Reply == "" {
				t.Fatal("FRA-003 changed replay accepted")
			}
		})
	}
}

func TestFeishuReturnDispatchPaths(t *testing.T) {
	for _, mode := range []string{"selector", "default", "sticky"} {
		t.Run(mode, func(t *testing.T) {
			r := newR14Env(t)
			if mode != "sticky" {
				t.Setenv("DW_FEISHU_STICKY_ENABLED", "0")
			}
			text := "question"
			msg := feishuInboundMessage("address-"+mode, text)
			if mode == "selector" {
				text = "#agentalpha167 question"
			}
			var res model.PrefixDispatchResult
			var handled bool
			var err error
			if mode == "selector" {
				res, handled, err = r.hub.dispatchSelector(r.ctx, msg, text)
			} else {
				res, handled, err = r.hub.dispatchDefaultPersonalSession(r.ctx, msg, text)
			}
			if err != nil || !handled || res.Reply != "" {
				t.Fatalf("FRA-001 dispatch %v %v", res, err)
			}
			env := r.readEnvUntil(r.peers["agentalpha167"], time.Second, func(e model.Envelope) bool { return e.ID == msg.ID })
			if env == nil || env.Body != expectedFeishuReturnBody(env.From, "question") {
				t.Fatalf("FRA-001 %s wire missing visible header: %#v", mode, env)
			}
		})
	}
}

func TestFeishuReturnAMRAmbiguityUnchanged(t *testing.T) {
	for _, line := range []string{"contact redacted@dw123.ai", "xou_alice#u_owner#ExampleBot_FAKE_TEST_ONLY", "mail@ou_FAKE4#u_owner#ExampleBot_FAKE_TEST_ONLY", "ou_FAKE4#u_owner#ExampleBot_FAKE_TEST_ONLY#fourth", "ou_FAKE4##ExampleBot_FAKE_TEST_ONLY", "#alpha task", "## heading", "ou_Z#owner#Bot中文", "ou_Z#owner#Bot_suffix#extra"} {
		if amrLiteralScanLine(line) != line {
			t.Fatalf("FRA-005 ambiguous syntax masked: %q", line)
		}
	}
	cs, looked := parseAMRCandidatesDetailed("contact redacted@dw123.ai\n@alpha 执行", "source", 4)
	if !looked || len(cs) != 2 || cs[0].selector != "#dw123.ai" || cs[1].selector != "#alpha" {
		t.Fatalf("FRA-005 old email behavior changed: %#v", cs)
	}
}

type feishuAddressReadFailure struct{ feishureply.Journal }

func (j feishuAddressReadFailure) GetOperation(context.Context, string) (feishureply.Operation, error) {
	return feishureply.Operation{}, errors.New("injected PG outcome unknown")
}
func TestFeishuReturnFR1ReadFailure(t *testing.T) {
	r, _ := fr1HubFixture(t)
	r.hub.FeishuReplies.Journal = feishuAddressReadFailure{r.hub.FeishuReplies.Journal}
	res, handled, e := r.hub.dispatchFeishuReply(r.ctx, fr1Inbound(r, "read-fail", "question"), "question")
	if e != nil || !handled || res.Reply == "" || r.repo.count() != 0 {
		t.Fatalf("FRA-003 uncertain operation read entered new delivery: %v %v count=%d", res, e, r.repo.count())
	}
}
func TestFeishuReturnLiteralSyntax(t *testing.T) {
	for _, addr := range []string{"ou_Z#u_owner#ExampleBot_FAKE_TEST_ONLY", "oc_K#u_owner#Bot-2.0"} {
		if !strictFeishuReturnAddress(addr) {
			t.Fatalf("FRA-002 valid address rejected %q", addr)
		}
	}
	for _, addr := range []string{"ou_Z##Bot", "ou_Z#owner#Bot#extra", "ou_Z#owner\n#Bot", "ou_Z#owner#机器人", "redacted@dw123.ai#owner#Bot", "ou_Z＃owner＃Bot", "ou_Z#owner#Bot`", strings.Repeat("x", 513)} {
		if strictFeishuReturnAddress(addr) {
			t.Fatalf("FRA-002 ambiguous address accepted %q", addr)
		}
	}
}
