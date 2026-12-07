package mcpgw

import (
	"context"
	"github.com/zhangzongchu2019/dingwei/internal/extseat"
	"github.com/zhangzongchu2019/dingwei/internal/extshared"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/tempgroup"
	"net/http"
	"testing"
	"time"
)

// Real gateway handlers, extseat/tempgroup services and PostgreSQL; only OAuth login/client discovery are unused fixtures.
func TestRenew15ActualMCPAndRESTPollingPG(t *testing.T) {
	_, pool, _ := dcrPG(t, true)
	ctx := context.Background()
	access := testAccess(t)
	dcrExec(t, pool, `INSERT INTO np_user(user_id,user_id_lc,short_name,short_name_lc,type,state,created_at) VALUES('owner','owner','zzc','zzc','member','active',now()); INSERT INTO np_agent(id,owner_lc,name,name_lc,origin,state,created_at) VALUES('target-id','owner','target','target','selfhost','active',now())`)
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	now := start
	groups := &tempgroup.Service{Pool: pool, Access: access, Now: func() time.Time { return now }}
	ids := identity.NewService(identity.NewPGStore(pool), func() time.Time { return now }, nil)
	ids.CommunicationTenantKey = "team"
	seats := &extseat.Service{Pool: pool, Access: access, Identity: ids, Groups: groups, TenantKey: "team", ExternalGroups: true, Resource: testOrigin + "/mcp", Now: func() time.Time { return now }}
	raw, a, _, err := seats.IssueToken(ctx, extshared.Principal{Provider: "feishu", TenantKey: "team", Issuer: "app", Subject: "renew-person", DisplayName: "renew-person"}, "renewbot", "target.zzc")
	if err != nil {
		t.Fatal(err)
	}
	gateway, _, mux := fixture(t)
	gateway.cfg.Seats = seats
	for i, c := range []struct{ protocol, name string }{{"rest", "check"}, {"rest", "wait_for_messages"}, {"mcp", "check"}, {"mcp", "wait_for_messages"}} {
		now = start.Add(time.Duration(i+1) * 2 * time.Hour)
		var request *http.Request
		if c.protocol == "mcp" {
			request = rpcRequestFor("tools/call", c.name, `{"wait_seconds":0}`)
		} else {
			request = restRequest(c.name, `{"wait_seconds":0}`)
		}
		// check accepts no wait_seconds; it is still a successful authenticated polling interaction.
		if c.name == "check" {
			if c.protocol == "mcp" {
				request = rpcRequestFor("tools/call", c.name, `{}`)
			} else {
				request = restRequest(c.name, `{}`)
			}
		}
		request.Header.Set("Authorization", "Bearer "+raw)
		response := serve(mux, request)
		if response.Code != 200 {
			t.Fatalf("RENEW15_HTTP %s/%s status=%d body=%s", c.protocol, c.name, response.Code, response.Body.String())
		}
		var tokenExpiry, groupExpiry time.Time
		row, err := pool.QueryRow(ctx, access, `SELECT t.expires_at,g.expires_at FROM np_extseat_token t CROSS JOIN np_temp_group g WHERE t.id=$1 AND g.code=$2`, a.TokenID, string(a.Group))
		if err != nil {
			t.Fatal(err)
		}
		if err = row.Scan(&tokenExpiry, &groupExpiry); err != nil {
			t.Fatal(err)
		}
		if !tokenExpiry.Equal(now.Add(360*time.Hour)) || !groupExpiry.Equal(now.Add(360*time.Hour)) {
			t.Fatalf("RENEW15_HTTP %s/%s did not renew both token=%s group=%s", c.protocol, c.name, tokenExpiry, groupExpiry)
		}
		t.Logf("RENEW15_HTTP %s/%s status200 token/group=now+360h", c.protocol, c.name)
	}
}
