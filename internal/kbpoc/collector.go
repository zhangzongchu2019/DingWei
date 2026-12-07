package kbpoc

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"
)

// MetaSource is trusted curator input keyed by snapshot and tree, never a
// query parameter or repository front matter. Formal owner/anchor admission
// from production trusted sources lands with B3/B5.
type MetaSource func(Snapshot, []TreeEntry) (TrustedMetadata, error)

type Collector struct {
	mirror     *Mirror
	builder    *Builder
	repository string
	meta       MetaSource
	// OnError is an optional trusted wiring hook (audit/alert seam, B5).
	OnError func(error)
	mu         sync.Mutex
	seen       map[string]string
	failures   map[string]int
	failedTip  map[string]string
}

func NewCollector(mirror *Mirror, builder *Builder, repository string, meta MetaSource) (*Collector, error) {
	if mirror == nil || builder == nil || meta == nil || !stableKey.MatchString(repository) || repository != builder.repository {
		return nil, ErrAdmission
	}
	return &Collector{mirror: mirror, builder: builder, repository: repository, meta: meta, seen: map[string]string{}, failures: map[string]int{}, failedTip: map[string]string{}}, nil
}

// RebuildRef fully rebuilds one ref at one pinned commit; never blends commits.
func (c *Collector) RebuildRef(ctx context.Context, ref, pin string) error {
	if !approvedRef(ref) || !fullOID.MatchString(pin) {
		return ErrSource
	}
	reader, e := NewGitReader(ReaderConfig{Sandbox: c.mirror.cfg.Sandbox, Bare: c.mirror.cfg.Bare, RepositoryID: c.repository, Pins: map[string]string{ref: pin}})
	if e != nil {
		return e
	}
	snap, e := reader.ResolveLocal(ctx, ref)
	if e != nil {
		return e
	}
	entries, e := reader.ListTree(ctx, snap)
	if e != nil {
		return e
	}
	trust, e := c.meta(snap, entries)
	if e != nil {
		return ErrAdmission
	}
	gate, e := NewAdmissionGate(snap, entries, trust)
	if e != nil {
		return ErrAdmission
	}
	return c.builder.RebuildLocal(ctx, snap, reader, gate)
}

func (c *Collector) probeWithRetry(ctx context.Context) (map[string]string, error) {
	var last error
	for attempt := 0; attempt < 3; attempt++ {
		tips, e := c.mirror.ProbeTips(ctx)
		if e == nil {
			return tips, nil
		}
		last = e
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
	}
	return nil, last
}

// closedSyncError reduces a per-ref failure to the closed label set before it
// reaches Sync's return value or the alert seam. Raw system errors (such as
// the os.WriteFile *PathError from mirror config normalization) embed store
// paths and must never be joined verbatim; only sentinel classes, the two
// closed guard sublabels and the approved ref name survive (KB-009).
func closedSyncError(ref string, e error) error {
	var closed error
	switch {
	case errors.Is(e, ErrGuard):
		closed = ErrGuard
		if e.Error() == "KBK_GUARD:reject_ratio" || e.Error() == "KBK_GUARD:pass_drop" {
			closed = e
		}
	case errors.Is(e, ErrLimit):
		closed = ErrLimit
	case errors.Is(e, ErrAdmission):
		closed = ErrAdmission
	default:
		closed = ErrSource
	}
	return fmt.Errorf("%w:%s", closed, ref)
}

// Sync probes remote tips and rebuilds only changed refs. A failed rebuild
// keeps the old generation (Builder marks it suspect); a missing ref never
// overwrites the old generation with an empty index. Every Refresh/rebuild
// failure and missing-ref suspect event is reduced to a closed label and
// joined into the returned error so Run's OnError seam alerts once per cycle
// (KB-009); per-ref continuation, backoff and keep-old-generation semantics
// are unchanged. Aggregating into the return value (rather than calling
// OnError here) reuses the single Run alert seam, gives exactly one alert per
// cycle, and avoids invoking a trusted callback while c.mu is held.
func (c *Collector) Sync(ctx context.Context) error {
	tips, e := c.probeWithRetry(ctx)
	if e != nil {
		return e
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	refs := append([]string(nil), mirrorRefs...)
	sort.Strings(refs)
	var syncErr error
	for _, ref := range refs {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		tip, present := tips[ref]
		if !present {
			if c.seen[ref] != "" {
				syncErr = errors.Join(syncErr, fmt.Errorf("%w:ref_missing:%s", ErrSource, ref))
				if markErr := c.builder.MarkSuspect(ref); markErr != nil {
					syncErr = errors.Join(syncErr, closedSyncError(ref, markErr))
				}
			}
			continue
		}
		if tip == c.seen[ref] {
			continue
		}
		if c.failures[ref] >= 3 && c.failedTip[ref] == tip {
			continue
		}
		if e := c.mirror.Refresh(ctx, map[string]string{ref: tip}); e != nil {
			c.failures[ref]++
			c.failedTip[ref] = tip
			syncErr = errors.Join(syncErr, closedSyncError(ref, e))
			if markErr := c.builder.MarkSuspect(ref); markErr != nil {
				syncErr = errors.Join(syncErr, closedSyncError(ref, markErr))
			}
			continue
		}
		if e := c.RebuildRef(ctx, ref, tip); e != nil {
			c.failures[ref]++
			c.failedTip[ref] = tip
			syncErr = errors.Join(syncErr, closedSyncError(ref, e))
			if markErr := c.builder.MarkSuspect(ref); markErr != nil {
				syncErr = errors.Join(syncErr, closedSyncError(ref, markErr))
			}
			continue
		}
		c.seen[ref] = tip
		c.failures[ref] = 0
		c.failedTip[ref] = ""
	}
	return syncErr
}

// Run is the D-6 periodic worker: initial 60s interval, bounded probe retries.
func (c *Collector) Run(ctx context.Context, interval time.Duration) error {
	if interval <= 0 {
		interval = 60 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if e := c.Sync(ctx); e != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if c.OnError != nil {
				c.OnError(e)
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func (c *Collector) Seen() map[string]string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := map[string]string{}
	for ref, id := range c.seen {
		out[ref] = id
	}
	return out
}
