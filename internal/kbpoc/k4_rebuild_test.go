package kbpoc

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestK4ExistingSandboxRebuildAndFailedPublish(t *testing.T) {
	f := makeFixture(t)
	b := f.builder(t)
	ctx := context.Background()
	if e := b.RebuildLocal(ctx, f.snapshot, f.reader, f.gate(t)); e != nil {
		t.Fatal(e)
	}
	first, e := os.ReadFile(filepath.Join(b.root, "CURRENT.json"))
	if e != nil {
		t.Fatal(e)
	}
	reopened, e := NewBuilder(f.sandbox, b.root, "fixture-enterprise", "fixture-repo", DefaultBudget(), b.now)
	if e != nil {
		t.Fatal(e)
	}
	if e = reopened.RebuildLocal(ctx, f.snapshot, f.reader, f.gate(t)); e != nil {
		t.Fatal(e)
	}
	again, e := os.ReadFile(filepath.Join(b.root, "CURRENT.json"))
	if e != nil || !bytes.Equal(first, again) {
		t.Fatal("K4_REBUILD_NOT_IDEMPOTENT", e)
	}
	reopened.fault = func(point string) error {
		if point == "before_pointer_rename" {
			return ErrSource
		}
		return nil
	}
	if e = reopened.RebuildLocal(ctx, f.snapshot, f.reader, f.gate(t)); e == nil {
		t.Fatal("K4_FAILED_PUBLISH_ACCEPTED")
	}
	g, state, e := reopened.LoadCurrent(RefMain)
	if e != nil || state != "suspect" || g.Snapshot != f.snapshot {
		t.Fatal("K4_FAILURE_NOT_SUSPECT", e)
	}
	stages, e := os.ReadDir(filepath.Join(b.root, "stages"))
	if e != nil || len(stages) != 0 {
		t.Fatal("K4_FAILED_STAGE_LEAK", e)
	}
	// A retained generation is not permission to serve stale bodies after failure.
	if _, e = NewProvider(reopened, RefMain, func(context.Context) (Access, error) { return Access{}, ErrHidden }, &captureAudit{}, b.now); e == nil {
		t.Fatal("K4_SUSPECT_PROVIDER_SERVED")
	}
	reopened.fault = nil
	if e = reopened.RebuildLocal(ctx, f.snapshot, f.reader, f.gate(t)); e != nil {
		t.Fatal(e)
	}
	final, e := os.ReadFile(filepath.Join(b.root, "CURRENT.json"))
	if e != nil || !bytes.Equal(first, final) {
		t.Fatal("K4_FAILED_REBUILD_NOT_RECOVERED", e)
	}
	if _, state, e = reopened.LoadCurrent(RefMain); e != nil || state != "active" {
		t.Fatal("K4_RESTORED_STATE", e)
	}
	t.Log("K4_REBUILD existing_idempotent=true failed_publish_rejected=true suspect_not_served=true recovered_equal=true stages_empty=true")
}
