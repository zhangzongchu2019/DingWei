package version

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Hub-only 版允许 helper 落后；下次带 helper 的发布恢复同号。
const bundledHelperVersion = "0.2.3.45"

// A coherent rollback of all three version lines must not silently turn the
// approved release back into the prior release.
func TestR60ReleasePins(t *testing.T) {
	const release = "0.2.3.46"
	root, err := os.ReadFile("../../VERSION")
	if err != nil {
		t.Fatal(err)
	}
	helper, err := os.ReadFile("../../tools/sessionhelper/sessionhelper/__init__.py")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`__version__\s*=\s*"([0-9.]+)"`).FindSubmatch(helper)
	if strings.TrimSpace(string(root)) != release || Version != release || len(m) != 2 || string(m[1]) != bundledHelperVersion {
		t.Fatal("Hub-only release requires approved root/Go and bundled helper pins")
	}
	lock, err := os.ReadFile("../../tools/sessionhelper/requirements-runtime.lock")
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(lock)) != "5ef8d5815239c3e165ae6ede14559fb545cce4f59cc144f49e20d8162453d2a0" {
		t.Fatal("runtime lock changed; r60 version bump cannot change dependencies")
	}
}

// 除经授权的两个测试文件外，helper 每个 blob 均须保持发布锚原字节。
func TestHubOnlyHelperProductBlobsUnchanged(t *testing.T) {
	const baseline = "434e151837100ff262ccfa994677940f6bafb2da"
	exempt := map[string]bool{"tools/sessionhelper/tests/test_sessionhelper.py": true, "tools/sessionhelper/tests/test_setup.py": true}
	git := func(args ...string) []byte {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir = "../.."
		out, e := c.CombinedOutput()
		if e != nil {
			t.Fatalf("helper blob audit git %v: %v: %s", args, e, out)
		}
		return out
	}
	expected := map[string]string{}
	for _, line := range strings.Split(string(git("ls-tree", "-rz", baseline, "--", "tools/sessionhelper")), "\x00") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) != 2 {
			t.Fatal("malformed baseline tree")
		}
		if exempt[parts[1]] {
			continue
		}
		fields := strings.Fields(parts[0])
		if len(fields) != 3 || fields[1] != "blob" {
			t.Fatal("unexpected helper object")
		}
		expected[parts[1]] = fields[2]
	}
	actual := map[string]bool{}
	for _, p := range strings.Split(string(git("ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", "tools/sessionhelper")), "\x00") {
		if p == "" || exempt[p] {
			continue
		}
		actual[p] = true
		want, ok := expected[p]
		if !ok {
			t.Fatalf("unexpected helper product path %s", p)
		}
		if _, err := os.Lstat(filepath.Join("../..", p)); err != nil {
			t.Fatalf("missing helper product path %s: %v", p, err)
		}
		got := strings.TrimSpace(string(git("hash-object", "--no-filters", p)))
		if got != want {
			t.Fatalf("helper product blob drift %s: got=%s want=%s", p, got, want)
		}
	}
	if len(expected) == 0 || len(actual) != len(expected) {
		t.Fatalf("helper product path set drift: actual=%d expected=%d", len(actual), len(expected))
	}
}
