package extconsole

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/extshared"
	"github.com/zhangzongchu2019/dingwei/internal/feishulogin"
)

// This backend is deliberately not a PG authorization test. It observes whether
// untrusted browser inputs reach identity/session operations at all.
type loginBackend struct {
	seats    []Snapshot
	writes   int
	reads    int
	lastHash string
}

func (b *loginBackend) Seats(_ context.Context, p extshared.Principal, now func() time.Time) ([]Snapshot, error) {
	b.reads++
	return b.seats, nil
}
func (b *loginBackend) Create(_ context.Context, p extshared.Principal, seat, hash string, ttl time.Duration, now func() time.Time) (Snapshot, error) {
	for _, s := range b.seats {
		if s.SeatID == seat {
			b.writes++
			b.lastHash = hash
			s.CreatedAt = now()
			s.ExpiresAt = now().Add(ttl)
			return s, nil
		}
	}
	return Snapshot{}, ErrDenied
}
func (b *loginBackend) Resolve(context.Context, string, string, string, string, func() time.Time) (Snapshot, error) {
	b.reads++
	return Snapshot{}, ErrDenied
}
func (b *loginBackend) Revoke(context.Context, string, string, string, string, func() time.Time) error {
	b.writes++
	return ErrDenied
}

type localOAuth struct {
	profile   feishulogin.UserInfo
	exchanges int
	fail      bool
}

func (o *localOAuth) AuthorizationURL(state, redirect string) (string, error) {
	return "https://local-fake.invalid/authorize?" + url.Values{"state": {state}, "redirect_uri": {redirect}}.Encode(), nil
}
func (o *localOAuth) ExchangeCode(context.Context, string, string) (feishulogin.UserAccessToken, error) {
	o.exchanges++
	if o.fail {
		return "", errors.New("synthetic upstream failure")
	}
	return feishulogin.UserAccessToken("synthetic-test-only"), nil
}
func (o *localOAuth) UserInfo(context.Context, feishulogin.UserAccessToken) (feishulogin.UserInfo, error) {
	return o.profile, nil
}

type loginFixture struct {
	l   *Login
	b   *loginBackend
	o   *localOAuth
	now time.Time
}

func setupLogin(t *testing.T) *loginFixture {
	t.Helper()
	f := &loginFixture{now: time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)}
	f.b = &loginBackend{seats: []Snapshot{{SeatID: "own-seat", Name: "my lite", AuthGeneration: 1, AGGeneration: 0}}}
	f.o = &localOAuth{profile: feishulogin.UserInfo{Name: "test", OpenID: "own-subject", TenantKey: "team"}}
	s := &Service{Backend: f.b, TenantKey: "team", Issuer: "app", Now: func() time.Time { return f.now }}
	var err error
	f.l, err = NewLogin(s, f.o, "https://console.invalid")
	if err != nil {
		t.Fatal(err)
	}
	return f
}
func (f *loginFixture) start(t *testing.T) (string, *http.Cookie) {
	t.Helper()
	r := httptest.NewRequest("POST", "https://console.invalid/console/ext/login/start", nil)
	r.Header.Set("Origin", "https://console.invalid")
	w := httptest.NewRecorder()
	f.l.Start(w, r)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("start %d", w.Code)
	}
	u, err := url.Parse(w.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	return u.Query().Get("state"), w.Result().Cookies()[0]
}
func (f *loginFixture) callback(state string, cookie *http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", "https://console.invalid/console/ext/login/callback?"+url.Values{"state": {state}, "code": {"local-code"}}.Encode(), nil)
	if cookie != nil {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	f.l.Callback(w, r)
	return w
}

func TestL03IndependentCookieAndHashOnly(t *testing.T) {
	f := setupLogin(t)
	state, browser := f.start(t)
	w := f.callback(state, browser)
	if w.Code != http.StatusSeeOther || f.b.writes != 1 || f.o.exchanges != 1 {
		t.Fatalf("callback %d writes=%d", w.Code, f.b.writes)
	}
	var session *http.Cookie
	for _, c := range w.Result().Cookies() {
		if c.Name == CookieName {
			session = c
		}
	}
	if session == nil || !session.HttpOnly || !session.Secure || session.SameSite != http.SameSiteLaxMode || session.Path != "/" || session.MaxAge > 43200 || session.MaxAge <= 0 {
		t.Fatal("L03_EXTERNAL_COOKIE_FLAGS_AND_TTL")
	}
	if f.b.lastHash == session.Value || f.b.lastHash != Hash(session.Value) || strings.Contains(w.Body.String(), session.Value) {
		t.Fatal("L03_COOKIE_SECRET_NEVER_IN_BODY_OR_STORAGE")
	}
	if w.Header().Get("Location") != "/console/ext/own-seat" {
		t.Fatal("unexpected redirect")
	}
	if f.callback(state, browser).Code != http.StatusForbidden || f.o.exchanges != 1 || f.b.writes != 1 {
		t.Fatal("L03_CALLBACK_ONCE")
	}
}

func TestL03CallbackWrongBrowserAndDuplicatesHaveZeroExchange(t *testing.T) {
	for _, mode := range []string{"no-cookie", "wrong-cookie", "duplicate-cookie", "duplicate-state", "wrong-state", "extra-field"} {
		t.Run(mode, func(t *testing.T) {
			f := setupLogin(t)
			state, cookie := f.start(t)
			q := url.Values{"state": {state}, "code": {"local-code"}}
			if mode == "wrong-state" {
				q.Set("state", strings.Repeat("a", 64))
			}
			if mode == "duplicate-state" {
				q.Add("state", state)
			}
			if mode == "extra-field" {
				q.Set("principal", "forged")
			}
			r := httptest.NewRequest("GET", "https://console.invalid/console/ext/login/callback?"+q.Encode(), nil)
			if mode == "wrong-cookie" {
				r.AddCookie(&http.Cookie{Name: loginCookieName, Value: strings.Repeat("b", 64)})
			} else if mode != "no-cookie" {
				r.AddCookie(cookie)
			}
			if mode == "duplicate-cookie" {
				r.AddCookie(cookie)
			}
			w := httptest.NewRecorder()
			f.l.Callback(w, r)
			if w.Code != http.StatusForbidden || f.o.exchanges != 0 || f.b.writes != 0 || f.b.reads != 0 {
				t.Fatal("L03_CALLBACK_BINDING_BEFORE_EXCHANGE")
			}
		})
	}
}

func TestL03CrossTenantLoginDeniedBeforeBackend(t *testing.T) {
	f := setupLogin(t)
	state, cookie := f.start(t)
	f.o.profile.TenantKey = "other"
	w := f.callback(state, cookie)
	if w.Code != http.StatusForbidden || f.b.reads != 0 || f.b.writes != 0 {
		t.Fatal("L03_CROSS_TENANT_LOGIN_DENIED")
	}
}

func TestL03UnmappedIdentityCannotCreate(t *testing.T) {
	f := setupLogin(t)
	f.b.seats = nil
	state, cookie := f.start(t)
	w := f.callback(state, cookie)
	if w.Code != http.StatusForbidden || f.b.writes != 0 {
		t.Fatal("L03_NO_INTERNAL_PRINCIPAL_CREATED")
	}
}

func TestL03ExpiredAndRolledBackClockNeverExchange(t *testing.T) {
	for _, delta := range []time.Duration{loginTTL, -time.Nanosecond} {
		t.Run(delta.String(), func(t *testing.T) {
			f := setupLogin(t)
			state, cookie := f.start(t)
			f.now = f.now.Add(delta)
			w := f.callback(state, cookie)
			if w.Code != http.StatusForbidden || f.o.exchanges != 0 || f.b.writes != 0 {
				t.Fatal("L03_EXPIRED_LOGIN_NO_EXCHANGE")
			}
		})
	}
}

func TestL03SelectionClosedSetOneTimeAndSafeHTML(t *testing.T) {
	for _, seat := range []string{"second-seat", "foreign-seat"} {
		t.Run(seat, func(t *testing.T) {
			f := setupLogin(t)
			f.b.seats = append(f.b.seats, Snapshot{SeatID: "second-seat", Name: "<img src=x onerror=alert(1)>"})
			state, cookie := f.start(t)
			w := f.callback(state, cookie)
			if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/console/ext/login/select" || f.b.writes != 0 {
				t.Fatal("L03_SELECTION_REQUIRES_FIXED_URL_NO_AUTOMATIC_WRITE")
			}
			selectRequest := httptest.NewRequest("GET", "https://console.invalid/console/ext/login/select", nil)
			selectRequest.AddCookie(cookie)
			for _, c := range w.Result().Cookies() {
				if c.Name == chooseCookieName {
					selectRequest.AddCookie(c)
				}
			}
			w = httptest.NewRecorder()
			f.l.SelectPage(w, selectRequest)
			if w.Code != http.StatusOK || strings.Contains(w.Body.String(), "<img") {
				t.Fatal("L03_SELECTION_SAFE_AND_NO_AUTOMATIC_WRITE")
			}
			marker := `name=state value="`
			_, tail, ok := strings.Cut(w.Body.String(), marker)
			if !ok {
				t.Fatal("selection state absent")
			}
			selection, _, _ := strings.Cut(tail, `"`)
			for _, c := range w.Result().Cookies() {
				if c.Name == loginCookieName {
					cookie = c
				}
			}
			form := url.Values{"state": {selection}, "seat": {seat}}.Encode()
			r := httptest.NewRequest("POST", "https://console.invalid/console/ext/login/choose", strings.NewReader(form))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			r.Header.Set("Origin", "https://console.invalid")
			r.AddCookie(cookie)
			w = httptest.NewRecorder()
			f.l.Choose(w, r)
			expected := 0
			if seat == "second-seat" {
				expected = 1
			}
			if f.b.writes != expected {
				t.Fatal("L03_CHOICE_ONLY_CURRENT_VERIFIED_SEATS")
			}
			r = httptest.NewRequest("POST", "https://console.invalid/console/ext/login/choose", strings.NewReader(form))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			r.Header.Set("Origin", "https://console.invalid")
			r.AddCookie(cookie)
			w = httptest.NewRecorder()
			f.l.Choose(w, r)
			if w.Code != http.StatusForbidden || f.b.writes != expected {
				t.Fatal("L03_SELECTION_ONCE")
			}
		})
	}
}

func TestL03LoginStartOriginAndPendingBound(t *testing.T) {
	f := setupLogin(t)
	r := httptest.NewRequest("POST", "https://console.invalid/console/ext/login/start", nil)
	r.Header.Set("Origin", "https://foreign.invalid")
	w := httptest.NewRecorder()
	f.l.Start(w, r)
	if w.Code != http.StatusForbidden || len(f.l.pending) != 0 {
		t.Fatal("L03_START_SAME_ORIGIN")
	}
	for i := 0; i < pendingLimit; i++ {
		f.l.pending[string(rune(i))] = pendingLogin{created: f.now, expires: f.now.Add(loginTTL)}
	}
	r.Header.Set("Origin", "https://console.invalid")
	w = httptest.NewRecorder()
	f.l.Start(w, r)
	if w.Code != http.StatusForbidden || len(f.l.pending) != pendingLimit {
		t.Fatal("L03_PENDING_MEMORY_BOUND")
	}
}

func TestL03LoginCSPAllowsOnlyConfiguredIdentityOrigin(t *testing.T) {
	f := setupLogin(t)
	w := httptest.NewRecorder()
	f.l.Page(w, httptest.NewRequest("GET", "https://console.invalid/console/ext/login", nil))
	csp := w.Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "form-action 'self' https://local-fake.invalid;") || strings.Contains(csp, "*") || !strings.Contains(csp, "default-src 'none'") {
		t.Fatal("L03_CSP_EXACT_IDENTITY_ORIGIN_ONLY")
	}
}

func TestL03ServiceRejectsBearerAndMissingProofBeforeBackend(t *testing.T) {
	f := setupLogin(t)
	for _, raw := range []string{"", strings.Repeat("a", 32) + "." + strings.Repeat("b", 64), "not-a-cookie"} {
		if _, err := f.l.Service.Resolve(context.Background(), raw, "own-seat"); err == nil {
			t.Fatal("L03_NO_BEARER_COOKIE")
		}
	}
	proof := extshared.Principal{Provider: "feishu", TenantKey: "other", Issuer: "app", Subject: "s"}
	if _, _, err := f.l.Service.Issue(context.Background(), proof, "own-seat"); err == nil || f.b.writes != 0 || f.b.reads != 0 {
		t.Fatal("L03_PROOF_BEFORE_BACKEND")
	}
	f.l.Service.Rand = bytes.NewReader(nil)
	proof.TenantKey = "team"
	if _, _, err := f.l.Service.Issue(context.Background(), proof, "own-seat"); err == nil || f.b.writes != 0 {
		t.Fatal("L03_ENTROPY_FAILURE_NO_WRITE")
	}
}
