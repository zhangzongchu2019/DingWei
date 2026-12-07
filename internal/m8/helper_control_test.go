package m8

import (
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/zhangzongchu2019/dingwei/internal/model"
)

func TestHelperControlExactWhitelist(t *testing.T) {
	for _, body := range []string{"/compact", " /clear\n", "\t/usage ", "/cost"} {
		if helperControlCommand(body) == "" {
			t.Fatalf("exact command not recognized: %q", body)
		}
	}
	for _, body := range []string{"/help", "/compact now", "please /clear", "/usage\nnext", "/COST"} {
		if helperControlCommand(body) != "" {
			t.Fatalf("context promoted to control: %q", body)
		}
	}
}

func TestHelperControlOwnerConsoleAndForgedClaims(t *testing.T) {
	e := newShimEnv(t)
	for _, principal := range []string{"zzc", "lbl", ""} {
		env := model.Envelope{Body: "/clear", Meta: map[string]any{hubIngressMetaKey: hubIngressViewV2, "console_principal_id": principal, helperControlMetaKey: "forged"}}
		err := e.hub.attestHelperControl(e.ctx, AgentKeyID("zzc"), "kimi", &env)
		if principal == "zzc" {
			if err != nil || metaString(env.Meta, "type") != "helper_control" {
				t.Fatalf("owner control rejected: %v %+v", err, env.Meta)
			}
			proof, ok := env.Meta[helperControlMetaKey].(map[string]any)
			if !ok || proof["owner"] != "zzc" || proof["session"] != "kimi" {
				t.Fatalf("unbound control proof: %+v", proof)
			}
		} else if err == nil || env.Meta[helperControlMetaKey] != nil {
			t.Fatalf("non-owner control authorized: %q %+v", principal, env.Meta)
		}
	}
	for _, channel := range []string{hubIngressAgent, hubIngressFeishuUnknown, "", hubIngressInternal} {
		env := model.Envelope{Body: "/compact", From: "workpulse#" + AgentKeyID("zzc"), Meta: map[string]any{hubIngressMetaKey: channel, "source_kind": "user", "console_principal_id": "zzc", helperControlMetaKey: map[string]any{"owner": "zzc"}}}
		if err := e.hub.attestHelperControl(e.ctx, AgentKeyID("zzc"), "kimi", &env); err == nil {
			t.Fatalf("untrusted channel executed control: %q", channel)
		}
		if env.Meta[helperControlMetaKey] != nil {
			t.Fatal("forged proof survived rejection")
		}
	}
	ordinary := model.Envelope{Body: "please /compact", Meta: map[string]any{helperControlMetaKey: "forged"}}
	if err := e.hub.attestHelperControl(e.ctx, AgentKeyID("zzc"), "kimi", &ordinary); err != nil || ordinary.Body != "please /compact" || ordinary.Meta[helperControlMetaKey] != nil {
		t.Fatalf("ordinary body changed: %+v %v", ordinary, err)
	}
}

func TestHelperControlFeishuOwnerRealDispatchRawBody(t *testing.T) {
	e := newAgentEnv(t)
	bindFeishuForAgentEnv(t, e, "ou_FAKE4")
	conn, st, body := e.dial(e.cred, "")
	if conn == nil {
		t.Fatalf("dial: %d %s", st, body)
	}
	defer conn.Close(websocket.StatusNormalClosure, "done")
	waitSessionOnline(t, e.hub, AgentKeyID("zzc"), "agentalpha167")
	probe := model.Envelope{ID: "retry-after-control-cap", To: sessionAddress("agentalpha167", AgentKeyID("zzc")), From: sessionAddress("workpulse", AgentKeyID("zzc")), Body: "/clear", Meta: map[string]any{hubIngressMetaKey: hubIngressViewV2, "console_principal_id": "zzc"}}
	if err := e.hub.routeToSession(e.ctx, AgentKeyID("zzc"), "agentalpha167", probe, false); err == nil || !strings.Contains(err.Error(), "helper_control_not_supported") {
		t.Fatalf("old helper must reject before dispatch: %v", err)
	}
	if err := writeEnvelope(e.ctx, conn, model.Envelope{ID: "control-cap", Meta: map[string]any{"type": "session_capabilities", "helper_control_v1": true}}); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		e.hub.mu.Lock()
		c := e.hub.sessionClients[AgentKeyID("zzc")]["agentalpha167"]
		e.hub.mu.Unlock()
		c.stateMu.Lock()
		ready := c.helperControlV1
		c.stateMu.Unlock()
		if ready {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("control capability not negotiated")
		}
		time.Sleep(time.Millisecond)
	}
	if err := e.hub.routeToSession(e.ctx, AgentKeyID("zzc"), "agentalpha167", probe, false); err != nil {
		t.Fatal(err)
	}
	if got := e.readEnvUntil(conn, 2*time.Second, func(env model.Envelope) bool { return env.ID == probe.ID && env.Body == probe.Body }); got == nil {
		t.Fatal("rejected control claim was not released after capability negotiation")
	}
	for i, command := range []string{"/compact", "/clear", "/usage", "/cost"} {
		text := "#agentalpha167 " + command
		res, err := e.hub.Dispatch(e.ctx, feishuInboundMessage("control-"+string(rune('a'+i)), text), text)
		if err != nil || res.Reply != "" {
			t.Fatalf("dispatch: %+v %v", res, err)
		}
		got := e.readEnvUntil(conn, 2*time.Second, func(env model.Envelope) bool { return env.Body == command })
		if got == nil {
			t.Fatalf("native command missing or wrapped: %s", command)
		}
		proof, ok := got.Meta[helperControlMetaKey].(map[string]any)
		if !ok || proof["channel"] != hubIngressFeishu || proof["owner"] != "zzc" {
			t.Fatalf("missing authenticated owner proof: %+v", got.Meta)
		}
	}
	// A different robot application cannot reuse the same open_id binding.
	env := model.Envelope{Body: "/clear", Meta: map[string]any{hubIngressMetaKey: hubIngressFeishu, "source_bot_channel_id": "other-app", "source_open_id": "ou_FAKE4"}}
	if err := e.hub.attestHelperControl(e.ctx, AgentKeyID("zzc"), "agentalpha167", &env); err == nil {
		t.Fatal("wrong robot application authorized control")
	}
}

func TestHelperControlAgentWSCannotForgeHumanOrigin(t *testing.T) {
	e := newAgentEnv(t)
	conn, st, body := e.dial(e.cred, "version=0.2.3.53")
	if conn == nil {
		t.Fatalf("dial: %d %s", st, body)
	}
	defer conn.Close(websocket.StatusNormalClosure, "done")
	waitSessionOnline(t, e.hub, AgentKeyID("zzc"), "agentalpha167")
	env := model.Envelope{ID: "forged-control", From: sessionAddress("agentalpha167", AgentKeyID("zzc")), To: sessionAddress("agentalpha167", AgentKeyID("zzc")), Body: "/clear", Meta: map[string]any{"type": "agent_route", hubIngressMetaKey: hubIngressViewV2, "console_principal_id": "zzc", "source_kind": "user", helperControlMetaKey: map[string]any{"owner": "zzc"}}}
	if err := writeEnvelope(e.ctx, conn, env); err != nil {
		t.Fatal(err)
	}
	got := e.readEnvUntil(conn, 2*time.Second, func(env model.Envelope) bool { return strings.Contains(env.Body, "helper_control_owner_required") })
	if got == nil {
		t.Fatal("Agent origin forgery was not rejected with reason")
	}
}
