package kbpoc

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
)

type Budget struct {
	MaxFiles       int
	MaxFileBytes   int64
	MaxTotalBytes  int64
	MaxChunks      int
	ChunkBytes     int
	Timeout        time.Duration
	MaxGenerations int
	MaxStoreBytes  int64
}

func DefaultBudget() Budget {
	return Budget{10000, 2 << 20, 128 << 20, 20000, 16384, 60 * time.Second, 16, 512 << 20}
}
func (b Budget) valid() bool {
	d := DefaultBudget()
	return b.MaxFiles > 0 && b.MaxFiles <= d.MaxFiles && b.MaxFileBytes > 0 && b.MaxFileBytes <= d.MaxFileBytes && b.MaxTotalBytes > 0 && b.MaxTotalBytes <= d.MaxTotalBytes && b.MaxChunks > 0 && b.MaxChunks <= d.MaxChunks && b.ChunkBytes >= 4 && b.ChunkBytes <= d.ChunkBytes && b.Timeout > 0 && b.Timeout <= d.Timeout && b.MaxGenerations > 0 && b.MaxGenerations <= d.MaxGenerations && b.MaxStoreBytes > 0 && b.MaxStoreBytes <= d.MaxStoreBytes
}

type Stats struct {
	TreeEntries int            `json:"tree_entries"`
	Candidates  int            `json:"candidates"`
	Excluded    int            `json:"excluded"`
	Rejected    int            `json:"rejected"`
	Rejections  map[string]int `json:"rejections,omitempty"`
	Bytes       int64          `json:"bytes"`
	Chunks      int            `json:"chunks"`
}

// KB-009: admission rejections are skipped per document and counted under a
// closed label set; system/integrity failures still abort the whole generation.
var rejectionLabels = map[string]bool{"KBK_META": true, "KBK_CONTENT": true}

func (s *Stats) countRejection(rule string) error {
	if !rejectionLabels[rule] {
		return ErrAdmission
	}
	if s.Rejections == nil {
		s.Rejections = map[string]int{}
	}
	s.Rejections[rule]++
	s.Rejected++
	return nil
}

// KB-009 anti-poison guard thresholds are constants, never caller parameters.
const (
	guardMaxRejectPercent = 80
	guardMinPassPercent   = 50
)

var ErrGuard = errors.New("KBK_GUARD")

func (b *Builder) poisonGuard(s Snapshot, state publishedState, gen *Generation) error {
	if gen.Stats.Candidates > 0 && gen.Stats.Rejected*100 > gen.Stats.Candidates*guardMaxRejectPercent {
		return fmt.Errorf("%w:reject_ratio", ErrGuard)
	}
	prior, ok := state.Refs[s.Ref]
	if !ok || prior.ID == "" {
		return nil
	}
	raw, e := readSmall(filepath.Join(b.root, "generations", prior.ID+".json"), b.budget.MaxStoreBytes)
	if e != nil {
		return ErrSource
	}
	var prev Generation
	if json.Unmarshal(raw, &prev) != nil {
		return ErrSource
	}
	prevPass := len(prev.Documents)
	if prevPass > 0 && len(gen.Documents)*100 < prevPass*guardMinPassPercent {
		return fmt.Errorf("%w:pass_drop", ErrGuard)
	}
	return nil
}
type Generation struct {
	Enterprise string     `json:"enterprise"`
	Snapshot   Snapshot   `json:"snapshot"`
	IndexedAt  time.Time  `json:"indexed_at"`
	Documents  []Document `json:"documents"`
	Stats      Stats      `json:"stats"`
}
type publishedRef struct {
	ID    string `json:"id"`
	State string `json:"state"`
}
type publishedState struct {
	Enterprise   string                  `json:"enterprise"`
	RepositoryID string                  `json:"repository_id"`
	Refs         map[string]publishedRef `json:"refs"`
}
type Builder struct {
	root, sandbox, enterprise, repository string
	budget                                Budget
	now                                   func() time.Time
	mu                                    sync.Mutex
	fault                                 func(string) error
}

func NewBuilder(sandbox, root, enterprise, repository string, budget Budget, now func() time.Time) (*Builder, error) {
	if !budget.valid() || enterprise == "" || repository == "" || now == nil || privateWithin(sandbox, root) != nil {
		return nil, ErrAdmission
	}
	for _, name := range []string{"generations", "stages"} {
		p := filepath.Join(root, name)
		if e := os.Mkdir(p, 0700); e != nil && !errors.Is(e, os.ErrExist) {
			return nil, ErrSource
		}
		if privateWithin(sandbox, p) != nil {
			return nil, ErrSource
		}
	}
	return &Builder{root: root, sandbox: sandbox, enterprise: enterprise, repository: repository, budget: budget, now: now}, nil
}
func (b *Builder) writerLock() (*os.File, error) {
	if privateWithin(b.sandbox, b.root) != nil || privateWithin(b.sandbox, filepath.Join(b.root, "generations")) != nil || privateWithin(b.sandbox, filepath.Join(b.root, "stages")) != nil {
		return nil, ErrSource
	}
	p := filepath.Join(b.root, "writer.lock")
	if st, e := os.Lstat(p); e == nil && (!st.Mode().IsRegular() || st.Mode()&os.ModeSymlink != 0) {
		return nil, ErrSource
	}
	f, e := os.OpenFile(p, os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0600)
	if e != nil {
		return nil, ErrSource
	}
	if syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		f.Close()
		return nil, ErrSource
	}
	return f, nil
}
func unlock(f *os.File) { syscall.Flock(int(f.Fd()), syscall.LOCK_UN); f.Close() }
func readSmall(p string, n int64) ([]byte, error) {
	f, e := os.OpenFile(p, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() || st.Size() > n {
		return nil, ErrLimit
	}
	out := make([]byte, st.Size())
	_, e = f.ReadAt(out, 0)
	if len(out) == 0 && e != nil {
		return nil, ErrSource
	}
	return out, e
}
func (b *Builder) state() (publishedState, error) {
	state := publishedState{Enterprise: b.enterprise, RepositoryID: b.repository, Refs: map[string]publishedRef{}}
	raw, e := readSmall(filepath.Join(b.root, "CURRENT.json"), 1<<20)
	if errors.Is(e, os.ErrNotExist) {
		return state, nil
	}
	if e != nil || json.Unmarshal(raw, &state) != nil || state.Enterprise != b.enterprise || state.RepositoryID != b.repository || state.Refs == nil || len(state.Refs) > 4 {
		return publishedState{}, ErrSource
	}
	for ref, v := range state.Refs {
		if !approvedRef(ref) || !digestID(v.ID) || (v.State != "active" && v.State != "suspect") {
			return publishedState{}, ErrSource
		}
	}
	return state, nil
}
func digestID(s string) bool {
	if len(s) != 64 {
		return false
	}
	_, e := hex.DecodeString(s)
	return e == nil
}
func syncDir(p string) error {
	f, e := os.Open(p)
	if e != nil {
		return ErrSource
	}
	defer f.Close()
	return f.Sync()
}
func (b *Builder) publishState(s publishedState) error {
	raw, e := json.Marshal(s)
	if e != nil {
		return ErrSource
	}
	f, e := os.CreateTemp(b.root, ".state-")
	if e != nil {
		return ErrSource
	}
	p := f.Name()
	defer os.Remove(p)
	if b.checkpoint("state_temp_created") != nil {
		f.Close()
		return ErrSource
	}
	if _, e = f.Write(raw); e == nil {
		e = f.Sync()
	}
	closeErr := f.Close()
	if e != nil || closeErr != nil {
		return ErrSource
	}
	if e = os.Rename(p, filepath.Join(b.root, "CURRENT.json")); e != nil {
		return ErrSource
	}
	return syncDir(b.root)
}
func (b *Builder) checkpoint(name string) error {
	if b.fault != nil {
		return b.fault(name)
	}
	return nil
}

// MarkSuspect flags the current generation of a ref whose source became
// unreadable or deleted; it never publishes an empty replacement.
func (b *Builder) MarkSuspect(ref string) error {
	if !approvedRef(ref) {
		return ErrSource
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	lock, e := b.writerLock()
	if e != nil {
		return e
	}
	defer unlock(lock)
	state, e := b.state()
	if e != nil {
		return e
	}
	prior, ok := state.Refs[ref]
	if !ok || prior.State == "suspect" {
		return nil
	}
	prior.State = "suspect"
	state.Refs[ref] = prior
	return b.publishState(state)
}
func (b *Builder) RebuildLocal(parent context.Context, s Snapshot, reader LocalGitReader, gate ContentGate) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	lock, e := b.writerLock()
	if e != nil {
		return e
	}
	defer unlock(lock)
	state, e := b.state()
	if e != nil {
		return e
	}
	stale, e := os.ReadDir(filepath.Join(b.root, "stages"))
	if e != nil || len(stale) > b.budget.MaxGenerations {
		return ErrSource
	}
	for _, entry := range stale {
		if !entry.IsDir() || !strings.HasPrefix(entry.Name(), "build-") {
			return ErrSource
		}
		if os.RemoveAll(filepath.Join(b.root, "stages", entry.Name())) != nil {
			return ErrSource
		}
	}
	if prior, ok := state.Refs[s.Ref]; ok {
		prior.State = "suspect"
		state.Refs[s.Ref] = prior
		if b.publishState(state) != nil {
			return ErrSource
		}
	}
	ctx, cancel := context.WithTimeout(parent, b.budget.Timeout)
	defer cancel()
	realReader, readerOK := reader.(*GitReader)
	g, ok := gate.(*AdmissionGate)
	if !ok || g == nil || !readerOK || realReader == nil || s.RepositoryID != b.repository || g.enterprise != b.enterprise || s.PolicyVersion != PolicyVersion {
		return ErrAdmission
	}
	resolved, e := reader.ResolveLocal(ctx, s.Ref)
	if e != nil || resolved != s {
		return ErrSource
	}
	entries, e := reader.ListTree(ctx, s)
	if e != nil {
		return e
	}
	gen := Generation{Enterprise: b.enterprise, Snapshot: s, IndexedAt: b.now().UTC(), Documents: []Document{}, Stats: Stats{TreeEntries: len(entries)}}
	if gen.IndexedAt.IsZero() || gen.IndexedAt.Before(s.UpdatedAt) {
		return ErrAdmission
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Path < entries[j].Path })
	for _, entry := range entries {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if allowed, _ := CheckPath(s.Ref, entry.Path, entry.Mode); !allowed {
			gen.Stats.Excluded++
			continue
		}
		gen.Stats.Candidates++
		if gen.Stats.Candidates > b.budget.MaxFiles || entry.Size < 0 || entry.Size > b.budget.MaxFileBytes || entry.Size > b.budget.MaxTotalBytes-gen.Stats.Bytes {
			return ErrLimit
		}
		// Trusted Meta is checked before the first body read; no fabricated owner/public defaults.
		rule, e := g.classifyMeta(s, entry)
		if e != nil {
			return ErrAdmission
		}
		if rule != "" {
			if e = gen.Stats.countRejection(rule); e != nil {
				return e
			}
			continue
		}
		body, e := reader.ReadBlob(ctx, s, entry, b.budget.MaxFileBytes)
		if e != nil {
			return e
		}
		if int64(len(body)) != entry.Size {
			return ErrSource
		}
		rejection, e := g.Check(ctx, s, entry, body)
		if e != nil {
			return e
		}
		if rejection.RuleID != "" {
			if e = gen.Stats.countRejection(rejection.RuleID); e != nil {
				return e
			}
			continue
		}
		doc, e := g.document(ctx, s, entry, body, b.budget.ChunkBytes)
		if e != nil {
			return e
		}
		for _, a := range doc.Meta.Anchors {
			if a.ObservedAt.After(gen.IndexedAt) {
				return ErrAdmission
			}
		}
		gen.Stats.Bytes += int64(len(body))
		gen.Stats.Chunks += len(doc.Chunks)
		if gen.Stats.Chunks > b.budget.MaxChunks {
			return ErrLimit
		}
		gen.Documents = append(gen.Documents, doc)
	}
	if len(entries) > 200000 {
		return ErrLimit
	}
	if e := b.poisonGuard(s, state, &gen); e != nil {
		return e
	}
	if len(gen.Documents) == 0 {
		return ErrAdmission
	}
	again, e := reader.ResolveLocal(ctx, s.Ref)
	if e != nil || again != s {
		return ErrSource
	}
	raw, e := marshalGeneration(gen, b.budget.MaxStoreBytes)
	if e != nil || int64(len(raw)) > b.budget.MaxStoreBytes {
		return ErrLimit
	}
	sum := sha256.Sum256(raw)
	id := hex.EncodeToString(sum[:])
	files, e := os.ReadDir(filepath.Join(b.root, "generations"))
	if e != nil {
		return ErrSource
	}
	target := filepath.Join(b.root, "generations", id+".json")
	reuse := false
	if previous, err := readSmall(target, b.budget.MaxStoreBytes); err == nil {
		if string(previous) != string(raw) {
			return ErrSource
		}
		reuse = true
	} else if !errors.Is(err, os.ErrNotExist) {
		return ErrSource
	}
	total := int64(0)
	newCount := 1
	if !reuse {
		total = int64(len(raw))
	} else {
		newCount = 0
	}
	for _, f := range files {
		st, er := f.Info()
		if er != nil || !st.Mode().IsRegular() {
			return ErrSource
		}
		total += st.Size()
	}
	if len(files)+newCount > b.budget.MaxGenerations || total > b.budget.MaxStoreBytes {
		return ErrLimit
	}
	stage, e := os.MkdirTemp(filepath.Join(b.root, "stages"), "build-")
	if e != nil {
		return ErrSource
	}
	defer os.RemoveAll(stage)
	f, e := os.OpenFile(filepath.Join(stage, "generation.json"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return ErrSource
	}
	_, e = f.Write(raw)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil || ce != nil {
		return ErrSource
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if b.checkpoint("before_generation_rename") != nil {
		return ErrSource
	}
	if !reuse {
		if e = os.Rename(filepath.Join(stage, "generation.json"), target); e != nil {
			return ErrSource
		}
	}
	published := false
	defer func() {
		if !published {
			current, err := b.state()
			if err != nil {
				return
			}
			for _, v := range current.Refs {
				if v.ID == id {
					return
				}
			}
			os.Remove(target)
		}
	}()
	if syncDir(filepath.Join(b.root, "generations")) != nil {
		return ErrSource
	}
	if b.checkpoint("before_pointer_rename") != nil {
		return ErrSource
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	state.Refs[s.Ref] = publishedRef{ID: id, State: "active"}
	if b.publishState(state) != nil {
		return ErrSource
	}
	published = true
	return nil
}

// LoadCurrent is a trusted local sandbox inspection API, NOT an authorized user
// query/fetch adapter. K2 must add authorization/audit before exposing content.
func (b *Builder) LoadCurrent(ref string) (Generation, string, error) {
	if !approvedRef(ref) || privateWithin(b.sandbox, b.root) != nil || privateWithin(b.sandbox, filepath.Join(b.root, "generations")) != nil {
		return Generation{}, "", ErrSource
	}
	state, e := b.state()
	if e != nil {
		return Generation{}, "", e
	}
	current, ok := state.Refs[ref]
	if !ok {
		return Generation{}, "", ErrSource
	}
	raw, e := readSmall(filepath.Join(b.root, "generations", current.ID+".json"), b.budget.MaxStoreBytes)
	if e != nil {
		return Generation{}, "", ErrSource
	}
	sum := sha256.Sum256(raw)
	if hex.EncodeToString(sum[:]) != current.ID {
		return Generation{}, "", ErrSource
	}
	var gen Generation
	if json.Unmarshal(raw, &gen) != nil || gen.Enterprise != b.enterprise || gen.Snapshot.RepositoryID != b.repository || gen.Snapshot.Ref != ref {
		return Generation{}, "", ErrSource
	}
	if gen.Snapshot.PolicyVersion != PolicyVersion {
		current.State = "suspect"
	}
	if current.State == "suspect" {
		for i := range gen.Documents {
			gen.Documents[i].Meta.State = "suspect"
		}
	}
	return gen, current.State, nil
}

// Marshal one bounded document at a time, never allocate the complete escaped
// JSON before enforcing the store limit. A source file is at most 2 MiB and
// makeChunks enforces a 20,000-chunk ceiling during construction.
func marshalGeneration(gen Generation, limit int64) ([]byte, error) {
	out := &cappedBuffer{limit: int(limit)}
	head, err := json.Marshal(struct {
		Enterprise string    `json:"enterprise"`
		Snapshot   Snapshot  `json:"snapshot"`
		IndexedAt  time.Time `json:"indexed_at"`
	}{gen.Enterprise, gen.Snapshot, gen.IndexedAt})
	if err != nil {
		return nil, ErrSource
	}
	write := func(p []byte) error { _, err := out.Write(p); return err }
	if write(head[:len(head)-1]) != nil || write([]byte(`,"documents":[`)) != nil {
		return nil, ErrLimit
	}
	for i, doc := range gen.Documents {
		if i > 0 && write([]byte(",")) != nil {
			return nil, ErrLimit
		}
		raw, err := json.Marshal(doc)
		if err != nil {
			return nil, ErrSource
		}
		if write(raw) != nil {
			return nil, ErrLimit
		}
	}
	stats, err := json.Marshal(gen.Stats)
	if err != nil {
		return nil, ErrSource
	}
	if write([]byte(`],"stats":`)) != nil || write(stats) != nil || write([]byte("}")) != nil {
		return nil, ErrLimit
	}
	return out.Bytes(), nil
}
