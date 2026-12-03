package repotree

import (
	"bytes"
	"context"
	"errors"
	"sort"
	"time"
	"unicode/utf8"
)

const requestLifetime = 120 * time.Second

type Authorizer interface {
	Authorize(ctx context.Context, actor Actor, repoID string, now time.Time) error
}

type gitReader interface {
	catType(ctx context.Context, root, commit string) error
	catBlob(ctx context.Context, root, oid string, max int64) ([]byte, error)
	listTree(ctx context.Context, root, commit, dir string, exact bool) ([]treeEntry, error)
}

type Service struct {
	registry *Registry
	git      gitReader
	auth     Authorizer
	cursor   *CursorCodec
	now      func() time.Time
	sem      map[string]chan struct{}
}

type ServiceConfig struct {
	Registry *Registry
	Git      gitReader
	Auth     Authorizer
	Cursor   *CursorCodec
	Now      func() time.Time
}

func NewService(cfg ServiceConfig) (*Service, error) {
	if cfg.Registry == nil || cfg.Auth == nil || cfg.Cursor == nil {
		return nil, ErrUnavailable
	}
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	git := cfg.Git
	if git == nil {
		git = LocalGit{}
	}
	s := &Service{registry: cfg.Registry, git: git, auth: cfg.Auth, cursor: cfg.Cursor, now: now, sem: make(map[string]chan struct{})}
	for _, id := range cfg.Registry.RepoIDs() {
		s.sem[id] = make(chan struct{}, maxActivePins)
	}
	return s, nil
}

// Repositories returns only registry entries with a current explicit grant.
// Registry membership alone never implies visibility.
func (s *Service) Repositories(ctx context.Context, actor Actor) ([]string, error) {
	if s == nil || s.auth == nil {
		return nil, ErrForbidden
	}
	out := make([]string, 0)
	for _, id := range s.registry.RepoIDs() {
		if err := s.auth.Authorize(ctx, actor, id, s.now()); err != nil {
			if errors.Is(err, ErrForbidden) {
				continue
			}
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}

type Branch struct {
	Name    string    `json:"name"`
	Commit  string    `json:"commit"`
	SyncUTC time.Time `json:"sync_utc"`
}

type DirPage struct {
	Entries    []treeEntry `json:"entries"`
	NextCursor string      `json:"next_cursor,omitempty"`
	Commit     string      `json:"commit"`
	Dir        string      `json:"dir"`
}

type Blob struct {
	Mode   string `json:"mode"`
	Size   int64  `json:"size"`
	OID    string `json:"oid"`
	Text   string `json:"text,omitempty"`
	Binary bool   `json:"binary"`
	// Data is the authorized raw object. It is intentionally excluded from JSON:
	// preview, image and download handlers select their explicit response shape.
	Data []byte `json:"-"`
}

func (s *Service) start(ctx context.Context, actor Actor, repoID string) (context.Context, context.CancelFunc, error) {
	if s == nil || s.auth == nil || !validRepoID(repoID) {
		return nil, nil, ErrForbidden
	}
	ctx, cancel := context.WithTimeout(ctx, requestLifetime)
	if err := s.auth.Authorize(ctx, actor, repoID, s.now()); err != nil {
		cancel()
		return nil, nil, err
	}
	sem := s.sem[repoID]
	if sem == nil {
		cancel()
		return nil, nil, ErrNotFound
	}
	select {
	case sem <- struct{}{}:
		return ctx, cancel, nil
	case <-ctx.Done():
		cancel()
		return nil, nil, ctx.Err()
	}
}

func (s *Service) finish(ctx context.Context, actor Actor, repoID string, lease *pinLease, cancel context.CancelFunc) error {
	defer cancel()
	defer func() { <-s.sem[repoID] }()
	defer func() {
		releaseCtx, releaseCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer releaseCancel()
		_ = lease.release(releaseCtx)
	}()
	// Authorization is deliberately checked after all slow Git reads and before
	// any bytes become visible to the caller.
	return s.auth.Authorize(ctx, actor, repoID, s.now())
}

func (s *Service) Branches(ctx context.Context, actor Actor, repoID string) ([]Branch, error) {
	ctx, cancel, err := s.start(ctx, actor, repoID)
	if err != nil {
		return nil, err
	}
	lease, snap, err := acquirePin(ctx, s.registry, repoID, "", s.now())
	if err != nil {
		cancel()
		<-s.sem[repoID]
		return nil, err
	}
	root, _ := s.registry.root(repoID)
	for _, branch := range snap.Published.Branches {
		if err := s.git.catType(ctx, root, branch); err != nil {
			_ = s.finish(ctx, actor, repoID, lease, cancel)
			return nil, err
		}
	}
	out := make([]Branch, 0, len(snap.Published.Branches))
	for name, commit := range snap.Published.Branches {
		out = append(out, Branch{Name: name, Commit: commit, SyncUTC: snap.Published.SyncUTC})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	if err := s.finish(ctx, actor, repoID, lease, cancel); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Service) ListDir(ctx context.Context, actor Actor, repoID, commit, dir, cursor string, limit int) (DirPage, error) {
	ctx, cancel, err := s.start(ctx, actor, repoID)
	if err != nil {
		return DirPage{}, err
	}
	if !commitRE.MatchString(commit) || validRelativePath(dir, true) != nil || limit < 0 || limit > 500 {
		cancel()
		<-s.sem[repoID]
		return DirPage{}, ErrInvalid
	}
	if limit == 0 {
		limit = 100
	}
	lastName := ""
	if cursor != "" {
		lastName, err = s.cursor.Decode(cursor, repoID, commit, dir, s.now())
		if err != nil {
			cancel()
			<-s.sem[repoID]
			return DirPage{}, err
		}
	}
	lease, _, err := acquirePin(ctx, s.registry, repoID, commit, s.now())
	if err != nil {
		cancel()
		<-s.sem[repoID]
		return DirPage{}, err
	}
	root, _ := s.registry.root(repoID)
	if err := s.git.catType(ctx, root, commit); err != nil {
		_ = s.finish(ctx, actor, repoID, lease, cancel)
		return DirPage{}, err
	}
	entries, err := s.git.listTree(ctx, root, commit, dir, false)
	if err != nil {
		_ = s.finish(ctx, actor, repoID, lease, cancel)
		return DirPage{}, err
	}
	start := 0
	if lastName != "" {
		found := false
		for i, entry := range entries {
			if entry.Name == lastName {
				start = i + 1
				found = true
				break
			}
		}
		if !found {
			_ = s.finish(ctx, actor, repoID, lease, cancel)
			return DirPage{}, ErrCursorContext
		}
	}
	end := len(entries)
	if start+limit < end {
		end = start + limit
	}
	page := DirPage{Entries: append([]treeEntry(nil), entries[start:end]...), Commit: commit, Dir: dir}
	if end < len(entries) && end > start {
		page.NextCursor, err = s.cursor.Encode(repoID, commit, dir, entries[end-1].Name, s.now())
		if err != nil {
			_ = s.finish(ctx, actor, repoID, lease, cancel)
			return DirPage{}, err
		}
	}
	if err := s.finish(ctx, actor, repoID, lease, cancel); err != nil {
		return DirPage{}, err
	}
	return page, nil
}

func (s *Service) ReadBlob(ctx context.Context, actor Actor, repoID, commit, path string) (Blob, error) {
	ctx, cancel, err := s.start(ctx, actor, repoID)
	if err != nil {
		return Blob{}, err
	}
	if !commitRE.MatchString(commit) || validRelativePath(path, false) != nil {
		cancel()
		<-s.sem[repoID]
		return Blob{}, ErrInvalid
	}
	lease, _, err := acquirePin(ctx, s.registry, repoID, commit, s.now())
	if err != nil {
		cancel()
		<-s.sem[repoID]
		return Blob{}, err
	}
	root, _ := s.registry.root(repoID)
	if err := s.git.catType(ctx, root, commit); err != nil {
		_ = s.finish(ctx, actor, repoID, lease, cancel)
		return Blob{}, err
	}
	entries, err := s.git.listTree(ctx, root, commit, path, true)
	if err != nil {
		_ = s.finish(ctx, actor, repoID, lease, cancel)
		return Blob{}, err
	}
	if len(entries) != 1 {
		_ = s.finish(ctx, actor, repoID, lease, cancel)
		return Blob{}, ErrNotFound
	}
	entry := entries[0]
	if entry.Type != "blob" || entry.Mode != "100644" && entry.Mode != "100755" || entry.Size < 0 {
		_ = s.finish(ctx, actor, repoID, lease, cancel)
		return Blob{}, ErrInvalid
	}
	if entry.Size > blobMaxBytes {
		_ = s.finish(ctx, actor, repoID, lease, cancel)
		return Blob{}, ErrLimit
	}
	raw, err := s.git.catBlob(ctx, root, entry.OID, entry.Size+1)
	if err != nil {
		_ = s.finish(ctx, actor, repoID, lease, cancel)
		if errors.Is(err, ErrLimit) {
			return Blob{}, ErrInvalid // actual bytes exceed the same-tree declaration
		}
		return Blob{}, err
	}
	if int64(len(raw)) != entry.Size {
		_ = s.finish(ctx, actor, repoID, lease, cancel)
		return Blob{}, ErrInvalid
	}
	blob := Blob{Mode: entry.Mode, Size: entry.Size, OID: entry.OID, Data: append([]byte(nil), raw...)}
	if !utf8.Valid(raw) || bytes.IndexByte(raw, 0) >= 0 {
		blob.Binary = true
	} else {
		blob.Text = string(raw)
	}
	if err := s.finish(ctx, actor, repoID, lease, cancel); err != nil {
		return Blob{}, err
	}
	return blob, nil
}
