package identity_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/identity/httpapi"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
	"github.com/zhangzongchu2019/dingwei/internal/store/pgtest"
)

// visibilityFixture 真 PG（pgtest）：identity 基线 schema ＋ 0106 临时编组 DDL。
// 场景（属主 alice；now=2026-11-27T04:00Z）：
//   AG1 已解散（镜像 np_group 已删、np_temp_group_member 保留）⇒ ex_dissolved 隐藏
//   AG2 已到期但 worker 未落 dissolved_at（镜像 np_group／成员行仍在）⇒ ex_expired 仍隐藏
//   AG3 有效 ⇒ ex_valid 保留
//   AG4 已解散，但 ex_regular 同时在常规编组 G1 ⇒ 保留
//   ex_plain 无临时编组关系 ⇒ 保留；bob 的 AG5 已解散 ⇒ 不进 alice 的集合
//   ha 是各 AG 的 internal 成员 ⇒ 永不隐藏
func visibilityFixture(t *testing.T) (*identity.PGStore, *repo.Pool, repo.AccessCtx, time.Time) {
	t.Helper()
	pool := pgtest.Pool(t)
	ctx := context.Background()
	access, err := repo.NewAccessCtx("identity-visibility-test", "isolated PG fixture")
	if err != nil {
		t.Fatal(err)
	}
	extDDL, err := os.ReadFile("../store/migrate/migrations/0105_extseat.sql")
	if err != nil {
		t.Fatal(err)
	}
	tempDDL, err := os.ReadFile("../store/migrate/migrations/0106_tempgroup.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, access, identity.PGSchemaSQL+string(extDDL)+string(tempDDL)); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 27, 4, 0, 0, 0, time.UTC)
	seed := []string{
		`INSERT INTO np_user(user_id_lc,user_id,short_name,short_name_lc,type,state,created_at) VALUES
		 ('alice','alice','alice','alice','member','active',$1),('bob','bob','bob','bob','member','active',$1)`,
		`INSERT INTO np_agent(id,owner_lc,name,name_lc,origin,state,created_at) VALUES
		 ('ha','alice','ha','ha','selfhost','active',$1),
		 ('ex_dissolved','alice','alice_ag1','alice_ag1','external','active',$1),
		 ('ex_expired','alice','alice_ag2','alice_ag2','external','active',$1),
		 ('ex_valid','alice','alice_ag3','alice_ag3','external','active',$1),
		 ('ex_regular','alice','alice_ag4','alice_ag4','external','active',$1),
		 ('ex_plain','alice','alice_ex','alice_ex','external','active',$1),
		 ('ex_other','bob','bob_ag5','bob_ag5','external','active',$1)`,
		`INSERT INTO np_temp_group(code,seq,created_by,created_by_display,owner_lc,external_agent_id,target_agent_id,created_at,expires_at,dissolved_at,dissolve_reason) VALUES
		 ('AG1',1,'feishu:u1','Owner','alice','ex_dissolved','ha',$1,$1,$1,'owner'),
		 ('AG2',2,'feishu:u1','Owner','alice','ex_expired','ha',$1,$1,NULL,''),
		 ('AG3',3,'feishu:u1','Owner','alice','ex_valid','ha',$1,'2099-01-01T00:00:00Z',NULL,''),
		 ('AG4',4,'feishu:u1','Owner','alice','ex_regular','ha',$1,$1,$1,'expired'),
		 ('AG5',5,'feishu:u2','Owner','bob','ex_other','ha',$1,$1,$1,'owner')`,
		`INSERT INTO np_temp_group_member(code,agent_id,role,created_at) VALUES
		 ('AG1','ex_dissolved','external',$1),('AG1','ha','internal',$1),
		 ('AG2','ex_expired','external',$1),('AG2','ha','internal',$1),
		 ('AG3','ex_valid','external',$1),('AG3','ha','internal',$1),
		 ('AG4','ex_regular','external',$1),('AG4','ha','internal',$1),
		 ('AG5','ex_other','external',$1),('AG5','ha','internal',$1)`,
		// 镜像：AG2（到期未解散）与 AG3（有效）仍在；AG1／AG4／AG5 解散时已删。
		`INSERT INTO np_group(code,short_name,creator_lc,leader_agent_id,additions_closed,leader_only,created_at,updated_at) VALUES
		 ('AG2','AG2-temp','alice','ha',true,true,$1,$1),
		 ('AG3','AG3-temp','alice','ha',true,true,$1,$1),
		 ('G1','regular','alice','ha',false,false,$1,$1)`,
		`INSERT INTO np_group_member(code,agent_id,created_at) VALUES
		 ('AG2','ex_expired',$1),('AG2','ha',$1),
		 ('AG3','ex_valid',$1),('AG3','ha',$1),
		 ('G1','ex_regular',$1),('G1','ha',$1)`,
	}
	for _, stmt := range seed {
		if _, err := pool.Exec(ctx, access, stmt, now); err != nil {
			t.Fatalf("seed: %v\n%s", err, stmt)
		}
	}
	return identity.NewPGStore(pool), pool, access, now
}

// CV-PG1 判据集合：只含「仅属已解散／已到期临时编组」的属主外部 Agent。
func TestDissolvedTempGroupOnlyAgentIDsPG(t *testing.T) {
	store, _, _, now := visibilityFixture(t)
	hidden, err := store.DissolvedTempGroupOnlyAgentIDs(context.Background(), "alice", now)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"ex_dissolved": true, "ex_expired": true}
	if len(hidden) != len(want) {
		t.Fatalf("hidden set = %v, want %v", hidden, want)
	}
	for id := range want {
		if !hidden[id] {
			t.Fatalf("missing %s in %v", id, hidden)
		}
	}
	// 到期边界：now 前一秒 AG2 尚未到期 ⇒ 只剩 AG1。
	before, err := store.DissolvedTempGroupOnlyAgentIDs(context.Background(), "alice", now.Add(-time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if len(before) != 1 || !before["ex_dissolved"] {
		t.Fatalf("before expiry hidden = %v, want only ex_dissolved", before)
	}
	// 属主隔离：bob 只看到自己的 ex_other。
	bob, err := store.DissolvedTempGroupOnlyAgentIDs(context.Background(), "bob", now)
	if err != nil {
		t.Fatal(err)
	}
	if len(bob) != 1 || !bob["ex_other"] {
		t.Fatalf("bob hidden = %v, want only ex_other", bob)
	}
}

// CV-PG2 真实 handler 端到端：GET /api/console/agents 隐藏 ex_dissolved／ex_expired，其余全保留。
func TestConsoleAgentsEndpointHidesDissolvedPG(t *testing.T) {
	store, _, _, now := visibilityFixture(t)
	svc := identity.NewService(store, func() time.Time { return now }, nil)
	api := &httpapi.API{Svc: svc, Actor: func(r *http.Request) (string, error) {
		if a := r.Header.Get("X-Test-Actor"); a != "" {
			return a, nil
		}
		return "", identity.ErrNotFound
	}}
	mux := http.NewServeMux()
	api.Register(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	req, err := http.NewRequest(http.MethodGet, srv.URL+"/api/console/agents", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Test-Actor", "alice")
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("status=%d", resp.StatusCode)
	}
	var body struct {
		Agents []struct {
			AgentID string `json:"agent_id"`
			Name    string `json:"name"`
		} `json:"agents"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, ag := range body.Agents {
		got[ag.AgentID] = true
	}
	for _, id := range []string{"ex_dissolved", "ex_expired"} {
		if got[id] {
			t.Fatalf("%s must be hidden from console agents: %v", id, got)
		}
	}
	for _, id := range []string{"ha", "ex_valid", "ex_regular", "ex_plain"} {
		if !got[id] {
			t.Fatalf("%s must stay visible: %v", id, got)
		}
	}
	if len(got) != 4 {
		t.Fatalf("unexpected agent set: %v", got)
	}
}
