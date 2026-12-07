package repotree

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type SyncReport struct {
	Status      string    `json:"status"`
	Manifest    Manifest  `json:"manifest"`
	LastSyncUTC time.Time `json:"last_sync_utc,omitempty"`
	Warning     string    `json:"warning,omitempty"`
	Checked     time.Time `json:"checked_utc"`
}

type Syncer struct {
	registry *Registry
	git      LocalGit
}

func NewSyncer(registry *Registry) (*Syncer, error) {
	if registry == nil {
		return nil, ErrInvalid
	}
	return &Syncer{registry: registry, git: LocalGit{}}, nil
}

func (s *Syncer) cleanupStaging(ctx context.Context, root, prefix string) error {
	refs, err := s.git.listRefs(ctx, root, prefix)
	if err != nil {
		return err
	}
	return s.git.deleteRefs(ctx, root, refs)
}

// Sync fetches only into a private generation namespace. A failed or partial
// fetch never changes the publication manifest.
func (s *Syncer) Sync(ctx context.Context, repoID string, now time.Time) (SyncReport, error) {
	if s == nil || now.IsZero() {
		return SyncReport{}, ErrInvalid
	}
	root, ok := s.registry.root(repoID)
	if !ok {
		return SyncReport{}, ErrNotFound
	}
	var report SyncReport
	err := lockedRepo(ctx, root, syncLock(root), func() error {
		var gen uint64 = 1
		if current, _, err := readManifest(filepath.Join(root, "dw-published.json"), repoID); err == nil {
			if current.Gen == ^uint64(0) {
				return ErrLimit
			}
			gen = current.Gen + 1
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		prefix := "refs/dw-staging/" + strconv.FormatUint(gen, 10)
		published := false
		defer func() {
			if !published {
				cleanupCtx, cancel := context.WithTimeout(context.Background(), gitCommandTimeout)
				defer cancel()
				_ = s.cleanupStaging(cleanupCtx, root, prefix)
			}
		}()
		if err := s.git.fetchStaging(ctx, root, gen); err != nil {
			return err
		}
		heads, err := s.git.listRefs(ctx, root, prefix+"/heads")
		if err != nil {
			return err
		}
		tags, err := s.git.listRefs(ctx, root, prefix+"/tags")
		if err != nil {
			return err
		}
		m := Manifest{Schema: 1, RepoID: repoID, Gen: gen, SyncUTC: now.UTC(), Branches: make(map[string]string), Tags: make(map[string]string)}
		for _, ref := range heads {
			name := strings.TrimPrefix(ref.Name, prefix+"/heads/")
			if name == "" || name == ref.Name {
				return ErrInvalid
			}
			m.Branches[name] = ref.OID
		}
		for _, ref := range tags {
			name := strings.TrimPrefix(ref.Name, prefix+"/tags/")
			if name == "" || name == ref.Name {
				return ErrInvalid
			}
			m.Tags[name] = ref.OID
		}
		raw, err := manifestJSON(m)
		if err != nil {
			return err
		}
		report = SyncReport{Status: "SYNC_OK", Manifest: m, LastSyncUTC: m.SyncUTC, Checked: now.UTC()}
		var cleanupWarnings []string
		if err := lockedRepo(ctx, root, pinsLock(root), func() error {
			current, currentRaw, err := readManifest(filepath.Join(root, "dw-published.json"), repoID)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			if err == nil {
				if current.Gen+1 != gen {
					return ErrConflict
				}
				if err := atomicWrite(manifestPath(root, current.Gen), currentRaw, 0600); err != nil {
					return err
				}
			}
			// The old generation is durable in retained before the single atomic
			// publication rename exposes any part of the new generation.
			return atomicWrite(filepath.Join(root, "dw-published.json"), raw, 0600)
		}); err != nil {
			return err
		}
		published = true
		if err := s.cleanupAfterPublish(ctx, root, m, now); err != nil {
			cleanupWarnings = append(cleanupWarnings, err.Error())
			report.Warning = strings.Join(cleanupWarnings, "; ")
		}
		return nil
	})
	if err != nil {
		failed := SyncReport{Status: "SYNC_FAIL", Checked: now.UTC()}
		if current, _, readErr := readManifest(filepath.Join(root, "dw-published.json"), repoID); readErr == nil {
			failed.LastSyncUTC = current.SyncUTC
		}
		return failed, err
	}
	return report, nil
}

func (s *Syncer) cleanupAfterPublish(ctx context.Context, root string, current Manifest, now time.Time) error {
	return lockedRepo(ctx, root, pinsLock(root), func() error {
		pins, err := readPins(pinsDir(root), current.RepoID)
		if err != nil {
			return err // unknown pin state: do not clean anything
		}
		if err := reapExpired(pinsDir(root), pins, now); err != nil {
			return err
		}
		protected := make(map[uint64]bool)
		for _, p := range pins {
			protected[p.Gen] = true
		}
		snap, err := s.registry.loadSnapshot(current.RepoID)
		if err != nil {
			return err
		}
		keep := map[uint64]bool{current.Gen: true}
		for i := len(snap.Retained) - 1; i >= 0 && len(keep) < retainedHistory+1; i-- {
			keep[snap.Retained[i].Gen] = true
		}
		for gen := range protected {
			keep[gen] = true
		}
		for _, old := range snap.Retained {
			if keep[old.Gen] {
				continue
			}
			if err := os.Remove(manifestPath(root, old.Gen)); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
		refs, err := s.git.listRefs(ctx, root, "refs/dw-staging")
		if err != nil {
			return err
		}
		var stale []gitRef
		for _, ref := range refs {
			rest := strings.TrimPrefix(ref.Name, "refs/dw-staging/")
			parts := strings.SplitN(rest, "/", 2)
			if len(parts) != 2 {
				return ErrInvalid
			}
			gen, err := strconv.ParseUint(parts[0], 10, 64)
			if err != nil || gen == 0 {
				return ErrInvalid
			}
			if gen < current.Gen && !keep[gen] && !protected[gen] {
				stale = append(stale, ref)
			}
		}
		sort.Slice(stale, func(i, j int) bool { return stale[i].Name < stale[j].Name })
		return s.git.deleteRefs(ctx, root, stale)
	})
}

func publishedBranches(s snapshot) []string {
	out := make([]string, 0, len(s.Published.Branches))
	for name, commit := range s.Published.Branches {
		out = append(out, fmt.Sprintf("%s=%s", name, commit))
	}
	sort.Strings(out)
	return out
}
