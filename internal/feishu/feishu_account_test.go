package feishu

import (
	"encoding/json"
	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"
	"strings"
	"testing"
)

func TestFBAccountNativeProofWithoutParent(t *testing.T) {
	raw := `{"header":{"app_id":"app","tenant_key":"tenant","event_id":"event"},"event":{"sender":{"sender_type":"user","tenant_key":"tenant","sender_id":{"open_id":"ou_FAKE000_000000000","union_id":"on_FAKE0_000000000"}},"message":{"message_id":"om_FFFB","chat_id":"oc_FFFA","chat_type":"p2p","message_type":"text","create_time":"1795478400000","content":"{\"text\":\"#login ABCDEFGH\"}"}}}`
	for _, tc := range []struct {
		name, input string
		want        bool
	}{{"valid", raw, true}, {"app-mismatch", strings.Replace(raw, `"app_id":"app"`, `"app_id":"cli_FAKE_TEST_d9298a10d1"`, 1), false}, {"tenant-mismatch", strings.Replace(raw, `"tenant_key":"tenant"`, `"tenant_key":"FEISHU_ID_FAKE_TEST_d9298a10d1"`, 1), false}} {
		t.Run(tc.name, func(t *testing.T) {
			var ev larkim.P2MessageReceiveV1
			if e := json.Unmarshal([]byte(tc.input), &ev); e != nil {
				t.Fatal(e)
			}
			g := &LarkGateway{appID: "app", botChannelID: "bot"}
			m, e := g.messageFromEvent(&ev)
			if e != nil {
				t.Fatal(e)
			}
			if (m.FeishuAccount != nil) != tc.want {
				t.Fatal("FR1-009 native account domain proof mismatch")
			}
			if tc.want && (m.FeishuContact == nil || !m.FeishuContact.Verified || m.FeishuContact.Subject != m.SenderOpenID) {
				t.Fatal("FPM_NATIVE_CONTACT_PROOF_MISSING")
			}
			if !tc.want && m.FeishuContact != nil {
				t.Fatal("FPM_INVALID_DOMAIN_CONTACT_PROOF")
			}
			if tc.want && (m.FeishuAccount.UnionID != "on_FAKE0_000000000" || !m.FeishuAccount.Verified || m.FeishuReply != nil) {
				t.Fatal("FR1-009 account proof missing on ordinary auth message")
			}
		})
	}
}
