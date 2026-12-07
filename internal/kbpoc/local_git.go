package kbpoc

import (
	"bytes"
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

var ErrSource = errors.New("KBK_SOURCE")
var ErrLimit = errors.New("KBK_LIMIT")
var ErrAdmission = errors.New("KBK_ADMISSION")
var stableKey = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.:/-]{0,127}$`)
var fullOID = regexp.MustCompile(`^[0-9a-f]{40}$`)

// KB-010: the trusted-root whitelist is trusted wiring configuration, never a
// query parameter. The default (/tmp) preserves the historical behavior.
var trustedRootsMu sync.Mutex
var trustedRootsList = []string{"/tmp"}

func SetTrustedRoots(roots []string) error {
	if len(roots) == 0 || len(roots) > 16 {
		return ErrSource
	}
	seen := map[string]bool{}
	clean := make([]string, 0, len(roots))
	for _, root := range roots {
		if !filepath.IsAbs(root) || filepath.Clean(root) != root || root == "/" || seen[root] {
			return ErrSource
		}
		real, e := filepath.EvalSymlinks(root)
		if e != nil || real != root {
			return ErrSource
		}
		st, e := os.Lstat(root)
		if e != nil || !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
			return ErrSource
		}
		seen[root] = true
		clean = append(clean, root)
	}
	trustedRootsMu.Lock()
	trustedRootsList = clean
	trustedRootsMu.Unlock()
	return nil
}

func trustedRoots() []string {
	trustedRootsMu.Lock()
	defer trustedRootsMu.Unlock()
	return append([]string(nil), trustedRootsList...)
}

func withinTrustedRoot(sandbox string) bool {
	for _, root := range trustedRoots() {
		rel, e := filepath.Rel(root, sandbox)
		if e == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
			return true
		}
	}
	return false
}

// ReaderConfig is supplied by the trusted sandbox preparer, never a query caller.
// Pins are independently selected local source coordinates, not inferred owners.
type ReaderConfig struct {
	Sandbox, Bare, RepositoryID string
	Pins                        map[string]string
	MaxTreeEntries              int
}
type GitReader struct {
	cfg       ReaderConfig
	mu        sync.Mutex
	snapshots map[string]Snapshot
	entries   map[Snapshot]map[string]TreeEntry
	blobReads int
	seal      string
}

func NewGitReader(c ReaderConfig) (*GitReader, error) {
	if !stableKey.MatchString(c.RepositoryID) || len(c.Pins) == 0 {
		return nil, ErrSource
	}
	if c.MaxTreeEntries == 0 {
		c.MaxTreeEntries = 200000
	}
	if c.MaxTreeEntries < 1 || c.MaxTreeEntries > 200000 {
		return nil, ErrLimit
	}
	pins := map[string]string{}
	for ref, id := range c.Pins {
		if !approvedRef(ref) || !fullOID.MatchString(id) {
			return nil, ErrSource
		}
		pins[ref] = id
	}
	c.Pins = pins
	r := &GitReader{cfg: c, snapshots: map[string]Snapshot{}, entries: map[Snapshot]map[string]TreeEntry{}}
	if r.guard() != nil {
		return nil, ErrSource
	}
	seal, err := r.fingerprint()
	if err != nil {
		return nil, ErrSource
	}
	r.seal = seal
	return r, nil
}
func privateWithin(sandbox, p string) error {
	if !filepath.IsAbs(sandbox) || !filepath.IsAbs(p) || filepath.Clean(sandbox) != sandbox || filepath.Clean(p) != p {
		return ErrSource
	}
	real, e := filepath.EvalSymlinks(sandbox)
	if e != nil || real != sandbox {
		return ErrSource
	}
	if !withinTrustedRoot(sandbox) {
		return ErrSource
	}
	rel, e := filepath.Rel(sandbox, p)
	if e != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return ErrSource
	}
	for q := p; ; q = filepath.Dir(q) {
		st, e := os.Lstat(q)
		if e != nil || !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
			return ErrSource
		}
		if q == sandbox {
			if st.Mode().Perm() != 0700 {
				return ErrSource
			}
			break
		}
	}
	return nil
}
func (r *GitReader) fingerprint() (string, error) {
	h := sha256.New()
	err := filepath.WalkDir(r.cfg.Bare, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return ErrSource
		}
		st, e := os.Lstat(p)
		if e != nil {
			return ErrSource
		}
		sys, ok := st.Sys().(*syscall.Stat_t)
		if !ok {
			return ErrSource
		}
		fmt.Fprintf(h, "%s\x00%d\x00%d\x00%d\x00%d:%d\x00%d\n", p, st.Mode(), st.Size(), st.ModTime().UnixNano(), sys.Ctim.Sec, sys.Ctim.Nsec, sys.Ino)
		return nil
	})
	if err != nil {
		return "", ErrSource
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
func (r *GitReader) guard() error {
	if privateWithin(r.cfg.Sandbox, r.cfg.Bare) != nil {
		return ErrSource
	}
	for _, p := range []string{"objects/info/alternates", "info/grafts", "commondir", "worktrees"} {
		if _, e := os.Lstat(filepath.Join(r.cfg.Bare, p)); !errors.Is(e, os.ErrNotExist) {
			return ErrSource
		}
	}
	// No symlinked object, hook, ref or config can escape the sandbox.
	count := 0
	e := filepath.WalkDir(r.cfg.Bare, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return ErrSource
		}
		count++
		if count > 250000 {
			return ErrLimit
		}
		if d.Type()&os.ModeSymlink != 0 {
			return ErrSource
		}
		if strings.Contains(p, string(os.PathSeparator)+"refs/replace/") {
			return ErrSource
		}
		return nil
	})
	if e != nil {
		return ErrSource
	}
	b, e := readSmall(filepath.Join(r.cfg.Bare, "config"), 4096)
	if e != nil || len(b) > 4096 {
		return ErrSource
	}
	for _, line := range strings.Split(string(b), "\n") {
		s := strings.TrimSpace(line)
		switch s {
		case "", "[core]", "repositoryformatversion = 0", "filemode = true", "bare = true", "logallrefupdates = false":
		default:
			return ErrSource
		}
	}
	if r.seal != "" {
		seal, e := r.fingerprint()
		if e != nil || seal != r.seal {
			return ErrSource
		}
	}
	return nil
}

type cappedBuffer struct {
	bytes.Buffer
	limit int
}

func (b *cappedBuffer) Write(p []byte) (int, error) {
	if len(p) > b.limit-b.Len() {
		return 0, ErrLimit
	}
	return b.Buffer.Write(p)
}
func (r *GitReader) git(ctx context.Context, limit int, args ...string) ([]byte, error) {
	return r.gitInput(ctx, limit, nil, args...)
}
func (r *GitReader) gitInput(ctx context.Context, limit int, input []byte, args ...string) ([]byte, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if r.guard() != nil {
		return nil, ErrSource
	}
	argv := []string{"--git-dir=" + r.cfg.Bare, "-c", "core.hooksPath=/dev/null", "-c", "protocol.allow=never", "-c", "core.commitGraph=false"}
	argv = append(argv, args...)
	cmd := exec.CommandContext(ctx, "/usr/bin/git", argv...)
	cmd.Dir = r.cfg.Sandbox
	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + r.cfg.Sandbox, "XDG_CONFIG_HOME=" + r.cfg.Sandbox, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_NO_REPLACE_OBJECTS=1", "GIT_NO_LAZY_FETCH=1", "GIT_TERMINAL_PROMPT=0", "GIT_OPTIONAL_LOCKS=0", "LANG=C", "TZ=UTC"}
	out := &cappedBuffer{limit: limit}
	cmd.Stdin = bytes.NewReader(input)
	cmd.Stdout = out
	cmd.Stderr = io.Discard
	if e := cmd.Run(); e != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, ErrSource
	}
	if r.guard() != nil {
		return nil, ErrSource
	}
	return out.Bytes(), nil
}
func (r *GitReader) ResolveLocal(ctx context.Context, ref string) (Snapshot, error) {
	pin, ok := r.cfg.Pins[ref]
	if !ok {
		return Snapshot{}, ErrSource
	}
	b, e := r.git(ctx, 128, "rev-parse", "--verify", "refs/heads/"+ref+"^{commit}")
	if e != nil || strings.TrimSpace(string(b)) != pin {
		return Snapshot{}, ErrSource
	}
	commit, e := r.git(ctx, 2<<20, "cat-file", "commit", pin)
	if e != nil || !objectMatches("commit", pin, commit) {
		return Snapshot{}, ErrSource
	}
	b, e = r.git(ctx, 128, "show", "-s", "--format=%T%n%ct", pin)
	if e != nil {
		return Snapshot{}, ErrSource
	}
	fields := strings.Fields(string(b))
	if len(fields) != 2 || !fullOID.MatchString(fields[0]) {
		return Snapshot{}, ErrSource
	}
	sec, e := strconv.ParseInt(fields[1], 10, 64)
	if e != nil || sec < 1 {
		return Snapshot{}, ErrSource
	}
	s := Snapshot{RepositoryID: r.cfg.RepositoryID, Ref: ref, Commit: pin, PolicyVersion: PolicyVersion, TreeID: fields[0], UpdatedAt: time.Unix(sec, 0).UTC()}
	r.mu.Lock()
	r.snapshots[ref] = s
	r.mu.Unlock()
	return s, nil
}
func (r *GitReader) valid(s Snapshot) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return s.PolicyVersion == PolicyVersion && r.snapshots[s.Ref] == s && s.RepositoryID == r.cfg.RepositoryID
}
func (r *GitReader) ListTree(ctx context.Context, s Snapshot) ([]TreeEntry, error) {
	if !r.valid(s) {
		return nil, ErrSource
	}
	now, e := r.ResolveLocal(ctx, s.Ref)
	if e != nil || now != s {
		return nil, ErrSource
	}
	if r.verifyTrees(ctx, s) != nil {
		return nil, ErrSource
	}
	raw, e := r.git(ctx, 32<<20, "ls-tree", "-rlz", "--full-tree", s.Commit)
	if e != nil {
		return nil, e
	}
	rows := bytes.Split(raw, []byte{0})
	if len(rows)-1 > r.cfg.MaxTreeEntries {
		return nil, ErrLimit
	}
	result := []TreeEntry{}
	seen := map[string]TreeEntry{}
	for _, row := range rows {
		if len(row) == 0 {
			continue
		}
		parts := bytes.SplitN(row, []byte{'\t'}, 2)
		if len(parts) != 2 {
			return nil, ErrSource
		}
		f := strings.Fields(string(parts[0]))
		if len(f) != 4 || !fullOID.MatchString(f[2]) {
			return nil, ErrSource
		}
		size := int64(0)
		if f[3] != "-" {
			size, e = strconv.ParseInt(f[3], 10, 64)
			if e != nil || size < 0 {
				return nil, ErrSource
			}
		}
		entry := TreeEntry{Path: string(parts[1]), Mode: f[0], BlobID: f[2], Size: size}
		if _, ok := seen[entry.Path]; ok {
			return nil, ErrSource
		}
		seen[entry.Path] = entry
		result = append(result, entry)
	}
	r.mu.Lock()
	r.entries[s] = seen
	r.mu.Unlock()
	return result, nil
}
func (r *GitReader) ReadBlob(ctx context.Context, s Snapshot, entry TreeEntry, max int64) ([]byte, error) {
	// Path and type must be checked before even starting cat-file.
	if ok, _ := CheckPath(s.Ref, entry.Path, entry.Mode); !ok {
		return nil, ErrAdmission
	}
	if !r.valid(s) || max <= 0 || max > 2<<20 || entry.Size < 0 || entry.Size > max {
		return nil, ErrLimit
	}
	r.mu.Lock()
	known, ok := r.entries[s][entry.Path]
	r.mu.Unlock()
	if !ok || known != entry {
		return nil, ErrSource
	}
	r.mu.Lock()
	r.blobReads++
	r.mu.Unlock()
	b, e := r.git(ctx, int(max)+1, "cat-file", "blob", entry.BlobID)
	if e != nil {
		return nil, e
	}
	if int64(len(b)) != entry.Size || int64(len(b)) > max {
		return nil, ErrSource
	}
	h := sha1.New()
	fmt.Fprintf(h, "blob %d\x00", len(b))
	h.Write(b)
	if hex.EncodeToString(h.Sum(nil)) != entry.BlobID {
		return nil, ErrSource
	}
	return b, nil
}

func (r *GitReader) BlobReads() int { r.mu.Lock(); defer r.mu.Unlock(); return r.blobReads }

func objectMatches(kind, id string, body []byte) bool {
	h := sha1.New()
	fmt.Fprintf(h, "%s %d\x00", kind, len(body))
	h.Write(body)
	return hex.EncodeToString(h.Sum(nil)) == id
}
func (r *GitReader) verifyTrees(ctx context.Context, s Snapshot) error {
	raw, e := r.git(ctx, 32<<20, "ls-tree", "-rtz", "--full-tree", s.Commit)
	if e != nil {
		return e
	}
	ids := []string{s.TreeID}
	seen := map[string]bool{s.TreeID: true}
	for _, row := range bytes.Split(raw, []byte{0}) {
		if len(row) == 0 {
			continue
		}
		parts := bytes.SplitN(row, []byte{'\t'}, 2)
		if len(parts) != 2 {
			return ErrSource
		}
		fields := strings.Fields(string(parts[0]))
		if len(fields) != 3 || !fullOID.MatchString(fields[2]) {
			return ErrSource
		}
		if fields[1] == "tree" && !seen[fields[2]] {
			ids = append(ids, fields[2])
			seen[fields[2]] = true
		}
	}
	input := []byte(strings.Join(ids, "\n") + "\n")
	data, e := r.gitInput(ctx, 64<<20, input, "cat-file", "--batch")
	if e != nil {
		return e
	}
	for _, id := range ids {
		n := bytes.IndexByte(data, '\n')
		if n < 0 {
			return ErrSource
		}
		fields := strings.Fields(string(data[:n]))
		if len(fields) != 3 || fields[0] != id || fields[1] != "tree" {
			return ErrSource
		}
		size, e := strconv.Atoi(fields[2])
		if e != nil || size < 0 || size > len(data)-n-2 {
			return ErrSource
		}
		body := data[n+1 : n+1+size]
		if !objectMatches("tree", id, body) || data[n+1+size] != '\n' {
			return ErrSource
		}
		data = data[n+2+size:]
	}
	if len(data) != 0 {
		return ErrSource
	}
	return nil
}
