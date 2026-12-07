package repotree

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

type testAuthorizer struct {
	mu    sync.Mutex
	allow bool
	calls int
}

func (a *testAuthorizer) Authorize(context.Context, Actor, string, time.Time) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.calls++
	if !a.allow {
		return ErrForbidden
	}
	return nil
}
func (a *testAuthorizer) set(v bool) { a.mu.Lock(); a.allow = v; a.mu.Unlock() }

func runTestGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=redacted@dw123.ai", "GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=redacted@dw123.ai", "GIT_CONFIG_NOSYSTEM=1")
	raw, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, raw)
	}
	return strings.TrimSpace(string(raw))
}

type repoFixture struct {
	root   string
	work   string
	syncer *Syncer
	svc    *Service
	auth   *testAuthorizer
	cursor *CursorCodec
	now    time.Time
}

func newRepoFixture(t *testing.T) *repoFixture {
	t.Helper()
	base := t.TempDir()
	root := filepath.Join(base, "mirror.git")
	work := filepath.Join(base, "work")
	runTestGit(t, base, "init", "--bare", root)
	runTestGit(t, base, "init", work)
	runTestGit(t, work, "config", "user.name", "Test")
	runTestGit(t, work, "config", "user.email", "redacted@dw123.ai")
	if err := os.MkdirAll(filepath.Join(work, "docs"), 0755); err != nil {
		t.Fatal(err)
	}
	writeFixtureFile(t, filepath.Join(work, "README.md"), "hello\n")
	writeFixtureFile(t, filepath.Join(work, "docs", "a.txt"), "a\n")
	writeFixtureFile(t, filepath.Join(work, "docs", "z.txt"), "z\n")
	runTestGit(t, work, "add", ".")
	runTestGit(t, work, "commit", "-m", "initial")
	runTestGit(t, work, "branch", "-M", "main")
	runTestGit(t, work, "remote", "add", "origin", root)
	runTestGit(t, work, "--git-dir="+root, "remote", "add", "origin", work)
	runTestGit(t, work, "push", "origin", "main")
	registry, err := NewRegistry(map[string]string{"dingwei": root})
	if err != nil {
		t.Fatal(err)
	}
	syncer, err := NewSyncer(registry)
	if err != nil {
		t.Fatal(err)
	}
	key := bytes.Repeat([]byte{0x42}, 32)
	cursor, err := NewCursorCodec(key)
	if err != nil {
		t.Fatal(err)
	}
	auth := &testAuthorizer{allow: true}
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	svc, err := NewService(ServiceConfig{Registry: registry, Auth: auth, Cursor: cursor, Now: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	f := &repoFixture{root: root, work: work, syncer: syncer, svc: svc, auth: auth, cursor: cursor, now: now}
	if _, err := syncer.Sync(context.Background(), "dingwei", now); err != nil {
		t.Fatal(err)
	}
	return f
}

func writeFixtureFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}
func (f *repoFixture) commitAll(t *testing.T, message string) string {
	t.Helper()
	runTestGit(t, f.work, "add", "-A")
	runTestGit(t, f.work, "commit", "-m", message)
	return runTestGit(t, f.work, "rev-parse", "HEAD")
}
func (f *repoFixture) head(t *testing.T) string { return runTestGit(t, f.work, "rev-parse", "HEAD") }
func (f *repoFixture) actor() Actor             { return Actor{PrincipalID: "member", TenantKey: "FEISHU_ID_FAKE_TEST_9f86d08188"} }

func TestLocalGitBranchesPaginationAndBlob(t *testing.T) {
	f := newRepoFixture(t)
	ctx := context.Background()
	branches, err := f.svc.Branches(ctx, f.actor(), "dingwei")
	if err != nil || len(branches) != 1 || branches[0].Name != "main" || branches[0].Commit != f.head(t) {
		t.Fatal(branches, err)
	}
	root, err := f.svc.ListDir(ctx, f.actor(), "dingwei", f.head(t), "", "", 500)
	if err != nil || len(root.Entries) != 2 {
		t.Fatal(root, err)
	}
	page1, err := f.svc.ListDir(ctx, f.actor(), "dingwei", f.head(t), "docs", "", 1)
	if err != nil || len(page1.Entries) != 1 || page1.Entries[0].Name != "a.txt" || page1.NextCursor == "" {
		t.Fatal(page1, err)
	}
	page2, err := f.svc.ListDir(ctx, f.actor(), "dingwei", f.head(t), "docs", page1.NextCursor, 1)
	if err != nil || len(page2.Entries) != 1 || page2.Entries[0].Name != "z.txt" || page2.NextCursor != "" {
		t.Fatal(page2, err)
	}
	blob, err := f.svc.ReadBlob(ctx, f.actor(), "dingwei", f.head(t), "docs/a.txt")
	if err != nil || blob.Text != "a\n" || blob.Binary || blob.Mode != "100644" || blob.Size != 2 {
		t.Fatal(blob, err)
	}
}

func TestLocalGitDefaultDenyAndClosedCommit(t *testing.T) {
	f := newRepoFixture(t)
	f.auth.set(false)
	if _, err := f.svc.Branches(context.Background(), f.actor(), "dingwei"); !errors.Is(err, ErrForbidden) {
		t.Fatal("zero-default branch read", err)
	}
	f.auth.set(true)
	writeFixtureFile(t, filepath.Join(f.work, "unpublished.txt"), "secret")
	unpublished := f.commitAll(t, "unpublished")
	if _, err := f.svc.ReadBlob(context.Background(), f.actor(), "dingwei", unpublished, "unpublished.txt"); !errors.Is(err, ErrNotFound) {
		t.Fatal("commit outside manifest closure accepted", err)
	}
}

func TestUnregisteredRepositoryPrecedesAuthorization(t *testing.T) {
	f := newRepoFixture(t)
	f.auth.set(false)
	calls := f.auth.calls
	if _, err := f.svc.Branches(context.Background(), f.actor(), "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unregistered repository without grant: %v", err)
	}
	if f.auth.calls != calls {
		t.Fatal("unregistered repository reached Authorize")
	}
	if _, err := f.svc.Branches(context.Background(), f.actor(), "dingwei"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("registered repository without grant: %v", err)
	}
	if f.auth.calls != calls+1 {
		t.Fatal("registered repository did not reach Authorize exactly once")
	}
}

func TestLocalGitPathAndModeBoundaries(t *testing.T) {
	f := newRepoFixture(t)
	for _, path := range []string{"../secret", "/etc/passwd", "docs/../README.md", "docs\\a.txt", "docs/%2e%2e/x", "-option", "docs/\x00x", "docs/a:b"} {
		if _, err := f.svc.ReadBlob(context.Background(), f.actor(), "dingwei", f.head(t), path); !errors.Is(err, ErrInvalid) {
			t.Errorf("path %q accepted: %v", path, err)
		}
	}
	if err := os.Symlink("a.txt", filepath.Join(f.work, "docs", "link")); err != nil {
		t.Fatal(err)
	}
	commit := f.head(t)
	runTestGit(t, f.work, "add", "docs/link")
	runTestGit(t, f.work, "update-index", "--add", "--cacheinfo", "160000,"+commit+",docs/submodule")
	runTestGit(t, f.work, "commit", "-m", "unsafe modes")
	newHead := f.head(t)
	runTestGit(t, f.work, "push", "origin", "main")
	if _, err := f.syncer.Sync(context.Background(), "dingwei", f.now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"docs/link", "docs/submodule"} {
		if _, err := f.svc.ReadBlob(context.Background(), f.actor(), "dingwei", newHead, path); !errors.Is(err, ErrInvalid) {
			t.Errorf("unsafe mode %s accepted: %v", path, err)
		}
	}
}

type sizeMismatchGit struct{ LocalGit }

func (g sizeMismatchGit) listTree(ctx context.Context, root, commit, dir string, exact bool) ([]treeEntry, error) {
	entries, err := g.LocalGit.listTree(ctx, root, commit, dir, exact)
	if err == nil && exact && len(entries) == 1 {
		entries[0].Size++ // declared size disagrees with the same blob's real bytes
	}
	return entries, err
}

func TestLocalGitRejectsDeclaredActualSizeMismatch(t *testing.T) {
	f := newRepoFixture(t)
	svc, err := NewService(ServiceConfig{Registry: f.svc.registry, Git: sizeMismatchGit{}, Auth: f.auth, Cursor: f.cursor, Now: func() time.Time { return f.now }})
	if err != nil {
		t.Fatal(err)
	}
	blob, err := svc.ReadBlob(context.Background(), f.actor(), "dingwei", f.head(t), "README.md")
	if !errors.Is(err, ErrInvalid) || blob.Text != "" {
		t.Fatalf("size mismatch returned content: %+v, %v", blob, err)
	}
}

func TestLocalGitBinaryAndSizeBoundaries(t *testing.T) {
	f := newRepoFixture(t)
	if err := os.WriteFile(filepath.Join(f.work, "nul.bin"), []byte{'a', 0, 'b'}, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.work, "invalid.bin"), []byte{0xff, 0xfe}, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.work, "large.bin"), bytes.Repeat([]byte{'x'}, blobMaxBytes+1), 0644); err != nil {
		t.Fatal(err)
	}
	head := f.commitAll(t, "binary")
	runTestGit(t, f.work, "push", "origin", "main")
	if _, err := f.syncer.Sync(context.Background(), "dingwei", f.now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"nul.bin", "invalid.bin"} {
		blob, err := f.svc.ReadBlob(context.Background(), f.actor(), "dingwei", head, path)
		if err != nil || !blob.Binary || blob.Text != "" {
			t.Fatalf("%s binary gate: %+v %v", path, blob, err)
		}
	}
	if _, err := f.svc.ReadBlob(context.Background(), f.actor(), "dingwei", head, "large.bin"); !errors.Is(err, ErrLimit) {
		t.Fatal("declared oversized blob accepted", err)
	}
}

func TestCursorBindingIntegrityAndFreshness(t *testing.T) {
	f := newRepoFixture(t)
	oldHead := f.head(t)
	page, err := f.svc.ListDir(context.Background(), f.actor(), "dingwei", oldHead, "docs", "", 1)
	if err != nil {
		t.Fatal(err)
	}
	writeFixtureFile(t, filepath.Join(f.work, "docs", "aa-new.txt"), "new")
	newHead := f.commitAll(t, "new entry")
	runTestGit(t, f.work, "push", "origin", "main")
	if _, err := f.syncer.Sync(context.Background(), "dingwei", f.now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.ListDir(context.Background(), f.actor(), "dingwei", newHead, "docs", page.NextCursor, 1); !errors.Is(err, ErrCursorContext) {
		t.Fatal("cross-commit cursor accepted", err)
	}
	parts := strings.Split(page.NextCursor, ".")
	raw, err := base64.RawURLEncoding.Strict().DecodeString(parts[0])
	if err != nil {
		t.Fatal(err)
	}
	var payload cursorPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatal(err)
	}
	payload.LastName = "z.txt" // valid JSON and context, but no longer signed bytes
	raw, err = json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	parts[0] = base64.RawURLEncoding.EncodeToString(raw)
	if _, err := f.svc.ListDir(context.Background(), f.actor(), "dingwei", oldHead, "docs", strings.Join(parts, "."), 1); !errors.Is(err, ErrCursorIntegrity) {
		t.Fatal("valid-JSON tampering did not fail at HMAC integrity", err)
	}
	f.svc.now = func() time.Time { return f.now.Add(cursorTTL + time.Second) }
	if _, err := f.svc.ListDir(context.Background(), f.actor(), "dingwei", oldHead, "docs", page.NextCursor, 1); !errors.Is(err, ErrCursorExpired) {
		t.Fatal("expired cursor accepted", err)
	}
	f.svc.now = func() time.Time { return f.now }
	missing, err := f.cursor.Encode("dingwei", oldHead, "docs", "not-present", f.now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.ListDir(context.Background(), f.actor(), "dingwei", oldHead, "docs", missing, 1); !errors.Is(err, ErrCursorContext) {
		t.Fatal("missing continuation name accepted", err)
	}
}

type blockingBlobGit struct {
	LocalGit
	started chan struct{}
	release chan struct{}
	once    sync.Once
}

func (g *blockingBlobGit) catBlob(ctx context.Context, root, oid string, max int64) ([]byte, error) {
	g.once.Do(func() { close(g.started) })
	select {
	case <-g.release:
		return g.LocalGit.catBlob(ctx, root, oid, max)
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func TestSlowReadRevocationDropsBytes(t *testing.T) {
	f := newRepoFixture(t)
	git := &blockingBlobGit{started: make(chan struct{}), release: make(chan struct{})}
	svc, err := NewService(ServiceConfig{Registry: f.svc.registry, Git: git, Auth: f.auth, Cursor: f.cursor, Now: func() time.Time { return f.now }})
	if err != nil {
		t.Fatal(err)
	}
	type answer struct {
		blob Blob
		err  error
	}
	done := make(chan answer, 1)
	go func() {
		blob, err := svc.ReadBlob(context.Background(), f.actor(), "dingwei", f.head(t), "README.md")
		done <- answer{blob, err}
	}()
	<-git.started
	f.auth.set(false)
	close(git.release)
	got := <-done
	if !errors.Is(got.err, ErrForbidden) || got.blob.Text != "" || len(got.blob.Data) != 0 {
		t.Fatalf("revocation after slow read returned bytes: %+v %v", got.blob, got.err)
	}
}

func TestPreviewImageAndDownloadRevocationDropsRawData(t *testing.T) {
	f := newRepoFixture(t)
	png := testPNG(t, 1, 1)
	writeFixtureFile(t, filepath.Join(f.work, "README.md"), "![pixel](pixel.png)\n")
	if err := os.WriteFile(filepath.Join(f.work, "pixel.png"), png, 0644); err != nil {
		t.Fatal(err)
	}
	writeFixtureFile(t, filepath.Join(f.work, "download.bin"), "download-secret")
	head := f.commitAll(t, "preview image and download")
	runTestGit(t, f.work, "push", "origin", "main")
	if _, err := f.syncer.Sync(context.Background(), "dingwei", f.now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	previewBlob, err := f.svc.ReadBlob(context.Background(), f.actor(), "dingwei", head, "README.md")
	if err != nil {
		t.Fatal(err)
	}
	preview := BuildPreview("dingwei", head, "README.md", previewBlob)
	if len(preview.Images) != 1 || preview.Images[0].Path != "pixel.png" {
		t.Fatalf("unexpected preview closure: %+v", preview)
	}
	for _, path := range []string{"pixel.png", "download.bin"} {
		blob, err := f.svc.ReadBlob(context.Background(), f.actor(), "dingwei", head, path)
		if err != nil || len(blob.Data) == 0 {
			t.Fatalf("authorized %s setup read: %+v %v", path, blob, err)
		}
	}
	f.auth.set(false)
	for _, path := range []string{"README.md", "pixel.png", "download.bin"} {
		blob, err := f.svc.ReadBlob(context.Background(), f.actor(), "dingwei", head, path)
		if !errors.Is(err, ErrForbidden) || blob.Text != "" || len(blob.Data) != 0 {
			t.Fatalf("revoked pINTERNAL_REVIEW_REFERENCE_REMOVED returned raw bytes: path=%s blob=%+v err=%v", path, blob, err)
		}
	}
}

func TestParseTreeDirectoryLimit(t *testing.T) {
	var raw bytes.Buffer
	for i := 0; i <= maxDirectoryItems; i++ {
		fmt.Fprintf(&raw, "100644 blob %s 1\tf%06d%c", strings.Repeat("a", 40), i, 0)
	}
	if _, err := parseTree(raw.Bytes(), false); !errors.Is(err, ErrLimit) {
		t.Fatal("over-limit tree accepted", err)
	}
}

func TestManifestBranchOrder(t *testing.T) {
	f := newRepoFixture(t)
	snap, err := f.svc.registry.loadSnapshot("dingwei")
	if err != nil {
		t.Fatal(err)
	}
	got := publishedBranches(snap)
	sort.Strings(got)
	if len(got) != 1 || !strings.HasPrefix(got[0], "main=") {
		t.Fatal(got)
	}
}
