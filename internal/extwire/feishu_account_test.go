package extwire

import (
	"context"
	"errors"
	"github.com/zhangzongchu2019/dingwei/internal/extseat"
	"github.com/zhangzongchu2019/dingwei/internal/extshared"
	"github.com/zhangzongchu2019/dingwei/internal/feishulogin"
	"testing"
)

func TestFBObserveOnlyCompleteOAuthIssuance(t *testing.T) {
	p := extshared.Principal{Provider: "feishu", Issuer: "app", TenantKey: "tenant", Subject: "ou_FAKE00_000000000", UnionID: "on_FAKE00_000000000"}
	f := &fakeSeats{raw: "local-token-canary", seat: extseat.Seat{ID: "seat", AgentID: "agent", OwnerLC: "exowner"}, group: "AG1"}
	calls := 0
	a := Issuer{Seats: f, Resource: "resource", ObserveAccount: func(_ context.Context, owner, seat string, got extshared.Principal) {
		calls++
		if owner != "exowner" || seat != "agent" || got != p {
			t.Fatal("FR1-009 OAuth changed ex-owner or original issuer")
		}
	}}
	req := feishulogin.IssueRequest{Principal: p}
	f.err = errors.New("upstream-token-canary")
	_, _ = a.IssueToken(context.Background(), req)
	if calls != 0 {
		t.Fatal("FR1-009 failed OAuth observed")
	}
	f.err = nil
	f.raw = ""
	_, _ = a.IssueToken(context.Background(), req)
	if calls != 0 {
		t.Fatal("FR1-009 incomplete OAuth observed")
	}
	f.raw = "local-token-canary"
	r, e := a.IssueToken(context.Background(), req)
	if e != nil || r.Token != f.raw || calls != 1 {
		t.Fatal("FR1-009 complete issuance not observed or result changed")
	}
}
