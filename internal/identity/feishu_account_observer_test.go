package identity_test

import (
	"context"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"strings"
	"testing"
	"time"
)

func TestFBOnlySuccessfulFeishuAuthenticationObserved(t *testing.T) {
	e := newN3(t)
	sender := identity.Identity{Provider: "feishu", Issuer: "bot", Subject: "ou_FAKE000_000000001"}
	calls := 0
	e.ob.OnFeishuAuthenticated = func(_ context.Context, owner string, got identity.Identity) {
		calls++
		if owner != "alice" || got != sender {
			t.Fatal("FR1-009 observer did not receive authenticated owner")
		}
	}
	if err := e.store.CreateUser(bg, identity.User{UserID: "Alice", ShortName: "al", Type: identity.UserMember, State: identity.UserPendingBind}); err != nil {
		t.Fatal(err)
	}
	if err := e.store.CreateRegistrationCode(bg, "alice", identity.HashSecret("ABCDEFGH"), e.clk.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	_ = e.ob.HandleRegister(bg, sender, "BADCODE1")
	if calls != 0 {
		t.Fatal("FR1-009 failed registration observed")
	}
	if reply := e.ob.HandleRegister(bg, sender, "ABCDEFGH"); !strings.Contains(reply, "绑定成功") || calls != 1 {
		t.Fatal("FR1-009 successful registration not observed")
	}
	code, err := e.ob.IssueLoginCode("Alice")
	if err != nil {
		t.Fatal(err)
	}
	bad := sender
	bad.Subject = "ou_FAKE0000_000000000"
	_ = e.ob.HandleLogin(bg, bad, code)
	if calls != 1 {
		t.Fatal("FR1-009 failed login observed")
	}
	if reply := e.ob.HandleLogin(bg, sender, code); !strings.Contains(reply, "已确认以") || calls != 2 {
		t.Fatal("FR1-009 successful login not observed")
	}
	if token, ok := e.ob.ClaimLogin(code); !ok || token == "" {
		t.Fatal("FR1-009 observer changed successful login result")
	}
	_ = e.ob.HandleLogin(bg, sender, code)
	if calls != 2 {
		t.Fatal("FR1-009 replay observed as new login")
	}
}
