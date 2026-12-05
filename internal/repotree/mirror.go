package repotree

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	manifestMaxBytes = 8 << 20
	maxManifestRefs  = 100000
	retainedHistory  = 2
)

type Manifest struct {
	Schema   int               `json:"schema"`
	RepoID   string            `json:"repo_id"`
	Gen      uint64            `json:"gen"`
	SyncUTC  time.Time         `json:"sync_utc"`
	Branches map[string]string `json:"branches"`
	Tags     map[string]string `json:"tags"`
}

type snapshot struct {
	Published Manifest
	Closed    map[string]uint64 // commit -> generation; newest generation wins
	Retained  []Manifest
}

func validateManifest(m Manifest, repoID string) error {
	if m.Schema != 1 || !validRepoID(m.RepoID) || m.RepoID != repoID || m.Gen == 0 || m.SyncUTC.IsZero() || len(m.Branches)+len(m.Tags) > maxManifestRefs {
		return ErrInvalid
	}
	for _, refs := range []map[string]string{m.Branches, m.Tags} {
		for name, commit := range refs {
			if name == "" || len(name) > 1024 || !utf8.ValidString(name) || strings.ContainsAny(name, "\x00\r\n") || !commitRE.MatchString(commit) {
				return ErrInvalid
			}
		}
	}
	return nil
}

func readManifest(path, repoID string) (Manifest, []byte, error) {
	var zero Manifest
	info, err := os.Lstat(path)
	if err != nil {
		return zero, nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > manifestMaxBytes {
		return zero, nil, ErrInvalid
	}
	f, err := os.Open(path)
	if err != nil {
		return zero, nil, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, manifestMaxBytes+1))
	if err != nil || len(raw) > manifestMaxBytes {
		return zero, nil, ErrInvalid
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var m Manifest
	if err := dec.Decode(&m); err != nil {
		return zero, nil, err
	}
	if dec.More() || !jsonEOF(dec) || validateManifest(m, repoID) != nil {
		return zero, nil, ErrInvalid
	}
	return m, raw, nil
}

func jsonEOF(dec *json.Decoder) bool {
	var extra any
	return errors.Is(dec.Decode(&extra), io.EOF)
}

func atomicWrite(path string, raw []byte, mode os.FileMode) error {
	return atomicWriteWithRename(path, raw, mode, os.Rename)
}

func atomicWriteWithRename(path string, raw []byte, mode os.FileMode, rename func(string, string) error) (err error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".dw-tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() {
		_ = tmp.Close()
		if err != nil {
			_ = os.Remove(tmpName)
		}
	}()
	if err = tmp.Chmod(mode); err != nil {
		return err
	}
	if _, err = tmp.Write(raw); err != nil {
		return err
	}
	if err = tmp.Sync(); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return rename(tmpName, path)
}

func (r *Registry) loadSnapshot(repoID string) (snapshot, error) {
	root, ok := r.root(repoID)
	if !ok {
		return snapshot{}, ErrNotFound
	}
	published, publishedRaw, err := readManifest(filepath.Join(root, "dw-published.json"), repoID)
	if err != nil {
		return snapshot{}, err
	}
	out := snapshot{Published: published, Closed: make(map[string]uint64)}
	add := func(m Manifest) {
		for _, refs := range []map[string]string{m.Branches, m.Tags} {
			for _, commit := range refs {
				if old := out.Closed[commit]; m.Gen > old {
					out.Closed[commit] = m.Gen
				}
			}
		}
	}
	add(published)
	dir := filepath.Join(root, "dw-retained")
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return snapshot{}, err
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		gen, err := strconv.ParseUint(strings.TrimSuffix(entry.Name(), ".json"), 10, 64)
		if err != nil || gen == 0 || gen > published.Gen {
			return snapshot{}, ErrInvalid
		}
		m, raw, err := readManifest(filepath.Join(dir, entry.Name()), repoID)
		if err != nil || m.Gen != gen {
			return snapshot{}, ErrInvalid
		}
		if gen == published.Gen {
			// Crash after retaining the old current generation but before the new
			// publication rename: only the identical old bytes may be deduplicated.
			if !bytes.Equal(raw, publishedRaw) {
				return snapshot{}, ErrInvalid
			}
			continue
		}
		out.Retained = append(out.Retained, m)
		add(m)
	}
	sort.Slice(out.Retained, func(i, j int) bool { return out.Retained[i].Gen < out.Retained[j].Gen })
	return out, nil
}

func (r *Registry) root(repoID string) (string, bool) {
	if r == nil || !validRepoID(repoID) {
		return "", false
	}
	root, ok := r.roots[repoID]
	return root, ok
}

type Registry struct{ roots map[string]string }

func NewRegistry(roots map[string]string) (*Registry, error) {
	if len(roots) == 0 || len(roots) > 128 {
		return nil, ErrInvalid
	}
	copyRoots := make(map[string]string, len(roots))
	for id, root := range roots {
		if !validRepoID(id) || root == "" || !filepath.IsAbs(root) || filepath.Clean(root) != root {
			return nil, ErrInvalid
		}
		info, err := os.Stat(root)
		if err != nil || !info.IsDir() {
			return nil, ErrUnavailable
		}
		copyRoots[id] = root
	}
	return &Registry{roots: copyRoots}, nil
}

func (r *Registry) RepoIDs() []string {
	out := make([]string, 0, len(r.roots))
	for id := range r.roots {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

func manifestPath(root string, gen uint64) string {
	return filepath.Join(root, "dw-retained", strconv.FormatUint(gen, 10)+".json")
}

func pinsDir(root string) string  { return filepath.Join(root, "dw-pins") }
func pinsLock(root string) string { return filepath.Join(root, "dw-pins.lock") }

func syncLock(root string) string { return filepath.Join(root, "dw-sync.lock") }

func lockedRepo(ctx context.Context, root, name string, fn func() error) error {
	return withFileLock(ctx, name, fn)
}

func manifestJSON(m Manifest) ([]byte, error) {
	if err := validateManifest(m, m.RepoID); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(m)
	if err != nil || len(raw) > manifestMaxBytes {
		return nil, ErrInvalid
	}
	return raw, nil
}

func debugSnapshot(s snapshot) string {
	return fmt.Sprintf("gen=%d closed=%d retained=%d", s.Published.Gen, len(s.Closed), len(s.Retained))
}
