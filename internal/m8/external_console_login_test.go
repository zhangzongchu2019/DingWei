package m8

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/extconsole"
	"github.com/zhangzongchu2019/dingwei/internal/extconsole/testkit"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/store/pgtest"
)

func TestL03LegacyUnmatchedPrincipalGetsOnlyExternalCookie(t *testing.T) {
	for _, mode := range []string{"valid", "cross-tenant", "untrusted-ingress", "wrong-app", "metadata-missing", "unmapped"} {
		t.Run(mode, func(t *testing.T) {
			now := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
			f, err := testkit.New(context.Background(), pgtest.DSN(t), func() time.Time { return now })
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			repo := &fakeLoginRepo{}
			auth, _ := ParseConsoleAuthEnabled("1")
			h := New(repo, auth)
			h.NowFunc = func() time.Time { return now }
			h.ExternalConsole = f.Service
			h.ExternalConsoleLogin, err = extconsole.NewLogin(f.Service, consoleFakeOAuth{}, "https://console.invalid")
			if err != nil {
				t.Fatal(err)
			}
			page := httptest.NewRecorder()
			h.HandleConsoleLoginPage(page, httptest.NewRequest("GET", "https://console.invalid/console/login", nil))
			matches := regexp.MustCompile(`#console (c[0-9a-f]{8})`).FindStringSubmatch(page.Body.String())
			if len(matches) != 2 {
				t.Fatal("login code absent")
			}
			code := matches[1]
			var nonce *http.Cookie
			for _, cookie := range page.Result().Cookies() {
				if cookie.Name == externalLegacyCookie {
					nonce = cookie
				}
			}
			if nonce == nil || !nonce.HttpOnly || !nonce.Secure {
				t.Fatal("legacy browser binding absent")
			}
			msg := model.Message{SenderOpenID: "subject-a", BotChannelID: "bot", IngressProvenance: model.IngressFeishuWSAuthenticated, FeishuReply: &model.FeishuReplyMetadata{Authenticated: true, AppID: "app", Tenant: "team", SenderTenant: "team"}}
			switch mode {
			case "cross-tenant":
				msg.FeishuReply.SenderTenant = "other"
			case "untrusted-ingress":
				msg.IngressProvenance = model.IngressUntrusted
			case "wrong-app":
				msg.FeishuReply.AppID = "other"
			case "metadata-missing":
				msg.FeishuReply = nil
			case "unmapped":
				msg.SenderOpenID = "no-such-subject"
			}
			if _, handled, err := h.dispatchConsoleLogin(context.Background(), msg, "#console "+code); err != nil || !handled {
				t.Fatal("dispatch", handled, err)
			}
			var count int
			row, _ := f.Pool.QueryRow(context.Background(), f.Access, `SELECT count(*) FROM np_extconsole_session`)
			if err = row.Scan(&count); err != nil {
				t.Fatal(err)
			}
			if mode != "valid" {
				if count != 0 || len(repo.created) != 0 {
					t.Fatal("L03_CROSS_TENANT_LOGIN_DENIED")
				}
				return
			}
			if count != 1 || len(repo.created) != 0 {
				t.Fatal("L03_NO_INTERNAL_PRINCIPAL_CREATED")
			}
			// Knowing the old code is insufficient to claim an external session.
			foreign := httptest.NewRecorder()
			h.HandleConsoleLoginStatus(foreign, httptest.NewRequest("GET", "https://console.invalid/console/login/status?code="+code, nil))
			if foreign.Code != 202 || len(foreign.Result().Cookies()) != 0 {
				t.Fatal("L03_LEGACY_SAME_BROWSER_CLAIM")
			}
			request := httptest.NewRequest("GET", "https://console.invalid/console/login/status?code="+code, nil)
			request.AddCookie(nonce)
			w := httptest.NewRecorder()
			h.HandleConsoleLoginStatus(w, request)
			if w.Code != 200 || !strings.Contains(w.Body.String(), `"redirect":"/console/ext/seat-a"`) {
				t.Fatal("external claim", w.Code, w.Body.String())
			}
			var session *http.Cookie
			for _, cookie := range w.Result().Cookies() {
				if cookie.Name == consoleSessionCookie {
					t.Fatal("L03_EXTERNAL_COOKIE_NAMESPACE")
				}
				if cookie.Name == extconsole.CookieName {
					session = cookie
				}
			}
			if session == nil || !session.Secure || !session.HttpOnly || session.SameSite != http.SameSiteLaxMode {
				t.Fatal("L03_EXTERNAL_COOKIE_FLAGS_AND_TTL")
			}
			if _, err := f.Service.Resolve(context.Background(), session.Value, "seat-a"); err != nil {
				t.Fatal(err)
			}
			repeat := httptest.NewRecorder()
			h.HandleConsoleLoginStatus(repeat, request)
			if repeat.Code != 202 {
				t.Fatal("L03_LEGACY_CLAIM_ONCE")
			}
		})
	}
}
