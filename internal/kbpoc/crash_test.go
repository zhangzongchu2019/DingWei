package kbpoc

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

type crashInput struct {
	Sandbox string
	Bare    string
	Commit  string
	Trust   TrustedMetadata
	Point   string
}

func TestPublicationCrashChild(t *testing.T) {
	file := os.Getenv("KB_POC_PRIVATE_CRASH_INPUT")
	if file == "" {
		return
	}
	raw, e := os.ReadFile(file)
	if e != nil {
		t.Fatal("input unavailable")
	}
	var in crashInput
	if json.Unmarshal(raw, &in) != nil {
		t.Fatal("input shape")
	}
	r, e := NewGitReader(ReaderConfig{Sandbox: in.Sandbox, Bare: in.Bare, RepositoryID: "fixture-repo", Pins: map[string]string{RefMain: in.Commit}})
	if e != nil {
		t.Fatal(e)
	}
	s, e := r.ResolveLocal(context.Background(), RefMain)
	if e != nil {
		t.Fatal(e)
	}
	entries, e := r.ListTree(context.Background(), s)
	if e != nil {
		t.Fatal(e)
	}
	g, e := NewAdmissionGate(s, entries, in.Trust)
	if e != nil {
		t.Fatal(e)
	}
	b, e := NewBuilder(in.Sandbox, filepath.Join(in.Sandbox, "index"), "fixture-enterprise", "fixture-repo", DefaultBudget(), func() time.Time { return time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC) })
	if e != nil {
		t.Fatal(e)
	}
	b.fault = func(point string) error {
		if point == in.Point {
			if os.WriteFile(filepath.Join(in.Sandbox, "reached"), []byte(point), 0600) != nil {
				t.Fatal("marker")
			}
			for {
				time.Sleep(time.Second)
			}
		}
		return nil
	}
	if e := b.RebuildLocal(context.Background(), s, r, g); e != nil {
		t.Fatal(e)
	}
	t.Fatal("child never reached crash point")
}
func TestActualKillLeavesNoPartialPublication(t *testing.T) {
	for _, point := range []string{"before_generation_rename", "before_pointer_rename"} {
		t.Run(point, func(t *testing.T) {
			f := makeFixture(t)
			b := f.builder(t)
			if e := b.RebuildLocal(context.Background(), f.snapshot, f.reader, f.gate(t)); e != nil {
				t.Fatal(e)
			}
			input := crashInput{f.sandbox, f.bare, f.snapshot.Commit, f.trust, point}
			raw, _ := json.Marshal(input)
			file := filepath.Join(f.sandbox, "crash-input.json")
			os.WriteFile(file, raw, 0600)
			cmd := exec.Command(os.Args[0], "-test.run=^TestPublicationCrashChild$", "-test.count=1")
			cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + f.sandbox, "TMPDIR=" + f.sandbox, "TZ=UTC", "KB_POC_PRIVATE_CRASH_INPUT=" + file}
			if cmd.Start() != nil {
				t.Fatal("child start")
			}
			done := false
			defer func() {
				if !done {
					cmd.Process.Kill()
					cmd.Wait()
				}
			}()
			deadline := time.Now().Add(5 * time.Second)
			for {
				if _, e := os.Stat(filepath.Join(f.sandbox, "reached")); e == nil {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("child crash point timeout")
				}
				time.Sleep(10 * time.Millisecond)
			}
			if cmd.Process.Kill() != nil {
				t.Fatal("kill failed")
			}
			err := cmd.Wait()
			done = true
			if err == nil {
				t.Fatal("SIGKILL child unexpectedly exited normally")
			}
			if _, state, e := b.LoadCurrent(RefMain); e != nil || state != "suspect" {
				t.Fatal("killed build exposed partial or lost old generation")
			}
			b.now = func() time.Time { return time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC) }
			if e := b.RebuildLocal(context.Background(), f.snapshot, f.reader, f.gate(t)); e != nil {
				t.Fatal("recovery rebuild failed")
			}
			stages, _ := os.ReadDir(filepath.Join(b.root, "stages"))
			if len(stages) != 0 {
				t.Fatal("crash stages not recovered")
			}
			if _, state, e := b.LoadCurrent(RefMain); e != nil || state != "active" {
				t.Fatal("post-kill recovery not active")
			}
			t.Log("SIGKILL window verified", point, "pid", cmd.Process.Pid)
		})
	}
}
