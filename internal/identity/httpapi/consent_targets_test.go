package httpapi_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/consenttargets"
	"github.com/zhangzongchu2019/dingwei/internal/identity/httpapi"
)

type consentPolicySpy struct {
	reads, edits  int
	denials       int
	actor, tenant string
	revision      int64
	ids           []string
	err           error
}

func (s *consentPolicySpy) RecordDenied(_ context.Context, _, _, _ string) error {
	s.denials++
	return nil
}

func (s *consentPolicySpy) ReadForAdmin(_ context.Context, actor, tenant string) (consenttargets.Policy, error) {
	s.reads++
	s.actor, s.tenant = actor, tenant
	return consenttargets.Policy{Tenant: tenant, Initialized: true, Revision: 7, Targets: []consenttargets.Target{{AgentID: "private-target", FullName: "Private.ow", Available: true}}}, s.err
}
func (s *consentPolicySpy) Replace(_ context.Context, actor, tenant string, revision int64, ids []string, _ string) (consenttargets.Policy, error) {
	s.edits++
	s.actor, s.tenant, s.revision, s.ids = actor, tenant, revision, ids
	return consenttargets.Policy{Tenant: tenant, Initialized: true, Revision: revision + 1, Targets: []consenttargets.Target{}}, s.err
}
func consentCall(e *adminViewEnv, actor, bearer, method, path, body, origin string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if actor != "" {
		r.AddCookie(&http.Cookie{Name: httpapi.SessionCookie, Value: "session-" + actor})
	}
	if bearer != "-" {
		r.Header["Authorization"] = []string{bearer}
	}
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	w := httptest.NewRecorder()
	e.mux.ServeHTTP(w, r)
	return w
}

const consentPath = "/api/console/platform/consent-targets/trusted-tenant"

func TestLiveTargetsHumanAdminBoundaryBeforePolicyProjection(t *testing.T) {
	e := newAdminViewEnv(t)
	spy := &consentPolicySpy{}
	e.api.ConsentPolicies, e.api.ConsentTenant = spy, "trusted-tenant"
	for _, tc := range []struct {
		actor, bearer string
		status        int
	}{
		{"", "-", 401}, {"alice", "-", 403}, {"manager", "-", 403}, {"disabled", "-", 401}, {"mustchange", "-", 403},
		{"admin", "Bearer agent-fixture-credential", 403}, {"admin", "", 403}, {"", "Bearer agent-fixture-credential", 403},
	} {
		w := consentCall(e, tc.actor, tc.bearer, "GET", consentPath, "", "")
		if w.Code != tc.status || strings.Contains(w.Body.String(), "Private.ow") {
			t.Fatalf("nonhuman/nonadmin got policy: %s %q status=%d body=%s", tc.actor, tc.bearer, w.Code, w.Body.String())
		}
	}
	if spy.reads != 0 || spy.edits != 0 {
		t.Fatalf("rejected caller reached privileged policy projection: reads=%d edits=%d", spy.reads, spy.edits)
	}
	if spy.denials != 8 {
		t.Fatalf("early authentication or role denial was not security-audited: %d", spy.denials)
	}
	w := consentCall(e, "admin", "-", "GET", consentPath, "", "")
	if w.Code != 200 || spy.reads != 1 || spy.actor != "admin" || spy.tenant != "trusted-tenant" || !strings.Contains(w.Body.String(), `"max_targets":64`) {
		t.Fatalf("admin policy read failed: %d %s %+v", w.Code, w.Body.String(), spy)
	}
}

func TestLiveTargetsHTTPTrustedTenantOriginCASAndFixedErrors(t *testing.T) {
	e := newAdminViewEnv(t)
	spy := &consentPolicySpy{}
	e.api.ConsentPolicies, e.api.ConsentTenant, e.api.PublicOrigin = spy, "trusted-tenant", "https://console.example"
	body := `{"expected_revision":7,"agent_ids":[],"reason":"clear approved list"}`
	for _, tc := range []struct{ path, origin string }{
		{"/api/console/platform/consent-targets/other-tenant", "https://console.example"},
		{consentPath, "https://attacker.example"}, {consentPath, ""},
	} {
		w := consentCall(e, "admin", "-", "PUT", tc.path, body, tc.origin)
		if w.Code != 403 {
			t.Fatalf("scope/origin bypass: %d %s", w.Code, w.Body.String())
		}
	}
	if spy.edits != 0 {
		t.Fatal("untrusted scope or origin reached policy writes")
	}
	w := consentCall(e, "admin", "-", "PUT", consentPath, body, "https://console.example")
	if w.Code != 200 || spy.edits != 1 || spy.revision != 7 || spy.ids == nil || len(spy.ids) != 0 {
		t.Fatalf("explicit empty policy lost or wrong CAS: %d %s %+v", w.Code, w.Body.String(), spy)
	}
	for _, tc := range []struct {
		err    error
		status int
		code   string
	}{
		{consenttargets.ErrCapacity, 400, "consent_targets_full"},
		{consenttargets.ErrRevision, 409, "consent_targets_revision_changed"},
		{consenttargets.ErrForbidden, 403, "consent_targets_forbidden"},
		{errors.New("private PG failure details"), 503, "consent_targets_store_unavailable"},
	} {
		spy.err = tc.err
		w = consentCall(e, "admin", "-", "PUT", consentPath, body, "https://console.example")
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.code) || !strings.Contains(w.Body.String(), `"message":`) || strings.Contains(w.Body.String(), "private PG") {
			t.Fatalf("wrong or leaking policy failure: %d %s", w.Code, w.Body.String())
		}
	}
}

func TestLiveTargetsHTTPRejectsAmbiguousOrUnboundedEdits(t *testing.T) {
	e := newAdminViewEnv(t)
	spy := &consentPolicySpy{}
	e.api.ConsentPolicies, e.api.ConsentTenant, e.api.PublicOrigin = spy, "trusted-tenant", "https://console.example"
	for _, body := range []string{
		`null`, `[]`, `{}`, `{"expected_revision":null,"agent_ids":[]}`, `{"expected_revision":0,"agent_ids":null}`,
		`{"expected_revision":0,"agent_ids":[],"tenant_key":"other"}`,
		`{"expected_revision":0,"expected_revision":1,"agent_ids":[]}`,
		`{"expected_revision":0,"agent_ids":[],"agent_ids":["private"]}`,
		`{"expected_revision":0,"agent_ids":[]} {}`,
		`{"expected_revision":0.5,"agent_ids":[]}`,
		`{"expected_revision":0,"agent_ids":[],"reason":"` + strings.Repeat("x", 17000) + `"}`,
	} {
		w := consentCall(e, "admin", "-", "PUT", consentPath, body, "https://console.example")
		if w.Code != 400 {
			t.Fatalf("ambiguous edit accepted: %d %s", w.Code, w.Body.String())
		}
	}
	if spy.edits != 0 {
		t.Fatal("invalid requests reached policy writes")
	}
}

func TestLiveTargetsAdminReadRoleChangeIsAudited(t *testing.T) {
	e := newAdminViewEnv(t)
	spy := &consentPolicySpy{err: consenttargets.ErrForbidden}
	e.api.ConsentPolicies, e.api.ConsentTenant = spy, "trusted-tenant"
	w := consentCall(e, "admin", "-", "GET", consentPath, "", "")
	if w.Code != 403 || spy.denials != 1 || spy.reads != 1 {
		t.Fatalf("transaction role loss was not denied and audited: status=%d denials=%d reads=%d", w.Code, spy.denials, spy.reads)
	}
}
