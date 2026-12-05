package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
)

var kbConsoleRoutes = []string{
	"GET /console/kb",
	"GET /api/console/kb-read",
	"GET /api/console/kb-fetch",
}

// F-KB-B4-01：真实 registerConsoleRoutes 注册表两侧契约。
// 默认关 ⇒ 零 KB 路由且请求走既有 404 兜底（不是 503）；开启 ⇒ 三条都在且无会话被认人中间件拒。
func TestKBRouteRegistrationSides(t *testing.T) {
	t.Run("default_off_zero_routes", func(t *testing.T) {
		t.Setenv("DW_KB_READ_ENABLED", "")
		hub := newplatHub(t)
		rec := &routeRecorder{mux: http.NewServeMux()}
		registerConsoleRoutes(rec, hub, true)
		for _, p := range rec.patterns {
			if strings.Contains(p, "/console/kb") {
				t.Errorf("KB_DEFAULT_OFF_ROUTE_REGISTERED pattern=%q", p)
			}
		}
		srv := httptest.NewServer(rec.mux)
		defer srv.Close()
		for _, path := range []string{"/console/kb", "/api/console/kb-read?q=x", "/api/console/kb-fetch?ref=main&reference=r"} {
			res, err := http.Get(srv.URL + path)
			if err != nil {
				t.Fatal(err)
			}
			res.Body.Close()
			if res.StatusCode != http.StatusNotFound {
				t.Errorf("KB_DEFAULT_OFF_FALLBACK_NOT_404 path=%s status=%d", path, res.StatusCode)
			}
		}
	})
	t.Run("enabled_three_routes_authenticated", func(t *testing.T) {
		tokenFile := filepath.Join(t.TempDir(), "kb-token")
		if err := os.WriteFile(tokenFile, []byte("isolated-test-token"), 0600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("DW_KB_READ_ENABLED", "1")
		t.Setenv("DW_KB_DATAD_ADDR", "127.0.0.1:18796")
		t.Setenv("DW_KB_DATAD_TOKEN_FILE", tokenFile)
		hub := newplatHub(t)
		rec := &routeRecorder{mux: http.NewServeMux()}
		const origin = "https://dw.szuma.net:55055"
		if err := wireNewPlatform(context.Background(), rec, hub, newPlatformConfig{publicOrigin: origin}, identity.NewMemStore(), nil); err != nil {
			t.Fatal(err)
		}
		registerConsoleRoutes(rec, hub, true)
		seen := map[string]bool{}
		for _, p := range rec.patterns {
			seen[p] = true
		}
		for _, p := range kbConsoleRoutes {
			if !seen[p] {
				t.Errorf("KB_ENABLED_ROUTE_MISSING pattern=%q", p)
			}
		}
		srv := httptest.NewServer(rec.mux)
		defer srv.Close()
		noFollow := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		for _, c := range []struct {
			path, accept string
			want         int
		}{
			{"/console/kb", "text/html,application/xhtml+xml", http.StatusFound},
			{"/api/console/kb-read?q=x", "application/json", http.StatusUnauthorized},
			{"/api/console/kb-fetch?ref=main&reference=r", "application/json", http.StatusUnauthorized},
		} {
			req, _ := http.NewRequest("GET", srv.URL+c.path, nil)
			req.Header.Set("Accept", c.accept)
			req.Header.Set("Origin", origin)
			res, err := noFollow.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			res.Body.Close()
			if res.StatusCode != c.want {
				t.Errorf("KB_ROUTE_AUTH_MISSING path=%s status=%d want=%d", c.path, res.StatusCode, c.want)
			}
		}
	})
}
