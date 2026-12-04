package kbpoc

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// MirrorConfig is trusted preparer input (operator/prodops), never a query
// caller. Source is fixed at preparation time; runtime refresh and probe use
// exactly this pre-approved source and never discover or elevate credentials.
type MirrorConfig struct {
	Sandbox      string
	Bare         string
	Source       string
	RepositoryID string
	Pins         map[string]string
}

type Mirror struct {
	cfg MirrorConfig
	mu  sync.Mutex
}

var mirrorRefs = []string{RefMain, RefPreprod, RefRulings, RefTasks}

func validSandbox(sandbox string) error {
	if !filepath.IsAbs(sandbox) || filepath.Clean(sandbox) != sandbox {
		return ErrSource
	}
	real, e := filepath.EvalSymlinks(sandbox)
	if e != nil || real != sandbox {
		return ErrSource
	}
	rel, e := filepath.Rel("/tmp", sandbox)
	if e != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return ErrSource
	}
	st, e := os.Lstat(sandbox)
	if e != nil || !st.IsDir() || st.Mode().Perm() != 0700 {
		return ErrSource
	}
	return nil
}

func validPins(pins map[string]string) error {
	if len(pins) == 0 || len(pins) > 4 {
		return ErrSource
	}
	for ref, id := range pins {
		if !approvedRef(ref) || !fullOID.MatchString(id) {
			return ErrSource
		}
	}
	return nil
}

func mirrorGit(ctx context.Context, sandbox string, limit int, args ...string) ([]byte, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	argv := append([]string{"-c", "core.hooksPath=/dev/null", "-c", "protocol.file.allow=always"}, args...)
	cmd := exec.CommandContext(ctx, "/usr/bin/git", argv...)
	cmd.Dir = sandbox
	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + sandbox, "XDG_CONFIG_HOME=" + sandbox, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_NO_REPLACE_OBJECTS=1", "GIT_NO_LAZY_FETCH=1", "GIT_TERMINAL_PROMPT=0", "GIT_OPTIONAL_LOCKS=0", "LANG=C", "TZ=UTC"}
	out := &cappedBuffer{limit: limit}
	cmd.Stdout = out
	cmd.Stderr = io.Discard
	if e := cmd.Run(); e != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, ErrSource
	}
	return out.Bytes(), nil
}

const mirrorConfigBody = "[core]\n\trepositoryformatversion = 0\n\tfilemode = true\n\tbare = true\n\tlogallrefupdates = false\n"

func normalizeMirrorConfig(bare string) error {
	return os.WriteFile(filepath.Join(bare, "config"), []byte(mirrorConfigBody), 0600)
}

func (m *Mirror) fetchPins(ctx context.Context, pins map[string]string) error {
	refs := make([]string, 0, len(pins))
	for ref := range pins {
		refs = append(refs, ref)
	}
	sort.Strings(refs)
	for _, ref := range refs {
		spec := pins[ref] + ":refs/heads/" + ref
		if _, e := mirrorGit(ctx, m.cfg.Sandbox, 4096, "--git-dir="+m.cfg.Bare, "fetch", "--no-tags", "--force", m.cfg.Source, spec); e != nil {
			return e
		}
	}
	for _, ref := range refs {
		b, e := mirrorGit(ctx, m.cfg.Sandbox, 128, "--git-dir="+m.cfg.Bare, "rev-parse", "--verify", "refs/heads/"+ref+"^{commit}")
		if e != nil || strings.TrimSpace(string(b)) != pins[ref] {
			return ErrSource
		}
	}
	fetchHead := filepath.Join(m.cfg.Bare, "FETCH_HEAD")
	if e := os.Remove(fetchHead); e != nil && !errors.Is(e, os.ErrNotExist) {
		return ErrSource
	}
	tags, e := mirrorGit(ctx, m.cfg.Sandbox, 1<<20, "--git-dir="+m.cfg.Bare, "for-each-ref", "--format=%(refname)", "refs/tags")
	if e != nil {
		return e
	}
	for _, line := range strings.Split(string(tags), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, "refs/tags/") {
			return ErrSource
		}
		if _, e := mirrorGit(ctx, m.cfg.Sandbox, 128, "--git-dir="+m.cfg.Bare, "update-ref", "-d", line); e != nil {
			return e
		}
	}
	return normalizeMirrorConfig(m.cfg.Bare)
}

// PrepareMirror builds a fresh trusted bare mirror at the approved pins.
func PrepareMirror(ctx context.Context, cfg MirrorConfig) (*Mirror, error) {
	if !stableKey.MatchString(cfg.RepositoryID) || cfg.Source == "" || validPins(cfg.Pins) != nil {
		return nil, ErrSource
	}
	if validSandbox(cfg.Sandbox) != nil || filepath.Clean(cfg.Bare) != cfg.Bare || filepath.Dir(cfg.Bare) != cfg.Sandbox {
		return nil, ErrSource
	}
	if _, e := os.Lstat(cfg.Bare); !errors.Is(e, os.ErrNotExist) {
		return nil, ErrSource
	}
	if e := os.Mkdir(cfg.Bare, 0700); e != nil {
		return nil, ErrSource
	}
	if privateWithin(cfg.Sandbox, cfg.Bare) != nil {
		return nil, ErrSource
	}
	m := &Mirror{cfg: cfg}
	if _, e := mirrorGit(ctx, cfg.Sandbox, 4096, "--git-dir="+cfg.Bare, "init", "--bare", "--template="); e != nil {
		return nil, e
	}
	if e := normalizeMirrorConfig(cfg.Bare); e != nil {
		return nil, ErrSource
	}
	if e := m.fetchPins(ctx, cfg.Pins); e != nil {
		return nil, e
	}
	if e := m.Compact(ctx); e != nil {
		return nil, e
	}
	if _, e := NewGitReader(ReaderConfig{Sandbox: cfg.Sandbox, Bare: cfg.Bare, RepositoryID: cfg.RepositoryID, Pins: cfg.Pins}); e != nil {
		return nil, e
	}
	return m, nil
}

// Refresh advances the mirror to new approved pins via the same fixed source.
func (m *Mirror) Refresh(ctx context.Context, pins map[string]string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if validPins(pins) != nil || privateWithin(m.cfg.Sandbox, m.cfg.Bare) != nil {
		return ErrSource
	}
	if e := m.fetchPins(ctx, pins); e != nil {
		return e
	}
	merged := map[string]string{}
	for ref, id := range m.cfg.Pins {
		merged[ref] = id
	}
	for ref, id := range pins {
		merged[ref] = id
	}
	m.cfg.Pins = merged
	return nil
}

// ProbeTips is the bounded read-only D-6 ls-remote probe; it never fetches.
func (m *Mirror) ProbeTips(ctx context.Context) (map[string]string, error) {
	m.mu.Lock()
	source := m.cfg.Source
	sandbox := m.cfg.Sandbox
	m.mu.Unlock()
	args := []string{"ls-remote", source}
	for _, ref := range mirrorRefs {
		args = append(args, "refs/heads/"+ref)
	}
	out, e := mirrorGit(ctx, sandbox, 4096, args...)
	if e != nil {
		return nil, e
	}
	tips := map[string]string{}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 || !fullOID.MatchString(fields[0]) {
			return nil, ErrSource
		}
		ref := strings.TrimPrefix(fields[1], "refs/heads/")
		if !approvedRef(ref) {
			return nil, ErrSource
		}
		if _, dup := tips[ref]; dup {
			return nil, ErrSource
		}
		tips[ref] = fields[0]
	}
	return tips, nil
}

// Compact packs objects and prunes unreachable ones after a refresh.
func (m *Mirror) Compact(ctx context.Context) error {
	if _, e := mirrorGit(ctx, m.cfg.Sandbox, 4096, "--git-dir="+m.cfg.Bare, "gc", "--prune=now", "--quiet"); e != nil {
		return e
	}
	return normalizeMirrorConfig(m.cfg.Bare)
}

func (m *Mirror) Pins() map[string]string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := map[string]string{}
	for ref, id := range m.cfg.Pins {
		out[ref] = id
	}
	return out
}
