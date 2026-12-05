package m8

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/extconsole"
	"github.com/zhangzongchu2019/dingwei/internal/extconsole/testkit"
	"github.com/zhangzongchu2019/dingwei/internal/feishulogin"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/identity/httpapi"
	"github.com/zhangzongchu2019/dingwei/internal/store/pgtest"
)

type consoleFakeOAuth struct{}

func (consoleFakeOAuth) AuthorizationURL(state, redirect string) (string, error) {
	return "https://fake.invalid/authorize?state=" + state, nil
}
func (consoleFakeOAuth) ExchangeCode(context.Context, string, string) (feishulogin.UserAccessToken, error) {
	return "test-only", nil
}
func (consoleFakeOAuth) UserInfo(context.Context, feishulogin.UserAccessToken) (feishulogin.UserInfo, error) {
	return feishulogin.UserInfo{Name: "Test", OpenID: "subject-a", TenantKey: "team"}, nil
}

func TestL03ExternalGuardOldAndN3PG(t *testing.T) {
	for _, n3 := range []bool{false, true} {
		t.Run(map[bool]string{false: "legacy", true: "N3"}[n3], func(t *testing.T) {
			now := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
			f, err := testkit.New(context.Background(), pgtest.DSN(t), func() time.Time { return now })
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			hub, _, _ := newTestHub(t)
			hub.ExternalConsole = f.Service
			hub.ExternalConsoleLogin, err = extconsole.NewLogin(f.Service, consoleFakeOAuth{}, "https://console.invalid")
			if err != nil {
				t.Fatal(err)
			}
			hub.Identity = identity.NewService(identity.NewPGStore(f.Pool), func() time.Time { return now }, nil)
			if n3 {
				hub.Onboarding = identity.NewOnboarding(hub.Identity)
			}
			_, raw, err := f.Service.Issue(context.Background(), f.Proof, "seat-a")
			if err != nil {
				t.Fatal(err)
			}
			mux := http.NewServeMux()
			hub.RegisterExternalConsoleRoutes(mux)
			reads, writes := 0, 0
			body := func(w http.ResponseWriter, r *http.Request) {
				reads++
				if r.Method == "POST" {
					writes++
				}
				if r.Context().Value(consolePrincipalContextKey{}) != nil || r.Context().Value(consoleSessionContextKey{}) != nil {
					t.Fatal("L03_NO_INTERNAL_PRINCIPAL_CREATED")
				}
				w.Write([]byte("own-private-content"))
			}
			mux.HandleFunc("GET /api/console/ext/{seatID}/probe", hub.RequireExternalConsolePrincipal(body))
			mux.HandleFunc("POST /api/console/ext/{seatID}/probe", hub.RequireExternalConsolePrincipal(body))
			request := func(method, path, cookieName, value, origin string) *httptest.ResponseRecorder {
				r := httptest.NewRequest(method, "https://console.invalid"+path, nil)
				if cookieName != "" {
					r.AddCookie(&http.Cookie{Name: cookieName, Value: value})
				}
				if origin != "" {
					r.Header.Set("Origin", origin)
				}
				w := httptest.NewRecorder()
				mux.ServeHTTP(w, r)
				return w
			}
			if w := request("GET", "/api/console/ext/seat-a/probe", extconsole.CookieName, raw, ""); w.Code != 200 || reads != 1 {
				t.Fatal("L03_EXTERNAL_AUTH_WITHOUT_INTERNAL_PROJECTION", w.Code)
			}
			for _, method := range []string{"GET", "POST"} {
				w := request(method, "/api/console/ext/seat-b/probe", extconsole.CookieName, raw, "https://console.invalid")
				if w.Code == 200 || strings.Contains(w.Body.String(), "private-content") || reads != 1 || writes != 0 {
					t.Fatal("L03_CROSS_SEAT_NO_BODY_OR_WRITE")
				}
			}
			for _, name := range []string{consoleSessionCookie, httpapi.SessionCookie} {
				if w := request("GET", "/api/console/ext/seat-a/probe", name, raw, ""); w.Code == 200 || reads != 1 {
					t.Fatal("L03_INTERNAL_COOKIE_CANNOT_AUTH_EXTERNAL")
				}
			}
			if w := request("POST", "/api/console/ext/seat-a/probe", extconsole.CookieName, raw, "https://evil.invalid"); w.Code != 403 || reads != 1 {
				t.Fatal("L03_EXTERNAL_WRITE_ORIGIN")
			}
			// Internal readers remain under their original guard; the external cookie is never a grant.
			reached := false
			r := httptest.NewRequest("GET", "https://console.invalid/api/console/agents", nil)
			r.AddCookie(&http.Cookie{Name: extconsole.CookieName, Value: raw})
			w := httptest.NewRecorder()
			hub.RequireConsolePrincipal(func(http.ResponseWriter, *http.Request) { reached = true })(w, r)
			if reached {
				t.Fatal("L03_EXTERNAL_COOKIE_CANNOT_AUTH_INTERNAL")
			}
			if _, err := f.Pool.Exec(context.Background(), f.Access, `UPDATE np_extseat SET revoked_at=$1 WHERE agent_id='seat-a'`, now); err != nil {
				t.Fatal(err)
			}
			for _, method := range []string{"GET", "POST"} {
				w := request(method, "/api/console/ext/seat-a/probe", extconsole.CookieName, raw, "https://console.invalid")
				if w.Code == 200 || reads != 1 || writes != 0 {
					t.Fatal("L03_STALE_SESSION_DENIED")
				}
			}
			var users, agents int
			row, _ := f.Pool.QueryRow(context.Background(), f.Access, `SELECT (SELECT count(*) FROM np_user),(SELECT count(*) FROM np_agent)`)
			if err := row.Scan(&users, &agents); err != nil || users != 1 || agents != 2 {
				t.Fatal("L03_NO_INTERNAL_PRINCIPAL_CREATED", err)
			}
		})
	}
}
