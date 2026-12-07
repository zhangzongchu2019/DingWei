package m8

import (
	"context"
	"encoding/json"
	"github.com/coder/websocket"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"strings"
	"testing"
	"time"
)

func TestNewPlatformDirectoryLeaderOnlyAndReplacement(t *testing.T) {
	v := newViewEnv(t)
	v.hub.onlineDebounce = time.Hour
	g, err := v.svc.CreateGroup(v.ctx, "zzc", v.agID, tg())
	if err != nil {
		t.Fatal(err)
	}
	a, _ := v.svc.Store.FindAgentByName(v.ctx, "zzc", "kimi")
	b, _ := v.svc.Store.FindAgentByName(v.ctx, "lbl", "kimi")
	for _, ag := range []struct{ owner, id string }{{"zzc", a.ID}, {"lbl", b.ID}} {
		if err := v.svc.JoinGroup(v.ctx, ag.owner, g.Code, ag.id); err != nil {
			t.Fatal(err)
		}
	}
	if err := v.svc.SetGroupLeaderOnly(v.ctx, "zzc", g.Code, true); err != nil {
		t.Fatal(err)
	}
	blocked := v.hub.enforceNewPlatformGrouping(v.ctx, address{Kind: addressSession, KeyID: "u_zzc", SessionName: "kimi"}, model.Envelope{}, "u_lbl", "kimi")
	if blocked == nil {
		t.Fatal("member-to-member route bypassed special group")
	}
	if err := v.hub.enforceNewPlatformGrouping(v.ctx, address{Kind: addressSession, KeyID: "u_zzc", SessionName: "agentalpha167"}, model.Envelope{}, "u_lbl", "kimi"); err != nil {
		t.Fatalf("leader route blocked: %v", err)
	}
	conns := map[string]*websocket.Conn{}
	for _, peer := range []struct{ name, cred, key, session string }{{"leader", v.cred, "u_zzc", "agentalpha167"}, {"a", v.zKimiCred, "u_zzc", "kimi"}, {"b", v.lKimiCr, "u_lbl", "kimi"}} {
		c, status, body := v.dial(peer.cred, "")
		if status != 101 {
			t.Fatalf("dial %s %d %s", peer.name, status, body)
		}
		defer c.Close(websocket.StatusNormalClosure, "done")
		conns[peer.name] = c
		waitSessionOnline(t, v.hub, peer.key, peer.session)
	}
	read := func(c *websocket.Conn) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(v.ctx, 5*time.Second)
		defer cancel()
		for {
			_, raw, err := c.Read(ctx)
			if err != nil {
				t.Fatal(err)
			}
			var env model.Envelope
			if err = json.Unmarshal(raw, &env); err != nil {
				t.Fatal(err)
			}
			if env.Meta["type"] == "online_directory" {
				if env.Meta["snapshot"] != true {
					t.Fatal("not replacement snapshot")
				}
				return env.Body
			}
		}
	}
	if err := v.hub.BroadcastOnlineDirectories(v.ctx); err != nil {
		t.Fatal(err)
	}
	leader := read(conns["leader"])
	if !strings.Contains(leader, "Kimi.zzc") || !strings.Contains(leader, "kimi.lb") {
		t.Fatalf("leader omitted cross-owner peers: %s", leader)
	}
	for _, n := range []string{"a", "b"} {
		body := read(conns[n])
		if !strings.Contains(body, "agentalpha167.zzc") || strings.Contains(body, "Kimi.zzc") || strings.Contains(body, "kimi.lb") {
			t.Fatalf("member peer leaked: %s", body)
		}
	}
	if err := v.svc.LeaveGroup(v.ctx, "lbl", g.Code, b.ID); err != nil {
		t.Fatal(err)
	}
	if err := v.hub.BroadcastOnlineDirectories(v.ctx); err != nil {
		t.Fatal(err)
	}
	if body := read(conns["b"]); strings.Contains(body, "agentalpha167.zzc") {
		t.Fatalf("removed member retained leader: %s", body)
	}
}

// S-GROUP-COMM-ANY-ALLOW：在线清单与授权同口径——任一共同组允许直连，
// 成员彼此重新可见；两个共同组都 leader_only 且双方均非组长时同步隐藏。
func TestNewPlatformDirectoryAnyAllowVisibilitySync(t *testing.T) {
	v := newViewEnv(t)
	v.hub.onlineDebounce = time.Hour
	restricted, err := v.svc.CreateGroup(v.ctx, "zzc", v.agID, tg())
	if err != nil {
		t.Fatal(err)
	}
	a, _ := v.svc.Store.FindAgentByName(v.ctx, "zzc", "kimi")
	b, _ := v.svc.Store.FindAgentByName(v.ctx, "lbl", "kimi")
	for _, ag := range []struct{ owner, id string }{{"zzc", a.ID}, {"lbl", b.ID}} {
		if err := v.svc.JoinGroup(v.ctx, ag.owner, restricted.Code, ag.id); err != nil {
			t.Fatal(err)
		}
	}
	if err := v.svc.SetGroupLeaderOnly(v.ctx, "zzc", restricted.Code, true); err != nil {
		t.Fatal(err)
	}
	open, err := v.svc.CreateGroup(v.ctx, "zzc", v.agID, tg())
	if err != nil {
		t.Fatal(err)
	}
	for _, ag := range []struct{ owner, id string }{{"zzc", a.ID}, {"lbl", b.ID}} {
		if err := v.svc.JoinGroup(v.ctx, ag.owner, open.Code, ag.id); err != nil {
			t.Fatal(err)
		}
	}
	if ok, err := v.svc.AgentsCanCommunicate(v.ctx, a, b); err != nil || !ok {
		t.Fatalf("any-allow authorization: %v %v", ok, err)
	}
	if err := v.hub.enforceNewPlatformGrouping(v.ctx, address{Kind: addressSession, KeyID: "u_zzc", SessionName: "kimi"}, model.Envelope{}, "u_lbl", "kimi"); err != nil {
		t.Fatalf("any-allow route blocked: %v", err)
	}
	conns := map[string]*websocket.Conn{}
	for _, peer := range []struct{ name, cred, key, session string }{{"a", v.zKimiCred, "u_zzc", "kimi"}, {"b", v.lKimiCr, "u_lbl", "kimi"}} {
		c, status, body := v.dial(peer.cred, "")
		if status != 101 {
			t.Fatalf("dial %s %d %s", peer.name, status, body)
		}
		defer c.Close(websocket.StatusNormalClosure, "done")
		conns[peer.name] = c
		waitSessionOnline(t, v.hub, peer.key, peer.session)
	}
	readUntil := func(c *websocket.Conn, substr string, want bool) {
		t.Helper()
		ctx, cancel := context.WithTimeout(v.ctx, 5*time.Second)
		defer cancel()
		for {
			_, raw, err := c.Read(ctx)
			if err != nil {
				t.Fatal(err)
			}
			var env model.Envelope
			if err = json.Unmarshal(raw, &env); err != nil {
				t.Fatal(err)
			}
			if env.Meta["type"] != "online_directory" {
				continue
			}
			if strings.Contains(env.Body, substr) == want {
				return
			}
		}
	}
	if err := v.hub.BroadcastOnlineDirectories(v.ctx); err != nil {
		t.Fatal(err)
	}
	readUntil(conns["a"], "kimi.lb", true)
	readUntil(conns["b"], "Kimi.zzc", true)
	if err := v.svc.SetGroupLeaderOnly(v.ctx, "zzc", open.Code, true); err != nil {
		t.Fatal(err)
	}
	if ok, err := v.svc.AgentsCanCommunicate(v.ctx, a, b); err != nil || ok {
		t.Fatalf("no allowing group still authorized: %v %v", ok, err)
	}
	if blocked := v.hub.enforceNewPlatformGrouping(v.ctx, address{Kind: addressSession, KeyID: "u_zzc", SessionName: "kimi"}, model.Envelope{}, "u_lbl", "kimi"); blocked == nil {
		t.Fatal("no-allowing-group route passed")
	}
	if err := v.hub.BroadcastOnlineDirectories(v.ctx); err != nil {
		t.Fatal(err)
	}
	readUntil(conns["a"], "kimi.lb", false)
	readUntil(conns["b"], "Kimi.zzc", false)
}
