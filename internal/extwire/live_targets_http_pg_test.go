package extwire_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/consenttargets"
	"github.com/zhangzongchu2019/dingwei/internal/extseat"
	"github.com/zhangzongchu2019/dingwei/internal/extshared"
	"github.com/zhangzongchu2019/dingwei/internal/extwire"
	"github.com/zhangzongchu2019/dingwei/internal/feishulogin"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/identity/httpapi"
	"github.com/zhangzongchu2019/dingwei/internal/mcpgw"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
	"github.com/zhangzongchu2019/dingwei/internal/store/migrate"
	"github.com/zhangzongchu2019/dingwei/internal/store/pgtest"
	"github.com/zhangzongchu2019/dingwei/internal/tempgroup"
)

// Two independent HTTP handlers, SQL connections and encrypted state stores
// share only the isolated PG database. Feishu alone is a synthetic upstream;
// no real Feishu, MCP client application or deployed Hub is contacted.
type liveHTTPFixture struct {
	t        *testing.T
	ctx      context.Context
	access   repo.AccessCtx
	pools    [2]*repo.Pool
	policies [2]*consenttargets.Store
	seats    [2]*extseat.Service
	servers  [2]*httptest.Server
	client   *http.Client
}
type liveHTTPFeishu struct{}

func (liveHTTPFeishu) AuthorizationURL(state, redirect string) (string, error) {
	return "https://dw123.ai/authorize?" + url.Values{"state": {state}, "redirect_uri": {redirect}}.Encode(), nil
}
func (liveHTTPFeishu) ExchangeCode(context.Context, string, string) (feishulogin.UserAccessToken, error) {
	return feishulogin.UserAccessToken("fixture-upstream"), nil
}
func (liveHTTPFeishu) UserInfo(context.Context, feishulogin.UserAccessToken) (feishulogin.UserInfo, error) {
	return feishulogin.UserInfo{Name: "测试用户", EnName: "Client", OpenID: "ou_FAKE_TEST_799d75ae5c", TenantKey: "FEISHU_ID_FAKE_TEST_ca9b066a04"}, nil
}

func newLiveHTTPFixture(t *testing.T) *liveHTTPFixture {
	t.Helper()
	f := &liveHTTPFixture{t: t, ctx: context.Background(), client: &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	var err error
	f.access, err = repo.NewAccessCtx("test", "live-consent-http")
	if err != nil {
		t.Fatal(err)
	}
	dsn := pgtest.DSN(t)
	for i := range f.pools {
		f.pools[i], err = repo.OpenPG(f.ctx, dsn)
		if err != nil {
			t.Fatal(err)
		}
		pool := f.pools[i]
		t.Cleanup(func() { _ = pool.Close() })
	}
	if _, err = migrate.Migrate(f.ctx, f.pools[0], migrate.HubDomains()); err != nil {
		t.Fatal(err)
	}
	at := time.Now().UTC()
	_, err = f.pools[0].Exec(f.ctx, f.access, `INSERT INTO np_user(user_id_lc,user_id,short_name,short_name_lc,type,state,created_at) VALUES('admin','admin','ad','ad','platform_admin','active',$1)`, at)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.pools[0].Exec(f.ctx, f.access, `INSERT INTO np_agent(id,owner_lc,name,name_lc,origin,state,created_at) VALUES('helper-a','admin','HelperA','helpera','selfhost','active',$1),('helper-b','admin','HelperB','helperb','selfhost','active',$1)`, at)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.pools[0].Exec(f.ctx, f.access, `INSERT INTO np_session(token_hash,user_id_lc,created_at,expires_at) VALUES($1,'admin',$2,$3)`, identity.HashSecret("fixture-admin-session"), at, at.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	for i, pool := range f.pools {
		policies := &consenttargets.Store{Pool: pool, Access: f.access}
		f.policies[i] = policies
		id := identity.NewService(identity.NewPGStore(pool), nil, nil)
		seats := &extseat.Service{Pool: pool, Access: f.access, Identity: id, Groups: &tempgroup.Service{Pool: pool, Access: f.access}, TenantKey: "FEISHU_ID_FAKE_TEST_ca9b066a04", Resource: "https://dw123.ai/mcp", ExternalGroups: true}
		seats.ConsentGuard = func(ctx context.Context, tx repo.Tx, p extshared.Principal, target string) error {
			return policies.GuardTx(ctx, tx, p.TenantKey, target)
		}
		f.seats[i] = seats
		states, err := mcpgw.NewSQLStore(f.ctx, pool, f.access, seats.Resource, bytes.Repeat([]byte{0x3a}, 32))
		if err != nil {
			t.Fatal(err)
		}
		defaults, _ := extwire.ParseConsentTargets(`{"live-tenant":["Stale.ad"]}`)
		defaults.Identity, defaults.Pool, defaults.Access = id, pool, f.access
		login, err := feishulogin.NewHandler(feishulogin.Config{AppID: "cli_FAKE_TEST_ce598a47ab", TeamTenantKey: "live-tenant", RedirectURI: "https://dw123.ai/mcp/oauth/feishu/callback", OAuth: liveHTTPFeishu{}, States: mcpgw.LoginStates{Store: states}, Tokens: extwire.Issuer{Seats: seats, Resource: seats.Resource}, Defaults: defaults, LiveTargets: policies, AllowUnpaired: true, AllowReauthentication: true})
		if err != nil {
			t.Fatal(err)
		}
		mux := http.NewServeMux()
		n3 := &httpapi.N3{OB: identity.NewOnboarding(id)}
		api := &httpapi.API{Svc: id, Actor: n3.Actor, PublicOrigin: "https://dw123.ai", ConsentTenant: "live-tenant", ConsentPolicies: policies}
		api.Register(mux)
		mux.HandleFunc("GET /connect", login.ServeConnectPage)
		mux.HandleFunc("POST /connect", login.ServeConnectPage)
		mux.HandleFunc("POST /callback", func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				http.Error(w, "bad form", 400)
				return
			}
			result, err := login.Callback(r.Context(), feishulogin.CallbackRequest{State: r.PostForm.Get("state"), Code: r.PostForm.Get("code"), Selection: r.PostForm.Get("selection"), Target: r.PostForm.Get("target"), AttemptID: "live-attempt"})
			if err != nil {
				http.Error(w, "callback rejected", 400)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(result)
		})
		server := httptest.NewServer(mux)
		f.servers[i] = server
		t.Cleanup(server.Close)
	}
	return f
}
func (f *liveHTTPFixture) request(hub int, method, path, body string, admin bool) (int, []byte, http.Header) {
	f.t.Helper()
	r, err := http.NewRequest(method, f.servers[hub].URL+path, strings.NewReader(body))
	if err != nil {
		f.t.Fatal(err)
	}
	if admin {
		r.AddCookie(&http.Cookie{Name: httpapi.SessionCookie, Value: "fixture-admin-session"})
		r.Header.Set("Origin", "https://dw123.ai")
		r.Header.Set("Content-Type", "application/json")
	} else if method == "POST" {
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	resp, err := f.client.Do(r)
	if err != nil {
		f.t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		f.t.Fatal(err)
	}
	return resp.StatusCode, data, resp.Header
}
func (f *liveHTTPFixture) replace(hub int, revision int, ids ...string) {
	f.t.Helper()
	body, _ := json.Marshal(map[string]any{"expected_revision": revision, "agent_ids": append([]string{}, ids...), "reason": "HTTP fixture update"})
	status, _, _ := f.request(hub, "PUT", "/api/console/platform/consent-targets/live-tenant", string(body), true)
	if status != 200 {
		f.t.Fatalf("real human-admin policy update status=%d", status)
	}
}
func (f *liveHTTPFixture) selection(startHub, callbackHub int) feishulogin.CallbackResult {
	f.t.Helper()
	status, html, _ := f.request(startHub, "GET", "/connect?attempt_id=live-attempt", "", false)
	csrf := regexp.MustCompile(`name="csrf_token" value="([^"]+)"`).FindSubmatch(html)
	if status != 200 || len(csrf) != 2 {
		f.t.Fatalf("connect did not render protected form: status=%d", status)
	}
	status, _, header := f.request(startHub, "POST", "/connect", url.Values{"csrf_token": {string(csrf[1])}, "attempt_id": {"live-attempt"}}.Encode(), false)
	if status != 303 {
		f.t.Fatalf("connect did not enter upstream OAuth: %d", status)
	}
	u, err := url.Parse(header.Get("Location"))
	if err != nil {
		f.t.Fatal(err)
	}
	return f.callback(callbackHub, url.Values{"state": {u.Query().Get("state")}, "code": {"fixture-code"}})
}
func (f *liveHTTPFixture) callback(hub int, form url.Values) feishulogin.CallbackResult {
	f.t.Helper()
	status, data, _ := f.request(hub, "POST", "/callback", form.Encode(), false)
	var result feishulogin.CallbackResult
	if status != 200 || json.Unmarshal(data, &result) != nil {
		f.t.Fatalf("cross-Hub callback failed: status=%d", status)
	}
	return result
}

func TestLiveTargetsTwoHTTPHubsFreshnessStaleConsentAndOutagePG(t *testing.T) {
	f := newLiveHTTPFixture(t)
	if err := f.policies[0].Seed(f.ctx, map[string][]string{"live-tenant": {"HelperA.ad"}}); err != nil {
		t.Fatal(err)
	}
	status, body, _ := f.request(1, "GET", "/connect?attempt_id=live-attempt", "", false)
	if status != 200 || !bytes.Contains(body, []byte("HelperA.ad")) || bytes.Contains(body, []byte("Stale.ad")) {
		t.Fatalf("second Hub did not read PG seed: status=%d", status)
	}
	selection := f.selection(0, 1)
	if selection.Selection == "" || len(selection.Targets) != 1 || selection.Targets[0] != "HelperA.ad" {
		t.Fatal("initial cross-Hub choices do not reflect PG")
	}
	f.replace(0, 1, "helper-b")
	status, body, _ = f.request(1, "GET", "/connect?attempt_id=live-attempt", "", false)
	if status != 200 || !bytes.Contains(body, []byte("HelperB.ad")) || bytes.Contains(body, []byte("HelperA.ad")) {
		t.Fatalf("committed change invisible to second Hub page: status=%d", status)
	}
	refreshed := f.callback(1, url.Values{"selection": {selection.Selection}, "target": {"HelperA.ad"}})
	if !refreshed.RefreshRequired || refreshed.Selection == "" || refreshed.Token != "" || len(refreshed.Targets) != 1 || refreshed.Targets[0] != "HelperB.ad" {
		t.Fatal("old page selection issued instead of refreshing current choices")
	}
	issued := f.callback(0, url.Values{"selection": {refreshed.Selection}, "target": {"HelperB.ad"}})
	if issued.Token == "" {
		t.Fatal("fresh explicit choice did not issue through real seat service")
	}
	if _, err := f.seats[1].Authenticate(f.ctx, issued.Token); err != nil {
		t.Fatalf("issued token not shared across Hubs: %v", err)
	}
	if err := f.policies[1].Seed(f.ctx, map[string][]string{"live-tenant": {"HelperA.ad"}}); err != nil {
		t.Fatal(err)
	}
	p, err := f.policies[0].Read(f.ctx, "live-tenant")
	if err != nil || p.Revision != 2 || len(p.Targets) != 1 || p.Targets[0].AgentID != "helper-b" {
		t.Fatal("second Hub startup seed overwrote administered policy")
	}
	// This fixture fails the actual PG read, with a stale static default still
	// deliberately installed. Neither Hub may render it as an error fallback.
	if _, err = f.pools[0].Exec(f.ctx, f.access, `ALTER TABLE np_consent_target_policy RENAME TO policy_offline`); err != nil {
		t.Fatal(err)
	}
	for hub := range f.servers {
		status, body, _ = f.request(hub, "GET", "/connect?attempt_id=live-attempt", "", false)
		if status != 503 || bytes.Contains(body, []byte("Stale.ad")) || bytes.Contains(body, []byte("HelperB.ad")) {
			t.Fatalf("Hub %d used stale policy/env during PG fault: status=%d", hub, status)
		}
	}
}

func TestLiveTargetsEmptyPolicyNoTargetRealSeatAndTenantBoundaryPG(t *testing.T) {
	f := newLiveHTTPFixture(t)
	f.replace(0, 0)
	status, _, _ := f.request(1, "PUT", "/api/console/platform/consent-targets/other-tenant", `{"expected_revision":0,"agent_ids":["helper-a"]}`, true)
	if status != 403 {
		t.Fatalf("request path manufactured trusted tenant scope: %d", status)
	}
	selection := f.selection(1, 0)
	if len(selection.Targets) != 0 || !selection.AllowUnpaired || selection.Token != "" {
		t.Fatal("explicit empty policy introduced a target or denied no-pair branch")
	}
	issued := f.callback(1, url.Values{"selection": {selection.Selection}, "target": {"__no_pair__"}})
	if issued.Token == "" || issued.Group != "" {
		t.Fatal("explicit empty did not create a real unpaired identity")
	}
	seat, err := f.seats[0].Authenticate(f.ctx, issued.Token)
	if err != nil || seat.Group != "" {
		t.Fatalf("unpaired credential failed cross-Hub authentication: %v", err)
	}
	ctx := extshared.WithRouting(f.ctx, extshared.Routing{Mode: "direct"})
	if _, err = f.seats[0].Send(ctx, seat, "HelperA.ad", "not authorized by allowlist", "fixture-send"); err == nil {
		t.Fatal("live policy granted group communication to ungrouped external identity")
	}
}
