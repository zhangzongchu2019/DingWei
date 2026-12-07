package extconsole

import (
	"crypto/rand"
	"encoding/hex"
	"html/template"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/extshared"
	"github.com/zhangzongchu2019/dingwei/internal/feishulogin"
)

const CookieName = "dw_extconsole"
const loginCookieName = "dw_extconsole_login"
const chooseCookieName = "dw_extconsole_choose"
const loginTTL = 5 * time.Minute
const pendingLimit = 1024

type pendingLogin struct {
	browserHash string
	expires     time.Time
	created     time.Time
	proof       *extshared.Principal
	seats       map[string]bool
}

// Login is a separate browser flow. It never invokes the R53 token issuer.
// Pending attempts are bounded and one-time. Restart invalidates only pending
// attempts; authenticated Console sessions remain authoritative in PG.
type Login struct {
	Service         *Service
	OAuth           feishulogin.OAuthClient
	Origin          string
	authorizeOrigin string
	mu              sync.Mutex
	pending         map[string]pendingLogin
}

func NewLogin(service *Service, oauth feishulogin.OAuthClient, origin string) (*Login, error) {
	if !service.configured() || oauth == nil || !ValidOrigin(origin) {
		return nil, ErrUnavailable
	}
	// This formats a URL only; it performs no exchange and creates no attempt.
	authorize, err := oauth.AuthorizationURL("configuration-origin-check", origin+"/console/ext/login/callback")
	if err != nil {
		return nil, ErrUnavailable
	}
	u, err := url.Parse(authorize)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
		return nil, ErrUnavailable
	}
	authorizeOrigin := u.Scheme + "://" + u.Host
	if !ValidOrigin(authorizeOrigin) {
		return nil, ErrUnavailable
	}
	return &Login{Service: service, OAuth: oauth, Origin: origin, authorizeOrigin: authorizeOrigin, pending: make(map[string]pendingLogin)}, nil
}

func (l *Login) RedirectURI() string { return l.Origin + "/console/ext/login/callback" }

func Headers(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
}

func deny(w http.ResponseWriter) {
	Headers(w)
	http.Error(w, "external console denied", http.StatusForbidden)
}

func randomValue() (string, error) {
	b := make([]byte, 32)
	_, err := io.ReadFull(rand.Reader, b)
	return hex.EncodeToString(b), err
}

func (l *Login) begin(w http.ResponseWriter, entry pendingLogin, browser string) (string, error) {
	state, err := randomValue()
	if err != nil {
		return "", ErrUnavailable
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.Service.now()
	for key, value := range l.pending {
		if !now.Before(value.expires) || now.Before(value.created) {
			delete(l.pending, key)
		}
	}
	if len(l.pending) >= pendingLimit {
		return "", ErrUnavailable
	}
	entry.browserHash = Hash(browser)
	entry.created = now
	entry.expires = now.Add(loginTTL)
	l.pending[Hash(state)] = entry
	http.SetCookie(w, &http.Cookie{Name: loginCookieName, Value: browser, Path: "/console/ext/login", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: int(loginTTL.Seconds()), Expires: entry.expires})
	return state, nil
}

func uniqueCookie(r *http.Request, name string) (string, bool) {
	value := ""
	count := 0
	for _, cookie := range r.Cookies() {
		if cookie.Name == name {
			value = cookie.Value
			count++
		}
	}
	return value, count == 1 && validToken(value)
}

func (l *Login) take(r *http.Request, state string, selection bool) (pendingLogin, bool) {
	if !validToken(state) {
		return pendingLogin{}, false
	}
	browser, ok := uniqueCookie(r, loginCookieName)
	if !ok {
		return pendingLogin{}, false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	key := Hash(state)
	value, ok := l.pending[key]
	if !ok || value.browserHash != Hash(browser) {
		return pendingLogin{}, false
	}
	delete(l.pending, key) // A valid same-browser attempt is single use, including errors.
	now := l.Service.now()
	return value, !now.Before(value.created) && now.Before(value.expires) && (value.proof != nil) == selection
}

func (l *Login) sameOrigin(r *http.Request) bool { return r.Header.Get("Origin") == l.Origin }

func (l *Login) Page(w http.ResponseWriter, r *http.Request) {
	Headers(w)
	// Native form redirects are subject to form-action as well. Only the
	// server-configured identity origin may receive this authorization navigation.
	w.Header().Set("Content-Security-Policy", "default-src 'none'; form-action 'self' "+l.authorizeOrigin+"; base-uri 'none'; frame-ancestors 'none'")
	// Native same-origin POST forms need a non-null Origin. This URL contains no
	// callback code/state; cross-origin navigation still receives no referrer.
	w.Header().Set("Referrer-Policy", "same-origin")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	io.WriteString(w, `<!doctype html><meta charset=utf-8><title>外部席位登录</title><h1>外部席位登录</h1><p>仅进入本人lite会话；不会取得内部控制台权限。</p><form method=post action="/console/ext/login/start"><button id=externalLogin>飞书扫码（外部席位）</button></form>`)
}

func (l *Login) Start(w http.ResponseWriter, r *http.Request) {
	Headers(w)
	if r.Method != http.MethodPost || !l.sameOrigin(r) {
		deny(w)
		return
	}
	browser, err := randomValue()
	if err != nil {
		deny(w)
		return
	}
	state, err := l.begin(w, pendingLogin{}, browser)
	if err != nil {
		deny(w)
		return
	}
	authorize, err := l.OAuth.AuthorizationURL(state, l.RedirectURI())
	if err != nil {
		deny(w)
		return
	}
	u, err := url.Parse(authorize)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.Scheme+"://"+u.Host != l.authorizeOrigin {
		deny(w)
		return
	}
	http.Redirect(w, r, authorize, http.StatusSeeOther)
}

func (l *Login) Callback(w http.ResponseWriter, r *http.Request) {
	Headers(w)
	query, err := url.ParseQuery(r.URL.RawQuery)
	if r.Method != http.MethodGet || err != nil || len(query) != 2 || len(query["state"]) != 1 {
		deny(w)
		return
	}
	for _, value := range query {
		if len(value) != 1 {
			deny(w)
			return
		}
	}
	attempt, ok := l.take(r, query.Get("state"), false)
	if !ok || !attempt.expires.After(l.Service.now()) || query.Get("error") != "" {
		deny(w)
		return
	}
	code := query.Get("code")
	if code == "" || len(code) > 4096 {
		deny(w)
		return
	}
	access, err := l.OAuth.ExchangeCode(r.Context(), code, l.RedirectURI())
	if err != nil {
		deny(w)
		return
	}
	info, err := l.OAuth.UserInfo(r.Context(), access)
	access = ""
	if err != nil {
		deny(w)
		return
	}
	proof, err := feishulogin.ResolvePrincipal(info, l.Service.Issuer, l.Service.TenantKey)
	if err != nil || !l.Service.now().Before(attempt.expires) || l.Service.now().Before(attempt.created) {
		deny(w)
		return
	}
	seats, err := l.Service.Seats(r.Context(), proof)
	if err != nil || len(seats) == 0 || !l.Service.now().Before(attempt.expires) || l.Service.now().Before(attempt.created) {
		deny(w)
		return
	}
	if len(seats) == 1 {
		l.issue(w, r, proof, seats[0].SeatID)
		return
	}
	browser, ok := uniqueCookie(r, loginCookieName)
	if !ok {
		deny(w)
		return
	}
	allowed := make(map[string]bool)
	for _, seat := range seats {
		allowed[seat.SeatID] = true
	}
	state, err := l.begin(w, pendingLogin{proof: &proof, seats: allowed}, browser)
	if err != nil {
		deny(w)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: chooseCookieName, Value: state, Path: "/console/ext/login", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: int(loginTTL.Seconds())})
	// Strip the consumed OAuth code from the document URL before serving a form.
	http.Redirect(w, r, "/console/ext/login/select", http.StatusSeeOther)
}

func (l *Login) SelectPage(w http.ResponseWriter, r *http.Request) {
	Headers(w)
	state, ok := uniqueCookie(r, chooseCookieName)
	if !ok {
		deny(w)
		return
	}
	browser, ok := uniqueCookie(r, loginCookieName)
	if !ok {
		deny(w)
		return
	}
	l.mu.Lock()
	entry, ok := l.pending[Hash(state)]
	l.mu.Unlock()
	now := l.Service.now()
	if !ok || entry.proof == nil || entry.browserHash != Hash(browser) || now.Before(entry.created) || !now.Before(entry.expires) {
		deny(w)
		return
	}
	seats, err := l.Service.Seats(r.Context(), *entry.proof)
	if err != nil {
		deny(w)
		return
	}
	if now = l.Service.now(); now.Before(entry.created) || !now.Before(entry.expires) {
		deny(w)
		return
	}
	filtered := make([]Snapshot, 0, len(seats))
	for _, seat := range seats {
		if entry.seats[seat.SeatID] {
			filtered = append(filtered, seat)
		}
	}
	w.Header().Set("Referrer-Policy", "same-origin")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	data := struct {
		State string
		Seats []Snapshot
	}{state, filtered}
	_ = selectionPage.Execute(w, data)
}

var selectionPage = template.Must(template.New("selection").Parse(`<!doctype html><meta charset=utf-8><title>选择本人席位</title><h1>选择本人席位</h1><form method=post action="/console/ext/login/choose"><input type=hidden name=state value="{{.State}}">{{range .Seats}}<button name=seat value="{{.SeatID}}">{{.Name}}</button>{{end}}</form>`))

func (l *Login) Choose(w http.ResponseWriter, r *http.Request) {
	Headers(w)
	if r.Method != http.MethodPost || !l.sameOrigin(r) {
		deny(w)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if err := r.ParseForm(); err != nil || len(r.PostForm) != 2 || r.URL.RawQuery != "" || len(r.PostForm["state"]) != 1 || len(r.PostForm["seat"]) != 1 {
		deny(w)
		return
	}
	attempt, ok := l.take(r, r.PostForm.Get("state"), true)
	if !ok || !attempt.seats[r.PostForm.Get("seat")] {
		deny(w)
		return
	}
	l.issue(w, r, *attempt.proof, r.PostForm.Get("seat"))
}

func (l *Login) issue(w http.ResponseWriter, r *http.Request, proof extshared.Principal, seat string) {
	snapshot, raw, err := l.Service.Issue(r.Context(), proof, seat)
	if err != nil {
		deny(w)
		return
	}
	cookie, err := SessionCookie(raw, snapshot.ExpiresAt, l.Service.now())
	if err != nil || snapshot.SeatID != seat {
		deny(w)
		return
	}
	http.SetCookie(w, cookie)
	http.SetCookie(w, &http.Cookie{Name: loginCookieName, Value: "", Path: "/console/ext/login", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: -1})
	http.SetCookie(w, &http.Cookie{Name: chooseCookieName, Value: "", Path: "/console/ext/login", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: -1})
	http.Redirect(w, r, "/console/ext/"+url.PathEscape(seat), http.StatusSeeOther)
}

// SessionCookie is shared by OAuth and the legacy trusted-message fallback.
func SessionCookie(raw string, expires, now time.Time) (*http.Cookie, error) {
	remaining := expires.Sub(now)
	if !validToken(raw) || remaining < time.Second || remaining > SessionTTL {
		return nil, ErrDenied
	}
	return &http.Cookie{Name: CookieName, Value: raw, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: int(remaining.Seconds()), Expires: expires}, nil
}

func (l *Login) Register(mux interface {
	HandleFunc(string, func(http.ResponseWriter, *http.Request))
}) {
	mux.HandleFunc("GET /console/ext/login", l.Page)
	mux.HandleFunc("POST /console/ext/login/start", l.Start)
	mux.HandleFunc("GET /console/ext/login/callback", l.Callback)
	mux.HandleFunc("POST /console/ext/login/choose", l.Choose)
	mux.HandleFunc("GET /console/ext/login/select", l.SelectPage)
}

// CookieToken rejects duplicate cookies and never falls back to a bearer header.
func CookieToken(r *http.Request) (string, bool) { return uniqueCookie(r, CookieName) }

func ValidOrigin(origin string) bool {
	u, err := url.Parse(origin)
	return err == nil && u.Scheme == "https" && u.Host != "" && u.User == nil && u.Path == "" && u.RawQuery == "" && u.Fragment == "" && !strings.ContainsAny(origin, "\r\n\t ")
}
