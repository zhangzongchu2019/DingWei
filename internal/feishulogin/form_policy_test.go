package feishulogin

import (
	"strings"
	"testing"
)

func TestFormRedirectPolicyValidatedOrigins(t *testing.T) {
	policy := FormRedirectPolicy(connectPageCSP, "https://dw123.ai/authorize?state=not-in-policy", "http://127.0.0.1:18999/callback?x=1")
	for _, part := range []string{"form-action 'self' https://dw123.ai http://127.0.0.1:18999;", "default-src 'none'", "frame-ancestors 'none'"} {
		if !strings.Contains(policy, part) {
			t.Fatalf("ZC_FORM_REDIRECT_ALLOWLIST missing %s: %s", part, policy)
		}
	}
	if strings.Contains(policy, "state=") || strings.Contains(policy, "?x=") {
		t.Fatal("query leaked to CSP")
	}
	for _, raw := range []string{"https://dw123.ai;script-src/", "https://*.example/", "https://user:redacted@dw123.ai", "data:text/html,x", "//dw123.ai", "https://dw123.ai'", "https://dw123.ai\n"} {
		if got := FormRedirectPolicy(connectPageCSP, raw); got != connectPageCSP {
			t.Fatalf("ZC_FORM_POLICY_UNSAFE_SOURCE %q: %s", raw, got)
		}
	}
}
