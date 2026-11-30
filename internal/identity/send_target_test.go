package identity

import (
	"context"
	"errors"
	"fmt"
	"github.com/zhangzongchu2019/dingwei/internal/extshared"
	"testing"
	"time"
)

type sendAGFixture struct {
	*MemStore
	agCodes map[string][]string
}

func (s sendAGFixture) SendTargetAGCodes(_ context.Context, id string, _ time.Time) ([]string, error) {
	return s.agCodes[id], nil
}
func sendResolverFixture(t *testing.T) (*Service, *MemStore) {
	t.Helper()
	m := NewMemStore()
	ctx := context.Background()
	for _, id := range []string{"alice", "bob", "carol", "private"} {
		if e := m.CreateUser(ctx, User{UserID: id, ShortName: id, State: UserActive}); e != nil {
			t.Fatal(e)
		}
	}
	m.agents["source"] = &Agent{ID: "source", Name: "sender", OwnerLC: "alice", Origin: OriginSelfhost, State: AgentActive}
	m.agents["b"] = &Agent{ID: "b", Name: "receiver", DisplayName: "李炳隆", OwnerLC: "bob", Origin: OriginSelfhost, State: AgentActive}
	m.agents["c"] = &Agent{ID: "c", Name: "other", DisplayName: "other display", OwnerLC: "carol", Origin: OriginSelfhost, State: AgentActive}
	m.agents["hidden"] = &Agent{ID: "hidden", Name: "receiver", DisplayName: "李炳隆", OwnerLC: "private", Origin: OriginSelfhost, State: AgentActive}
	m.groups["open"] = &Group{Code: "open", LeaderAgentID: "source"}
	m.members["open"] = map[string]time.Time{"source": {}, "b": {}, "c": {}}
	return NewService(sendAGFixture{m, map[string][]string{"b": {"AG13"}}}, nil, nil), m
}
func TestSendTargetFourFormsAndUnauthorizedNames(t *testing.T) {
	s, _ := sendResolverFixture(t)
	ctx := context.Background()
	for _, input := range []string{"receiver.bob", "receiver", "AG13", "李炳隆"} {
		got, e := s.ResolveSendTarget(ctx, "source", input, extshared.Routing{})
		if e != nil || got.Status != "unique" || got.Target.AgentID != "b" {
			t.Fatalf("SAR_FOUR_FORMS input=%s got=%+v err=%v", input, got, e)
		}
	}
	got, e := s.ResolveSendTarget(ctx, "source", "receiver.private", extshared.Routing{})
	if e != nil || got.Status != "target_not_found" || got.Target != nil {
		t.Fatalf("SAR_AUTH_SCOPE hidden=%+v err=%v", got, e)
	}
}
func TestSendTargetAmbiguityDedupAndInvalidFull(t *testing.T) {
	s, m := sendResolverFixture(t)
	ctx := context.Background()
	m.agents["c"].DisplayName = "李炳隆"
	got, e := s.ResolveSendTarget(ctx, "source", "李炳隆", extshared.Routing{})
	if e != nil || got.Status != "target_ambiguous" || got.Total != 2 || len(got.Candidates) != 2 {
		t.Fatalf("SAR_UNIQUENESS got=%+v err=%v", got, e)
	}
	for _, c := range got.Candidates {
		if c.AgentID == "hidden" {
			t.Fatal("SAR_AUTH_SCOPE_HIDDEN_CANDIDATE")
		}
	}
	m.agents["b"].DisplayName = "receiver"
	got, e = s.ResolveSendTarget(ctx, "source", "receiver", extshared.Routing{})
	if e != nil || got.Status != "unique" || got.Target.AgentID != "b" {
		t.Fatalf("SAR_ID_DEDUP %+v %v", got, e)
	}
	m.agents["b"].DisplayName = "invalid.name.more"
	got, e = s.ResolveSendTarget(ctx, "source", "invalid.name.more", extshared.Routing{})
	if e != nil || got.Status != "target_not_found" {
		t.Fatalf("SAR_INVALID_FULL_NO_FALLBACK %+v %v", got, e)
	}
}
func TestSendTargetRevocationAndStoreFailure(t *testing.T) {
	s, m := sendResolverFixture(t)
	ctx := context.Background()
	delete(m.members["open"], "b")
	for _, input := range []string{"receiver.bob", "receiver", "AG13", "李炳隆"} {
		got, e := s.ResolveSendTarget(ctx, "source", input, extshared.Routing{})
		if e != nil || got.Status != "target_not_found" {
			t.Fatalf("SAR_REVOKE input=%s %+v %v", input, got, e)
		}
	}
	s.Store = sendFailStore{s.Store}
	_, e := s.ResolveSendTarget(ctx, "source", "receiver", extshared.Routing{})
	if !errors.Is(e, ErrSendTargetUnavailable) {
		t.Fatalf("SAR_UNAVAILABLE %v", e)
	}
}

type sendFailStore struct{ Store }

func (s sendFailStore) ListAgentGroups(context.Context, string) ([]string, error) {
	return nil, errors.New("synthetic unavailable")
}

func TestSendTargetAGCollisionStatesAndBounds(t *testing.T) {
	s, m := sendResolverFixture(t)
	ctx := context.Background()
	m.agents["c"].Name = "AG13"
	got, e := s.ResolveSendTarget(ctx, "source", "AG13", extshared.Routing{})
	if e != nil || got.Status != "target_ambiguous" || got.Total != 2 {
		t.Fatalf("SAR_AG_NO_PRIORITY %+v %v", got, e)
	}
	m.agents["c"].State = AgentSuspended
	got, e = s.ResolveSendTarget(ctx, "source", "AG13", extshared.Routing{})
	if e != nil || got.Status != "unique" || got.Target.AgentID != "b" {
		t.Fatalf("SAR_SUSPENDED_NOT_TARGET %+v %v", got, e)
	}
	for _, input := range []string{"@receiver", "#AG13", "bad\ninput", string([]byte{0xff})} {
		got, e = s.ResolveSendTarget(ctx, "source", input, extshared.Routing{})
		if e != nil || got.Status != "invalid_target" {
			t.Fatalf("SAR_BOUNDED_INPUT %+v %v", got, e)
		}
	}
	m.agents["source"].State = AgentSuspended
	if _, e = s.ResolveSendTarget(ctx, "source", "receiver.bob", extshared.Routing{}); !errors.Is(e, ErrSendTargetUnavailable) {
		t.Fatal("SAR_ACTIVE_SOURCE", e)
	}
	m.agents["source"].State = AgentActive
	for i := 0; i < SendTargetLimit; i++ {
		m.members["open"][fmt.Sprint("fake", i)] = time.Time{}
	}
	if _, e = s.ResolveSendTarget(ctx, "source", "receiver", extshared.Routing{}); !errors.Is(e, ErrSendTargetTooLarge) {
		t.Fatal("SAR_NO_TRUNCATED_UNIQUENESS", e)
	}
	got, e = s.ResolveSendTarget(ctx, "source", "receiver.bob", extshared.Routing{})
	if e != nil || got.Status != "unique" {
		t.Fatal("SAR_FULL_LARGE_DIRECTORY", got, e)
	}
}
