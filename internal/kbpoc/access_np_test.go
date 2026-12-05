package kbpoc

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type npIdentityFunc func(context.Context) (NPIdentity, error)

func (f npIdentityFunc) AuthenticatedNPIdentity(ctx context.Context) (NPIdentity, error) {
	return f(ctx)
}

func npStatic(id NPIdentity) NPPrincipalSource {
	return npIdentityFunc(func(context.Context) (NPIdentity, error) { return id, nil })
}

type npOwners struct {
	mu       sync.Mutex
	grants   map[string][]Grant
	revision string
	reads    []string
}

func newNPOwners(revision string, grants map[string][]Grant) *npOwners {
	o := &npOwners{grants: map[string][]Grant{}, revision: revision}
	for p, g := range grants {
		o.grants[p] = append([]Grant(nil), g...)
	}
	return o
}
func (o *npOwners) GrantsFor(_ context.Context, principal string) ([]Grant, string, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.reads = append(o.reads, principal)
	g, ok := o.grants[principal]
	if !ok {
		return nil, o.revision, nil
	}
	return append([]Grant(nil), g...), o.revision, nil
}
func (o *npOwners) replace(principal string, grants []Grant, revision string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if grants == nil {
		delete(o.grants, principal)
	} else {
		o.grants[principal] = append([]Grant(nil), grants...)
	}
	o.revision = revision
}
func (o *npOwners) bump(revision string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.revision = revision
}
func (o *npOwners) seen() []string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]string(nil), o.reads...)
}

var npPubGrant = Grant{"fixture-owner", "D1", "restricted"}
var npPrivGrant = Grant{"private-owner", "D2", "restricted"}

func npSetup(t *testing.T, ids NPPrincipalSource, owners OwnerGrantSource) (*Provider, *captureAudit, *fixture, *Builder) {
	t.Helper()
	files := map[string]string{
		"docs/README.md":  "# Intro\nneedle public answer.\n",
		"docs/private.md": "# Private\nneedle private answer.\n",
	}
	f := makeFixture(t, files)
	f.trust.Owners["private-owner"] = "fixture-enterprise"
	f.trust.OwnerDomains["private-owner"] = "D2"
	key := MetadataKey(f.snapshot, "docs/private.md")
	m := f.trust.Documents[key]
	m.OwnerKey = "private-owner"
	m.DomainLevel = "D2"
	f.trust.Documents[key] = m
	b := f.builder(t)
	if e := b.RebuildLocal(context.Background(), f.snapshot, f.reader, f.gate(t)); e != nil {
		t.Fatal(e)
	}
	audit := &captureAudit{}
	p, e := NewProvider(b, RefMain, NewNPResolveAccess("fixture-enterprise", ids, owners), audit, func() time.Time {
		return time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	})
	if e != nil {
		t.Fatal(e)
	}
	return p, audit, f, b
}

func npPrivateID(t *testing.T, p *Provider) string {
	t.Helper()
	for id, e := range p.catalog.entries {
		if e.meta.OwnerKey == "private-owner" {
			return id
		}
	}
	t.Fatal("private fixture entry missing")
	return ""
}

func TestNPMatrixRolesAndFilterFirst(t *testing.T) {
	owners := newNPOwners("rev-1", map[string][]Grant{"alice": {npPubGrant}, "bob": {npPrivGrant}})
	alice, auditA, f, b := npSetup(t, npStatic(NPIdentity{Principal: "alice"}), owners)
	privateID := npPrivateID(t, alice)
	alice.readSpy = func(id string) {
		if id == privateID {
			t.Fatal("NP filter-first violated: unauthorized body read")
		}
	}
	alice.engine = testEngine(func(ctx context.Context, q string, v CandidateSet) ([]EngineHit, error) {
		for _, id := range v.IDs() {
			if id == privateID {
				t.Fatal("NP filter-first violated: unauthorized source reached engine enumeration")
			}
		}
		return substringEngine{}.Search(ctx, q, v)
	})
	page, e := alice.QueryPage(context.Background(), "needle", 5, "")
	if e != nil || len(page.Hits) != 1 || page.Hits[0].Anchor.Path != "docs/README.md" {
		t.Fatalf("NP matrix alice must see only her granted doc: %v %+v", e, page.Hits)
	}
	bob, auditB, _, _ := npSetup(t, npStatic(NPIdentity{Principal: "bob"}), owners)
	_ = f
	_ = b
	pageB, e := bob.QueryPage(context.Background(), "needle", 5, "")
	if e != nil || len(pageB.Hits) != 1 || pageB.Hits[0].Anchor.Path != "docs/private.md" {
		t.Fatalf("NP matrix bob must see only his granted doc: %v %+v", e, pageB.Hits)
	}
	carol, auditC, _, _ := npSetup(t, npStatic(NPIdentity{Principal: "carol"}), owners)
	if _, e := carol.QueryPage(context.Background(), "needle", 5, ""); e != ErrHidden {
		t.Fatalf("NP matrix zero-grant carol must be denied: %v", e)
	}
	aliceAllowed := 0
	for _, entry := range alice.catalog.entries {
		if entry.meta.OwnerKey == "fixture-owner" {
			aliceAllowed++
		}
	}
	if aliceAllowed == 0 || len(alice.catalog.entries) <= aliceAllowed {
		t.Fatal("NP matrix fixture must contain an unauthorized entry")
	}
	for _, pair := range []struct {
		audit *captureAudit
		want  int
	}{{auditA, aliceAllowed}, {auditB, 1}} {
		pair.audit.mu.Lock()
		for _, ev := range pair.audit.entries {
			if ev.Outcome == "allowed" && ev.Candidates != pair.want {
				t.Fatalf("NP audit candidates must be post-filter count, got %d want %d", ev.Candidates, pair.want)
			}
		}
		pair.audit.mu.Unlock()
	}
	auditC.mu.Lock()
	defer auditC.mu.Unlock()
	for _, ev := range auditC.entries {
		if ev.Outcome != "denied" || ev.Candidates != 0 || len(ev.Sources) != 0 {
			t.Fatalf("NP denied audit must carry no pre-filter counts or sources: %+v", ev)
		}
	}
}

func TestNPRevocationInvalidatesCursorAndFetch(t *testing.T) {
	owners := newNPOwners("rev-1", map[string][]Grant{"alice": {npPubGrant, npPrivGrant}})
	p, audit, _, _ := npSetup(t, npStatic(NPIdentity{Principal: "alice"}), owners)
	page, e := p.QueryPage(context.Background(), "needle", 1, "")
	if e != nil || page.Cursor == "" || len(page.Hits) != 1 {
		t.Fatalf("NP setup query must page: %v %+v", e, page)
	}
	ref := page.Hits[0].Reference
	owners.replace("alice", nil, "rev-2")
	if _, e := p.QueryPage(context.Background(), "needle", 1, page.Cursor); e != ErrHidden {
		t.Fatal("NP revoked principal must not continue old cursor")
	}
	if _, e := p.Fetch(context.Background(), ref); e != ErrHidden {
		t.Fatal("NP revoked principal must not fetch old reference")
	}
	if _, e := p.QueryPage(context.Background(), "needle", 5, ""); e != ErrHidden {
		t.Fatal("NP revoked principal must be denied on fresh query")
	}
	audit.mu.Lock()
	defer audit.mu.Unlock()
	denied := 0
	for _, ev := range audit.entries {
		if ev.Outcome == "denied" {
			denied++
		}
	}
	if denied < 3 {
		t.Fatalf("NP revocation denials must be audited, got %d", denied)
	}
}

func TestNPCrossPrincipalCursorRejected(t *testing.T) {
	owners := newNPOwners("rev-1", map[string][]Grant{"alice": {npPubGrant, npPrivGrant}, "bob": {npPubGrant, npPrivGrant}})
	current := NPIdentity{Principal: "alice"}
	ids := npIdentityFunc(func(context.Context) (NPIdentity, error) { return current, nil })
	p, _, _, _ := npSetup(t, ids, owners)
	page, e := p.QueryPage(context.Background(), "needle", 1, "")
	if e != nil || page.Cursor == "" || len(page.Hits) != 1 {
		t.Fatalf("NP setup query must page: %v %+v", e, page)
	}
	current = NPIdentity{Principal: "bob"}
	if _, e := p.QueryPage(context.Background(), "needle", 1, page.Cursor); e != ErrHidden {
		t.Fatal("NP cursor must be bound to its principal: cross-principal page accepted")
	}
	if _, e := p.Fetch(context.Background(), page.Hits[0].Reference); e != ErrHidden {
		t.Fatal("NP reference must be bound to its principal: cross-principal fetch accepted")
	}
}

func TestNPRevisionChangeInvalidatesCursor(t *testing.T) {
	owners := newNPOwners("rev-1", map[string][]Grant{"alice": {npPubGrant, npPrivGrant}})
	p, _, _, _ := npSetup(t, npStatic(NPIdentity{Principal: "alice"}), owners)
	page, e := p.QueryPage(context.Background(), "needle", 1, "")
	if e != nil || page.Cursor == "" {
		t.Fatalf("NP setup query must page: %v", e)
	}
	owners.bump("rev-2")
	if _, e := p.QueryPage(context.Background(), "needle", 1, page.Cursor); e != ErrHidden {
		t.Fatal("NP policy revision change must invalidate old cursor")
	}
	if _, e := p.QueryPage(context.Background(), "needle", 5, ""); e != nil {
		t.Fatalf("NP fresh query after revision bump must still work: %v", e)
	}
}

func TestNPServiceAccountRejected(t *testing.T) {
	owners := newNPOwners("rev-1", map[string][]Grant{"svc-bot": {npPubGrant, npPrivGrant}})
	p, _, _, _ := npSetup(t, npStatic(NPIdentity{Principal: "svc-bot", ServiceAccount: true}), owners)
	if _, e := p.QueryPage(context.Background(), "needle", 5, ""); e != ErrHidden {
		t.Fatal("NP service account identity must be rejected even with grants")
	}
	for _, read := range owners.seen() {
		if read == "svc-bot" {
			t.Fatal("NP service account must be rejected before grant lookup")
		}
	}
	carol, _, _, _ := npSetup(t, npStatic(NPIdentity{Principal: "carol"}), owners)
	if _, e := carol.QueryPage(context.Background(), "needle", 5, ""); e != ErrHidden {
		t.Fatal("NP user without grants must not borrow service account grants")
	}
}

func TestNPInvalidPrincipalRejected(t *testing.T) {
	owners := newNPOwners("rev-1", map[string][]Grant{"alice": {npPubGrant}})
	for _, id := range []NPIdentity{{Principal: ""}, {Principal: "bad principal"}, {Principal: "../escape"}, {Principal: strings.Repeat("x", 200)}} {
		p, _, _, _ := npSetup(t, npStatic(id), owners)
		if _, e := p.QueryPage(context.Background(), "needle", 5, ""); e != ErrHidden {
			t.Fatalf("NP invalid principal %q must be rejected: %v", id.Principal, e)
		}
	}
	failing := npIdentityFunc(func(context.Context) (NPIdentity, error) { return NPIdentity{}, errors.New("session revoked") })
	p, _, _, _ := npSetup(t, failing, owners)
	if _, e := p.QueryPage(context.Background(), "needle", 5, ""); e != ErrHidden {
		t.Fatalf("NP identity source failure must be denied: %v", e)
	}
	bad := NewNPResolveAccess("", npStatic(NPIdentity{Principal: "alice"}), owners)
	if _, e := bad(context.Background()); e != ErrHidden {
		t.Fatal("NP empty enterprise boundary must be rejected")
	}
	bad = NewNPResolveAccess("fixture-enterprise", nil, owners)
	if _, e := bad(context.Background()); e != ErrHidden {
		t.Fatal("NP nil identity source must be rejected")
	}
}

func TestNPIdentityRevokedMidResolution(t *testing.T) {
	owners := newNPOwners("rev-1", map[string][]Grant{"alice": {npPubGrant}})
	calls := 0
	ids := npIdentityFunc(func(context.Context) (NPIdentity, error) {
		calls++
		if calls == 1 {
			return NPIdentity{Principal: "alice"}, nil
		}
		return NPIdentity{}, errors.New("revoked mid-resolution")
	})
	resolve := NewNPResolveAccess("fixture-enterprise", ids, owners)
	if _, e := resolve(context.Background()); e != ErrHidden {
		t.Fatal("NP mid-resolution identity revocation not rejected")
	}
}

func TestNPEnterpriseBoundaryMismatch(t *testing.T) {
	owners := newNPOwners("rev-1", map[string][]Grant{"alice": {npPubGrant}})
	f := makeFixture(t, map[string]string{"docs/README.md": "# Intro\nneedle public answer.\n"})
	b := f.builder(t)
	if e := b.RebuildLocal(context.Background(), f.snapshot, f.reader, f.gate(t)); e != nil {
		t.Fatal(e)
	}
	p, e := NewProvider(b, RefMain, NewNPResolveAccess("other-enterprise", npStatic(NPIdentity{Principal: "alice"}), owners), &captureAudit{}, func() time.Time {
		return time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	})
	if e != nil {
		t.Fatal(e)
	}
	if _, e := p.QueryPage(context.Background(), "needle", 5, ""); e != ErrHidden {
		t.Fatal("NP enterprise boundary mismatch must be denied")
	}
	resolve := NewNPResolveAccess("fixture-enterprise", npStatic(NPIdentity{Principal: "alice"}), owners)
	a, e := resolve(context.Background())
	if e != nil || a.Enterprise != "fixture-enterprise" || a.Principal != "alice" || a.PolicyVersion != NPAccessPolicyVersion || a.Revision != "rev-1" || len(a.Grants) != 1 {
		t.Fatalf("NP access shape wrong: %+v %v", a, e)
	}
}

func TestNPUniformDenyNoSideChannel(t *testing.T) {
	owners := newNPOwners("rev-1", map[string][]Grant{"alice": {npPubGrant}})
	carol, auditC, _, _ := npSetup(t, npStatic(NPIdentity{Principal: "carol"}), owners)
	_, e1 := carol.QueryPage(context.Background(), "needle", 5, "")
	alice, _, _, _ := npSetup(t, npStatic(NPIdentity{Principal: "alice"}), owners)
	_, e2 := alice.QueryPage(context.Background(), "nonexistent-term-xyz", 5, "")
	hidden(t, e1)
	hidden(t, e2)
	if e1.Error() != e2.Error() {
		t.Fatal("NP zero-grant and no-match denials must be indistinguishable")
	}
	if strings.Contains(e1.Error(), "docs/") || strings.Contains(e1.Error(), "private") {
		t.Fatal("NP denial leaks path or title")
	}
	auditC.mu.Lock()
	defer auditC.mu.Unlock()
	for _, ev := range auditC.entries {
		if ev.Outcome != "denied" || ev.Reason != "not_found_or_hidden" || ev.Candidates != 0 || len(ev.Sources) != 0 {
			t.Fatalf("NP denied audit side channel: %+v", ev)
		}
	}
}

func TestNPFetchRechecksAuthorization(t *testing.T) {
	owners := newNPOwners("rev-1", map[string][]Grant{"alice": {npPubGrant, npPrivGrant}})
	p, _, _, _ := npSetup(t, npStatic(NPIdentity{Principal: "alice"}), owners)
	page, e := p.QueryPage(context.Background(), "needle", 1, "")
	if e != nil || len(page.Hits) != 1 {
		t.Fatalf("NP setup query must page: %v", e)
	}
	ref := page.Hits[0].Reference
	if _, e := p.Fetch(context.Background(), ref); e != nil {
		t.Fatalf("NP granted fetch must succeed: %v", e)
	}
	owners.replace("alice", nil, "rev-2")
	if _, e := p.Fetch(context.Background(), ref); e != ErrHidden {
		t.Fatal("NP fetch must re-resolve authorization after revocation")
	}
}

func TestNPGrantsForReceivesAuthenticatedPrincipalOnly(t *testing.T) {
	owners := newNPOwners("rev-1", map[string][]Grant{"alice": {npPubGrant}, "bob": {npPrivGrant}})
	p, _, _, _ := npSetup(t, npStatic(NPIdentity{Principal: "alice"}), owners)
	if _, e := p.QueryPage(context.Background(), "needle", 5, ""); e != nil {
		t.Fatal(e)
	}
	reads := owners.seen()
	if len(reads) == 0 {
		t.Fatal("NP grant source never consulted")
	}
	for _, r := range reads {
		if r != "alice" {
			t.Fatalf("NP grant lookup must use only the authenticated principal, got %q", r)
		}
	}
}

func TestNPCrossRefCursorRejected(t *testing.T) {
	owners := newNPOwners("rev-1", map[string][]Grant{"alice": {npPubGrant, npPrivGrant}})
	alice, _, f, b := npSetup(t, npStatic(NPIdentity{Principal: "alice"}), owners)
	page, e := alice.QueryPage(context.Background(), "needle", 1, "")
	if e != nil || len(page.Hits) != 1 || page.Cursor == "" {
		t.Fatalf("NP cross-ref fixture must yield two authorized hits and a non-empty cursor: %v %+v", e, page)
	}
	page2, e := alice.QueryPage(context.Background(), "needle", 1, page.Cursor)
	if e != nil || len(page2.Hits) != 1 || page2.Hits[0].Anchor.Path == page.Hits[0].Anchor.Path {
		t.Fatalf("NP same-ref cursor positive leg must page to the second authorized hit: %v %+v", e, page2)
	}
	command(t, f.bare, "branch", "preprod", f.snapshot.Commit)
	reader2, e := NewGitReader(ReaderConfig{Sandbox: f.sandbox, Bare: f.bare, RepositoryID: "fixture-repo", Pins: map[string]string{RefPreprod: f.snapshot.Commit}})
	if e != nil {
		t.Fatal(e)
	}
	s2, e := reader2.ResolveLocal(context.Background(), RefPreprod)
	if e != nil {
		t.Fatal(e)
	}
	entries2, e := reader2.ListTree(context.Background(), s2)
	if e != nil {
		t.Fatal(e)
	}
	trust2 := TrustedMetadata{Enterprise: "fixture-enterprise", Owners: map[string]string{"fixture-owner": "fixture-enterprise"}, OwnerDomains: map[string]string{"fixture-owner": "D1"}, Types: map[string]bool{"spec": true}, Documents: map[string]Meta{}}
	for _, entry := range entries2 {
		if ok, _ := CheckPath(RefPreprod, entry.Path, entry.Mode); !ok {
			continue
		}
		trust2.Documents[MetadataKey(s2, entry.Path)] = Meta{DomainLevel: "D1", OwnerKey: "fixture-owner", Visibility: "restricted", Type: "spec", Version: s2.Commit, UpdatedAt: s2.UpdatedAt, State: "active", Anchors: []Anchor{{Type: "artifact", Ref: s2.Ref, Commit: s2.Commit, Path: entry.Path, BlobID: entry.BlobID}}}
	}
	gate2, e := NewAdmissionGate(s2, entries2, trust2)
	if e != nil {
		t.Fatal(e)
	}
	if e := b.RebuildLocal(context.Background(), s2, reader2, gate2); e != nil {
		t.Fatal(e)
	}
	preprod, e := NewProvider(b, RefPreprod, NewNPResolveAccess("fixture-enterprise", npStatic(NPIdentity{Principal: "alice"}), owners), &captureAudit{}, func() time.Time {
		return time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	})
	if e != nil {
		t.Fatal(e)
	}
	if _, e := preprod.QueryPage(context.Background(), "needle", 5, ""); e != nil {
		t.Fatalf("NP cross-ref positive leg must work: %v", e)
	}
	if _, e := preprod.QueryPage(context.Background(), "needle", 1, page.Cursor); e != ErrHidden {
		t.Fatal("NP cursor must not cross ref scope")
	}
	if _, e := preprod.Fetch(context.Background(), page.Hits[0].Reference); e != ErrHidden {
		t.Fatal("NP reference must not cross ref scope")
	}
}

func writeOwnerFile(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if e := os.WriteFile(path, []byte(content), mode); e != nil {
		t.Fatal(e)
	}
	if e := os.Chmod(path, mode); e != nil {
		t.Fatal(e)
	}
}

const npOwnerFileV1 = `{"revision":"file-r1","principals":{"alice":{"revision":"alice-r1","grants":[{"owner_key":"fixture-owner","domain":"D1","visibility":"restricted"}]}}}`

func TestNPUnknownPrincipalZeroGrants(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "owners.json")
	writeOwnerFile(t, path, npOwnerFileV1, 0600)
	owners, e := NewFileOwnerGrants(path)
	if e != nil {
		t.Fatal(e)
	}
	p, _, _, _ := npSetup(t, npStatic(NPIdentity{Principal: "mallory"}), owners)
	if _, e := p.QueryPage(context.Background(), "needle", 5, ""); e != ErrHidden {
		t.Fatal("NP unknown principal must default to zero grants")
	}
	alice, _, _, _ := npSetup(t, npStatic(NPIdentity{Principal: "alice"}), owners)
	if _, e := alice.QueryPage(context.Background(), "needle", 5, ""); e != nil {
		t.Fatalf("NP known principal positive leg must work: %v", e)
	}
}

func TestFileOwnerGrantsLooseModeRejected(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "owners.json")
	writeOwnerFile(t, path, npOwnerFileV1, 0644)
	owners, e := NewFileOwnerGrants(path)
	if e != nil {
		t.Fatal(e)
	}
	if _, _, e := owners.GrantsFor(context.Background(), "alice"); e != ErrHidden {
		t.Fatal("NP owner file with group/other permission bits must be rejected")
	}
}

func TestFileOwnerGrantsStrictMode(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "owners.json")
	writeOwnerFile(t, path, npOwnerFileV1, 0600)
	owners, e := NewFileOwnerGrants(path)
	if e != nil {
		t.Fatal(e)
	}
	grants, revision, e := owners.GrantsFor(context.Background(), "alice")
	if e != nil || len(grants) != 1 || revision != "alice-r1" {
		t.Fatalf("NP owner file mode 0600 positive leg must work: %v %v %v", grants, revision, e)
	}
	for _, mode := range []os.FileMode{0400, 0700, 0644} {
		if e := os.Remove(path); e != nil {
			t.Fatal(e)
		}
		writeOwnerFile(t, path, npOwnerFileV1, mode)
		if _, _, e := owners.GrantsFor(context.Background(), "alice"); e != ErrHidden {
			t.Fatalf("NP owner file mode %#o must fail closed (strict 0600): %v", mode, e)
		}
	}
	if e := os.Remove(path); e != nil {
		t.Fatal(e)
	}
	writeOwnerFile(t, path, npOwnerFileV1, 0600)
	if _, _, e := owners.GrantsFor(context.Background(), "alice"); e != nil {
		t.Fatalf("NP owner file restored to 0600 must work again: %v", e)
	}
}

func TestFileOwnerGrantsFreshnessAndRevocation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "owners.json")
	writeOwnerFile(t, path, npOwnerFileV1, 0600)
	owners, e := NewFileOwnerGrants(path)
	if e != nil {
		t.Fatal(e)
	}
	p, _, _, _ := npSetup(t, npStatic(NPIdentity{Principal: "alice"}), owners)
	page, e := p.QueryPage(context.Background(), "needle", 1, "")
	if e != nil || len(page.Hits) != 1 {
		t.Fatalf("NP file-source positive leg must work: %v %+v", e, page)
	}
	writeOwnerFile(t, path, `{"revision":"file-r2","principals":{"alice":{"revision":"alice-r2","grants":[]}}}`, 0600)
	grants, revision, e := owners.GrantsFor(context.Background(), "alice")
	if e != nil || len(grants) != 0 || revision != "alice-r2" {
		t.Fatalf("NP file source must re-read per call without caching: %v %v %v", grants, revision, e)
	}
	if _, e := p.Fetch(context.Background(), page.Hits[0].Reference); e != ErrHidden {
		t.Fatal("NP file-source revocation must deny fetch")
	}
	if _, e := p.QueryPage(context.Background(), "needle", 5, ""); e != ErrHidden {
		t.Fatal("NP file-source revocation must deny fresh query")
	}
}

func TestFileOwnerGrantsFailClosed(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "owners.json")
	owners, e := NewFileOwnerGrants(path)
	if e != nil {
		t.Fatal(e)
	}
	if _, _, e := owners.GrantsFor(context.Background(), "alice"); e != ErrHidden {
		t.Fatal("NP missing owner file must be rejected")
	}
	badCases := []string{
		`{bad json`,
		`{"revision":"file-r1","principals":{},"unknown_field":1}`,
		`{"revision":"file-r1","principals":{}} trailing`,
		`{"revision":"","principals":{}}`,
		`{"revision":"file-r1","principals":{"alice":{"revision":"","grants":[]}}}`,
		`{"revision":"file-r1","principals":{"alice":{"revision":"a1","grants":[{"owner_key":"fixture-owner","domain":"D9","visibility":"restricted"}]}}}`,
		`{"revision":"file-r1","principals":{"alice":{"revision":"a1","grants":[{"owner_key":"fixture-owner","domain":"D1","visibility":"world"}]}}}`,
		`{"revision":"file-r1","principals":{"alice":{"revision":"a1","grants":[{"owner_key":"bad owner","domain":"D1","visibility":"restricted"}]}}}`,
	}
	for _, content := range badCases {
		writeOwnerFile(t, path, content, 0600)
		if _, _, e := owners.GrantsFor(context.Background(), "alice"); e != ErrHidden {
			t.Fatalf("NP malformed owner file must fail closed: %s", content)
		}
	}
	writeOwnerFile(t, path, `{"revision":"file-r1","principals":{}}`+strings.Repeat(" ", ownerGrantFileMaxBytes), 0600)
	if _, _, e := owners.GrantsFor(context.Background(), "alice"); e != ErrHidden {
		t.Fatal("NP oversize owner file must be rejected")
	}
	if _, _, e := owners.GrantsFor(context.Background(), ""); e != ErrHidden {
		t.Fatal("NP empty principal must be rejected")
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, e := owners.GrantsFor(cancelled, "alice"); e != ErrHidden {
		t.Fatal("NP cancelled context must be rejected")
	}
	if _, e := NewFileOwnerGrants(""); e != ErrHidden {
		t.Fatal("NP empty owner file path must be rejected")
	}
}
