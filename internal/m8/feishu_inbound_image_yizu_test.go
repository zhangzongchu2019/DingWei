package m8

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/model"
)

// yizuBindingSpy counts every durable binding-store call so the identity PEP
// can assert zero binding operations when the Hub proof gate fails. The marker
// domain is identity per the gate convention even though the test lives in m8.
type yizuBindingSpy struct {
	*identity.PGStore
	mu    sync.Mutex
	calls int
}

func (s *yizuBindingSpy) count() { s.mu.Lock(); s.calls++; s.mu.Unlock() }
func (s *yizuBindingSpy) reset() { s.mu.Lock(); s.calls = 0; s.mu.Unlock() }
func (s *yizuBindingSpy) n() int { s.mu.Lock(); defer s.mu.Unlock(); return s.calls }

func (s *yizuBindingSpy) AcceptMediaBinding(ctx context.Context, b identity.MediaBinding, now time.Time) (bool, error) {
	s.count()
	return s.PGStore.AcceptMediaBinding(ctx, b, now)
}
func (s *yizuBindingSpy) CompleteMediaBinding(ctx context.Context, id string, a identity.MediaAsset, now time.Time) error {
	s.count()
	return s.PGStore.CompleteMediaBinding(ctx, id, a, now)
}
func (s *yizuBindingSpy) MarkMediaDispatched(ctx context.Context, id, d string, now time.Time) error {
	s.count()
	return s.PGStore.MarkMediaDispatched(ctx, id, d, now)
}
func (s *yizuBindingSpy) MarkMediaTerminal(ctx context.Context, id, st string, now time.Time) error {
	s.count()
	return s.PGStore.MarkMediaTerminal(ctx, id, st, now)
}
func (s *yizuBindingSpy) MediaBindingByMessage(ctx context.Context, bot, msg, key string) (*identity.MediaBinding, error) {
	s.count()
	return s.PGStore.MediaBindingByMessage(ctx, bot, msg, key)
}
func (s *yizuBindingSpy) MediaBindingByDelivery(ctx context.Context, d string) (*identity.MediaBinding, error) {
	s.count()
	return s.PGStore.MediaBindingByDelivery(ctx, d)
}
func (s *yizuBindingSpy) RecoverableMediaBindings(ctx context.Context, now time.Time, limit int) ([]identity.MediaBinding, error) {
	s.count()
	return s.PGStore.RecoverableMediaBindings(ctx, now, limit)
}

func yizuImgSpy(t *testing.T) (*imgRig, *yizuBindingSpy) {
	t.Helper()
	r := imgFixture(t)
	spy := &yizuBindingSpy{PGStore: r.s}
	r.e.svc.Store = spy
	return r, spy
}

// yizuBadProofMsg keeps a recognized single-image personal message but breaks
// the adapter-verified proof (content digest mismatch), so feishuImageProof fails.
func yizuBadProofMsg(r *imgRig, id, key string) model.Message {
	m := r.imageMsg(id, key)
	// A structurally valid 64-hex digest that does not match the content: the
	// proof fails on digest mismatch (not length), so a removed gate reaches a
	// real binding call (spy>0) rather than a binding validation error.
	m.FeishuAccount.ContentSHA = strings.Repeat("cd", 32)
	return m
}

// YIZU_PEP_BEFORE_RESOLVE(identity)
func TestYizuFeishuImageProofPEPBeforeResolve(t *testing.T) {
	r, spy := yizuImgSpy(t)
	msg := yizuBadProofMsg(r, "om_FFX", "img_v2_pep")
	spy.reset()
	res := r.dispatch(msg)
	if spy.n() != 0 {
		t.Fatalf("PROOF_PEP_BINDING_CALLS_BEFORE_GATE %d want0", spy.n())
	}
	if !res.Matched || res.Reply != feishuImageRefuseIdentity {
		t.Fatalf("PROOF_PEP_DENY_SHAPE %+v", res)
	}
}

// YIZU_DENY_NOT_EMPTY_SET(identity)
func TestYizuFeishuImageProofDenyNotEmptySet(t *testing.T) {
	r, spy := yizuImgSpy(t)
	res := r.dispatch(yizuBadProofMsg(r, "om_FFFF", "img_v2_deny"))
	// Proof failure is an explicit refusal, never a silent empty success that
	// would fall through to the ordinary text/LLM route.
	if !res.Matched || res.Reply != feishuImageRefuseIdentity {
		t.Fatalf("PROOF_DENY_NOT_EXPLICIT %+v", res)
	}
	if res.Reply == "" {
		t.Fatal("PROOF_DENY_EMPTY_SUCCESS")
	}
	if spy.n() != 0 {
		t.Fatalf("PROOF_DENY_BINDING_CALLS %d want0", spy.n())
	}
}

// YIZU_EXISTENCE_INDISTINGUISHABLE(identity)
func TestYizuFeishuImageProofExistenceIndistinguishable(t *testing.T) {
	r, spy := yizuImgSpy(t)
	// Seed a binding that exists for (bot, om_FAKE7, img_v2_exist).
	b := identity.MediaBinding{
		ID: identity.ContactRandom(), BotChannelID: "devplatform", MessageID: "om_FAKE7",
		ImageKey: "img_v2_exist", Tenant: "tenant", SenderOpenID: "ou_FAKE4", AppID: "app",
		ContentSHA: strings.Repeat("ab", 32), Expires: r.now.Add(time.Hour),
	}
	if _, err := r.s.AcceptMediaBinding(r.e.ctx, b, r.now); err != nil {
		t.Fatal(err)
	}

	// Case A: binding exists but the proof fails (tampered/foreign identity).
	spy.reset()
	resA := r.dispatch(yizuBadProofMsg(r, "om_FAKE7", "img_v2_exist"))
	callsA := spy.n()
	// Case B: no binding at all, proof fails.
	spy.reset()
	resB := r.dispatch(yizuBadProofMsg(r, "om_FAKE06", "img_v2_absent"))
	callsB := spy.n()

	if resA != resB {
		t.Fatalf("PROOF_EXISTENCE_SHAPE_DIFFERS %+v %+v", resA, resB)
	}
	if resA.Reply != feishuImageRefuseIdentity {
		t.Fatalf("PROOF_EXISTENCE_NOT_DENY %+v", resA)
	}
	if callsA != 0 || callsB != 0 {
		t.Fatalf("PROOF_EXISTENCE_BINDING_CALLS %d/%d want0", callsA, callsB)
	}
}

// YIZU_MINIMAL_DENY_AUDIT(identity)
func TestYizuFeishuImageProofMinimalDenyAudit(t *testing.T) {
	r, spy := yizuImgSpy(t)
	type denyRec struct {
		At     time.Time
		Domain string
		Reason string
	}
	var deny []denyRec
	r.e.hub.FeishuImageOnDeny = func(at time.Time, domain, reason string) {
		deny = append(deny, denyRec{at, domain, reason})
	}
	res := r.dispatch(yizuBadProofMsg(r, "om_FAKE3", "img_v2_audit"))
	if res.Reply != feishuImageRefuseIdentity {
		t.Fatalf("PROOF_AUDIT_DENY_SHAPE %+v", res)
	}
	if len(deny) != 1 {
		t.Fatalf("PROOF_MINIMAL_DENY_AUDIT_MISSING n=%d", len(deny))
	}
	d := deny[0]
	if d.Domain != "identity" || d.Reason != "feishu_image_proof" || !d.At.Equal(r.now) {
		t.Fatalf("PROOF_MINIMAL_DENY_AUDIT_SHAPE %+v", d)
	}
	raw, _ := json.Marshal(d)
	for _, secret := range []string{"img_v2_audit", "om_FAKE3", "img_v2", "image_key", "ou_FAKE4", strings.Repeat("cd", 32)} {
		if strings.Contains(string(raw), secret) {
			t.Fatalf("PROOF_AUDIT_LEAK %s in %s", secret, raw)
		}
	}
	if spy.n() != 0 {
		t.Fatalf("PROOF_AUDIT_BINDING_CALLS %d want0", spy.n())
	}
}
