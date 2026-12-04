package kbpoc

import (
	"bytes"
	"compress/zlib"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type fixture struct {
	sandbox, bare, source string
	reader                *GitReader
	snapshot              Snapshot
	entries               []TreeEntry
	trust                 TrustedMetadata
}

func command(t *testing.T, dir string, args ...string) string {
	t.Helper()
	c := exec.Command("/usr/bin/git", args...)
	c.Dir = dir
	c.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + dir, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_AUTHOR_NAME=fixture", "GIT_AUTHOR_EMAIL=fixture@example.invalid", "GIT_COMMITTER_NAME=fixture", "GIT_COMMITTER_EMAIL=fixture@example.invalid", "GIT_AUTHOR_DATE=2026-01-01T00:00:00Z", "GIT_COMMITTER_DATE=2026-01-01T00:00:00Z", "TZ=UTC"}
	b, e := c.CombinedOutput()
	if e != nil {
		t.Fatalf("local fixture git failed: %v: %s", e, b)
	}
	return strings.TrimSpace(string(b))
}
func makeFixture(t *testing.T, overrides ...map[string]string) *fixture {
	t.Helper()
	root := t.TempDir()
	os.Chmod(root, 0700)
	source := filepath.Join(root, "source")
	os.Mkdir(source, 0700)
	command(t, source, "init", "--template=", "-b", "main")
	files := map[string]string{"docs/README.md": "# Intro\nSafe public fixture.\n## 二级\n中文内容不丢字。\n", "docs/runbooks/release.md": "# Release\nLocal fixture instructions.\n", "docs/reviews/x/MANIFEST.json": "{\"title\":\"Fixture\",\"summary\":\"Safe summary\",\"raw\":\"raw/details.json\"}", "docs/reviews/x/raw/REPORT.md": "NEVER_READ_REJECTED", "internal/fixture.go": "package fixture\n"}
	for _, values := range overrides {
		for p, value := range values {
			files[p] = value
		}
	}
	for p, s := range files {
		os.MkdirAll(filepath.Dir(filepath.Join(source, p)), 0700)
		os.WriteFile(filepath.Join(source, p), []byte(s), 0600)
	}
	command(t, source, "add", ".")
	command(t, source, "commit", "-qm", "fixture")
	id := command(t, source, "rev-parse", "HEAD")
	bare := filepath.Join(root, "reader.git")
	command(t, root, "clone", "--bare", "--no-hardlinks", "--no-local", "--depth=1", "file://"+source, bare)
	os.WriteFile(filepath.Join(bare, "config"), []byte("[core]\n\trepositoryformatversion = 0\n\tfilemode = true\n\tbare = true\n"), 0600)
	reader, e := NewGitReader(ReaderConfig{Sandbox: root, Bare: bare, RepositoryID: "fixture-repo", Pins: map[string]string{RefMain: id}})
	if e != nil {
		t.Fatal(e)
	}
	s, e := reader.ResolveLocal(context.Background(), RefMain)
	if e != nil {
		t.Fatal(e)
	}
	entries, e := reader.ListTree(context.Background(), s)
	if e != nil {
		t.Fatal(e)
	}
	trust := TrustedMetadata{Enterprise: "fixture-enterprise", Owners: map[string]string{"fixture-owner": "fixture-enterprise"}, OwnerDomains: map[string]string{"fixture-owner": "D1"}, Types: map[string]bool{"spec": true}, Documents: map[string]Meta{}}
	for _, entry := range entries {
		if ok, _ := CheckPath(RefMain, entry.Path, entry.Mode); !ok {
			continue
		}
		trust.Documents[MetadataKey(s, entry.Path)] = Meta{DomainLevel: "D1", OwnerKey: "fixture-owner", Visibility: "restricted", Type: "spec", Version: s.Commit, UpdatedAt: s.UpdatedAt, State: "active", Anchors: []Anchor{{Type: "artifact", Ref: s.Ref, Commit: s.Commit, Path: entry.Path, BlobID: entry.BlobID}}}
	}
	return &fixture{root, bare, source, reader, s, entries, trust}
}
func (f *fixture) gate(t *testing.T) *AdmissionGate {
	t.Helper()
	g, e := NewAdmissionGate(f.snapshot, f.entries, f.trust)
	if e != nil {
		t.Fatal(e)
	}
	return g
}
func (f *fixture) builder(t *testing.T) *Builder {
	t.Helper()
	root := filepath.Join(f.sandbox, "index")
	os.Mkdir(root, 0700)
	b, e := NewBuilder(f.sandbox, root, "fixture-enterprise", "fixture-repo", DefaultBudget(), func() time.Time { return time.Date(2026, 11, 26, 15, 0, 0, 0, time.UTC) })
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func TestReaderRejectsBeforeBody(t *testing.T) {
	f := makeFixture(t)
	for _, entry := range f.entries {
		if strings.Contains(entry.Path, "/raw/") {
			before := f.reader.BlobReads()
			_, e := f.reader.ReadBlob(context.Background(), f.snapshot, entry, 1000)
			if e == nil || f.reader.BlobReads() != before {
				t.Fatal("excluded path caused a blob read")
			}
		}
	}
}
func TestReaderObjectBindingAndBounds(t *testing.T) {
	f := makeFixture(t)
	e := f.entries[0]
	for _, v := range f.entries {
		if v.Path == "docs/README.md" {
			e = v
		}
	}
	ctx := context.Background()
	b, err := f.reader.ReadBlob(ctx, f.snapshot, e, 2<<20)
	if err != nil || len(b) == 0 {
		t.Fatal(err)
	}
	forged := e
	for _, other := range f.entries {
		if other.Path == "docs/runbooks/release.md" {
			forged.BlobID = other.BlobID
			forged.Size = other.Size
		}
	}
	if _, err = f.reader.ReadBlob(ctx, f.snapshot, forged, 1000); err == nil {
		t.Fatal("forged entry accepted")
	}
	beforeBound := f.reader.BlobReads()
	if _, err = f.reader.ReadBlob(ctx, f.snapshot, e, 1); err == nil {
		t.Fatal("file bound ignored")
	}
	if f.reader.BlobReads() != beforeBound {
		t.Fatal("pre-read size limit was bypassed")
	}
	if _, err = f.reader.ReadBlob(ctx, f.snapshot, e, 0); err == nil {
		t.Fatal("zero bound accepted")
	}
	snap := f.snapshot
	snap.Commit = strings.Repeat("b", 40)
	if _, err = f.reader.ReadBlob(ctx, snap, e, 1000); err == nil {
		t.Fatal("foreign snapshot accepted")
	}
	command(t, f.source, "commit", "--allow-empty", "-qm", "advance")
	id := command(t, f.source, "rev-parse", "HEAD")
	command(t, f.sandbox, "--git-dir="+f.bare, "fetch", "--depth=2", "--no-tags", "file://"+f.source, id+":refs/heads/main")
	if _, err = f.reader.ListTree(ctx, f.snapshot); err == nil {
		t.Fatal("changed ref silently reused old snapshot")
	}
}
func TestReaderRejectsEscapeAndConfig(t *testing.T) {
	for _, cut := range []string{"alternates", "include", "symlink"} {
		t.Run(cut, func(t *testing.T) {
			f := makeFixture(t)
			switch cut {
			case "alternates":
				os.WriteFile(filepath.Join(f.bare, "objects/info/alternates"), []byte("/must/not/read"), 0600)
			case "include":
				x, _ := os.OpenFile(filepath.Join(f.bare, "config"), os.O_APPEND|os.O_WRONLY, 0)
				x.WriteString("[include]\npath = /must/not/read\n")
				x.Close()
			case "symlink":
				os.Symlink("/must/not/read", filepath.Join(f.bare, "objects/escape"))
			}
			if _, e := f.reader.ListTree(context.Background(), f.snapshot); e == nil {
				t.Fatal("unsafe repository admitted")
			}
		})
	}
}
func TestContentAndMetadataFailClosed(t *testing.T) {
	f := makeFixture(t)
	entry := f.entries[0]
	for _, e := range f.entries {
		if e.Path == "docs/README.md" {
			entry = e
		}
	}
	key := MetadataKey(f.snapshot, entry.Path)
	original := f.trust.Documents[key]
	for _, cut := range []string{"owner", "visibility", "type", "domain", "owner-domain", "state", "version", "time", "deploy", "anchor-ref", "anchor-blob", "missing"} {
		t.Run(cut, func(t *testing.T) {
			m := original
			m.Anchors = append([]Anchor(nil), m.Anchors...)
			switch cut {
			case "owner":
				m.OwnerKey = ""
			case "visibility":
				m.Visibility = ""
			case "type":
				m.Type = ""
			case "domain":
				m.DomainLevel = ""
			case "owner-domain":
				m.DomainLevel = "D2"
			case "state":
				m.State = ""
			case "version":
				m.Version = ""
			case "time":
				m.UpdatedAt = time.Time{}
			case "deploy":
				m.Anchors[0].Type = "deploy"
			case "anchor-ref":
				m.Anchors[0].Ref = RefPreprod
			case "anchor-blob":
				m.Anchors[0].BlobID = strings.Repeat("c", 40)
			}
			f.trust.Documents[key] = m
			if cut == "missing" {
				delete(f.trust.Documents, key)
			}
			g := f.gate(t)
			r, e := g.Check(context.Background(), f.snapshot, entry, []byte("safe body"))
			if e == nil && r.RuleID == "" {
				t.Fatal("invalid metadata admitted: " + cut)
			}
			f.trust.Documents[key] = original
		})
	}
	for _, body := range []string{"password = unit-fixture-value", "password=short", "postgres://synthetic:fixture@example.invalid/db", "-----BEGIN PRIVATE KEY-----", "Bearer XyZaBcDeFg0123456789tokentest", "AbCdEfGhIjKlMnOpQrStUvWxYz0123456789+/=", "bad\x00body", string([]byte{0xff})} {
		r, e := f.gate(t).Check(context.Background(), f.snapshot, entry, []byte(body))
		if e == nil && r.RuleID == "" {
			t.Fatal("content gate admitted secret-shaped fixture")
		}
		raw, _ := json.Marshal(r)
		var fields map[string]any
		json.Unmarshal(raw, &fields)
		if len(fields) != 3 || strings.Contains(string(raw), body) {
			t.Fatal("rejection leaked content")
		}
	}
}
func TestChunksAndManifestAreBounded(t *testing.T) {
	f := makeFixture(t)
	for _, entry := range f.entries {
		if ok, _ := CheckPath(RefMain, entry.Path, entry.Mode); !ok {
			continue
		}
		body, e := f.reader.ReadBlob(context.Background(), f.snapshot, entry, 2<<20)
		if e != nil {
			t.Fatal(e)
		}
		doc, e := f.gate(t).document(context.Background(), f.snapshot, entry, body, 32)
		if e != nil {
			t.Fatal(e)
		}
		var joined bytes.Buffer
		ids := map[string]bool{}
		for i, c := range doc.Chunks {
			if len(c.Text) > 32 || !utf8Valid(c.Text) || c.Ordinal != i || ids[c.ID] {
				t.Fatal("chunk bound/identity broken")
			}
			ids[c.ID] = true
			joined.WriteString(c.Text)
		}
		if entry.Path == "docs/reviews/x/MANIFEST.json" {
			if strings.Contains(joined.String(), "details") || doc.Projection != "manifest-summary" {
				t.Fatal("manifest raw reference indexed")
			}
		} else if !bytes.Equal(joined.Bytes(), body) {
			t.Fatal("chunking lost content")
		}
	}
}
func utf8Valid(s string) bool { return strings.ToValidUTF8(s, "INVALID") == s }
func TestAtomicGenerationAndFailure(t *testing.T) {
	f := makeFixture(t)
	b := f.builder(t)
	ctx := context.Background()
	if e := b.RebuildLocal(ctx, f.snapshot, f.reader, f.gate(t)); e != nil {
		t.Fatal(e)
	}
	first, state, e := b.LoadCurrent(RefMain)
	if e != nil || state != "active" || len(first.Documents) != 3 {
		t.Fatal("complete generation missing")
	}
	for _, point := range []string{"before_generation_rename", "before_pointer_rename"} {
		b.now = func() time.Time { return first.IndexedAt.Add(time.Minute) }
		b.fault = func(stage string) error {
			if stage == point {
				old, state, e := b.LoadCurrent(RefMain)
				if e != nil || state != "suspect" || old.Snapshot != first.Snapshot {
					t.Fatal("stage exposed or old generation missing")
				}
				return ErrSource
			}
			return nil
		}
		if e = b.RebuildLocal(ctx, f.snapshot, f.reader, f.gate(t)); e == nil {
			t.Fatal("injected publication failure ignored")
		}
		old, state, e := b.LoadCurrent(RefMain)
		if e != nil || state != "suspect" || old.Snapshot != first.Snapshot || old.Documents[0].Meta.State != "suspect" {
			t.Fatal("failed build replaced old generation")
		}
		stages, _ := os.ReadDir(filepath.Join(b.root, "stages"))
		if len(stages) != 0 {
			t.Fatal("stage not cleaned")
		}
	}
	b.fault = nil
	b.now = func() time.Time { return first.IndexedAt.Add(2 * time.Minute) }
	if e = b.RebuildLocal(ctx, f.snapshot, f.reader, f.gate(t)); e != nil {
		t.Fatal(e)
	}
	next, state, e := b.LoadCurrent(RefMain)
	if e != nil || state != "active" || !next.IndexedAt.After(first.IndexedAt) {
		t.Fatal("generation did not atomically advance")
	}
	raw, _ := os.ReadFile(filepath.Join(b.root, "CURRENT.json"))
	var pointer publishedState
	json.Unmarshal(raw, &pointer)
	file := filepath.Join(b.root, "generations", pointer.Refs[RefMain].ID+".json")
	os.WriteFile(file, []byte("corrupt"), 0600)
	if _, _, e = b.LoadCurrent(RefMain); e == nil {
		t.Fatal("corrupt generation accepted")
	}
}
func TestMissingGateAndBudgetsKeepOld(t *testing.T) {
	f := makeFixture(t)
	b := f.builder(t)
	ctx := context.Background()
	if e := b.RebuildLocal(ctx, f.snapshot, f.reader, f.gate(t)); e != nil {
		t.Fatal(e)
	}
	reads := f.reader.BlobReads()
	if e := b.RebuildLocal(ctx, f.snapshot, f.reader, nil); e == nil {
		t.Fatal("missing content gate published")
	}
	if reads != f.reader.BlobReads() {
		t.Fatal("missing gate read body")
	}
	for _, kind := range []string{"files", "bytes", "chunks", "cancel"} {
		old := b.budget
		b.budget = DefaultBudget()
		switch kind {
		case "files":
			b.budget.MaxFiles = 1
		case "bytes":
			b.budget.MaxTotalBytes = 1
		case "chunks":
			b.budget.MaxChunks = 1
		}
		run := ctx
		if kind == "cancel" {
			c, cancel := context.WithCancel(ctx)
			cancel()
			run = c
		}
		if e := b.RebuildLocal(run, f.snapshot, f.reader, f.gate(t)); e == nil {
			t.Fatal("build limit ignored: " + kind)
		}
		if _, state, e := b.LoadCurrent(RefMain); e != nil || state != "suspect" {
			t.Fatal("budget failure lost old generation")
		}
		b.budget = old
	}
}

func TestRebuildSameGenerationIsIdempotent(t *testing.T) {
	f := makeFixture(t)
	b := f.builder(t)
	for i := 0; i < 2; i++ {
		if e := b.RebuildLocal(context.Background(), f.snapshot, f.reader, f.gate(t)); e != nil {
			t.Fatal("identical rebuild failed")
		}
	}
	files, _ := os.ReadDir(filepath.Join(b.root, "generations"))
	if len(files) != 1 {
		t.Fatal("identical rebuild duplicated generation")
	}
}

func TestGenerationDoesNotBypassContent(t *testing.T) {
	f := makeFixture(t, map[string]string{"docs/README.md": "password = synthetic-fixture-only"})
	b := f.builder(t)
	if e := b.RebuildLocal(context.Background(), f.snapshot, f.reader, f.gate(t)); e != nil {
		t.Fatalf("KB009 mixed corpus rebuild failed: %v", e)
	}
	gen, _, e := b.LoadCurrent(RefMain)
	if e != nil {
		t.Fatal(e)
	}
	for _, doc := range gen.Documents {
		if doc.Path == "docs/README.md" {
			t.Fatal("generation published rejected content")
		}
	}
	if gen.Stats.Rejections["KBK_CONTENT"] != 1 {
		t.Fatalf("rejected content not counted: %+v", gen.Stats)
	}
}
func TestGenerationRejectsMissingMetadataBeforeBody(t *testing.T) {
	f := makeFixture(t)
	f.trust.Documents = map[string]Meta{}
	b := f.builder(t)
	if e := b.RebuildLocal(context.Background(), f.snapshot, f.reader, f.gate(t)); e == nil {
		t.Fatal("generation published missing metadata")
	}
	if f.reader.BlobReads() != 0 {
		t.Fatal("missing metadata caused body read")
	}
}
func TestFourRefsAndCommitIsolation(t *testing.T) {
	f := makeFixture(t, map[string]string{"runbooks/team.md": "# Team\nOnly task runbook.\n"})
	pins := map[string]string{}
	for _, ref := range []string{RefMain, RefPreprod, RefRulings, RefTasks} {
		command(t, f.sandbox, "--git-dir="+f.bare, "update-ref", "refs/heads/"+ref, f.snapshot.Commit)
		pins[ref] = f.snapshot.Commit
	}
	r, e := NewGitReader(ReaderConfig{Sandbox: f.sandbox, Bare: f.bare, RepositoryID: "fixture-repo", Pins: pins})
	if e != nil {
		t.Fatal(e)
	}
	b := f.builder(t)
	for _, ref := range []string{RefMain, RefPreprod, RefRulings, RefTasks} {
		s, e := r.ResolveLocal(context.Background(), ref)
		if e != nil {
			t.Fatal(e)
		}
		entries, e := r.ListTree(context.Background(), s)
		if e != nil {
			t.Fatal(e)
		}
		trust := TrustedMetadata{Enterprise: f.trust.Enterprise, Owners: f.trust.Owners, OwnerDomains: f.trust.OwnerDomains, Types: f.trust.Types, Documents: map[string]Meta{}}
		for _, entry := range entries {
			if ok, _ := CheckPath(ref, entry.Path, entry.Mode); !ok {
				continue
			}
			trust.Documents[MetadataKey(s, entry.Path)] = Meta{DomainLevel: "D1", OwnerKey: "fixture-owner", Visibility: "restricted", Type: "spec", Version: s.Commit, UpdatedAt: s.UpdatedAt, State: "active", Anchors: []Anchor{{Type: "artifact", Ref: s.Ref, Commit: s.Commit, Path: entry.Path, BlobID: entry.BlobID}}}
		}
		gate, e := NewAdmissionGate(s, entries, trust)
		if e != nil {
			t.Fatal(e)
		}
		if e = b.RebuildLocal(context.Background(), s, r, gate); e != nil {
			t.Fatal(e)
		}
		for _, previous := range []string{RefMain, ref} {
			gen, state, e := b.LoadCurrent(previous)
			if e != nil || state != "active" || gen.Snapshot.Ref != previous || gen.Snapshot.Commit != s.Commit {
				t.Fatal("mixed or lost ref generation")
			}
			for _, doc := range gen.Documents {
				if previous == RefTasks && !strings.HasPrefix(doc.Path, "runbooks/") {
					t.Fatal("task generation escaped root runbooks")
				}
			}
		}
	}
}

func TestStatePointerNeverExposesTruncation(t *testing.T) {
	f := makeFixture(t)
	b := f.builder(t)
	if e := b.RebuildLocal(context.Background(), f.snapshot, f.reader, f.gate(t)); e != nil {
		t.Fatal(e)
	}
	seen := 0
	b.now = func() time.Time { return time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC) }
	b.fault = func(point string) error {
		if point == "state_temp_created" {
			seen++
			gen, state, e := b.LoadCurrent(RefMain)
			if e != nil || len(gen.Documents) != 3 || (state != "active" && state != "suspect") {
				t.Fatal("non-atomic pointer exposed truncation or partial generation")
			}
		}
		return nil
	}
	if e := b.RebuildLocal(context.Background(), f.snapshot, f.reader, f.gate(t)); e != nil {
		t.Fatal(e)
	}
	if seen != 2 {
		t.Fatal("state pointer checkpoints not exercised")
	}
}

func TestReaderRejectsMutatedClone(t *testing.T) {
	f := makeFixture(t)
	files, _ := filepath.Glob(filepath.Join(f.bare, "objects/pack/*.pack"))
	if len(files) != 1 {
		t.Fatal("fixture pack missing")
	}
	now := time.Now().Add(time.Second)
	os.Chtimes(files[0], now, now)
	if _, e := f.reader.ListTree(context.Background(), f.snapshot); e == nil {
		t.Fatal("mutable clone accepted after seal")
	}
}
func TestReaderRejectsCorruptTreeObject(t *testing.T) {
	f := makeFixture(t)
	cmd := exec.Command("/usr/bin/git", "--git-dir="+f.bare, "cat-file", "tree", f.snapshot.TreeID)
	cmd.Env = []string{"HOME=" + f.sandbox, "PATH=/usr/bin:/bin", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
	body, e := cmd.Output()
	if e != nil {
		t.Fatal(e)
	}
	changed := bytes.Replace(body, []byte("docs\x00"), []byte("zzzz\x00"), 1)
	if bytes.Equal(body, changed) {
		t.Fatal("tree corruption target missing")
	}
	var raw bytes.Buffer
	z := zlib.NewWriter(&raw)
	fmt.Fprintf(z, "tree %d\x00", len(changed))
	z.Write(changed)
	z.Close()
	packs, _ := filepath.Glob(filepath.Join(f.bare, "objects/pack/*.pack"))
	if len(packs) != 1 {
		t.Fatal("fixture pack missing")
	}
	packBytes, err := os.ReadFile(packs[0])
	if err != nil {
		t.Fatal(err)
	}
	if os.Rename(filepath.Join(f.bare, "objects/pack"), filepath.Join(f.sandbox, "saved-pack")) != nil {
		t.Fatal("pack move")
	}
	os.Mkdir(filepath.Join(f.bare, "objects/pack"), 0700)
	unpack := exec.Command("/usr/bin/git", "--git-dir="+f.bare, "unpack-objects", "-r")
	unpack.Env = []string{"HOME=" + f.sandbox, "PATH=/usr/bin:/bin", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
	unpack.Stdin = bytes.NewReader(packBytes)
	if err = unpack.Run(); err != nil {
		t.Fatal("fixture unpack")
	}
	name := filepath.Join(f.bare, "objects", f.snapshot.TreeID[:2], f.snapshot.TreeID[2:])
	os.MkdirAll(filepath.Dir(name), 0700)
	if os.Chmod(name, 0600) != nil {
		t.Fatal("fixture tree mode")
	}
	if os.WriteFile(name, raw.Bytes(), 0600) != nil {
		t.Fatal("fixture tree overwrite")
	}
	r, e := NewGitReader(f.reader.cfg)
	if e != nil {
		t.Fatal(e)
	}
	s, e := r.ResolveLocal(context.Background(), RefMain)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = r.ListTree(context.Background(), s); e == nil {
		t.Fatal("corrupt tree accepted as fixed snapshot")
	}
}

func TestNewTipRebuildAndPolicyInvalidation(t *testing.T) {
	f := makeFixture(t)
	b := f.builder(t)
	ctx := context.Background()
	if e := b.RebuildLocal(ctx, f.snapshot, f.reader, f.gate(t)); e != nil {
		t.Fatal(e)
	}
	old, _, _ := b.LoadCurrent(RefMain)
	os.WriteFile(filepath.Join(f.source, "docs/README.md"), []byte("# Updated\nNew deterministic content.\n"), 0600)
	command(t, f.source, "add", ".")
	command(t, f.source, "commit", "-qm", "new tip")
	id := command(t, f.source, "rev-parse", "HEAD")
	command(t, f.sandbox, "--git-dir="+f.bare, "fetch", "--depth=2", "--no-tags", "--no-write-fetch-head", "file://"+f.source, id+":refs/heads/main")
	c := f.reader.cfg
	c.Pins = map[string]string{RefMain: id}
	r, e := NewGitReader(c)
	if e != nil {
		t.Fatal(e)
	}
	sn, e := r.ResolveLocal(ctx, RefMain)
	if e != nil {
		t.Fatal(e)
	}
	entries, e := r.ListTree(ctx, sn)
	if e != nil {
		t.Fatal(e)
	}
	trust := f.trust
	trust.Documents = map[string]Meta{}
	for _, v := range entries {
		if ok, _ := CheckPath(sn.Ref, v.Path, v.Mode); ok {
			m := f.trust.Documents[MetadataKey(f.snapshot, v.Path)]
			m.Version = sn.Commit
			m.UpdatedAt = sn.UpdatedAt
			m.Anchors = []Anchor{{Type: "code", Ref: sn.Ref, Commit: sn.Commit, Path: v.Path, BlobID: v.BlobID}}
			trust.Documents[MetadataKey(sn, v.Path)] = m
		}
	}
	g, e := NewAdmissionGate(sn, entries, trust)
	if e != nil {
		t.Fatal(e)
	}
	if e = b.RebuildLocal(ctx, sn, r, g); e != nil {
		t.Fatal(e)
	}
	gen, state, e := b.LoadCurrent(RefMain)
	if e != nil || state != "active" || gen.Snapshot.Commit == old.Snapshot.Commit || len(gen.Documents) != 3 {
		t.Fatal("new tip not completely rebuilt")
	}
	for _, doc := range gen.Documents {
		if doc.Meta.Version != sn.Commit || doc.Meta.Anchors[0].Commit != sn.Commit {
			t.Fatal("generation mixed commits")
		}
	}
	// A retained generation from an obsolete admission policy can only be suspect.
	gen.Snapshot.PolicyVersion = "obsolete-policy"
	raw, _ := json.Marshal(gen)
	sum := sha256.Sum256(raw)
	digest := hex.EncodeToString(sum[:])
	os.WriteFile(filepath.Join(b.root, "generations", digest+".json"), raw, 0600)
	st, _ := b.state()
	st.Refs[RefMain] = publishedRef{ID: digest, State: "active"}
	if b.publishState(st) != nil {
		t.Fatal("fixture pointer")
	}
	if _, state, e = b.LoadCurrent(RefMain); e != nil || state != "suspect" {
		t.Fatal("obsolete policy stayed active")
	}
	if e = b.RebuildLocal(ctx, sn, r, g); e != nil {
		t.Fatal(e)
	}
	if gen, state, e = b.LoadCurrent(RefMain); e != nil || state != "active" || gen.Snapshot.PolicyVersion != PolicyVersion {
		t.Fatal("policy rebuild failed")
	}
}
func TestExternalAnchorAndLongHeading(t *testing.T) {
	f := makeFixture(t)
	e := f.entries[0]
	for _, v := range f.entries {
		if v.Path == "docs/README.md" {
			e = v
		}
	}
	key := MetadataKey(f.snapshot, e.Path)
	m := f.trust.Documents[key]
	m.Anchors = []Anchor{{Type: "external", URI: "https://example.invalid/reference", ObservedAt: f.snapshot.UpdatedAt}}
	f.trust.Documents[key] = m
	if r, err := f.gate(t).Check(context.Background(), f.snapshot, e, []byte("safe body")); err != nil || r.RuleID != "" {
		t.Fatal("valid external observation rejected")
	}
	m.Anchors[0].URI = "https://example.invalid/reference?token=fixture"
	f.trust.Documents[key] = m
	if r, err := f.gate(t).Check(context.Background(), f.snapshot, e, []byte("safe body")); err == nil && r.RuleID == "" {
		t.Fatal("credential-bearing external anchor admitted")
	}
	if _, err := makeChunks("fixture-enterprise", f.snapshot, e.Path, "# "+strings.Repeat("a", 513)+"\n", 32); err == nil {
		t.Fatal("unbounded heading metadata admitted")
	}
}

func TestChunkAndSerializationAllocationBounds(t *testing.T) {
	f := makeFixture(t)
	if _, e := makeChunks("fixture-enterprise", f.snapshot, "docs/README.md", strings.Repeat("abcd", 20001), 4); e == nil {
		t.Fatal("chunk allocation exceeded ceiling")
	}
	gen := Generation{Enterprise: "fixture-enterprise", Snapshot: f.snapshot, IndexedAt: f.snapshot.UpdatedAt, Documents: []Document{{Path: "docs/a.md", Chunks: []Chunk{{Text: strings.Repeat("<", 100)}}}}}
	raw, e := marshalGeneration(gen, 4096)
	if e != nil {
		t.Fatal(e)
	}
	var decoded Generation
	if json.Unmarshal(raw, &decoded) != nil || decoded.Documents[0].Chunks[0].Text != gen.Documents[0].Chunks[0].Text {
		t.Fatal("bounded serialization lost content")
	}
	if _, e = marshalGeneration(gen, 100); e == nil {
		t.Fatal("serialized store bound ignored")
	}
}
