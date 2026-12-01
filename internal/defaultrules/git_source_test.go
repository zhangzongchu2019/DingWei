package defaultrules

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func fixtureGit(t *testing.T, symlink bool) (string, string) {
	t.Helper()
	root := t.TempDir()
	run := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
		raw, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("fixture git: %v %s", err, raw)
		}
		return strings.TrimSpace(string(raw))
	}
	run("init", "--quiet")
	if err := os.MkdirAll(filepath.Join(root, "docs/rules"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range Names() {
		path := filepath.Join(root, "docs/rules", name)
		if symlink && name == "TEAM_COLLABORATION.md" {
			if err := os.Symlink("../private-instructions", path); err != nil {
				t.Fatal(err)
			}
		} else if err := os.WriteFile(path, []byte("fixture line\r\n原字节\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	run("add", "docs/rules")
	run("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "commit", "--quiet", "-m", "synthetic rules")
	return root, run("rev-parse", "HEAD")
}
func TestGitSourceUsesCommitBytesNotModifiedWorkingFiles(t *testing.T) {
	root, commit := fixtureGit(t, false)
	if err := os.WriteFile(filepath.Join(root, "docs/rules/TEAM_COLLABORATION.md"), []byte("unapproved draft"), 0600); err != nil {
		t.Fatal(err)
	}
	r, err := ReadGit(context.Background(), root, "fixture.1", commit)
	if err != nil {
		t.Fatal(err)
	}
	if string(r.Documents["TEAM_COLLABORATION.md"]) != "fixture line\r\n原字节\n" {
		t.Fatal("read mutable working tree or transformed bytes")
	}
	if _, err = ReadGit(context.Background(), root, "fixture.1", "HEAD"); err == nil {
		t.Fatal("accepted moving ref instead of immutable commit")
	}
}
func TestGitSourceRejectsSymlinkDocument(t *testing.T) {
	root, commit := fixtureGit(t, true)
	if _, err := ReadGit(context.Background(), root, "fixture.1", commit); err == nil {
		t.Fatal("Git symlink accepted as approved rule text")
	}
}
