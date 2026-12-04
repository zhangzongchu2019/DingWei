package kbpoc

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type Anchor struct {
	Type       string    `json:"type"`
	Ref        string    `json:"ref,omitempty"`
	Commit     string    `json:"commit,omitempty"`
	Path       string    `json:"path,omitempty"`
	BlobID     string    `json:"blob_id,omitempty"`
	URI        string    `json:"uri,omitempty"`
	ObservedAt time.Time `json:"observed_at"`
}
type Meta struct {
	DomainLevel string    `json:"domain_level"`
	OwnerKey    string    `json:"owner_key"`
	Visibility  string    `json:"visibility"`
	Type        string    `json:"type"`
	Anchors     []Anchor  `json:"anchors"`
	Version     string    `json:"version"`
	UpdatedAt   time.Time `json:"updated_at"`
	State       string    `json:"state"`
}
type Chunk struct {
	ID       string   `json:"id"`
	Ordinal  int      `json:"ordinal"`
	Headings []string `json:"headings"`
	Text     string   `json:"text"`
	SHA256   string   `json:"sha256"`
}
type Document struct {
	Path       string  `json:"path"`
	BlobID     string  `json:"blob_id"`
	Meta       Meta    `json:"meta"`
	Projection string  `json:"projection"`
	Chunks     []Chunk `json:"chunks"`
}

// TrustedMetadata is explicit sandbox fixture/curator input, not repository
// front matter, inferred file ownership, service privileges or a query parameter.
type TrustedMetadata struct {
	Enterprise   string
	Owners       map[string]string
	Types        map[string]bool
	Documents    map[string]Meta
	OwnerDomains map[string]string
}

func MetadataKey(s Snapshot, p string) string {
	return s.RepositoryID + "\x00" + s.Ref + "\x00" + s.Commit + "\x00" + p
}

type AdmissionGate struct {
	enterprise   string
	owners       map[string]string
	types        map[string]bool
	docs         map[string]Meta
	tree         map[string]TreeEntry
	snapshot     Snapshot
	ownerDomains map[string]string
}

func NewAdmissionGate(s Snapshot, entries []TreeEntry, t TrustedMetadata) (*AdmissionGate, error) {
	if len(t.Documents) > 10000 || len(t.Owners) > 1000 || len(t.OwnerDomains) > 1000 || len(t.Types) > 100 || !stableKey.MatchString(t.Enterprise) || !fullOID.MatchString(s.Commit) || s.PolicyVersion != PolicyVersion {
		return nil, ErrAdmission
	}
	g := &AdmissionGate{enterprise: t.Enterprise, owners: map[string]string{}, types: map[string]bool{}, docs: map[string]Meta{}, tree: map[string]TreeEntry{}, snapshot: s}
	g.ownerDomains = map[string]string{}
	for k, v := range t.OwnerDomains {
		g.ownerDomains[k] = v
	}
	for k, v := range t.Owners {
		g.owners[k] = v
	}
	for k, v := range t.Types {
		g.types[k] = v
	}
	for k, v := range t.Documents {
		v.Anchors = append([]Anchor(nil), v.Anchors...)
		g.docs[k] = v
	}
	for _, e := range entries {
		g.tree[e.Path] = e
	}
	return g, nil
}
func (g *AdmissionGate) metadata(s Snapshot, e TreeEntry) (Meta, error) {
	if g == nil || s != g.snapshot || g.tree[e.Path] != e {
		return Meta{}, ErrAdmission
	}
	allowed, _ := CheckPath(s.Ref, e.Path, e.Mode)
	if !allowed {
		return Meta{}, ErrAdmission
	}
	return g.admittedMeta(s, e)
}

// classifyMeta separates structural/integrity failures (error, whole-generation
// abort) from admission rejections (closed label, per-document skip). KB-009.
func (g *AdmissionGate) classifyMeta(s Snapshot, e TreeEntry) (string, error) {
	if g == nil || s != g.snapshot || g.tree[e.Path] != e {
		return "", ErrAdmission
	}
	if allowed, _ := CheckPath(s.Ref, e.Path, e.Mode); !allowed {
		return "", ErrAdmission
	}
	if _, err := g.admittedMeta(s, e); err != nil {
		return "KBK_META", nil
	}
	return "", nil
}

func (g *AdmissionGate) admittedMeta(s Snapshot, e TreeEntry) (Meta, error) {
	m, ok := g.docs[MetadataKey(s, e.Path)]
	if !ok {
		return Meta{}, ErrAdmission
	}
	if !stableKey.MatchString(m.OwnerKey) || g.owners[m.OwnerKey] != g.enterprise || g.ownerDomains[m.OwnerKey] != m.DomainLevel || !g.types[m.Type] || !stableKey.MatchString(m.Type) || m.Version != s.Commit || !m.UpdatedAt.Equal(s.UpdatedAt) || m.State != "active" || len(m.Anchors) == 0 || len(m.Anchors) > 16 {
		return Meta{}, ErrAdmission
	}
	switch m.DomainLevel {
	case "D0", "D1", "D2", "D3":
	default:
		return Meta{}, ErrAdmission
	}
	switch m.Visibility {
	case "public", "internal", "restricted":
	default:
		return Meta{}, ErrAdmission
	}
	for _, a := range m.Anchors {
		switch a.Type {
		case "code", "artifact":
			found, ok := g.tree[a.Path]
			if !ok || a.Ref != s.Ref || a.Commit != s.Commit || !canonicalGitPath(a.Path) || a.BlobID != found.BlobID || (found.Mode != ModeFile && found.Mode != ModeExecutable) || a.URI != "" {
				return Meta{}, ErrAdmission
			}
			for _, part := range strings.Split(a.Path, "/") {
				if forbiddenSegment(part) || strings.EqualFold(part, ExcludedRawDirectory) {
					return Meta{}, ErrAdmission
				}
			}
		case "external":
			if len(a.URI) > 2048 {
				return Meta{}, ErrAdmission
			}
			u, err := url.Parse(a.URI)
			if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.User != nil || a.ObservedAt.IsZero() || a.Ref != "" || a.Commit != "" || a.Path != "" || a.BlobID != "" || unsafeURI(u) {
				return Meta{}, ErrAdmission
			}
		default:
			return Meta{}, ErrAdmission // deploy and unknown anchors fail closed
		}
	}
	m.Anchors = append([]Anchor(nil), m.Anchors...)
	return m, nil
}
func unsafeURI(u *url.URL) bool {
	for k := range u.Query() {
		switch strings.ToLower(k) {
		case "token", "secret", "password", "key", "api_key", "access_token", "authorization":
			return true
		}
	}
	return false
}

var assignmentSecret = regexp.MustCompile(`(?i)(?:password|passwd|api[_-]?key|access[_-]?token|secret|authorization|cookie)\s*[=:]\s*["']?[^\s"'<>]{1,}`)
var uriCredential = regexp.MustCompile(`[a-zA-Z][a-zA-Z0-9+.-]*://[^/\s@]+:[^/\s@]+@`)
var bearerSecret = regexp.MustCompile(`(?i)bearer\s+[a-z0-9._~+/-]{16,}`)
var opaqueClasses = []*regexp.Regexp{regexp.MustCompile(`[a-z]`), regexp.MustCompile(`[A-Z]`), regexp.MustCompile(`[0-9]`), regexp.MustCompile(`[_+/=-]`)}
var opaqueWord = regexp.MustCompile(`[A-Za-z0-9_+/=-]{24,}`)

func contentSafe(b []byte) bool {
	if len(b) == 0 || !utf8.Valid(b) || strings.ContainsRune(string(b), 0) {
		return false
	}
	s := string(b)
	for _, r := range s {
		if unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' {
			return false
		}
	}
	if strings.Contains(s, "-----BEGIN ") || assignmentSecret.Match(b) || bearerSecret.Match(b) || uriCredential.Match(b) {
		return false
	}
	for _, word := range opaqueWord.FindAllString(s, -1) {
		// Public object/digest literals are not credential-shaped on their own.
		if len(word) == 40 || len(word) == 64 {
			if _, e := hex.DecodeString(word); e == nil {
				continue
			}
		}
		classes := 0
		for _, re := range opaqueClasses {
			if re.MatchString(word) {
				classes++
			}
		}
		freq := map[rune]int{}
		for _, r := range word {
			freq[r]++
		}
		entropy := 0.0
		for _, n := range freq {
			p := float64(n) / float64(len(word))
			entropy -= p * math.Log2(p)
		}
		if classes >= 3 && entropy >= 4.0 {
			return false
		}
	}
	return true
}
func (g *AdmissionGate) Check(ctx context.Context, s Snapshot, e TreeEntry, b []byte) (Rejection, error) {
	if ctx.Err() != nil {
		return Rejection{}, ctx.Err()
	}
	if _, err := g.metadata(s, e); err != nil {
		return Rejection{"KBK_META", "metadata", PolicyVersion}, nil
	}
	if !contentSafe(b) {
		return Rejection{"KBK_CONTENT", "content", PolicyVersion}, nil
	}
	return Rejection{}, nil
}
func (g *AdmissionGate) document(ctx context.Context, s Snapshot, e TreeEntry, b []byte, maxChunk int) (Document, error) {
	m, err := g.metadata(s, e)
	if err != nil {
		return Document{}, err
	}
	rejection, err := g.Check(ctx, s, e, b)
	if err != nil || rejection.RuleID != "" {
		return Document{}, ErrAdmission
	}
	text := string(b)
	projection := "markdown"
	if path.Base(e.Path) == EvidenceManifest {
		var fields map[string]json.RawMessage
		if json.Unmarshal(b, &fields) != nil {
			return Document{}, ErrAdmission
		}
		summary := map[string]string{}
		for _, key := range []string{"title", "summary", "status", "commit"} {
			if raw, ok := fields[key]; ok {
				var v string
				if json.Unmarshal(raw, &v) != nil || len(v) > 8192 {
					return Document{}, ErrAdmission
				}
				summary[key] = v
			}
		}
		if len(summary) == 0 {
			return Document{}, ErrAdmission
		}
		raw, err := json.Marshal(summary)
		if err != nil {
			return Document{}, ErrAdmission
		}
		text = string(raw)
		projection = "manifest-summary"
	}
	chunks, err := makeChunks(g.enterprise, s, e.Path, text, maxChunk)
	if err != nil {
		return Document{}, err
	}
	return Document{Path: e.Path, BlobID: e.BlobID, Meta: m, Projection: projection, Chunks: chunks}, nil
}
func makeChunks(enterprise string, s Snapshot, p, text string, max int) ([]Chunk, error) {
	if max < 4 || max > 16384 {
		return nil, ErrLimit
	}
	chunks := []Chunk{}
	headings := []string{}
	buf := ""
	fenced := false
	flush := func() error {
		if buf == "" {
			return nil
		}
		if len(chunks) >= DefaultBudget().MaxChunks {
			return ErrLimit
		}
		sum := sha256.Sum256([]byte(buf))
		digest := hex.EncodeToString(sum[:])
		ordinal := len(chunks)
		key, _ := json.Marshal([]any{enterprise, s.RepositoryID, s.Ref, s.Commit, s.PolicyVersion, p, ordinal, digest})
		id := sha256.Sum256(key)
		chunks = append(chunks, Chunk{ID: hex.EncodeToString(id[:]), Ordinal: ordinal, Headings: append([]string(nil), headings...), Text: buf, SHA256: digest})
		buf = ""
		return nil
	}
	for _, line := range strings.SplitAfter(text, "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "```") || strings.HasPrefix(trim, "~~~") {
			fenced = !fenced
		}
		if !fenced && strings.HasPrefix(line, "#") {
			n := 0
			for n < len(line) && line[n] == '#' {
				n++
			}
			if n <= 6 && n < len(line) && line[n] == ' ' {
				if err := flush(); err != nil {
					return nil, err
				}
				if n <= len(headings) {
					headings = headings[:n-1]
				}
				title := strings.TrimSpace(line[n+1:])
				if len(title) > 512 {
					return nil, ErrLimit
				}
				headings = append(headings, title)
			}
		}
		for len(line) > 0 {
			space := max - len(buf)
			if space == 0 {
				if err := flush(); err != nil {
					return nil, err
				}
				space = max
			}
			n := len(line)
			if n > space {
				n = space
				for n > 0 && !utf8.RuneStart(line[n]) {
					n--
				}
			}
			if n == 0 {
				if err := flush(); err != nil {
					return nil, err
				}
				continue
			}
			buf += line[:n]
			line = line[n:]
			if len(buf) == max {
				if err := flush(); err != nil {
					return nil, err
				}
			}
		}
	}
	if err := flush(); err != nil {
		return nil, err
	}
	if len(chunks) == 0 {
		return nil, ErrAdmission
	}
	return chunks, nil
}
