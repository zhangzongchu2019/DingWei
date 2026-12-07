package kbpoc

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func mirrorSource(t *testing.T) (string, map[string]string) {
	t.Helper()
	source := t.TempDir()
	os.Chmod(source, 0700)
	command(t, source, "init", "--template=", "-b", "main")
	files := map[string]string{
		"docs/README.md":            "# Intro\nSafe fixture body.\n",
		"docs/design/x.md":          "# Design\nFixture design body.\n",
		"docs/runbooks/RELEASE.md":  "# Release\nFixture release body.\n",
		"INTERNAL_REVIEW_REFERENCE_REMOVED":  "# Report\nFixture report body.\n",
		"docs/rulings/rules.md":     "# Rulings\nFixture ruling body.\n",
		"openspec/spec.md":          "# Spec\nFixture spec body.\n",
		"runbooks/team/README.md":   "# Team\nFixture runbook body.\n",
		"INTERNAL_REVIEW_REFERENCE_REMOVED": "NEVER_INDEXED\n",
	}
	for path, body := range files {
		full := filepath.Join(source, path)
		os.MkdirAll(filepath.Dir(full), 0700)
		if e := os.WriteFile(full, []byte(body), 0600); e != nil {
			t.Fatal(e)
		}
	}
	command(t, source, "add", ".")
	command(t, source, "commit", "-m", "fixture base")
	for _, ref := range []string{RefPreprod, RefRulings, RefTasks} {
		command(t, source, "branch", ref)
	}
	pins := map[string]string{}
	for _, ref := range mirrorRefs {
		pins[ref] = command(t, source, "rev-parse", "refs/heads/"+ref)
	}
	return source, pins
}

func devMeta(enterprise string) MetaSource {
	return func(s Snapshot, entries []TreeEntry) (TrustedMetadata, error) {
		trust := TrustedMetadata{
			Enterprise:   enterprise,
			Owners:       map[string]string{"curator": enterprise},
			OwnerDomains: map[string]string{"curator": "D1"},
			Types:        map[string]bool{"doc": true},
			Documents:    map[string]Meta{},
		}
		for _, entry := range entries {
			if allowed, _ := CheckPath(s.Ref, entry.Path, entry.Mode); !allowed {
				continue
			}
			trust.Documents[MetadataKey(s, entry.Path)] = Meta{
				DomainLevel: "D1", OwnerKey: "curator", Visibility: "restricted", Type: "doc",
				Anchors:   []Anchor{{Type: "code", Ref: s.Ref, Commit: s.Commit, Path: entry.Path, BlobID: entry.BlobID, ObservedAt: s.UpdatedAt}},
				Version:   s.Commit,
				UpdatedAt: s.UpdatedAt,
				State:     "active",
			}
		}
		return trust, nil
	}
}

func mirrorRig(t *testing.T) (*Mirror, *Builder, *Collector, string, map[string]string) {
	t.Helper()
	source, pins := mirrorSource(t)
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
	collector, e := NewCollector(mirror, builder, "test-repo", devMeta("test-enterprise"))
	if e != nil {
		t.Fatalf("collector: %v", e)
	}
	return mirror, builder, collector, source, pins
}

func advanceSource(t *testing.T, source, ref, name, body string) string {
	t.Helper()
	command(t, source, "checkout", "-q", ref)
	full := filepath.Join(source, name)
	os.MkdirAll(filepath.Dir(full), 0700)
	if e := os.WriteFile(full, []byte(body), 0600); e != nil {
		t.Fatal(e)
	}
	command(t, source, "add", ".")
	command(t, source, "commit", "-m", "advance "+ref)
	return command(t, source, "rev-parse", "refs/heads/"+ref)
}

func TestPrepareMirrorAndRebuild(t *testing.T) {
	_, builder, collector, _, pins := mirrorRig(t)
	ctx := context.Background()
	for _, ref := range mirrorRefs {
		if e := collector.RebuildRef(ctx, ref, pins[ref]); e != nil {
			t.Fatalf("rebuild %s: %v", ref, e)
		}
		gen, state, e := builder.LoadCurrent(ref)
		if e != nil || state != "active" || gen.Snapshot.Commit != pins[ref] || len(gen.Documents) == 0 {
			t.Fatalf("%s generation wrong: state=%s err=%v docs=%d", ref, state, e, len(gen.Documents))
		}
		for _, doc := range gen.Documents {
			if doc.Path == "INTERNAL_REVIEW_REFERENCE_REMOVED" {
				t.Fatal("raw document indexed")
			}
		}
	}
	if _, _, e := builder.LoadCurrent(RefMain); e != nil {
		t.Fatal(e)
	}
	rulings, _, e := builder.LoadCurrent(RefRulings)
	if e != nil {
		t.Fatal(e)
	}
	found := false
	for _, doc := range rulings.Documents {
		if doc.Path == "docs/runbooks/RELEASE.md" {
			found = true
		}
	}
	if !found {
		t.Fatal("D-3 rulings docs/runbooks not indexed")
	}
}

func TestSyncRebuildOnTipChange(t *testing.T) {
	_, builder, collector, source, pins := mirrorRig(t)
	ctx := context.Background()
	if e := collector.Sync(ctx); e != nil {
		t.Fatalf("initial sync: %v", e)
	}
	if len(collector.Seen()) != 4 {
		t.Fatalf("seen=%v", collector.Seen())
	}
	newTip := advanceSource(t, source, RefMain, "docs/README.md", "# Intro v2\nAdvanced fixture body.\n")
	if newTip == pins[RefMain] {
		t.Fatal("tip did not advance")
	}
	if e := collector.Sync(ctx); e != nil {
		t.Fatalf("second sync: %v", e)
	}
	gen, state, e := builder.LoadCurrent(RefMain)
	if e != nil || state != "active" || gen.Snapshot.Commit != newTip {
		t.Fatalf("main not rebuilt to new tip: state=%s commit=%s err=%v", state, gen.Snapshot.Commit, e)
	}
	if collector.Seen()[RefMain] != newTip {
		t.Fatal("seen tip not updated")
	}
	preprod, _, e := builder.LoadCurrent(RefPreprod)
	if e != nil || preprod.Snapshot.Commit != pins[RefPreprod] {
		t.Fatal("unchanged ref blended into new commit")
	}
}

func TestFailureKeepsOldGenSuspect(t *testing.T) {
	_, builder, collector, source, pins := mirrorRig(t)
	ctx := context.Background()
	if e := collector.Sync(ctx); e != nil {
		t.Fatal(e)
	}
	collector.meta = func(Snapshot, []TreeEntry) (TrustedMetadata, error) {
		return TrustedMetadata{}, os.ErrPermission
	}
	newTip := advanceSource(t, source, RefMain, "docs/README.md", "# Intro v3\nFailure fixture body.\n")
	e := collector.Sync(ctx)
	if e == nil || !errors.Is(e, ErrAdmission) {
		t.Fatalf("KB009_SYNC_FAILURE_ALERT_MISSING %v", e)
	}
	gen, state, e := builder.LoadCurrent(RefMain)
	if e != nil || state != "suspect" || gen.Snapshot.Commit != pins[RefMain] {
		t.Fatalf("failed rebuild overwrote old generation: state=%s commit=%s err=%v", state, gen.Snapshot.Commit, e)
	}
	for _, doc := range gen.Documents {
		if doc.Meta.State != "suspect" {
			t.Fatal("suspect generation documents not marked")
		}
	}
	collector.meta = devMeta("test-enterprise")
	nextTip := advanceSource(t, source, RefMain, "docs/README.md", "# Intro v4\nRecovery fixture body.\n")
	if nextTip == newTip {
		t.Fatal("recovery tip not new")
	}
	if e := collector.Sync(ctx); e != nil {
		t.Fatal(e)
	}
	gen, state, e = builder.LoadCurrent(RefMain)
	if e != nil || state != "active" || gen.Snapshot.Commit != nextTip {
		t.Fatalf("recovery rebuild failed: state=%s err=%v", state, e)
	}
}

func TestMissingRefNoOverwrite(t *testing.T) {
	_, builder, collector, source, pins := mirrorRig(t)
	ctx := context.Background()
	if e := collector.Sync(ctx); e != nil {
		t.Fatal(e)
	}
	command(t, source, "update-ref", "-d", "refs/heads/"+RefMain)
	e := collector.Sync(ctx)
	if e == nil || !errors.Is(e, ErrSource) || !strings.Contains(e.Error(), "ref_missing:"+RefMain) {
		t.Fatalf("KB009_MISSING_REF_ALERT_MISSING %v", e)
	}
	gen, state, e := builder.LoadCurrent(RefMain)
	if e != nil || state != "suspect" || gen.Snapshot.Commit != pins[RefMain] || len(gen.Documents) == 0 {
		t.Fatalf("missing ref overwrote old generation: state=%s err=%v", state, e)
	}
}

func TestSyncFailureClosedLabels(t *testing.T) {
	mirror, _, collector, source, _ := mirrorRig(t)
	ctx := context.Background()
	if e := collector.Sync(ctx); e != nil {
		t.Fatal(e)
	}
	config := filepath.Join(mirror.cfg.Bare, "config")
	if e := os.Chmod(config, 0400); e != nil {
		t.Fatal(e)
	}
	defer os.Chmod(config, 0600)
	advanceSource(t, source, RefMain, "docs/README.md", "# Intro v3\nClosed label fixture body.\n")
	e := collector.Sync(ctx)
	if e == nil {
		t.Fatalf("KB009_SYNC_RAW_FAILURE_SWALLOWED %v", e)
	}
	if e.Error() != "KBK_SOURCE:"+RefMain {
		t.Fatalf("KB009_SYNC_ALERT_LEAKS_RAW %q", e.Error())
	}
	if !errors.Is(e, ErrSource) {
		t.Fatalf("KB009_SYNC_RAW_FAILURE_CLASS_WRONG %v", e)
	}
	raw := fmt.Errorf("open %s: permission denied", mirror.cfg.Bare)
	for _, in := range []error{raw, fmt.Errorf("%w: %s", ErrSource, raw), os.ErrPermission} {
		out := closedSyncError(RefMain, in)
		if out.Error() != "KBK_SOURCE:"+RefMain {
			t.Fatalf("KB009_SANITIZER_LEAKS %q", out.Error())
		}
	}
}

func TestPrepareWrongPinRejected(t *testing.T) {
	source, pins := mirrorSource(t)
	sandbox := t.TempDir()
	os.Chmod(sandbox, 0700)
	pins[RefMain] = "0123456789012345678901234567890123456789"
	_, e := PrepareMirror(context.Background(), MirrorConfig{Sandbox: sandbox, Bare: filepath.Join(sandbox, "mirror.git"), Source: source, RepositoryID: "test-repo", Pins: pins})
	if e == nil {
		t.Fatal("unreachable pin accepted")
	}
}

func TestProbeFailureBounded(t *testing.T) {
	mirror, _, collector, _, _ := mirrorRig(t)
	if e := collector.Sync(context.Background()); e != nil {
		t.Fatal(e)
	}
	mirror.cfg.Source = filepath.Join(t.TempDir(), "absent-source")
	if e := collector.Sync(context.Background()); e == nil {
		t.Fatal("probe failure not surfaced")
	}
	if len(collector.Seen()) != 4 {
		t.Fatal("probe failure lost seen tips")
	}
}
