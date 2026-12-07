package m8

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"html/template"
	"net/http"

	"github.com/zhangzongchu2019/dingwei/internal/extconsole"
	"github.com/zhangzongchu2019/dingwei/internal/identity/httpapi"
)

type externalConsoleContextKey struct{}

// This guard never invokes an internal principal resolver or user projection.
func (h *Hub) RequireExternalConsolePrincipal(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		extconsole.Headers(w)
		if h.ExternalConsole == nil || h.ExternalConsoleLogin == nil {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Header.Get("Origin") != h.ExternalConsoleLogin.Origin {
			http.Error(w, "external console denied", http.StatusForbidden)
			return
		}
		raw, ok := extconsole.CookieToken(r)
		if !ok {
			http.Error(w, "authentication required", http.StatusUnauthorized)
			return
		}
		snapshot, err := h.ExternalConsole.Resolve(r.Context(), raw, r.PathValue("seatID"))
		if err != nil {
			http.Error(w, "authentication required", http.StatusUnauthorized)
			return
		}
		ctx := context.WithValue(r.Context(), externalConsoleContextKey{}, snapshot)
		next(w, r.WithContext(ctx))
	}
}

func externalConsoleSnapshot(r *http.Request) (extconsole.Snapshot, bool) {
	s, ok := r.Context().Value(externalConsoleContextKey{}).(extconsole.Snapshot)
	return s, ok
}

func (h *Hub) HandleExternalConsoleSession(w http.ResponseWriter, r *http.Request) {
	snapshot, ok := externalConsoleSnapshot(r)
	if !ok {
		http.Error(w, "authentication required", http.StatusUnauthorized)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(snapshot)
}

//go:embed assets/lite-readonly-view.js
var externalConsoleReadOnlyScript string

var externalConsolePage = template.Must(template.New("external").Parse(`<!doctype html><meta charset=utf-8><meta name=viewport content="width=device-width,initial-scale=1"><title>本人会话</title><h1>本人会话</h1><p id=ownSeat>{{.Name}}</p><section data-lite-readonly data-seat-id="{{.SeatID}}" aria-label="本人只读终端"><p data-terminal-status role=status>终端暂未连接。只读框架，真实帧源尚未接通。</p><pre data-terminal-screen aria-label="只读终端画面"></pre></section><form method=post action="/api/console/ext/{{.SeatID}}/logout"><button>退出登录</button></form><script>{{.Script}}</script>`))

func (h *Hub) HandleExternalConsolePage(w http.ResponseWriter, r *http.Request) {
	snapshot, ok := externalConsoleSnapshot(r)
	if !ok {
		http.Error(w, "authentication required", http.StatusUnauthorized)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Referrer-Policy", "same-origin")
	// Only these compiled, non-user-controlled script bytes receive CSP permission.
	digest := sha256.Sum256([]byte(externalConsoleReadOnlyScript))
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'sha256-"+base64.StdEncoding.EncodeToString(digest[:])+"'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
	_ = externalConsolePage.Execute(w, struct {
		extconsole.Snapshot
		Script template.JS
	}{snapshot, template.JS(externalConsoleReadOnlyScript)})
}

func (h *Hub) HandleExternalConsoleLogout(w http.ResponseWriter, r *http.Request) {
	raw, ok := extconsole.CookieToken(r)
	if !ok {
		http.Error(w, "authentication required", http.StatusUnauthorized)
		return
	}
	if err := h.ExternalConsole.Revoke(r.Context(), raw, r.PathValue("seatID")); err != nil {
		http.Error(w, "authentication required", http.StatusUnauthorized)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: extconsole.CookieName, Value: "", Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: -1})
	http.Redirect(w, r, "/console/ext/login", http.StatusSeeOther)
}

func (h *Hub) RegisterExternalConsoleRoutes(mux httpapi.Mux) {
	// R53 publishes both components only after successful enabled assembly.
	// Keep the default-off registry identical to main, rather than registering
	// dormant handlers whose authentication wrapper merely returns 404.
	if h.ExternalConsole == nil || h.ExternalConsoleLogin == nil {
		return
	}
	h.ExternalConsoleLogin.Register(mux)
	mux.HandleFunc("GET /console/ext/{seatID}", h.RequireExternalConsolePrincipal(h.HandleExternalConsolePage))
	mux.HandleFunc("GET /api/console/ext/{seatID}/session", h.RequireExternalConsolePrincipal(h.HandleExternalConsoleSession))
	mux.HandleFunc("POST /api/console/ext/{seatID}/logout", h.RequireExternalConsolePrincipal(h.HandleExternalConsoleLogout))
}

func (h *Hub) externalConsoleLoginLink() string {
	if h.ExternalConsole == nil || h.ExternalConsoleLogin == nil {
		return ""
	}
	return `<p><a id="externalSeatLogin" href="/console/ext/login">飞书扫码（外部席位）</a></p>`
}
