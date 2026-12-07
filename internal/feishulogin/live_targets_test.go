package feishulogin

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/consenttargets"
	"github.com/zhangzongchu2019/dingwei/internal/extshared"
)

type livePolicyFake struct {
	p          consenttargets.Policy
	err        error
	reads      int
	onRead     func(int)
	manualID   string
	resolveErr error
}

func (s *livePolicyFake) Read(_ context.Context, tenant string) (consenttargets.Policy, error) {
	s.reads++
	if s.onRead != nil {
		s.onRead(s.reads)
	}
	p := s.p
	p.Targets = append([]consenttargets.Target{}, p.Targets...)
	return p, s.err
}
func (s *livePolicyFake) Resolve(_ context.Context, name string) (string, error) {
	if s.resolveErr != nil {
		return "", s.resolveErr
	}
	if s.err != nil {
		return "", s.err
	}
	if name == "Helper.zzc" && s.manualID != "" {
		return s.manualID, nil
	}
	for _, t := range s.p.Targets {
		if t.FullName == name && t.Available {
			return t.AgentID, nil
		}
	}
	return "", consenttargets.ErrTarget
}

func TestLiveTargetsManualIdentityStoreFailureIsTemporary(t *testing.T) {
	f, s := liveFixture(t, false)
	s.resolveErr = errors.New("identity PG unavailable")
	_, err := f.handler.Start(context.Background(), StartRequest{ShortName: "mybot", TargetAgent: "Helper.zzc"})
	if !errors.Is(err, ErrConsentPolicyUnavailable) {
		t.Fatalf("manual identity storage fault became invalid input or successful fallback: %v", err)
	}
	if f.issuer.calls != 0 {
		t.Fatal("identity store failure issued token")
	}
}

type startupPolicyTrap struct{ calls int }

func (s *startupPolicyTrap) Allowed(string) []string { s.calls++; return []string{"Stale.zzc"} }
func (s *startupPolicyTrap) Valid(context.Context, string) bool {
	s.calls++
	return true
}
func (*startupPolicyTrap) Recent(context.Context, extshared.Principal) (string, error) {
	return "", nil
}
func liveFixture(t *testing.T, initialized bool) (*connectFixture, *livePolicyFake) {
	f := newConnectFixture(t)
	s := &livePolicyFake{p: consenttargets.Policy{Tenant: "FEISHU_ID_FAKE_TEST_0a96abb33b", Initialized: initialized}, manualID: "helper-id"}
	if initialized {
		s.p.Revision = 1
		s.p.Targets = []consenttargets.Target{{AgentID: "helper-id", FullName: "Helper.zzc", Available: true}}
	}
	f.handler.live = s
	old := &startupPolicyTrap{}
	f.handler.defaults = old
	t.Cleanup(func() {
		if old.calls != 0 {
			t.Fatalf("live consent used startup policy fallback: %d calls", old.calls)
		}
	})
	return f, s
}
func liveSelection(t *testing.T, f *connectFixture) CallbackResult {
	t.Helper()
	started, err := f.handler.Start(context.Background(), StartRequest{Automatic: true, AttemptID: "outer-attempt-1"})
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(started.AuthorizationURL)
	r, err := f.handler.Callback(context.Background(), CallbackRequest{State: u.Query().Get("state"), Code: "fixture-code", AttemptID: "outer-attempt-1"})
	if err != nil || r.Selection == "" || r.Token != "" {
		t.Fatalf("live selection missing or disclosed token early: err=%v selection=%t token=%t", err, r.Selection != "", r.Token != "")
	}
	return r
}
func TestLiveTargetsUninitializedManualAndExplicitEmpty(t *testing.T) {
	f, s := liveFixture(t, false)
	w, csrf := f.getForm(t, "outer-attempt-1")
	if !strings.Contains(w.Body.String(), `name="short_name"`) {
		t.Fatal("uninitialized tenant lost manual form")
	}
	started := f.postForm(t, validConnectValues(csrf))
	state := oauthStateFromRedirect(t, started)
	r, err := f.handler.Callback(context.Background(), CallbackRequest{State: state, Code: "fixture-code", AttemptID: "outer-attempt-1"})
	if err != nil || r.Token == "" || f.issuer.calls != 1 || !f.issuer.request.Policy.Known || f.issuer.request.Policy.Initialized || f.issuer.request.Policy.TargetID != "helper-id" {
		t.Fatalf("manual flow did not retain server stable identity: %v", err)
	}
	s.p.Initialized, s.p.Revision, s.p.Targets = true, 1, nil
	w = httptest.NewRecorder()
	f.handler.ServeConnectPage(w, httptest.NewRequest("GET", "/feishu/connect", nil))
	if w.Code != 403 || strings.Contains(w.Body.String(), `name="short_name"`) {
		t.Fatalf("explicit empty fell back to manual: %d", w.Code)
	}
	f.handler.allowUnpaired = true
	f.issuer.result.Group = ""
	selection := liveSelection(t, f)
	if !selection.AllowUnpaired || len(selection.Targets) != 0 {
		t.Fatal("empty policy did not preserve only no-target branch")
	}
	r, err = f.handler.Callback(context.Background(), CallbackRequest{Selection: selection.Selection, Target: "__no_pair__", AttemptID: "outer-attempt-1"})
	if err != nil || r.Token == "" || !f.issuer.request.WithoutPair || f.issuer.request.Policy.TargetID != "" {
		t.Fatalf("empty policy blocked approved no-target branch: %v", err)
	}
}

func TestLiveTargetsStaleSelectionRequiresNewConsent(t *testing.T) {
	f, s := liveFixture(t, true)
	f.handler.allowUnpaired = true
	selection := liveSelection(t, f)
	s.p.Revision = 2
	s.p.Targets = []consenttargets.Target{{AgentID: "other-id", FullName: "Other.zzc", Available: true}}
	r, err := f.handler.Callback(context.Background(), CallbackRequest{Selection: selection.Selection, Target: "Helper.zzc", AttemptID: "outer-attempt-1"})
	if err != nil || r.Selection == "" || !r.RefreshRequired || f.issuer.calls != 0 || len(r.Targets) != 1 || r.Targets[0] != "Other.zzc" {
		t.Fatalf("stale selection was not refreshed before issuance: %v calls=%d", err, f.issuer.calls)
	}
	issued, err := f.handler.Callback(context.Background(), CallbackRequest{Selection: r.Selection, Target: "Other.zzc", AttemptID: "outer-attempt-1"})
	if err != nil || issued.Token == "" || f.issuer.calls != 1 || f.issuer.request.Policy.Revision != 2 || f.issuer.request.Policy.TargetID != "other-id" {
		t.Fatalf("fresh consent did not bind current revision and stable ID: %v", err)
	}
	if _, err = f.handler.Callback(context.Background(), CallbackRequest{Selection: r.Selection, Target: "Other.zzc"}); err == nil || f.issuer.calls != 1 {
		t.Fatal("consumed selection replay issued again")
	}
}

func TestLiveTargetsFreshIssuanceCheckIsIndependentOfSelection(t *testing.T) {
	f, s := liveFixture(t, true)
	f.handler.allowUnpaired = true
	selection := liveSelection(t, f)
	s.reads = 0
	s.onRead = func(n int) {
		if n == 2 {
			s.p.Revision = 2
			s.p.Targets = nil
		}
	}
	r, err := f.handler.Callback(context.Background(), CallbackRequest{Selection: selection.Selection, Target: "Helper.zzc", AttemptID: "outer-attempt-1"})
	if err != nil || r.Selection == "" || !r.RefreshRequired || len(r.Targets) != 0 || f.issuer.calls != 0 {
		t.Fatalf("selection-time check substituted for fresh issue check: %v calls=%d", err, f.issuer.calls)
	}
}

func TestLiveTargetsTransactionConflictRefreshesInsteadOfIssuing(t *testing.T) {
	f, s := liveFixture(t, true)
	f.handler.allowUnpaired = true
	selection := liveSelection(t, f)
	f.issuer.err = consenttargets.ErrRevision
	// Emulate the final in-transaction policy guard rejecting a race after
	// the page/selection reads. The real PG/seat fence has separate PG tests.
	r, err := f.handler.Callback(context.Background(), CallbackRequest{Selection: selection.Selection, Target: "Helper.zzc", AttemptID: "outer-attempt-1"})
	if err != nil || r.Token != "" || r.Selection == "" || !r.RefreshRequired || f.issuer.calls != 1 {
		t.Fatalf("transaction conflict failed to require fresh consent: %v", err)
	}
	s.err = errors.New("PG unavailable")
	w := httptest.NewRecorder()
	f.handler.ServeConnectPage(w, httptest.NewRequest("GET", "/feishu/connect", nil))
	if w.Code != http.StatusServiceUnavailable || strings.Contains(w.Body.String(), "Helper.zzc") {
		t.Fatalf("PG failure used stale env/list or leaked target: %d", w.Code)
	}
	if _, err = f.handler.Start(context.Background(), StartRequest{Automatic: true}); !errors.Is(err, ErrStateUnavailable) {
		t.Fatalf("PG failure became successful start: %v", err)
	}
}

func TestLiveTargetsConnectRevisionAndSameNameReplacementFailClosed(t *testing.T) {
	f, s := liveFixture(t, true)
	_, csrf := f.getForm(t, "outer-attempt-1")
	s.p.Revision = 2
	w := f.postForm(t, url.Values{"csrf_token": {csrf}, "attempt_id": {"outer-attempt-1"}})
	if w.Code != http.StatusConflict || f.oauth.exchangeCalls.Load() != 0 {
		t.Fatalf("stale connect form did not require reconfirmation: %d", w.Code)
	}
	f, s = liveFixture(t, false)
	started, err := f.handler.Start(context.Background(), StartRequest{ShortName: "mybot", TargetAgent: "Helper.zzc", AttemptID: "outer-attempt-1"})
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(started.AuthorizationURL)
	s.manualID = "replacement-id"
	r, err := f.handler.Callback(context.Background(), CallbackRequest{State: u.Query().Get("state"), Code: "fixture-code", AttemptID: "outer-attempt-1"})
	if err == nil || r.Token != "" || f.issuer.calls != 0 {
		t.Fatalf("same-name replacement inherited manual target identity: %v calls=%d", err, f.issuer.calls)
	}
}

func TestLiveTargetsEligibilityUsesCurrentIdentityNotPresence(t *testing.T) {
	f, s := liveFixture(t, true)
	f.handler.allowUnpaired = true
	s.p.Targets = append(s.p.Targets, consenttargets.Target{AgentID: "unavailable-id", FullName: "Unavailable.zzc", Available: false})
	selection := liveSelection(t, f)
	if len(selection.Targets) != 1 || selection.Targets[0] != "Helper.zzc" {
		t.Fatalf("unavailable identity became eligible or valid offline identity disappeared: %v", selection.Targets)
	}
	if _, err := f.handler.Callback(context.Background(), CallbackRequest{Selection: selection.Selection, Target: "Unavailable.zzc", AttemptID: "outer-attempt-1"}); err == nil || f.issuer.calls != 0 {
		t.Fatalf("unavailable choice issued token: err=%v calls=%d", err, f.issuer.calls)
	}
}

func TestLiveTargetsTransactionStorageFaultRemainsTemporary(t *testing.T) {
	f, _ := liveFixture(t, true)
	f.handler.allowUnpaired = true
	selection := liveSelection(t, f)
	f.issuer.err = consenttargets.ErrUnavailable
	r, err := f.handler.Callback(context.Background(), CallbackRequest{Selection: selection.Selection, Target: "Helper.zzc", AttemptID: "outer-attempt-1"})
	if !errors.Is(err, ErrConsentPolicyUnavailable) || r.Token != "" || f.issuer.calls != 1 {
		t.Fatalf("final policy store failure was not temporary: err=%v calls=%d", err, f.issuer.calls)
	}
}
