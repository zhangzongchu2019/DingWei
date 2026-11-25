package externalsend

import (
	"encoding/json"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"strings"
	"testing"
)

func TestConfigExplicitBoundedLimits(t *testing.T) {
	c, e := ParseConfig(func(string) string { return "" })
	if e != nil || c.Enabled || c.Limits != DefaultLimits() || c.QueryPerSecond != 2 || c.MaxPending != 32 {
		t.Fatalf("defaults %+v %v", c, e)
	}
	for _, pair := range [][2]string{{"DW_EXTERNAL_SEND_RECEIPT_V1_ENABLED", "yes"}, {"DW_EXTERNAL_SEND_MAX_RESULTS", "1000001"}, {"DW_EXTERNAL_SEND_MAX_PENDING", "0"}, {"DW_EXTERNAL_SEND_QUERY_PER_SECOND", "101"}, {"DW_EXTERNAL_SEND_MAX_WAITERS", "129"}, {"DW_EXTERNAL_SEND_MAX_PER_SENDER", "not-a-number-canary"}} {
		_, e = ParseConfig(func(k string) string {
			if k == pair[0] {
				return pair[1]
			}
			return ""
		})
		if e == nil || strings.Contains(e.Error(), pair[1]) {
			t.Fatalf("configuration reject without raw value: %v", e)
		}
	}
	values := map[string]string{"DW_EXTERNAL_SEND_RECEIPT_V1_ENABLED": "1", "DW_EXTERNAL_SEND_MAX_RESULTS": "10", "DW_EXTERNAL_SEND_MAX_PER_SENDER": "4", "DW_EXTERNAL_SEND_MAX_PENDING": "2"}
	c, e = ParseConfig(func(k string) string { return values[k] })
	if e != nil || !c.Enabled || c.Limits != (Limits{10, 4, 2}) {
		t.Fatalf("configured %+v %v", c, e)
	}
}
func TestServerSemanticBindingCannotTrustClientTag(t *testing.T) {
	base := model.Envelope{To: "ou_fixture#owner#bot", Body: "<>&\u2028📨", Meta: map[string]any{"ipc_body_amr_v1": true, "kind": "reply", "external_request_digest": strings.Repeat("a", 64), "external_send_nonce": strings.Repeat("b", 32)}}
	digest, e := SemanticDigest(base)
	if e != nil {
		t.Fatal(e)
	}
	changed := base
	changed.Body += "different"
	other, e := SemanticDigest(changed)
	if e != nil || digest == other {
		t.Fatal("same client tag hid changed body", e)
	}
	base.Meta["external_send_nonce"] = strings.Repeat("c", 32)
	same, e := SemanticDigest(base)
	if e != nil || same != digest {
		t.Fatal("transport nonce changed intent", e)
	}
	base.Meta["kind"] = json.Number("9007199254740993")
	a, e := SemanticDigest(base)
	if e != nil {
		t.Fatal(e)
	}
	base.Meta["kind"] = json.Number("9007199254740992")
	b, e := SemanticDigest(base)
	if e != nil || a == b {
		t.Fatal("large integer precision lost", e)
	}
	base.Meta["forged_scope"] = "other"
	if _, e = SemanticDigest(base); e == nil {
		t.Fatal("untrusted metadata silently accepted")
	}
}
func TestPayloadHMACBindsActorScopeCredentialAndRenderedText(t *testing.T) {
	key, e := DeriveKey(strings.Repeat("x", 32))
	if e != nil {
		t.Fatal(e)
	}
	r := Record{Key: Key{"stable", "owner", strings.Repeat("1", 32)}, JobID: "job", KeyVersion: KeyVersion, SemanticDigest: strings.Repeat("a", 64), CredentialHash: "credential", Bot: "bot", App: "app", Tenant: "tenant", Epoch: "epoch", Recipient: "ou_target", ChatType: "personal"}
	r.PayloadHMAC = PayloadSignature(key, r, "text")
	if !VerifyPayload(key, r, "text") {
		t.Fatal("valid signature rejected")
	}
	if VerifyPayload(key, r, "changed") {
		t.Fatal("rendered body not bound")
	}
	for _, mutate := range []func(*Record){func(r *Record) { r.Key.Sender = "other" }, func(r *Record) { r.Key.Owner = "other" }, func(r *Record) { r.Tenant = "other" }, func(r *Record) { r.Epoch = "other" }, func(r *Record) { r.App = "other" }, func(r *Record) { r.Recipient = "ou_other" }, func(r *Record) { r.CredentialHash = "new" }} {
		m := r
		mutate(&m)
		if VerifyPayload(key, m, "text") {
			t.Fatal("signature did not bind scope/actor")
		}
	}
	if VerifyPayload(nil, r, "text") {
		t.Fatal("missing key accepted")
	}
}
