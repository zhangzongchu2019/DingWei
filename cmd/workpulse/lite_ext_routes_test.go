package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/extconsole"
	"github.com/zhangzongchu2019/dingwei/internal/extconsole/testkit"
	"github.com/zhangzongchu2019/dingwei/internal/extseat"
	"github.com/zhangzongchu2019/dingwei/internal/feishulogin"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/lifecycle"
	"github.com/zhangzongchu2019/dingwei/internal/store/pgtest"
	"github.com/zhangzongchu2019/dingwei/internal/tempgroup"
)

var liteExtRoutePatterns = []string{"GET /console/ext/{seatID}", "GET /api/console/ext/{seatID}/session", "POST /api/console/ext/{seatID}/logout"}

// The golden is the complete real main 84e91811 registration minus exactly the
// three ext routes that item3 (b790d6d6b) makes conditional (lead ruling
// 2026-12-08T00:01:37Z: default-off reductions attribute to frozen items).
// Derived from main's real registrar, never from the candidate.
func TestLiteExtDefaultOffMatchesMainRouteTable(t *testing.T) {
	raw, err := os.ReadFile("testdata/lite_ext_routes_main_84e91811.json")
	if err != nil {
		t.Fatal(err)
	}
	var want map[string][]string
	if err = json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	for _, n3 := range []bool{false, true} {
		for _, flag := range []string{"", "0", "true"} {
			name := "legacy"
			if n3 {
				name = "N3"
			}
			t.Run(name+"/flag="+flag, func(t *testing.T) {
				t.Setenv("DW_R53_EXTSEAT", flag)
				h := newplatHub(t)
				rec := &routeRecorder{mux: http.NewServeMux()}
				if n3 {
					if err := wireNewPlatform(context.Background(), rec, h, newPlatformConfig{publicOrigin: "https://console.invalid"}, identity.NewMemStore(), nil); err != nil {
						t.Fatal(err)
					}
				}
				if err := wireR53(context.Background(), r53Config{}, nil, nil, r53Dependencies{mux: rec.mux, hub: h}); err != nil {
					t.Fatal(err)
				}
				registerConsoleRoutes(rec, h, n3)
				sort.Strings(rec.patterns)
				if !reflect.DeepEqual(rec.patterns, want[name]) {
					t.Fatalf("LITE_EXT_DEFAULT_OFF_MAIN_ROUTE_TABLE got=%v want=%v", rec.patterns, want[name])
				}
			})
		}
	}
}

type liteExtRouteOAuth struct {
	bad    bool
	checks *int
}

func (f liteExtRouteOAuth) AuthorizationURL(string, string) (string, error) {
	if f.checks != nil {
		*f.checks++
	}
	if f.bad {
		return "http://fake.invalid/authorize", nil
	}
	return "https://fake.invalid/authorize", nil
}
func (liteExtRouteOAuth) ExchangeCode(context.Context, string, string) (feishulogin.UserAccessToken, error) {
	return "synthetic-only", nil
}
func (liteExtRouteOAuth) UserInfo(context.Context, feishulogin.UserAccessToken) (feishulogin.UserInfo, error) {
	return feishulogin.UserInfo{OpenID: "subject-a", TenantKey: "team"}, nil
}

type liteExtRouteGroups struct{ *tempgroup.Service }

func TestLiteExtRoutesRequireSuccessfulAssemblyPG(t *testing.T) {
	for _, n3 := range []bool{false, true} {
		for _, scenario := range []string{"enabled", "missing-key", "bad-console-oauth", "late-worker-refusal", "late-seat-worker-refusal"} {
			t.Run(fmt.Sprintf("N3=%v/%s", n3, scenario), func(t *testing.T) {
				t.Setenv("DW_R53_EXTSEAT", "1")
				t.Setenv("DW_MCP_DCR_ENABLED", "false")
				wiringKey(t)
				ctx, cancel := context.WithCancel(context.Background())
				jobs := &lifecycle.Group{}
				ctx = context.WithValue(ctx, runTasksKey{}, jobs)
				f, err := testkit.New(ctx, pgtest.DSN(t), time.Now)
				if err != nil {
					cancel()
					t.Fatal(err)
				}
				defer func() {
					cancel()
					wait, stop := context.WithTimeout(context.Background(), 5*time.Second)
					defer stop()
					if err := jobs.Wait(wait); err != nil {
						t.Error(err)
					}
					f.Close()
				}()
				h := newplatHub(t)
				rec := &routeRecorder{mux: http.NewServeMux()}
				store := identity.NewPGStore(f.Pool)
				h.Identity = identity.NewService(store, nil, nil)
				if n3 {
					if err := wireNewPlatform(ctx, rec, h, newPlatformConfig{publicOrigin: "https://console.invalid"}, store, nil); err != nil {
						t.Fatal(err)
					}
				}
				if scenario == "missing-key" {
					t.Setenv("DW_MCPGW_OAUTH_KEY_FILE", filepath.Join(t.TempDir(), "missing"))
				}
				if strings.HasPrefix(scenario, "late-") {
					jobs.Seal()
				}
				cfg := r53Config{tenantKey: "team", publicOrigin: "https://console.invalid", resource: "https://console.invalid/mcp", copyDisabled: true}
				consoleChecks := 0
				d := r53Dependencies{mux: rec.mux, hub: h, pool: f.Pool, appID: "app", appSecret: "synthetic-only", clients: wiringClients{}, oauth: liteExtRouteOAuth{}, externalConsoleOAuth: liteExtRouteOAuth{bad: scenario == "bad-console-oauth", checks: &consoleChecks}}
				var groups extseat.Groups = &tempgroup.Service{Pool: f.Pool, Notifier: h}
				if scenario == "late-seat-worker-refusal" {
					groups = &liteExtRouteGroups{groups.(*tempgroup.Service)}
				}
				err = wireR53(ctx, cfg, pgTableChecker{pool: f.Pool}, groups, d)
				if scenario == "enabled" && err != nil {
					t.Fatal(err)
				}
				if strings.HasPrefix(scenario, "late-") && err == nil {
					t.Fatal("LITE_EXT_FAILURE_FIXTURE_MUST_FAIL", scenario)
				}
				if scenario != "missing-key" && consoleChecks == 0 {
					t.Fatal("LITE_EXT_FAILURE_FIXTURE_REACHES_CONSOLE_ASSEMBLY", scenario)
				}
				registerConsoleRoutes(rec, h, n3)
				patterns := wiringPaths(t, rec.mux)
				if scenario != "enabled" {
					for _, p := range patterns {
						if strings.Contains(p, "/console/ext/") {
							t.Fatalf("LITE_EXT_FAILED_ASSEMBLY_ROUTES_ZERO scenario=%s route=%s", scenario, p)
						}
					}
					return
				}
				for _, p := range liteExtRoutePatterns {
					found := false
					for _, got := range patterns {
						if got == p {
							found = true
						}
					}
					if !found {
						t.Fatal("LITE_EXT_ENABLED_ROUTE_PRESENT", p)
					}
				}
				_, token, err := h.ExternalConsole.Issue(ctx, f.Proof, "seat-a")
				if err != nil {
					t.Fatal(err)
				}
				call := func(method, path, cookieName, token, origin string) *httptest.ResponseRecorder {
					r := httptest.NewRequest(method, "https://console.invalid"+path, nil)
					if cookieName != "" {
						r.AddCookie(&http.Cookie{Name: cookieName, Value: token})
					}
					if origin != "" {
						r.Header.Set("Origin", origin)
					}
					w := httptest.NewRecorder()
					rec.mux.ServeHTTP(w, r)
					return w
				}
				for _, entry := range []struct{ method, path string }{{"GET", "/console/ext/seat-a"}, {"GET", "/api/console/ext/seat-a/session"}, {"POST", "/api/console/ext/seat-a/logout"}} {
					for _, cookie := range []string{"", "dw_console_session", "dw_np_session"} {
						w := call(entry.method, entry.path, cookie, token, "https://console.invalid")
						if w.Code != 401 {
							t.Fatal("LITE_EXT_ENABLED_AUTH_REQUIRED", entry.path, w.Code)
						}
					}
					other := strings.ReplaceAll(entry.path, "seat-a", "seat-b")
					w := call(entry.method, other, extconsole.CookieName, token, "https://console.invalid")
					if w.Code != 401 || strings.Contains(w.Body.String(), "ownSeat") || strings.Contains(w.Body.String(), `"seat_id"`) {
						t.Fatal("LITE_EXT_ENABLED_CROSS_SEAT_DENIED", other, w.Code)
					}
				}
				for _, path := range []string{"/console/ext/seat-a", "/api/console/ext/seat-a/session"} {
					w := call("GET", path, extconsole.CookieName, token, "")
					if w.Code != 200 {
						t.Fatal("LITE_EXT_ENABLED_OWN_ROUTE", path, w.Code)
					}
				}
				if w := call("POST", "/api/console/ext/seat-a/logout", extconsole.CookieName, token, "https://evil.invalid"); w.Code != 403 {
					t.Fatal("LITE_EXT_LOGOUT_ORIGIN_REQUIRED", w.Code)
				}
				if w := call("POST", "/api/console/ext/seat-a/logout", extconsole.CookieName, token, "https://console.invalid"); w.Code != 303 {
					t.Fatal("LITE_EXT_ENABLED_LOGOUT", w.Code)
				}
				if w := call("GET", "/api/console/ext/seat-a/session", extconsole.CookieName, token, ""); w.Code != 401 {
					t.Fatal("LITE_EXT_LOGOUT_REVOKES_SESSION", w.Code)
				}
			})
		}
	}
}
