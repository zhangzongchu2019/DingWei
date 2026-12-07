package m8

import (
	"crypto/sha256"
	"encoding/base64"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRepoTreeAdminPageUsesEmbeddedJSAndClosedCSP(t *testing.T) {
	h := &Hub{}
	w := httptest.NewRecorder()
	h.HandleRepoTreeAdminPage(w, httptest.NewRequest("GET", "/console/repo-grants", nil))
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	body := w.Body.String()
	if strings.Contains(body, "/*REPO_TREE_ADMIN_SCRIPT*/") || !strings.Contains(body, "const endpoint = '/api/console/repo-grants'") {
		t.Fatal("embedded admin script missing")
	}
	sum := sha256.Sum256([]byte(repoTreeAdminJS))
	csp := w.Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "script-src 'sha256-"+base64.StdEncoding.EncodeToString(sum[:])+"'") || strings.Contains(csp, "unsafe-eval") || !strings.Contains(csp, "default-src 'none'") || !strings.Contains(csp, "connect-src 'self'") {
		t.Fatal("unexpected CSP", csp)
	}
	if w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("X-Content-Type-Options") != "nosniff" || w.Header().Get("Referrer-Policy") != "no-referrer" {
		t.Fatal("missing response protections", w.Header())
	}
	if strings.Contains(body, "allow-scripts") || strings.Contains(body, "PGPASSWORD") {
		t.Fatal("unexpected privileged content")
	}
}
