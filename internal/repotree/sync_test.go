package repotree

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestAtomicWriteReaderNeverObservesTruncatedPublication(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dw-published.json")
	if err := os.WriteFile(path, []byte("old-complete-manifest"), 0600); err != nil {
		t.Fatal(err)
	}
	entered := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- atomicWriteWithRename(path, []byte("new-complete-manifest"), 0600, func(old, new string) error {
			close(entered)
			<-release
			return os.Rename(old, new)
		})
	}()
	<-entered
	observed, readErr := os.ReadFile(path)
	close(release)
	writeErr := <-done
	if readErr != nil || writeErr != nil {
		t.Fatal(readErr, writeErr)
	}
	if string(observed) != "old-complete-manifest" {
		t.Fatalf("reader observed a partial publication: %q", observed)
	}
	final, err := os.ReadFile(path)
	if err != nil || string(final) != "new-complete-manifest" {
		t.Fatalf("completed publication=%q, %v", final, err)
	}
}

func TestSyncPartialFetchNeverPublishesMixedGeneration(t *testing.T) {
	f := newRepoFixture(t)
	ctx := context.Background()
	runTestGit(t, f.work, "checkout", "-b", "other")
	runTestGit(t, f.work, "push", "origin", "other")
	if _, err := f.syncer.Sync(ctx, "dingwei", f.now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	liveMainBefore := runTestGit(t, f.work, "--git-dir="+f.root, "rev-parse", "refs/heads/main")
	liveOtherBefore := runTestGit(t, f.work, "--git-dir="+f.root, "rev-parse", "refs/heads/other")
	// Advance the two upstream branches independently.
	runTestGit(t, f.work, "checkout", "main")
	writeFixtureFile(t, filepath.Join(f.work, "main-new.txt"), "main-new")
	mainNew := f.commitAll(t, "main new")
	runTestGit(t, f.work, "push", "origin", "main")
	runTestGit(t, f.work, "checkout", "other")
	writeFixtureFile(t, filepath.Join(f.work, "other-new.txt"), "other-new")
	otherNew := f.commitAll(t, "other new")
	runTestGit(t, f.work, "push", "origin", "other")
	// The publication reader must ignore live heads. Reset them to the old pair
	// so the writer+reader architecture mutant starts its direct-fetch probe
	// from the same old state instead of receiving the pushes prematurely.
	runTestGit(t, f.work, "--git-dir="+f.root, "update-ref", "refs/heads/main", liveMainBefore)
	runTestGit(t, f.work, "--git-dir="+f.root, "update-ref", "refs/heads/other", liveOtherBefore)
	before, _, err := readManifest(filepath.Join(f.root, "dw-published.json"), "dingwei")
	if err != nil {
		t.Fatal(err)
	}
	lockDir := filepath.Join(f.root, "refs", "dw-staging", strconv.FormatUint(before.Gen+1, 10), "heads")
	if err := os.MkdirAll(lockDir, 0700); err != nil {
		t.Fatal(err)
	}
	lockPath := filepath.Join(lockDir, "other.lock")
	if err := os.WriteFile(lockPath, []byte("held"), 0600); err != nil {
		t.Fatal(err)
	}
	if report, err := f.syncer.Sync(ctx, "dingwei", f.now.Add(2*time.Minute)); err == nil || report.Status != "SYNC_FAIL" {
		t.Fatalf("partial fetch unexpectedly succeeded: %+v %v", report, err)
	}
	after, _, err := readManifest(filepath.Join(f.root, "dw-published.json"), "dingwei")
	if err != nil {
		t.Fatal(err)
	}
	if after.Gen != before.Gen || after.Branches["main"] == mainNew || after.Branches["other"] == otherNew {
		t.Fatalf("partial staging became published: before=%+v after=%+v", before, after)
	}
	branches, err := f.svc.Branches(ctx, f.actor(), "dingwei")
	if err != nil {
		t.Fatal(err)
	}
	for _, branch := range branches {
		if branch.Commit == mainNew || branch.Commit == otherNew {
			t.Fatal("reader observed partially fetched branch", branches)
		}
	}
	if err := os.Remove(lockPath); err != nil {
		t.Fatal(err)
	}
	if _, err := f.syncer.Sync(ctx, "dingwei", f.now.Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	published, _, err := readManifest(filepath.Join(f.root, "dw-published.json"), "dingwei")
	if err != nil {
		t.Fatal(err)
	}
	if published.Branches["main"] != mainNew || published.Branches["other"] != otherNew {
		t.Fatal("complete retry did not publish one coherent pair", published)
	}
}

func TestSyncHalfWrittenManifestFailsClosed(t *testing.T) {
	f := newRepoFixture(t)
	path := filepath.Join(f.root, "dw-published.json")
	good, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, good[:len(good)/2], 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Branches(context.Background(), f.actor(), "dingwei"); err == nil {
		t.Fatal("half-written manifest was served")
	}
	if err := os.WriteFile(path, good, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestSyncRetainsPinnedGenerationBeyondTwoHistory(t *testing.T) {
	f := newRepoFixture(t)
	first := f.head(t)
	lease, _, err := acquirePin(context.Background(), f.svc.registry, "dingwei", first, f.now)
	if err != nil {
		t.Fatal(err)
	}
	for i := 2; i <= 4; i++ {
		writeFixtureFile(t, filepath.Join(f.work, "generation.txt"), strconv.Itoa(i))
		f.commitAll(t, "generation")
		runTestGit(t, f.work, "push", "origin", "main")
		if _, err := f.syncer.Sync(context.Background(), "dingwei", f.now.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(manifestPath(f.root, lease.rec.Gen)); err != nil {
		t.Fatal("actively pinned old generation was removed", err)
	}
	if err := lease.release(context.Background()); err != nil {
		t.Fatal(err)
	}
	writeFixtureFile(t, filepath.Join(f.work, "generation.txt"), "5")
	f.commitAll(t, "generation")
	runTestGit(t, f.work, "push", "origin", "main")
	if _, err := f.syncer.Sync(context.Background(), "dingwei", f.now.Add(5*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(manifestPath(f.root, lease.rec.Gen)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("unpinned generation beyond history was not cleaned", err)
	}
}

func TestPinConcurrentAndResidualBudgets(t *testing.T) {
	f := newRepoFixture(t)
	commit := f.head(t)
	leases := make([]*pinLease, 0, maxActivePins)
	for i := 0; i < maxActivePins; i++ {
		lease, _, err := acquirePin(context.Background(), f.svc.registry, "dingwei", commit, f.now)
		if err != nil {
			t.Fatal(i, err)
		}
		leases = append(leases, lease)
	}
	if _, _, err := acquirePin(context.Background(), f.svc.registry, "dingwei", commit, f.now); !errors.Is(err, ErrLimit) {
		t.Fatal("ninth active pin accepted", err)
	}
	if err := leases[0].release(context.Background()); err != nil {
		t.Fatal(err)
	}
	lease, _, err := acquirePin(context.Background(), f.svc.registry, "dingwei", commit, f.now)
	if err != nil {
		t.Fatal("released active slot was not reusable", err)
	}
	leases = append(leases[1:], lease)
	// Crash residue with a proven-dead owner counts toward total 64 but not
	// active concurrency before its expiry.
	for i := len(leases); i < maxTotalPins; i++ {
		rec, err := newPinRecord("dingwei", 1, commit, f.now)
		if err != nil {
			t.Fatal(err)
		}
		rec.OwnerPID = 99999999
		raw, err := manifestJSON(Manifest{}) // deliberately exercise validation below, not pin encoding
		_ = raw
		if err == nil {
			t.Fatal("invalid manifest accepted")
		}
		raw = []byte(`{"repo_id":"dingwei","gen":1,"commit":"` + commit + `","request_id":"` + rec.RequestID + `","started_utc":"` + rec.StartedUTC.Format(time.RFC3339Nano) + `","expires_at":"` + rec.ExpiresAt.Format(time.RFC3339Nano) + `","owner_pid":99999999,"owner_start":1}`)
		if err := os.WriteFile(filepath.Join(pinsDir(f.root), rec.RequestID+".json"), raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := acquirePin(context.Background(), f.svc.registry, "dingwei", commit, f.now); !errors.Is(err, ErrLimit) {
		t.Fatal("65th total pin accepted", err)
	}
	for _, lease := range leases {
		_ = lease.release(context.Background())
	}
}

func TestPinTotalBudgetWithOnlyResidual(t *testing.T) {
	f := newRepoFixture(t)
	commit := f.head(t)
	if err := os.MkdirAll(pinsDir(f.root), 0700); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < maxTotalPins; i++ {
		rec, err := newPinRecord("dingwei", 1, commit, f.now)
		if err != nil {
			t.Fatal(err)
		}
		rec.OwnerPID = 99999999
		raw := []byte(`{"repo_id":"dingwei","gen":1,"commit":"` + commit + `","request_id":"` + rec.RequestID + `","started_utc":"` + rec.StartedUTC.Format(time.RFC3339Nano) + `","expires_at":"` + rec.ExpiresAt.Format(time.RFC3339Nano) + `","owner_pid":99999999,"owner_start":1}`)
		if err := os.WriteFile(filepath.Join(pinsDir(f.root), rec.RequestID+".json"), raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	lease, _, err := acquirePin(context.Background(), f.svc.registry, "dingwei", commit, f.now)
	if !errors.Is(err, ErrLimit) || lease != nil {
		_ = lease.release(context.Background())
		t.Fatal("65th residual-only pin accepted", err)
	}
}

func TestPinReaperRequiresProvenDeadOwner(t *testing.T) {
	f := newRepoFixture(t)
	if err := os.MkdirAll(pinsDir(f.root), 0700); err != nil {
		t.Fatal(err)
	}
	live, err := newPinRecord("dingwei", 1, f.head(t), f.now.Add(-2*pinLifetime))
	if err != nil {
		t.Fatal(err)
	}
	dead := live
	dead.RequestID = "00000000000000000000000000000000"
	dead.OwnerPID = 99999999
	dead.OwnerStart = 1
	for _, rec := range []pinRecord{live, dead} {
		raw := []byte(`{"repo_id":"dingwei","gen":1,"commit":"` + rec.Commit + `","request_id":"` + rec.RequestID + `","started_utc":"` + rec.StartedUTC.Format(time.RFC3339Nano) + `","expires_at":"` + rec.ExpiresAt.Format(time.RFC3339Nano) + `","owner_pid":` + strconv.Itoa(rec.OwnerPID) + `,"owner_start":` + strconv.FormatUint(rec.OwnerStart, 10) + `}`)
		if err := os.WriteFile(filepath.Join(pinsDir(f.root), rec.RequestID+".json"), raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	pins, err := readPins(pinsDir(f.root), "dingwei")
	if err != nil {
		t.Fatal(err)
	}
	if err := reapExpired(pinsDir(f.root), pins, f.now); err != nil {
		t.Fatal(err)
	}
	if _, ok := pins[live.RequestID+".json"]; !ok {
		t.Fatal("expired pin with live owner was reaped")
	}
	if _, ok := pins[dead.RequestID+".json"]; ok {
		t.Fatal("expired pin with proven-dead owner was not reaped")
	}
}

func TestLocalGitOutputLimit(t *testing.T) {
	f := newRepoFixture(t)
	entries, err := (LocalGit{}).listTree(context.Background(), f.root, f.head(t), "", false)
	if err != nil {
		t.Fatal(err)
	}
	var oid string
	for _, entry := range entries {
		if entry.Name == "README.md" {
			oid = entry.OID
		}
	}
	if oid == "" {
		t.Fatal("README OID absent")
	}
	if _, err := (LocalGit{}).catBlob(context.Background(), f.root, oid, 2); !errors.Is(err, ErrLimit) {
		t.Fatal("stdout limit did not kill bounded read", err)
	}
}

func TestSnapshotDeduplicatesRetainedCurrentAfterCrashBeforeRename(t *testing.T) {
	f := newRepoFixture(t)
	publishedPath := filepath.Join(f.root, "dw-published.json")
	raw, err := os.ReadFile(publishedPath)
	if err != nil {
		t.Fatal(err)
	}
	current, _, err := readManifest(publishedPath, "dingwei")
	if err != nil {
		t.Fatal(err)
	}
	if err := atomicWrite(manifestPath(f.root, current.Gen), raw, 0600); err != nil {
		t.Fatal(err)
	}
	snap, err := f.svc.registry.loadSnapshot("dingwei")
	if err != nil || len(snap.Retained) != 0 || len(snap.Closed) != 1 {
		t.Fatalf("identical pre-rename retained copy was not deduplicated: %s %v", debugSnapshot(snap), err)
	}
	// A different manifest at the same generation is not a harmless crash copy.
	current.SyncUTC = current.SyncUTC.Add(time.Second)
	raw, err = manifestJSON(current)
	if err != nil {
		t.Fatal(err)
	}
	if err := atomicWrite(manifestPath(f.root, current.Gen), raw, 0600); err == nil {
		// atomicWrite itself is intentionally byte-agnostic; validation happens
		// at the publication/read boundary.
		if _, err := f.svc.registry.loadSnapshot("dingwei"); err == nil {
			t.Fatal("different same-generation retained bytes accepted")
		}
	} else {
		t.Fatal(err)
	}
}
