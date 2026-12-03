package kbpoc

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/datad"
)

type captureAudit struct {
	mu       sync.Mutex
	entries  []QueryAudit
	fail     bool
	callback func()
}

func (a *captureAudit) AppendKnowledgeAudit(_ context.Context, e QueryAudit) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.callback != nil {
		a.callback()
	}
	if a.fail {
		return errors.New("private-backend-detail-must-not-escape")
	}
	a.entries = append(a.entries, e)
	return nil
}

type testEngine func(context.Context, string, CandidateSet) ([]EngineHit, error)

func (f testEngine) Search(ctx context.Context, q string, v CandidateSet) ([]EngineHit, error) {
	return f(ctx, q, v)
}

type k2Fixture struct {
	f                  *fixture
	b                  *Builder
	p                  *Provider
	policy             *SandboxPolicy
	audit              *captureAudit
	alpha, beta, empty context.Context
}

func k2Setup(t *testing.T, extra ...map[string]string) *k2Fixture {
	t.Helper()
	files := map[string]string{"docs/README.md": "# Intro\nneedle public answer.\n", "docs/second.md": "# Second\nneedle second answer.\n", "docs/private.md": "# Private\n" + strings.Repeat("needle ", 1000)}
	for _, values := range extra {
		for path, text := range values {
			files[path] = text
		}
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
	policy, e := NewSandboxPolicy("fixture-enterprise", "policy-k2-v1", map[string][]Grant{
		"alpha": {{"fixture-owner", "D1", "restricted"}}, "beta": {{"private-owner", "D2", "restricted"}}, "empty": {},
	})
	if e != nil {
		t.Fatal(e)
	}
	audit := &captureAudit{}
	p, e := NewProvider(b, RefMain, policy.Resolve, audit, func() time.Time { return time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC) })
	if e != nil {
		t.Fatal(e)
	}
	a, _ := policy.Bind(context.Background(), "alpha")
	bb, _ := policy.Bind(context.Background(), "beta")
	empty, _ := policy.Bind(context.Background(), "empty")
	return &k2Fixture{f, b, p, policy, audit, a, bb, empty}
}
func hidden(t *testing.T, e error) {
	t.Helper()
	if e != ErrHidden || e.Error() != "NOT_FOUND_OR_HIDDEN" {
		t.Fatalf("nonuniform hidden/notfound error: %v", e)
	}
}

func TestK2AuthorizedBeforeBodyAndScoring(t *testing.T) {
	f := k2Setup(t)
	reads := []string{}
	privateID := ""
	for id, e := range f.p.catalog.entries {
		if e.meta.OwnerKey == "private-owner" {
			privateID = id
		}
	}
	f.p.readSpy = func(id string) {
		if id == privateID {
			t.Fatal("unauthorized body read before selector")
		}
		reads = append(reads, id)
	}
	f.p.engine = testEngine(func(ctx context.Context, q string, v CandidateSet) ([]EngineHit, error) {
		for _, id := range v.IDs() {
			if id == privateID {
				t.Fatal("unauthorized source reached engine enumeration")
			}
		}
		if _, e := v.Read(privateID); e != ErrHidden {
			t.Fatal("engine arbitrary read bypassed candidate selector")
		}
		return substringEngine{}.Search(ctx, q, v)
	})
	page, e := f.p.QueryPage(f.alpha, "needle", 1, "")
	if e != nil {
		t.Fatal(e)
	}
	if len(page.Hits) != 1 || page.Hits[0].Anchor.Path == "docs/private.md" || len(reads) == 0 {
		t.Fatal("private high score changed authorized topK")
	}
	if page.Hits[0].Score > 10 {
		t.Fatal("private score leaked")
	}
	for _, a := range f.audit.entries {
		if a.Outcome == "allowed" && a.Candidates != 4 {
			t.Fatalf("audit candidates include unauthorized global count: %d", a.Candidates)
		}
	}
}
func TestK2QueryFetchAnchorsAndCompatibility(t *testing.T) {
	f := k2Setup(t)
	hits, e := f.p.Query(f.alpha, "needle", 5)
	if e != nil || len(hits) != 2 {
		t.Fatalf("query: %v %d", e, len(hits))
	}
	for _, hit := range hits {
		result, e := f.p.Fetch(f.alpha, hit.Source)
		if e != nil {
			t.Fatal(e)
		}
		a := result.Anchor
		if a.Ref != RefMain || a.Commit != f.f.snapshot.Commit || a.Repository != "fixture-repo" || a.Chunk == "" || a.SourceID == "" || a.Generation != f.p.catalog.generation || a.IndexedAt.IsZero() || result.Meta.OwnerKey != "fixture-owner" || !strings.Contains(result.Text, "needle") {
			t.Fatal("hit lost same-generation trusted metadata/anchor")
		}
		// 返回结构是拷贝，不允许客户端改slice污染下一次结果。
		result.Meta.Anchors[0].Path = "forged"
		result.Anchor.Anchors[0].Path = "forged"
		again, e := f.p.Fetch(f.alpha, hit.Source)
		if e != nil || again.Meta.Anchors[0].Path == "forged" {
			t.Fatal("returned metadata aliases catalog")
		}
	}
}
func TestK2UniformDenialAndNoDefaultPrincipal(t *testing.T) {
	f := k2Setup(t)
	for _, ctx := range []context.Context{context.Background(), f.empty} {
		hits, e := f.p.Query(ctx, "needle", 5)
		hidden(t, e)
		if hits != nil {
			t.Fatal("denial leaked hits")
		}
	}
	hits, e := f.p.Query(f.alpha, "absent text", 5)
	hidden(t, e)
	if hits != nil {
		t.Fatal("notfound leaked hits")
	}
	r, e := f.p.Fetch(f.alpha, "malformed")
	hidden(t, e)
	if r.Text != "" || r.Anchor.Path != "" {
		t.Fatal("hidden response leaked anchor/body")
	}
	if len(f.audit.entries) != 4 {
		t.Fatalf("denied request missing audit: %d", len(f.audit.entries))
	}
	for _, a := range f.audit.entries {
		if a.Outcome != "denied" || a.QueryID == "" || a.Hits != 0 || a.Candidates != 0 || len(a.Sources) != 0 || a.Reason != "not_found_or_hidden" {
			t.Fatal("denied audit leaks global content/counts")
		}
	}
}
func TestK2CursorBindsQueryPrincipalScopePolicy(t *testing.T) {
	f := k2Setup(t)
	first, e := f.p.QueryPage(f.alpha, "needle", 1, "")
	if e != nil || first.Cursor == "" {
		t.Fatal("missing first cursor", e)
	}
	second, e := f.p.QueryPage(f.alpha, "needle", 1, first.Cursor)
	if e != nil || len(second.Hits) != 1 || second.Hits[0].Anchor.SourceID == first.Hits[0].Anchor.SourceID {
		t.Fatal("paging did not advance", e)
	}
	for _, row := range []struct {
		ctx  context.Context
		q, c string
	}{{f.beta, "needle", first.Cursor}, {f.alpha, "different", first.Cursor}, {f.alpha, "needle", first.Cursor + "x"}} {
		page, e := f.p.QueryPage(row.ctx, row.q, 1, row.c)
		hidden(t, e)
		if len(page.Hits) != 0 {
			t.Fatal("invalid cursor leaked hits")
		}
	}
	if f.policy.Replace("alpha", []Grant{{"fixture-owner", "D1", "restricted"}}) != nil {
		t.Fatal("policy update")
	}
	_, e = f.p.QueryPage(f.alpha, "needle", 1, first.Cursor)
	hidden(t, e)
	// 同主体、相同字段但另一个部署/绑定注册表不具有本次身份。
	other, _ := NewSandboxPolicy("other-enterprise", "policy-k2-v1", map[string][]Grant{"alpha": {{"fixture-owner", "D1", "restricted"}}})
	ctx, _ := other.Bind(context.Background(), "alpha")
	_, e = f.p.QueryPage(ctx, "needle", 1, first.Cursor)
	hidden(t, e)
}
func TestK2FetchReauthorizesAndRevocation(t *testing.T) {
	f := k2Setup(t)
	hits, e := f.p.Query(f.alpha, "needle", 5)
	if e != nil {
		t.Fatal(e)
	}
	_, e = f.p.Fetch(f.beta, hits[0].Source)
	hidden(t, e)
	f.policy.Revoke("alpha")
	r, e := f.p.Fetch(f.alpha, hits[0].Source)
	hidden(t, e)
	if r.Text != "" {
		t.Fatal("revoked fetch leaked body")
	}
	_, e = f.p.Query(f.alpha, "needle", 5)
	hidden(t, e)
}
func TestK2AuditFailureClosedAndPolicyRace(t *testing.T) {
	f := k2Setup(t)
	hits, e := f.p.Query(f.alpha, "needle", 5)
	if e != nil {
		t.Fatal(e)
	}
	f.audit.fail = true
	result, e := f.p.Query(f.alpha, "needle", 5)
	hidden(t, e)
	if result != nil {
		t.Fatal("audit failure returned query body")
	}
	body, e := f.p.Fetch(f.alpha, hits[0].Source)
	hidden(t, e)
	if body.Text != "" {
		t.Fatal("audit failure returned fetch body")
	}
	f.audit.fail = false
	f.audit.callback = func() { f.policy.Revoke("alpha") }
	result, e = f.p.Query(f.alpha, "needle", 5)
	hidden(t, e)
	if result != nil {
		t.Fatal("revocation during audit returned body")
	}
}
func TestK2EngineSourceJoinRejectsUntrustedSource(t *testing.T) {
	f := k2Setup(t)
	privateID := ""
	for id, e := range f.p.catalog.entries {
		if e.meta.OwnerKey == "private-owner" {
			privateID = id
		}
	}
	f.p.engine = testEngine(func(context.Context, string, CandidateSet) ([]EngineHit, error) {
		return []EngineHit{{privateID, 1000}}, nil
	})
	hits, e := f.p.Query(f.alpha, "needle", 5)
	hidden(t, e)
	if hits != nil {
		t.Fatal("engine forged unauthorized source joined")
	}
}
func TestK2NoLegacyQueryOrIngestBypass(t *testing.T) {
	f := k2Setup(t)
	hidden(t, f.p.Ingest(f.alpha, datad.KBDoc{Source: "x", Content: "needle"}))
	// 旧HTTP即使配置为新provider，也没有可信沙箱context绑定，不能用coordinator替用户。
	server := datad.New(datad.Config{Store: datad.NewMemStore(), KB: f.p, Tokens: map[string]datad.Identity{"FAKE_TEST_ONLY": {Session: "coordinator-fixture", Role: "coordinator"}}})
	req := httptest.NewRequest("POST", "/v1/kb/query", strings.NewReader(`{"q":"needle"}`))
	req.Header.Set("Authorization", "Bearer FAKE_TEST_ONLY")
	out := httptest.NewRecorder()
	server.ServeHTTP(out, req)
	if out.Code < 400 || !strings.Contains(out.Body.String(), "NOT_FOUND_OR_HIDDEN") || strings.Contains(out.Body.String(), "public answer") {
		t.Fatal("legacy HTTP bypassed authorization/ingest gate")
	}
	// kb-phase1 B1(设计 §14):旧写口在 KB-002 改造完成前 MUST 关闭——任何角色一律 501,
	// 不再经 provider.Ingest 的 NOT_FOUND_OR_HIDDEN 路径;关闭不得泄露正文。
	req = httptest.NewRequest("POST", "/v1/kb/ingest", strings.NewReader(`{"source":"x","content":"needle"}`))
	req.Header.Set("Authorization", "Bearer FAKE_TEST_ONLY")
	out = httptest.NewRecorder()
	server.ServeHTTP(out, req)
	if out.Code != 501 || strings.Contains(out.Body.String(), "public answer") || strings.Contains(out.Body.String(), "needle") {
		t.Fatal("legacy ingest write path must stay closed (501) without body leakage")
	}
}
func TestK2VisibilityAndOwnerNeverDefault(t *testing.T) {
	f := k2Setup(t)
	for _, grants := range [][]Grant{{}, {{"fixture-owner", "D1", "public"}}, {{"other-owner", "D1", "restricted"}}, {{"fixture-owner", "D2", "restricted"}}} {
		if f.policy.Replace("alpha", grants) != nil {
			t.Fatal("fixture grant")
		}
		_, e := f.p.Query(f.alpha, "needle", 5)
		hidden(t, e)
	}
	if _, e := NewProvider(f.b, RefMain, nil, f.audit, time.Now); e != ErrHidden {
		t.Fatal("nil identity resolver accepted")
	}
	if _, e := NewProvider(f.b, RefMain, f.policy.Resolve, nil, time.Now); e != ErrHidden {
		t.Fatal("nil audit accepted")
	}
}
func TestK2GenerationChangeRejectsOldCatalogAndReferences(t *testing.T) {
	f := k2Setup(t)
	first, e := f.p.QueryPage(f.alpha, "needle", 1, "")
	if e != nil {
		t.Fatal(e)
	}
	// 可信内部构建更换整代，同源码但IndexedAt前进亦有不同generation digest。
	f.b.now = func() time.Time { return time.Date(2026, 11, 28, 1, 0, 0, 0, time.UTC) }
	if e = f.b.RebuildLocal(context.Background(), f.f.snapshot, f.f.reader, f.f.gate(t)); e != nil {
		t.Fatal(e)
	}
	_, e = f.p.Query(f.alpha, "needle", 5)
	hidden(t, e) // 不在cold Query自动重读全库。
	if e = f.p.RefreshVerifiedLocal(); e != nil {
		t.Fatal(e)
	}
	_, e = f.p.Fetch(f.alpha, first.Hits[0].Reference)
	hidden(t, e)
	_, e = f.p.QueryPage(f.alpha, "needle", 1, first.Cursor)
	hidden(t, e)
	if _, e = f.p.Query(f.alpha, "needle", 5); e != nil {
		t.Fatal("new generation unavailable", e)
	}
}
func TestK2SuspectGenerationNoRead(t *testing.T) {
	f := k2Setup(t)
	state, e := f.b.state()
	if e != nil {
		t.Fatal(e)
	}
	ref := state.Refs[RefMain]
	ref.State = "suspect"
	state.Refs[RefMain] = ref
	if e = f.b.publishState(state); e != nil {
		t.Fatal(e)
	}
	reads := 0
	f.p.readSpy = func(string) { reads++ }
	_, e = f.p.Query(f.alpha, "needle", 5)
	hidden(t, e)
	if reads != 0 {
		t.Fatal("suspect generation body read")
	}
}
func TestK2CatalogRejectsMissingOrCrossGenerationMeta(t *testing.T) {
	f := k2Setup(t)
	for _, cut := range []string{"owner", "version", "chunk"} {
		t.Run(cut, func(t *testing.T) {
			gen, _, e := f.b.LoadCurrent(RefMain)
			if e != nil {
				t.Fatal(e)
			}
			switch cut {
			case "owner":
				gen.Documents[0].Meta.OwnerKey = ""
			case "version":
				gen.Documents[0].Meta.Version = strings.Repeat("a", 40)
			case "chunk":
				gen.Documents[0].Chunks[0].ID = strings.Repeat("b", 64)
			}
			raw, e := marshalGeneration(gen, f.b.budget.MaxStoreBytes)
			if e != nil {
				t.Fatal(e)
			}
			id := hashValueRaw(raw)
			path := filepath.Join(f.b.root, "generations", id+".json")
			if os.WriteFile(path, raw, 0600) != nil {
				t.Fatal("fixture write")
			}
			state, _ := f.b.state()
			prior := state.Refs[RefMain]
			state.Refs[RefMain] = publishedRef{id, "active"}
			if f.b.publishState(state) != nil {
				t.Fatal("fixture publish")
			}
			hidden(t, f.p.RefreshVerifiedLocal())
			state.Refs[RefMain] = prior
			if f.b.publishState(state) != nil {
				t.Fatal("fixture restore")
			}
		})
	}
}
func hashValueRaw(raw []byte) string { // 真实generation文件摘要，不是JSON byte-array编码。
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}
func TestK2ConcurrentQueryRace(t *testing.T) {
	f := k2Setup(t)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, e := f.p.Query(f.alpha, "needle", 5); e != nil {
				t.Error(e)
			}
		}()
	}
	wg.Wait()
	if len(f.audit.entries) != 8 {
		t.Fatal("query audit missing under concurrency")
	}
}
func TestK2AuditFieldsNoBodyOrRawQuery(t *testing.T) {
	f := k2Setup(t)
	_, e := f.p.Query(f.alpha, "needle", 5)
	if e != nil {
		t.Fatal(e)
	}
	for _, a := range f.audit.entries {
		raw, _ := json.Marshal(a)
		if a.QueryID == "" || a.Principal != "alpha" || a.Enterprise != "fixture-enterprise" || a.Scope == "" || a.Ref != RefMain || a.Generation == "" || a.Outcome != "allowed" || a.At.IsZero() || a.Hits != 2 {
			t.Fatal("incomplete reliable audit")
		}
		if strings.Contains(string(raw), "public answer") || strings.Contains(string(raw), "private.md") || strings.Contains(string(raw), "needle") || strings.Contains(string(raw), "\\u0000") {
			t.Fatal("audit leaked raw query/body/private path")
		}
	}
}

func TestK2SnippetKeepsLateUnicodeMatch(t *testing.T) {
	f := k2Setup(t, map[string]string{"docs/README.md": "# Intro\n" + strings.Repeat("before ", 1000) + "late针 query answer.\n"})
	hits, e := f.p.Query(f.alpha, "late针", 5)
	if e != nil || len(hits) != 1 || !strings.Contains(hits[0].Chunk, "late针") || len([]rune(hits[0].Chunk)) > 400 {
		t.Fatal("bounded snippet lost late Unicode query match")
	}
}
