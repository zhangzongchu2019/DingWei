package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/consenttargets"
	"github.com/zhangzongchu2019/dingwei/internal/extshared"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/identity/httpapi"
	"github.com/zhangzongchu2019/dingwei/internal/lifecycle"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
	"github.com/zhangzongchu2019/dingwei/internal/tempgroup"
)

// Exercise the actual production constructors, not a handler assembled by a
// test: the seed is read once, the Console and OAuth then share request-time PG.
func TestLiveTargetsProductionWiringPG(t *testing.T) {
	t.Setenv("DW_FEISHU_AUTHORIZE_URL", "https://dw123.ai/authorize")
	t.Setenv("DW_FEISHU_TOKEN_URL", "https://dw123.ai/token")
	t.Setenv("DW_FEISHU_USERINFO_URL", "https://dw123.ai/user")
	t.Setenv("DW_R53_EXTSEAT", "1")
	t.Setenv("DW_MCP_CONSENT_TARGETS_JSON", `{"team":["helper.ad"]}`)
	wiringKey(t)
	jobs := &lifecycle.Group{}
	ctx, cancel := context.WithCancel(context.WithValue(context.Background(), runTasksKey{}, jobs))
	st, pool, closeStore, err := openNewPlatformStore(ctx, pgSchemaDSN(t, false))
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	defer closeStore()
	defer func() {
		cancel()
		c, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if err := jobs.Wait(c); err != nil {
			t.Error(err)
		}
	}()
	at := time.Now().UTC()
	if err = st.CreateUser(ctx, identity.User{UserID: "admin", ShortName: "ad", Type: identity.UserPlatformAdmin, State: identity.UserActive}); err != nil {
		t.Fatal(err)
	}
	if _, err = pool.Exec(ctx, repo.SystemCtx(), `INSERT INTO np_agent(id,owner_lc,name,name_lc,origin,state,created_at) VALUES('helper','admin','helper','helper','selfhost','active',$1)`, at); err != nil {
		t.Fatal(err)
	}
	if err = st.CreateSession(ctx, identity.Session{TokenHash: identity.HashSecret("fixture-admin-cookie"), UserIDLC: "admin", ExpiresAt: at.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	hub := newplatHub(t)
	mux := http.NewServeMux()
	if err = wireNewPlatform(ctx, mux, hub, newPlatformConfig{publicOrigin: wiringOrigin, consentTenant: "team"}, st, pool); err != nil {
		t.Fatal(err)
	}
	cfg := wiringConfig()
	cfg.externalGroups = true
	if err = wireR53(ctx, cfg, pgTableChecker{pool: pool}, &tempgroup.Service{Pool: pool, Notifier: hub}, r53Dependencies{mux: mux, hub: hub, pool: pool, appID: "app", appSecret: "test-only", clients: wiringClients{}}); err != nil {
		t.Fatal(err)
	}
	if hub.ExternalSeats == nil {
		t.Fatal("live policy production gateway not enabled")
	}
	r := httptest.NewRequest("GET", wiringOrigin+"/api/console/platform/consent-targets/team", nil)
	r.AddCookie(&http.Cookie{Name: httpapi.SessionCookie, Value: "fixture-admin-cookie"})
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	var response struct {
		Policy consenttargets.Policy `json:"policy"`
	}
	if w.Code != 200 {
		t.Fatalf("production admin policy route not wired: %d", w.Code)
	}
	if err = json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.Policy.Targets) != 1 || response.Policy.Targets[0].AgentID != "helper" {
		t.Fatal("production seed did not initialize stable target")
	}
	page := func() string {
		t.Helper()
		digest := sha256.Sum256([]byte("abcdefghijklmnopqrstuvwxyz0123456789ABCDEFG"))
		q := url.Values{"response_type": {"code"}, "client_id": {"https://dw123.ai/client.json"}, "redirect_uri": {"http://127.0.0.1:43123/callback"}, "resource": {cfg.resource}, "scope": {extshared.ScopeString()}, "state": {"outer-state"}, "code_challenge_method": {"S256"}, "code_challenge": {base64.RawURLEncoding.EncodeToString(digest[:])}}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", wiringOrigin+"/oauth/authorize?"+q.Encode(), nil))
		if w.Code != 302 {
			t.Fatalf("production authorize=%d", w.Code)
		}
		r := httptest.NewRequest("GET", w.Header().Get("Location"), nil)
		for _, c := range w.Result().Cookies() {
			r.AddCookie(c)
		}
		w = httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatalf("production connect=%d", w.Code)
		}
		return w.Body.String()
	}
	if !strings.Contains(page(), "helper.ad") {
		t.Fatal("production OAuth did not read seeded policy")
	}
	policy := &consenttargets.Store{Pool: pool, Access: repo.SystemCtx()}
	if _, err = policy.Replace(ctx, "admin", "team", 1, []string{}, "explicit empty"); err != nil {
		t.Fatal(err)
	}
	// Changing even malformed startup configuration cannot affect an open page;
	// only the next process startup may parse this trusted seed again.
	t.Setenv("DW_MCP_CONSENT_TARGETS_JSON", `not valid startup JSON`)
	if strings.Contains(page(), "helper.ad") {
		t.Fatal("production OAuth fell back to stale startup target after PG clear")
	}
}
