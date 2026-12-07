package m8

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
)

func TestDefaultRulesConsoleOnlyCurrentOwnedSeatsAndNoBodies(t *testing.T) {
	e, _, _, _ := rulesHubEnv(t)
	e.hub.Onboarding = identity.NewOnboarding(e.svc)
	call := func(actor, query string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "http://fixture/api/console/default-rules/status"+query, nil)
		r = r.WithContext(context.WithValue(r.Context(), consolePrincipalContextKey{}, actor))
		w := httptest.NewRecorder()
		e.hub.HandleDefaultRulesStatus(w, r)
		return w
	}
	if w := call("zzc", ""); w.Code != 200 || !strings.Contains(w.Body.String(), e.agID) {
		t.Fatal("DRD_CONSOLE_OWN_LIST", w.Code, w.Body)
	}
	if w := call("zzc", "?agent="+e.agID); w.Code != 200 || !strings.Contains(w.Body.String(), "fixture-rules-A") || strings.Contains(w.Body.String(), "合成完整版") {
		t.Fatal("DRD_CONSOLE_DESCRIPTOR_ONLY", w.Code, w.Body)
	}
	if w := call("foreign-owner", "?agent="+e.agID); w.Code != 404 || strings.Contains(w.Body.String(), e.agID) {
		t.Fatal("DRD_CONSOLE_FOREIGN", w.Code, w.Body)
	}
	if w := call("zzc", "?agent="+e.agID+"&agent=foreign"); w.Code != 400 {
		t.Fatal("duplicate agent accepted")
	}
	if w := call("", "?agent="+e.agID); w.Code != 401 {
		t.Fatal("unauthenticated status", w.Code)
	}
	r := httptest.NewRequest("GET", "http://fixture/console/default-rules", nil)
	w := httptest.NewRecorder()
	e.hub.HandleDefaultRulesPage(w, r)
	if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Security-Policy"), "sha256-") || strings.Contains(w.Body.String(), "/*RULES_SCRIPT*/") {
		t.Fatal("DRD_CONSOLE_CSP", w.Code)
	}
}

func TestDefaultRulesManagementHasAuthenticatedActorAndStrictGitOnlyInputs(t *testing.T) {
	e, _, _, _ := rulesHubEnv(t)
	e.hub.Onboarding = identity.NewOnboarding(e.svc)
	e.hub.DefaultRulesGitDir = "/synthetic-nonexistent-git"
	call := func(actor string, body any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(body)
		r := httptest.NewRequest("POST", "http://fixture/api/console/default-rules", strings.NewReader(string(raw)))
		r = r.WithContext(context.WithValue(r.Context(), consolePrincipalContextKey{}, actor))
		w := httptest.NewRecorder()
		e.hub.HandleDefaultRulesManagement(w, r)
		return w
	}
	body := map[string]any{"operation": "publish", "scope": "platform", "version": "fixture", "source_commit": strings.Repeat("f", 40), "expected_seq": "0", "approval_ref": "fixture"}
	if w := call("not-admin", body); w.Code != 403 {
		t.Fatal("DRD_PUBLISHER_CHECK_BEFORE_GIT", w.Code, w.Body)
	}
	for _, key := range []string{"actor", "repository", "files", "url"} {
		b := map[string]any{}
		for k, v := range body {
			b[k] = v
		}
		b[key] = "private-input-not-accepted"
		if w := call("zzc", b); w.Code != 400 || strings.Contains(w.Body.String(), "private-input") {
			t.Fatal("DRD_NO_SOURCE_BODY_OR_PATH", key, w.Code, w.Body)
		}
	}
	if w := call("", body); w.Code != 403 {
		t.Fatal("missing actor published", w.Code)
	}
}
