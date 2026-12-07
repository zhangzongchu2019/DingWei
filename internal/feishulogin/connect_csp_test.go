package feishulogin

import (
	"context"
	"strings"
	"testing"
)

type fixedAuthorize struct {
	fakeOAuth
	raw string
}

func (f *fixedAuthorize) AuthorizationURL(string, string) (string, error) { return f.raw, nil }

var _ = context.Background

// Browsers enforce form-action across the connect POST's 303 to Feishu; with
// 'self' alone Chromium refuses the hop (r56.1 现网实测，2026-11-09)。
func TestConnectPageCSPAllowsExactFeishuAuthorizeOrigin(t *testing.T) {
	fixture := newConnectFixture(t)
	recorder, _ := fixture.getForm(t, "outer-attempt-csp")
	csp := recorder.Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "form-action 'self' https://dw123.ai;") {
		t.Fatalf("CSP_FORM_ACTION_MISSING_FEISHU %q", csp)
	}
	for _, keep := range []string{"default-src 'none'", "frame-ancestors 'none'", "base-uri 'none'"} {
		if !strings.Contains(csp, keep) {
			t.Fatalf("CSP_DIRECTIVE_DROPPED %q in %q", keep, csp)
		}
	}
}

func TestConnectPageCSPRejectsUnusualAuthorizeOrigins(t *testing.T) {
	for _, raw := range []string{
		"http://dw123.ai/open-apis/authen/v1/authorize",
		"https://dw123.ai; script-src *",
		"https://redacted@dw123.ai/x",
		"::not a url",
	} {
		if got := authorizeOriginOf(&fixedAuthorize{raw: raw}, testRedirectURI); got != "" {
			t.Fatalf("CSP_ORIGIN_ACCEPTED %q -> %q", raw, got)
		}
	}
	if got := authorizeOriginOf(&fixedAuthorize{raw: DefaultAuthorizeURL + "?state=x"}, testRedirectURI); got != "https://dw123.ai" {
		t.Fatalf("CSP_ORIGIN_DEFAULT %q", got)
	}
	if connectPageCSPFor("") != connectPageCSP {
		t.Fatal("CSP_EMPTY_ORIGIN_NOT_SELF_ONLY")
	}
}
