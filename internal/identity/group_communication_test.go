package identity_test

import (
	"errors"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"testing"
)

func TestGroupLeaderOnlyCommunicationAndBypass(t *testing.T) {
	f := newFixture(t)
	leader, a, b := f.hosted(t, "zzc", "Lead"), f.hosted(t, "zzc", "Alpha"), f.hosted(t, "lbl", "Beta")
	g, err := f.svc.CreateGroup(bg, "zzc", leader.ID, tg())
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []*identity.Agent{a, b} {
		if err := f.svc.JoinGroup(bg, x.OwnerLC, g.Code, x.ID); err != nil {
			t.Fatal(err)
		}
	}
	check := func(x, y *identity.Agent, want bool) {
		t.Helper()
		got, err := f.svc.AgentsCanCommunicate(bg, x, y)
		if err != nil || got != want {
			t.Fatalf("%s -> %s: %v %v want %v", x.Name, y.Name, got, err, want)
		}
	}
	check(a, b, true)
	if err := f.svc.SetGroupLeaderOnly(bg, "lbl", g.Code, true); !errors.Is(err, identity.ErrForbidden) {
		t.Fatalf("noncreator mode change: %v", err)
	}
	if err := f.svc.SetGroupLeaderOnly(bg, "zzc", g.Code, true); err != nil {
		t.Fatal(err)
	}
	check(leader, a, true)
	check(a, leader, true)
	check(a, b, false)
	check(b, a, false)
	bypass, err := f.svc.CreateGroup(bg, "zzc", a.ID, tg())
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.JoinGroup(bg, "lbl", bypass.Code, b.ID); err != nil {
		t.Fatal(err)
	}
	// S-GROUP-COMM-ANY-ALLOW：bypass 是开放组，任一共同组允许直连即放行；
	// leader_only 的 g 只约束经由 g 的通信，可见性（mention 目录）与授权同步放宽。
	check(a, b, true)
	check(b, a, true)
	cs, err := f.svc.MentionCandidates(bg, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, c := range cs {
		if c.Agent.ID == b.ID {
			found = true
		}
	}
	if !found {
		t.Fatal("allowing-group peer missing from mentions")
	}
	if err := f.svc.SetGroupLeaderOnly(bg, "zzc", g.Code, false); err != nil {
		t.Fatal(err)
	}
	check(a, b, true)
	outsider := f.hosted(t, "zzc", "Outside")
	check(a, outsider, false)
	outsider.State = identity.AgentSuspended
	check(leader, outsider, false)
}

func TestMentionCandidateOtherOwnerAlwaysFullName(t *testing.T) {
	f := newFixture(t)
	self, same, other := f.hosted(t, "zzc", "Lead"), f.hosted(t, "zzc", "Local"), f.hosted(t, "lbl", "Foreign")
	g, err := f.svc.CreateGroup(bg, "zzc", self.ID, tg())
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range []*identity.Agent{same, other} {
		if err := f.svc.JoinGroup(bg, a.OwnerLC, g.Code, a.ID); err != nil {
			t.Fatal(err)
		}
	}
	cs, err := f.svc.MentionCandidates(bg, self.ID)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, c := range cs {
		got[c.Agent.ID] = c.Insert
	}
	if got[same.ID] != "Local" || got[other.ID] != "Foreign.lb" {
		t.Fatalf("same-owner insert=%q; cross-owner insert=%q", got[same.ID], got[other.ID])
	}
}
