package m8

import (
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"strings"
	"testing"
	"time"
)

func TestNegotiatedCrossOwnerShortSelectorRetainsAuthorization(t *testing.T) {
	e := newAgentEnv(t)
	codes, err := e.svc.Store.ListAgentGroups(e.ctx, e.agID)
	if err != nil || len(codes) == 0 {
		t.Fatal("fixture source group", codes, err)
	}
	if err = e.svc.Store.CreateUser(e.ctx, identity.User{UserID: "lbl", ShortName: "lb", State: identity.UserActive}); err != nil {
		t.Fatal(err)
	}
	cred := e.enrollForOwner("lbl", "optin-other-device", "Outsider")
	target, err := e.svc.Store.FindAgentByName(e.ctx, "lbl", "outsider")
	if err != nil {
		t.Fatal(err)
	}
	if err = e.svc.JoinGroup(e.ctx, "lbl", codes[0], target.ID); err != nil {
		t.Fatal(err)
	}
	a, _, _ := e.dial(e.cred, "")
	other, _, _ := e.dial(cred, "")
	if a == nil || other == nil {
		t.Fatal("fixture WS connect")
	}
	defer a.CloseNow()
	defer other.CloseNow()
	waitSessionOnline(t, e.hub, AgentKeyID("zzc"), "agentalpha167")
	waitSessionOnline(t, e.hub, AgentKeyID("lbl"), "outsider")
	e.sendEnv(a, model.Envelope{ID: "optin-internal-cap", Meta: map[string]any{"type": "session_capabilities", outboundReceiptRequestKey: true, "outbound_receipt_cap_nonce": strings.Repeat("b", 32), "target_resolve_v1": true}})
	reply := e.readEnvUntil(a, envelopeReadTimeout, func(env model.Envelope) bool { return metaString(env.Meta, "type") == "outbound_capabilities" })
	if reply == nil || reply.Meta["target_resolve_v1"] != true {
		t.Fatal("SAR_OPTIN_INTERNAL_CAP", reply)
	}
	for _, to := range []string{"#outsider", sessionAddress("outsider", AgentKeyID("zzc"))} {
		e.sendEnv(a, model.Envelope{ID: randomHex(16), From: "agentalpha167#" + placeholderFromKey, To: to, Body: "negotiated-authorized-short"})
		got := e.readEnvUntil(other, envelopeReadTimeout, func(env model.Envelope) bool { return env.Body == "negotiated-authorized-short" })
		if got == nil || got.To != sessionAddress("outsider", AgentKeyID("lbl")) || got.From != sessionAddress("agentalpha167", AgentKeyID("zzc")) {
			t.Fatalf("SAR_OPTIN_INTERNAL_ENABLED to=%s got=%+v", to, got)
		}
	}
	if err = e.svc.LeaveGroup(e.ctx, "lbl", codes[0], target.ID); err != nil {
		t.Fatal(err)
	}
	e.sendEnv(a, model.Envelope{ID: "optin-internal-revoked", From: "agentalpha167#" + placeholderFromKey, To: "#outsider", Body: "negotiated-revoked-short"})
	rejected := e.readEnvUntil(a, envelopeReadTimeout, func(env model.Envelope) bool {
		return strings.Contains(env.Body, "目标会话无法补全为在线 canonical 地址")
	})
	if rejected == nil {
		t.Fatal("SAR_OPTIN_INTERNAL_REVOKED: removed membership must reject")
	}
	if got := e.readEnvUntil(other, 250*time.Millisecond, func(env model.Envelope) bool { return env.Body == "negotiated-revoked-short" }); got != nil {
		t.Fatal("SAR_OPTIN_INTERNAL_REVOKED_DELIVERED", got)
	}
}
