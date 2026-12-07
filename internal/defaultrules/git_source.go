package defaultrules

import (
	"context"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// ReadGit reads only the configured local repository's immutable commit objects.
// No checkout, filters, hooks, fetch, external URLs, or executable rule text.
// Management authentication and its approval reference are checked by Publish.
func ReadGit(ctx context.Context, repository, version, commit string) (Release, error) {
	if !filepath.IsAbs(repository) || !versionRE.MatchString(version) || !commitRE.MatchString(commit) {
		return Release{}, ErrIntegrity
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	git, err := exec.LookPath("git")
	if err != nil {
		return Release{}, ErrUnavailable
	}
	run := func(args ...string) ([]byte, error) {
		argv := append([]string{"--no-pager", "--no-optional-locks", "-c", "core.fsmonitor=false", "-c", "core.hooksPath=/dev/null", "-c", "protocol.allow=never", "-C", repository}, args...)
		cmd := exec.CommandContext(ctx, git, argv...)
		cmd.Env = []string{"PATH=/usr/local/bin:/usr/bin:/bin", "GIT_TERMINAL_PROMPT=0", "GIT_NO_LAZY_FETCH=1", "LC_ALL=C"}
		raw, err := cmd.Output()
		if err != nil {
			return nil, ErrUnavailable
		}
		return raw, nil
	}
	kind, err := run("cat-file", "-t", commit)
	if err != nil {
		return Release{}, err
	}
	if string(kind) != "commit\n" {
		return Release{}, ErrIntegrity
	}
	documents := map[string][]byte{}
	for _, name := range Names() {
		path := "docs/rules/" + name
		tree, err := run("ls-tree", "-z", commit, "--", path)
		if err != nil {
			return Release{}, err
		}
		record := strings.TrimSuffix(string(tree), "\x00")
		parts := strings.Split(record, "\t")
		if len(parts) != 2 || parts[1] != path {
			return Release{}, ErrIntegrity
		}
		fields := strings.Fields(parts[0])
		if len(fields) != 3 || fields[0] != "100644" || fields[1] != "blob" || !commitRE.MatchString(fields[2]) {
			return Release{}, ErrIntegrity
		}
		size, err := run("cat-file", "-s", fields[2])
		if err != nil {
			return Release{}, err
		}
		n, err := strconv.Atoi(strings.TrimSpace(string(size)))
		if err != nil || n <= 0 || n > FileMax {
			return Release{}, ErrIntegrity
		}
		body, err := run("cat-file", "blob", fields[2])
		if err != nil {
			return Release{}, err
		}
		if len(body) != n {
			return Release{}, ErrIntegrity
		}
		documents[name] = body
	}
	return Build(version, commit, documents)
}
