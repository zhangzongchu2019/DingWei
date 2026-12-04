package kbpoc

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func kb009Source(t *testing.T, files map[string]string) (string, map[string]string) {
	t.Helper()
	source := t.TempDir()
	os.Chmod(source, 0700)
	command(t, source, "init", "--template=", "-b", "main")
	for path, body := range files {
		full := filepath.Join(source, path)
		os.MkdirAll(filepath.Dir(full), 0700)
		if e := os.WriteFile(full, []byte(body), 0600); e != nil {
			t.Fatal(e)
		}
	}
	command(t, source, "add", ".")
	command(t, source, "commit", "-m", "kb009 fixture")
	pins := map[string]string{"main": command(t, source, "rev-parse", "refs/heads/main")}
	return source, pins
}

func kb009Rig(t *testing.T, files map[string]string, meta MetaSource) (*Mirror, *Builder, *Collector, string, map[string]string) {
	t.Helper()
	source, pins := kb009Source(t, files)
	sandbox := t.TempDir()
	os.Chmod(sandbox, 0700)
	bare := filepath.Join(sandbox, "mirror.git")
	mirror, e := PrepareMirror(context.Background(), MirrorConfig{Sandbox: sandbox, Bare: bare, Source: source, RepositoryID: "test-repo", Pins: pins})
	if e != nil {
		t.Fatalf("prepare mirror: %v", e)
	}
	index := filepath.Join(sandbox, "index")
	os.Mkdir(index, 0700)
	builder, e := NewBuilder(sandbox, index, "test-enterprise", "test-repo", DefaultBudget(), time.Now)
	if e != nil {
		t.Fatalf("builder: %v", e)
	}
	collector, e := NewCollector(mirror, builder, "test-repo", meta)
	if e != nil {
		t.Fatalf("collector: %v", e)
	}
	return mirror, builder, collector, source, pins
}

func kb009MetaWithout(enterprise string, omit ...string) MetaSource {
	return func(s Snapshot, entries []TreeEntry) (TrustedMetadata, error) {
		trust, e := devMeta(enterprise)(s, entries)
		if e != nil {
			return TrustedMetadata{}, e
		}
		for _, path := range omit {
			delete(trust.Documents, MetadataKey(s, path))
		}
		return trust, nil
	}
}

func TestKB009RejectionSkipClosedLabels(t *testing.T) {
	files := map[string]string{
		"docs/README.md":           "# Good\nSafe fixture body.\n",
		"docs/design/bad.md":       "# Bad\npassword = hunter2secret\n",
		"docs/runbooks/nometa.md":  "# NoMeta\nSafe fixture body.\n",
	}
	_, builder, collector, _, pins := kb009Rig(t, files, kb009MetaWithout("test-enterprise", "docs/runbooks/nometa.md"))
	if e := collector.RebuildRef(context.Background(), "main", pins["main"]); e != nil {
		t.Fatalf("KB009_REJECTION_ABORTED_WHOLE_GEN %v", e)
	}
	gen, state, e := builder.LoadCurrent("main")
	if e != nil || state != "active" {
		t.Fatalf("KB009_SKIPPED_GEN_NOT_PUBLISHED %v %q", e, state)
	}
	if len(gen.Documents) != 1 || gen.Documents[0].Path != "docs/README.md" {
		t.Fatalf("KB009_WRONG_DOC_SET %d", len(gen.Documents))
	}
	if gen.Stats.Rejected != 2 || gen.Stats.Rejections["KBK_META"] != 1 || gen.Stats.Rejections["KBK_CONTENT"] != 1 {
		t.Fatalf("KB009_CLOSED_LABEL_COUNTS_WRONG %+v", gen.Stats)
	}
	for label := range gen.Stats.Rejections {
		if label != "KBK_META" && label != "KBK_CONTENT" {
			t.Fatalf("KB009_LABEL_NOT_CLOSED %q", label)
		}
	}
	for _, doc := range gen.Documents {
		if strings.Contains(doc.Path, "bad.md") || strings.Contains(doc.Path, "nometa.md") {
			t.Fatal("KB009_REJECTED_DOC_INDEXED")
		}
	}
}

func TestKB009StructuralFailureAbortsWholeGen(t *testing.T) {
	files := map[string]string{
		"docs/README.md":          "# Good\nSafe fixture body.\n",
		"docs/design/second.md":   "# Second\nSafe fixture body.\n",
	}
	_, builder, _, _, pins := kb009Rig(t, files, devMeta("test-enterprise"))
	ctx := context.Background()
	reader, e := NewGitReader(ReaderConfig{Sandbox: builder.sandbox, Bare: filepath.Join(builder.sandbox, "mirror.git"), RepositoryID: "test-repo", Pins: pins})
	if e != nil {
		t.Fatal(e)
	}
	snap, e := reader.ResolveLocal(ctx, "main")
	if e != nil {
		t.Fatal(e)
	}
	entries, e := reader.ListTree(ctx, snap)
	if e != nil {
		t.Fatal(e)
	}
	tampered := append([]TreeEntry(nil), entries...)
	for i := range tampered {
		if tampered[i].Path == "docs/design/second.md" {
			tampered[i].Mode = ModeExecutable
		}
	}
	trust, e := devMeta("test-enterprise")(snap, entries)
	if e != nil {
		t.Fatal(e)
	}
	gate, e := NewAdmissionGate(snap, tampered, trust)
	if e != nil {
		t.Fatal(e)
	}
	err := builder.RebuildLocal(ctx, snap, reader, gate)
	if !errors.Is(err, ErrAdmission) {
		t.Fatalf("KB009_STRUCTURAL_FAILURE_NOT_ABORT %v", err)
	}
	if _, _, e := builder.LoadCurrent("main"); e == nil {
		t.Fatal("KB009_STRUCTURAL_FAILURE_PUBLISHED")
	}
}

func TestKB009SystemReadFailureAborts(t *testing.T) {
	files := map[string]string{"docs/README.md": "# Good\nSafe fixture body.\n"}
	_, builder, collector, _, pins := kb009Rig(t, files, devMeta("test-enterprise"))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := collector.RebuildRef(ctx, "main", pins["main"])
	if err == nil {
		t.Fatal("KB009_CANCELLED_CTX_PUBLISHED")
	}
	if errors.Is(err, ErrGuard) {
		t.Fatalf("KB009_SYSTEM_FAILURE_COUNTED_AS_GUARD %v", err)
	}
	if _, _, e := builder.LoadCurrent("main"); e == nil {
		t.Fatal("KB009_SYSTEM_FAILURE_PUBLISHED")
	}
}

func TestKB009GuardRejectRatioFirstGen(t *testing.T) {
	files := map[string]string{"docs/README.md": "# Good\nSafe fixture body.\n"}
	for i := 0; i < 9; i++ {
		files["docs/design/bad"+string(rune('a'+i))+".md"] = "# Bad\npassword = hunter2secret\n"
	}
	_, builder, collector, _, pins := kb009Rig(t, files, devMeta("test-enterprise"))
	err := collector.RebuildRef(context.Background(), "main", pins["main"])
	if !errors.Is(err, ErrGuard) || !strings.Contains(err.Error(), "reject_ratio") {
		t.Fatalf("KB009_RATIO_GUARD_NOT_TRIPPED %v", err)
	}
	if _, _, e := builder.LoadCurrent("main"); e == nil {
		t.Fatal("KB009_RATIO_GUARD_PUBLISHED")
	}
}

func TestKB009GuardPassDropKeepsOldGen(t *testing.T) {
	files := map[string]string{
		"docs/README.md":         "# Good\nSafe fixture body.\n",
		"docs/design/two.md":     "# Two\nSafe fixture body.\n",
		"docs/design/three.md":   "# Three\nSafe fixture body.\n",
		"docs/runbooks/four.md":  "# Four\nSafe fixture body.\n",
	}
	mirror, builder, collector, source, pins := kb009Rig(t, files, devMeta("test-enterprise"))
	ctx := context.Background()
	if e := collector.RebuildRef(ctx, "main", pins["main"]); e != nil {
		t.Fatalf("first gen: %v", e)
	}
	oldGen, _, e := builder.LoadCurrent("main")
	if e != nil || len(oldGen.Documents) != 4 {
		t.Fatalf("first gen wrong: %v %d", e, len(oldGen.Documents))
	}
	command(t, source, "checkout", "-q", "main")
	for _, name := range []string{"docs/design/two.md", "docs/design/three.md", "docs/runbooks/four.md"} {
		command(t, source, "rm", "-q", name)
	}
	command(t, source, "commit", "-m", "shrink corpus")
	newTip := command(t, source, "rev-parse", "refs/heads/main")
	if e := mirror.Refresh(ctx, map[string]string{"main": newTip}); e != nil {
		t.Fatal(e)
	}
	err := collector.RebuildRef(ctx, "main", newTip)
	if !errors.Is(err, ErrGuard) || !strings.Contains(err.Error(), "pass_drop") {
		t.Fatalf("KB009_PASS_DROP_GUARD_NOT_TRIPPED %v", err)
	}
	kept, state, e := builder.LoadCurrent("main")
	if e != nil || len(kept.Documents) != 4 || kept.Snapshot.Commit != pins["main"] {
		t.Fatalf("KB009_OLD_GEN_NOT_KEPT %v %d %q", e, len(kept.Documents), state)
	}
}

func TestKB009FirstGenLowRatioPublishes(t *testing.T) {
	files := map[string]string{
		"docs/README.md":     "# Good\nSafe fixture body.\n",
		"docs/design/bad.md": "# Bad\npassword = hunter2secret\n",
	}
	_, builder, collector, _, pins := kb009Rig(t, files, devMeta("test-enterprise"))
	if e := collector.RebuildRef(context.Background(), "main", pins["main"]); e != nil {
		t.Fatalf("KB009_LOW_RATIO_FIRST_GEN_BLOCKED %v", e)
	}
	gen, _, e := builder.LoadCurrent("main")
	if e != nil || len(gen.Documents) != 1 || gen.Stats.Rejected != 1 {
		t.Fatalf("KB009_LOW_RATIO_GEN_WRONG %v %+v", e, gen.Stats)
	}
}

func TestKB010TrustedRootWhitelist(t *testing.T) {
	rootA := t.TempDir()
	os.Chmod(rootA, 0700)
	rootB := t.TempDir()
	os.Chmod(rootB, 0700)
	sandbox := filepath.Join(rootB, "sbx")
	os.Mkdir(sandbox, 0700)
	inner := filepath.Join(sandbox, "index")
	os.Mkdir(inner, 0700)
	t.Cleanup(func() { SetTrustedRoots([]string{"/tmp"}) })
	if e := SetTrustedRoots([]string{rootA}); e != nil {
		t.Fatal(e)
	}
	if privateWithin(sandbox, inner) == nil {
		t.Fatal("KB010_OUT_OF_WHITELIST_ACCEPTED")
	}
	if validSandbox(sandbox) == nil {
		t.Fatal("KB010_VALID_SANDBOX_OUT_OF_WHITELIST_ACCEPTED")
	}
	if _, e := NewBuilder(sandbox, inner, "test-enterprise", "test-repo", DefaultBudget(), time.Now); e == nil {
		t.Fatal("KB010_BUILDER_OUT_OF_WHITELIST_ACCEPTED")
	}
	if e := SetTrustedRoots([]string{rootA, rootB}); e != nil {
		t.Fatal(e)
	}
	if e := privateWithin(sandbox, inner); e != nil {
		t.Fatalf("KB010_WHITELISTED_ROOT_REJECTED %v", e)
	}
	if e := SetTrustedRoots([]string{"/tmp"}); e != nil {
		t.Fatal(e)
	}
	if e := privateWithin(sandbox, inner); e != nil {
		t.Fatalf("KB010_DEFAULT_TMP_REJECTED %v", e)
	}
}

func TestKB010WhitelistValidation(t *testing.T) {
	t.Cleanup(func() { SetTrustedRoots([]string{"/tmp"}) })
	for _, bad := range [][]string{nil, {}, {"relative/path"}, {"/"}, {"/tmp", "/tmp"}, {"/nonexistent-kb-root"}} {
		if e := SetTrustedRoots(bad); e == nil {
			t.Fatalf("KB010_BAD_WHITELIST_ACCEPTED %v", bad)
		}
	}
	dir := t.TempDir()
	os.Chmod(dir, 0700)
	link := filepath.Join(t.TempDir(), "link")
	os.Symlink(dir, link)
	if e := SetTrustedRoots([]string{link}); e == nil {
		t.Fatal("KB010_SYMLINK_ROOT_ACCEPTED")
	}
}

func TestKB010Non0700Rejected(t *testing.T) {
	sandbox := t.TempDir()
	os.Chmod(sandbox, 0755)
	inner := filepath.Join(sandbox, "index")
	os.Mkdir(inner, 0700)
	if privateWithin(sandbox, inner) == nil {
		t.Fatal("KB010_NON_0700_ACCEPTED")
	}
	if _, e := NewBuilder(sandbox, inner, "test-enterprise", "test-repo", DefaultBudget(), time.Now); e == nil {
		t.Fatal("KB010_BUILDER_NON_0700_ACCEPTED")
	}
}

// KB-009 periodic-path contract: a 90% rejection generation reached through
// the periodic Sync/Run worker must alert exactly once via OnError, keep the
// old generation suspect and never publish the new one.
func TestKB009PeriodicGuardAlertOnce(t *testing.T) {
	files := map[string]string{"docs/README.md": "# Good\nSafe fixture body.\n"}
	_, builder, collector, source, pins := kb009Rig(t, files, devMeta("test-enterprise"))
	ctx := context.Background()
	if e := collector.Sync(ctx); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 9; i++ {
		advanceSource(t, source, RefMain, "docs/design/bad"+string(rune('a'+i))+".md", "# Bad\npassword = hunter2secret\n")
	}
	var alerts []error
	runCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	collector.OnError = func(e error) {
		alerts = append(alerts, e)
		cancel()
	}
	_ = collector.Run(runCtx, time.Hour)
	if len(alerts) != 1 {
		t.Fatalf("KB009_PERIODIC_ALERT_NOT_EXACTLY_ONCE alerts=%d", len(alerts))
	}
	if !errors.Is(alerts[0], ErrGuard) || !strings.Contains(alerts[0].Error(), "reject_ratio") {
		t.Fatalf("KB009_PERIODIC_ALERT_NOT_GUARD %v", alerts[0])
	}
	if strings.Contains(alerts[0].Error(), source) || strings.Contains(alerts[0].Error(), builder.root) {
		t.Fatalf("KB009_PERIODIC_ALERT_LEAKS_PATH %v", alerts[0])
	}
	gen, state, e := builder.LoadCurrent(RefMain)
	if e != nil || state != "suspect" || gen.Snapshot.Commit != pins[RefMain] || len(gen.Documents) != 1 {
		t.Fatalf("KB009_PERIODIC_OLD_GEN_NOT_KEPT state=%s commit=%s docs=%d err=%v", state, gen.Snapshot.Commit, len(gen.Documents), e)
	}
	if collector.Seen()[RefMain] != pins[RefMain] {
		t.Fatalf("KB009_PERIODIC_NEW_GEN_PUBLISHED seen=%s", collector.Seen()[RefMain])
	}
}

// Multiple failing refs in one cycle aggregate into a single closed-label
// alert; the callback is never invoked per ref.
func TestPeriodicSyncAggregatesOneAlert(t *testing.T) {
	_, _, collector, source, _ := mirrorRig(t)
	ctx := context.Background()
	if e := collector.Sync(ctx); e != nil {
		t.Fatal(e)
	}
	collector.meta = func(Snapshot, []TreeEntry) (TrustedMetadata, error) {
		return TrustedMetadata{}, os.ErrPermission
	}
	for _, ref := range mirrorRefs {
		advanceSource(t, source, ref, "docs/README.md", "# Advance "+ref+"\nAggregation fixture body.\n")
	}
	var alerts []error
	runCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	collector.OnError = func(e error) {
		alerts = append(alerts, e)
		cancel()
	}
	_ = collector.Run(runCtx, time.Hour)
	if len(alerts) != 1 {
		t.Fatalf("KB009_AGGREGATED_ALERT_NOT_ONCE alerts=%d", len(alerts))
	}
	if !errors.Is(alerts[0], ErrAdmission) {
		t.Fatalf("KB009_AGGREGATED_ALERT_CLASS_WRONG %v", alerts[0])
	}
	for _, ref := range mirrorRefs {
		if !strings.Contains(alerts[0].Error(), "KBK_ADMISSION:"+ref) {
			t.Fatalf("KB009_AGGREGATED_ALERT_REF_MISSING %s %v", ref, alerts[0])
		}
	}
}
