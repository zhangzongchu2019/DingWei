package httpapi_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/identity/httpapi"
)

// visibilityStore 包装 MemStore：ListAgents 返回合成列表（含外部 Agent），并实现可选的临时编组可见性能力。
type visibilityStore struct {
	identity.Store
	agents    []identity.Agent
	hidden    map[string]bool
	err       error
	ownerSeen string
	nowSeen   time.Time
	calls     int
}

func (v *visibilityStore) ListAgents(context.Context, string) ([]identity.Agent, error) {
	return v.agents, nil
}

func (v *visibilityStore) DissolvedTempGroupOnlyAgentIDs(_ context.Context, ownerLC string, now time.Time) (map[string]bool, error) {
	v.calls++
	v.ownerSeen, v.nowSeen = ownerLC, now
	return v.hidden, v.err
}

func visibilityEnv(t *testing.T, store identity.Store) *env {
	t.Helper()
	e := newEnv(t)
	e.svc = identity.NewService(store, e.clk.Now, nil)
	e.api = &httpapi.API{
		Svc:          e.svc,
		PublicOrigin: origin,
		Actor: func(r *http.Request) (string, error) {
			if a := r.Header.Get("X-Test-Actor"); a != "" {
				return a, nil
			}
			return "", identity.ErrNotFound
		},
	}
	mux := http.NewServeMux()
	e.api.Register(mux)
	e.srv = httptest.NewServer(mux)
	t.Cleanup(e.srv.Close)
	return e
}

func visibilityAgents() []identity.Agent {
	return []identity.Agent{
		{ID: "ag_internal", OwnerLC: "zzc", Name: "Helper", Origin: identity.OriginSelfhost, State: identity.AgentActive},
		{ID: "ag_dissolved", OwnerLC: "zzc", Name: "alice_AG7", Origin: identity.OriginExternal, State: identity.AgentActive},
		{ID: "ag_valid", OwnerLC: "zzc", Name: "bob_AG8", Origin: identity.OriginExternal, State: identity.AgentActive},
	}
}

// CV1 实现可选能力的存储：命中集合的外部 Agent 从左栏列表消失，其余项与字段原样保留。
func TestConsoleAgentsHideDissolvedTempGroupOnly(t *testing.T) {
	base := identity.NewMemStore()
	if err := base.CreateUser(context.Background(), identity.User{UserID: "zzc", ShortName: "zzc", State: identity.UserActive}); err != nil {
		t.Fatal(err)
	}
	store := &visibilityStore{Store: base, agents: visibilityAgents(), hidden: map[string]bool{"ag_dissolved": true}}
	e := visibilityEnv(t, store)
	r := e.do("GET", "/api/console/agents", nil, map[string]string{"X-Test-Actor": "zzc"})
	if r.status != 200 {
		t.Fatalf("status=%d body=%v", r.status, r.body)
	}
	list := r.body["agents"].([]any)
	if len(list) != 2 {
		t.Fatalf("expected 2 agents, got %v", list)
	}
	ids := []string{}
	for _, item := range list {
		row := item.(map[string]any)
		ids = append(ids, row["agent_id"].(string))
	}
	if ids[0] != "ag_internal" || ids[1] != "ag_valid" {
		t.Fatalf("kept agents wrong: %v", ids)
	}
	row := list[1].(map[string]any)
	if row["full_name"] != "bob_AG8.zzc" || row["origin"] != "external" || row["agent_type"] != "external" {
		t.Fatalf("kept agent fields changed: %v", row)
	}
	if store.calls != 1 || store.ownerSeen != "zzc" {
		t.Fatalf("visibility call: calls=%d owner=%q", store.calls, store.ownerSeen)
	}
	if !store.nowSeen.Equal(e.clk.Now()) {
		t.Fatalf("visibility now=%v want %v", store.nowSeen, e.clk.Now())
	}
}

// plainListStore 只覆盖 ListAgents，不实现可见性能力。
type plainListStore struct {
	identity.Store
	agents []identity.Agent
}

func (p *plainListStore) ListAgents(context.Context, string) ([]identity.Agent, error) {
	return p.agents, nil
}

// CV2 未实现可选能力的存储（如 MemStore）：行为与改前逐字一致，全量返回。
func TestConsoleAgentsWithoutVisibilityCapabilityUnchanged(t *testing.T) {
	base := identity.NewMemStore()
	if err := base.CreateUser(context.Background(), identity.User{UserID: "zzc", ShortName: "zzc", State: identity.UserActive}); err != nil {
		t.Fatal(err)
	}
	e := visibilityEnv(t, &plainListStore{Store: base, agents: visibilityAgents()})
	r := e.do("GET", "/api/console/agents", nil, map[string]string{"X-Test-Actor": "zzc"})
	if r.status != 200 {
		t.Fatalf("status=%d body=%v", r.status, r.body)
	}
	if list := r.body["agents"].([]any); len(list) != 3 {
		t.Fatalf("without capability must keep all 3 agents, got %v", list)
	}
}

// CV3 可见性查询失败：整列表按既有错误口径失败（500 internal），不出部分列表。
func TestConsoleAgentsVisibilityErrorFailsWholeList(t *testing.T) {
	base := identity.NewMemStore()
	if err := base.CreateUser(context.Background(), identity.User{UserID: "zzc", ShortName: "zzc", State: identity.UserActive}); err != nil {
		t.Fatal(err)
	}
	store := &visibilityStore{Store: base, agents: visibilityAgents(), err: errors.New("visibility down")}
	e := visibilityEnv(t, store)
	r := e.do("GET", "/api/console/agents", nil, map[string]string{"X-Test-Actor": "zzc"})
	if r.status != 500 || r.body["error"] != "internal" {
		t.Fatalf("visibility error must fail whole list: %d %v", r.status, r.body)
	}
}
