package kbpoc

// K2只提供隔离沙箱的受权适配器，不注册既有datad HTTP、Console或helper。
import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/zhangzongchu2019/dingwei/internal/datad"
)

// ErrHidden不区分不存在、无权、无匹配、引用失效或底层错误，不携正文/计数。
var ErrHidden = errors.New("NOT_FOUND_OR_HIDDEN")

// Access由构造者注入的可信沙箱解析器逐次生成；不从查询参数或Meta推导主体。
// Grants为精确owner/domain/visibility三元组，无public或owner默认值。
type Access struct {
	Enterprise    string
	Principal     string
	PolicyVersion string
	Revision      string
	Grants        []Grant
}
type Grant struct{ OwnerKey, DomainLevel, Visibility string }
type ResolveAccess func(context.Context) (Access, error)

type QueryAudit struct {
	QueryID    string    `json:"query_id"`
	Principal  string    `json:"principal"`
	Enterprise string    `json:"enterprise"`
	Operation  string    `json:"operation"`
	Scope      string    `json:"scope"`
	Ref        string    `json:"ref"`
	Generation string    `json:"generation"`
	QueryHash  string    `json:"query_hash,omitempty"`
	Candidates int       `json:"candidates"`
	Hits       int       `json:"hits"`
	Outcome    string    `json:"outcome"`
	Reason     string    `json:"reason,omitempty"`
	Sources    []string  `json:"sources"`
	At         time.Time `json:"at"`
}
type AuditSink interface {
	AppendKnowledgeAudit(context.Context, QueryAudit) error
}

type SourceAnchor struct {
	SourceID   string    `json:"source_id"`
	Repository string    `json:"repository"`
	Ref        string    `json:"ref"`
	Commit     string    `json:"commit"`
	Path       string    `json:"path"`
	Chunk      string    `json:"chunk"`
	Anchors    []Anchor  `json:"anchors"`
	IndexedAt  time.Time `json:"indexed_at"`
	Generation string    `json:"generation"`
}
type SearchHit struct {
	Reference string       `json:"reference"`
	Snippet   string       `json:"snippet"`
	Score     float64      `json:"score"`
	Meta      Meta         `json:"meta"`
	Anchor    SourceAnchor `json:"anchor"`
}
type SearchPage struct {
	Hits   []SearchHit `json:"hits"`
	Cursor string      `json:"cursor,omitempty"`
}
type FetchResult struct {
	Text   string       `json:"text"`
	Meta   Meta         `json:"meta"`
	Anchor SourceAnchor `json:"anchor"`
}

type catalogEntry struct {
	meta   Meta
	anchor SourceAnchor
}
type catalog struct {
	generation string
	entries    map[string]catalogEntry
	bodies     map[string]string
}

// CandidateSet没有全库枚举或任意Source读取面；只有先授权的IDs能进入读体/计分。
type CandidateSet struct {
	ids  []string
	read func(string) (string, error)
}

func (s CandidateSet) IDs() []string                  { return append([]string(nil), s.ids...) }
func (s CandidateSet) Read(id string) (string, error) { return s.read(id) }

type EngineHit struct {
	SourceID string
	Score    float64
}
type SearchEngine interface {
	Search(context.Context, string, CandidateSet) ([]EngineHit, error)
}
type substringEngine struct{}

func (substringEngine) Search(ctx context.Context, q string, view CandidateSet) ([]EngineHit, error) {
	out := []EngineHit{}
	for _, id := range view.IDs() {
		if ctx.Err() != nil {
			return nil, ErrHidden
		}
		text, e := view.Read(id)
		if e != nil {
			return nil, ErrHidden
		}
		n := strings.Count(strings.ToLower(text), strings.ToLower(q))
		if n > 0 {
			out = append(out, EngineHit{id, float64(n) / float64(1+len(text)/1000)})
		}
	}
	return out, nil
}

type Provider struct {
	builder *Builder
	ref     string
	resolve ResolveAccess
	audit   AuditSink
	now     func() time.Time
	key     [32]byte
	mu      sync.Mutex
	catalog catalog
	engine  SearchEngine
	readSpy func(string) // 包内正式测试：实际body读取，不是候选数量。
}

var _ datad.KBProvider = (*Provider)(nil)

func NewProvider(b *Builder, ref string, resolve ResolveAccess, audit AuditSink, now func() time.Time) (*Provider, error) {
	if b == nil || !approvedRef(ref) || resolve == nil || audit == nil || now == nil {
		return nil, ErrHidden
	}
	p := &Provider{builder: b, ref: ref, resolve: resolve, audit: audit, now: now, engine: substringEngine{}}
	if _, e := rand.Read(p.key[:]); e != nil {
		return nil, ErrHidden
	}
	// 内部初始化/构建通路加载已验证的整代；用户Query绝不调用LoadCurrent读全库正文。
	if e := p.RefreshVerifiedLocal(); e != nil {
		return nil, ErrHidden
	}
	return p, nil
}

func hashValue(v any) string {
	raw, _ := json.Marshal(v)
	s := sha256.Sum256(raw)
	return hex.EncodeToString(s[:])
}
func sameAccess(a, b Access) bool { return accessFingerprint(a) == accessFingerprint(b) }
func accessFingerprint(a Access) string {
	grants := append([]Grant(nil), a.Grants...)
	sort.Slice(grants, func(i, j int) bool { return hashValue(grants[i]) < hashValue(grants[j]) })
	return hashValue([]any{a.Enterprise, a.Principal, a.PolicyVersion, a.Revision, grants})
}
func (p *Provider) access(ctx context.Context) (Access, error) {
	a, e := p.resolve(ctx)
	if e != nil || ctx.Err() != nil || !stableKey.MatchString(a.Enterprise) || a.Enterprise != p.builder.enterprise || !stableKey.MatchString(a.Principal) || !stableKey.MatchString(a.PolicyVersion) || !stableKey.MatchString(a.Revision) || len(a.Grants) > 1000 {
		return Access{}, ErrHidden
	}
	a.Grants = append([]Grant(nil), a.Grants...)
	for _, g := range a.Grants {
		if !stableKey.MatchString(g.OwnerKey) || !validDomain(g.DomainLevel) || !validVisibility(g.Visibility) {
			return Access{}, ErrHidden
		}
	}
	return a, nil
}
func validDomain(v string) bool     { return v == "D0" || v == "D1" || v == "D2" || v == "D3" }
func validVisibility(v string) bool { return v == "public" || v == "internal" || v == "restricted" }
func permitted(a Access, m Meta) bool {
	if m.State != "active" || m.OwnerKey == "" || !validDomain(m.DomainLevel) || !validVisibility(m.Visibility) {
		return false
	}
	for _, g := range a.Grants {
		if g.OwnerKey == m.OwnerKey && g.DomainLevel == m.DomainLevel && g.Visibility == m.Visibility {
			return true
		}
	}
	return false
}

// holdGeneration串行CURRENT和整代读；跨进程沿用K1唯一writer文件锁。
// Query只读CURRENT元数据；不能在cold Query里偷偷读取/建立全库正文视图。
func (p *Provider) holdGeneration() (func(), string, error) {
	b := p.builder
	b.mu.Lock()
	f, e := b.writerLock()
	if e != nil {
		b.mu.Unlock()
		return nil, "", ErrHidden
	}
	release := func() { unlock(f); b.mu.Unlock() }
	state, e := b.state()
	if e != nil {
		release()
		return nil, "", ErrHidden
	}
	r, ok := state.Refs[p.ref]
	if !ok || r.State != "active" {
		release()
		return nil, "", ErrHidden
	}
	return release, r.ID, nil
}

// RefreshVerifiedLocal只由可信内部构建器调用，不是HTTP/工具/query自动刷新入口。
func (p *Provider) RefreshVerifiedLocal() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	release, id, e := p.holdGeneration()
	if e != nil {
		return ErrHidden
	}
	defer release()
	gen, state, e := p.builder.LoadCurrent(p.ref)
	if e != nil || state != "active" || gen.Snapshot.PolicyVersion != PolicyVersion || !fullOID.MatchString(gen.Snapshot.Commit) || gen.IndexedAt.IsZero() || gen.Snapshot.UpdatedAt.IsZero() || gen.IndexedAt.Before(gen.Snapshot.UpdatedAt) || !fullOID.MatchString(gen.Snapshot.TreeID) {
		return ErrHidden
	}
	c := catalog{generation: id, entries: map[string]catalogEntry{}, bodies: map[string]string{}}
	if len(gen.Documents) > p.builder.budget.MaxFiles {
		return ErrHidden
	}
	for _, doc := range gen.Documents {
		m := doc.Meta
		allowed, _ := CheckPath(gen.Snapshot.Ref, doc.Path, ModeFile)
		if !allowed || !fullOID.MatchString(doc.BlobID) || !stableKey.MatchString(m.OwnerKey) || !validDomain(m.DomainLevel) || !validVisibility(m.Visibility) || !stableKey.MatchString(m.Type) || m.Version != gen.Snapshot.Commit || !m.UpdatedAt.Equal(gen.Snapshot.UpdatedAt) || m.State != "active" || len(m.Anchors) == 0 || len(m.Anchors) > 16 {
			return ErrHidden
		}
		for _, a := range m.Anchors {
			switch a.Type {
			case "code", "artifact":
				if a.Ref != p.ref || a.Commit != gen.Snapshot.Commit || !canonicalGitPath(a.Path) || !fullOID.MatchString(a.BlobID) || a.URI != "" {
					return ErrHidden
				}
			case "external":
				if a.URI == "" || a.ObservedAt.IsZero() || a.ObservedAt.After(gen.IndexedAt) {
					return ErrHidden
				}
			default:
				return ErrHidden
			}
		}
		for ordinal, ch := range doc.Chunks {
			sum := sha256.Sum256([]byte(ch.Text))
			bodyHash := hex.EncodeToString(sum[:])
			expected := hashValue([]any{gen.Enterprise, gen.Snapshot.RepositoryID, gen.Snapshot.Ref, gen.Snapshot.Commit, gen.Snapshot.PolicyVersion, doc.Path, ordinal, bodyHash})
			if ch.Ordinal != ordinal || ch.ID != expected || ch.SHA256 != bodyHash || len(ch.Text) > p.builder.budget.ChunkBytes || !utf8.ValidString(ch.Text) {
				return ErrHidden
			}
			id := hashValue([]string{gen.Enterprise, gen.Snapshot.RepositoryID, p.ref, gen.Snapshot.Commit, ch.ID})
			if _, exists := c.entries[id]; exists {
				return ErrHidden
			}
			m.Anchors = append([]Anchor(nil), m.Anchors...)
			anchor := SourceAnchor{id, gen.Snapshot.RepositoryID, p.ref, gen.Snapshot.Commit, doc.Path, ch.ID, append([]Anchor(nil), m.Anchors...), gen.IndexedAt, c.generation}
			c.entries[id] = catalogEntry{m, anchor}
			c.bodies[id] = ch.Text
			if len(c.entries) > p.builder.budget.MaxChunks {
				return ErrHidden
			}
		}
	}
	p.catalog = c
	return nil
}

// BuildVerifiedLocal保留K1已验证的内部构建通路；Ingest(KBDoc)永远拒绝。
func (p *Provider) BuildVerifiedLocal(ctx context.Context, s Snapshot, r *GitReader, g *AdmissionGate) error {
	if p.builder.RebuildLocal(ctx, s, r, g) != nil {
		return ErrHidden
	}
	return p.RefreshVerifiedLocal()
}
func (p *Provider) Ingest(context.Context, datad.KBDoc) error { return ErrHidden }

func (p *Provider) view(a Access) CandidateSet {
	ids := []string{}
	allowed := map[string]bool{}
	for id, entry := range p.catalog.entries {
		if permitted(a, entry.meta) {
			ids = append(ids, id)
			allowed[id] = true
		}
	}
	sort.Strings(ids)
	return CandidateSet{ids: ids, read: func(id string) (string, error) {
		if !allowed[id] {
			return "", ErrHidden
		}
		text, ok := p.catalog.bodies[id]
		if !ok {
			return "", ErrHidden
		}
		if p.readSpy != nil {
			p.readSpy(id)
		}
		return text, nil
	}}
}

type sealed struct {
	Kind       string `json:"kind"`
	Binding    string `json:"binding"`
	Generation string `json:"generation"`
	Scope      string `json:"scope"`
	Query      string `json:"query,omitempty"`
	Position   int    `json:"position,omitempty"`
	Source     string `json:"source,omitempty"`
}

func (p *Provider) seal(s sealed) string {
	raw, _ := json.Marshal(s)
	h := hmac.New(sha256.New, p.key[:])
	h.Write(raw)
	return base64.RawURLEncoding.EncodeToString(raw) + "." + base64.RawURLEncoding.EncodeToString(h.Sum(nil))
}
func (p *Provider) unseal(token string) (sealed, error) {
	var s sealed
	if len(token) > 4096 {
		return s, ErrHidden
	}
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return s, ErrHidden
	}
	raw, e := base64.RawURLEncoding.DecodeString(parts[0])
	if e != nil {
		return s, ErrHidden
	}
	signature, e := base64.RawURLEncoding.DecodeString(parts[1])
	if e != nil {
		return s, ErrHidden
	}
	h := hmac.New(sha256.New, p.key[:])
	h.Write(raw)
	if !hmac.Equal(h.Sum(nil), signature) || json.Unmarshal(raw, &s) != nil {
		return sealed{}, ErrHidden
	}
	return s, nil
}
func (p *Provider) scope() string {
	raw, _ := json.Marshal([]string{p.builder.repository, p.ref})
	return string(raw)
}
func (p *Provider) validate(s sealed, a Access, kind string) bool {
	return s.Kind == kind && s.Binding == accessFingerprint(a) && s.Generation == p.catalog.generation && s.Scope == p.scope()
}
func cloneMeta(m Meta) Meta { m.Anchors = append([]Anchor(nil), m.Anchors...); return m }
func cloneAnchor(a SourceAnchor) SourceAnchor {
	a.Anchors = append([]Anchor(nil), a.Anchors...)
	return a
}
func (p *Provider) record(ctx context.Context, a Access, op, qhash, queryID string, candidates int, ids []string) error {
	again, e := p.access(ctx)
	if e != nil || !sameAccess(a, again) {
		return ErrHidden
	}
	event := QueryAudit{QueryID: queryID, Principal: a.Principal, Enterprise: a.Enterprise, Operation: op, Scope: p.scope(), Ref: p.ref, Generation: p.catalog.generation, QueryHash: qhash, Candidates: candidates, Hits: len(ids), Outcome: "allowed", Sources: append([]string(nil), ids...), At: p.now().UTC()}
	if event.QueryID == "" || event.At.IsZero() || p.audit.AppendKnowledgeAudit(ctx, event) != nil {
		return ErrHidden
	}
	again, e = p.access(ctx)
	if e != nil || !sameAccess(a, again) {
		return ErrHidden
	}
	return nil
}

func (p *Provider) Query(ctx context.Context, q string, topK int) ([]datad.KBHit, error) {
	page, e := p.QueryPage(ctx, q, topK, "")
	if e != nil {
		return nil, ErrHidden
	}
	hits := make([]datad.KBHit, 0, len(page.Hits))
	for _, h := range page.Hits {
		hits = append(hits, datad.KBHit{Source: h.Reference, Chunk: h.Snippet, Score: h.Score})
	}
	return hits, nil
}
func (p *Provider) QueryPage(ctx context.Context, q string, topK int, cursor string) (result SearchPage, resultErr error) {
	queryID := newAuditID()
	actor := Access{}
	defer func() {
		if resultErr != nil {
			p.denied(ctx, actor, "query", hashValue(q), queryID)
		}
	}()
	empty := SearchPage{}
	if q == "" || len(q) > 256 || !utf8.ValidString(q) {
		return empty, ErrHidden
	}
	if topK <= 0 {
		topK = 5
	}
	if topK > 20 {
		return empty, ErrHidden
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	a, e := p.access(ctx)
	if e != nil {
		return empty, ErrHidden
	}
	actor = a
	release, id, e := p.holdGeneration()
	if e != nil {
		return empty, ErrHidden
	}
	defer release()
	if p.catalog.generation != id {
		return empty, ErrHidden
	}
	qhash := hashValue(q)
	position := 0
	if cursor != "" {
		s, e := p.unseal(cursor)
		if e != nil || !p.validate(s, a, "cursor") || s.Query != qhash || s.Position < 0 || s.Position > p.builder.budget.MaxChunks {
			return empty, ErrHidden
		}
		position = s.Position
	}
	view := p.view(a)
	if len(view.ids) == 0 {
		return empty, ErrHidden
	}
	ranked, e := p.engine.Search(ctx, q, view)
	if e != nil || len(ranked) > len(view.ids) {
		return empty, ErrHidden
	}
	allowed := map[string]bool{}
	for _, id := range view.ids {
		allowed[id] = true
	}
	seen := map[string]bool{}
	for _, h := range ranked {
		entry, exists := p.catalog.entries[h.SourceID]
		if !exists || !allowed[h.SourceID] || seen[h.SourceID] || !permitted(a, entry.meta) || math.IsNaN(h.Score) || math.IsInf(h.Score, 0) || h.Score <= 0 {
			return empty, ErrHidden
		}
		seen[h.SourceID] = true
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].Score == ranked[j].Score {
			return ranked[i].SourceID < ranked[j].SourceID
		}
		return ranked[i].Score > ranked[j].Score
	})
	if position >= len(ranked) {
		return empty, ErrHidden
	}
	end := position + topK
	if end > len(ranked) {
		end = len(ranked)
	}
	page := SearchPage{Hits: []SearchHit{}}
	ids := []string{}
	for _, h := range ranked[position:end] {
		entry := p.catalog.entries[h.SourceID]
		text, e := view.Read(h.SourceID)
		if e != nil {
			return empty, ErrHidden
		}
		excerpt := []rune(text)
		lower := strings.ToLower(text)
		at := strings.Index(lower, strings.ToLower(q))
		if at < 0 {
			return empty, ErrHidden
		}
		start := utf8.RuneCountInString(lower[:at]) - 100
		if start < 0 {
			start = 0
		}
		end := start + 400
		if end > len(excerpt) {
			end = len(excerpt)
		}
		excerpt = excerpt[start:end]
		ref := p.seal(sealed{Kind: "source", Binding: accessFingerprint(a), Generation: id, Scope: p.scope(), Source: h.SourceID})
		page.Hits = append(page.Hits, SearchHit{ref, string(excerpt), h.Score, cloneMeta(entry.meta), cloneAnchor(entry.anchor)})
		ids = append(ids, h.SourceID)
	}
	if end < len(ranked) {
		page.Cursor = p.seal(sealed{Kind: "cursor", Binding: accessFingerprint(a), Generation: id, Scope: p.scope(), Query: qhash, Position: end})
	}
	if p.record(ctx, a, "query", qhash, queryID, len(view.ids), ids) != nil {
		return empty, ErrHidden
	}
	return page, nil
}
func (p *Provider) Fetch(ctx context.Context, reference string) (result FetchResult, resultErr error) {
	queryID := newAuditID()
	actor := Access{}
	defer func() {
		if resultErr != nil {
			p.denied(ctx, actor, "fetch", "", queryID)
		}
	}()
	empty := FetchResult{}
	p.mu.Lock()
	defer p.mu.Unlock()
	a, e := p.access(ctx)
	if e != nil {
		return empty, ErrHidden
	}
	actor = a
	release, id, e := p.holdGeneration()
	if e != nil {
		return empty, ErrHidden
	}
	defer release()
	if p.catalog.generation != id {
		return empty, ErrHidden
	}
	s, e := p.unseal(reference)
	if e != nil || !p.validate(s, a, "source") {
		return empty, ErrHidden
	}
	entry, ok := p.catalog.entries[s.Source]
	if !ok || !permitted(a, entry.meta) {
		return empty, ErrHidden
	}
	text, e := p.view(a).Read(s.Source)
	if e != nil {
		return empty, ErrHidden
	}
	if p.record(ctx, a, "fetch", "", queryID, 1, []string{s.Source}) != nil {
		return empty, ErrHidden
	}
	return FetchResult{text, cloneMeta(entry.meta), cloneAnchor(entry.anchor)}, nil
}

func newAuditID() string {
	var b [16]byte
	if _, e := rand.Read(b[:]); e != nil {
		return ""
	}
	return hex.EncodeToString(b[:])
}

// 拒绝只记闭集原因和已核主体，无候选/命中正文或全局计数；审计失败仍拒读。
func (p *Provider) denied(ctx context.Context, a Access, op, qhash, queryID string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	principal := "unverified"
	if stableKey.MatchString(a.Principal) {
		principal = a.Principal
	}
	if queryID == "" {
		return
	}
	_ = p.audit.AppendKnowledgeAudit(ctx, QueryAudit{QueryID: queryID, Principal: principal, Enterprise: p.builder.enterprise, Operation: op, Scope: p.scope(), Ref: p.ref, Generation: p.catalog.generation, QueryHash: qhash, Outcome: "denied", Reason: "not_found_or_hidden", At: p.now().UTC()})
}
