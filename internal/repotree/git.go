package repotree

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	gitCommandTimeout = 15 * time.Second
	lsTreeMaxBytes    = 8 << 20
	blobMaxBytes      = 2 << 20
	maxDirectoryItems = 100000
)

var (
	commitRE = regexp.MustCompile(`^[a-f0-9]{40}$`)
	oidRE    = regexp.MustCompile(`^[a-f0-9]{40}$`)
	ErrLimit = errors.New("repotree: limit exceeded")
)

type gitRef struct{ Name, OID string }

type LocalGit struct{}

type limitedBuffer struct {
	b       bytes.Buffer
	max     int
	exceeds bool
}

func (w *limitedBuffer) Write(p []byte) (int, error) {
	if w.b.Len()+len(p) > w.max {
		remaining := w.max - w.b.Len()
		if remaining > 0 {
			_, _ = w.b.Write(p[:remaining])
		}
		w.exceeds = true
		return 0, ErrLimit
	}
	return w.b.Write(p)
}

func runGit(ctx context.Context, root string, maxOutput int, stdin []byte, args ...string) ([]byte, error) {
	if root == "" || maxOutput <= 0 {
		return nil, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, gitCommandTimeout)
	defer cancel()
	argv := []string{"--no-pager", "--no-replace-objects", "--git-dir=" + root}
	argv = append(argv, args...)
	cmd := exec.CommandContext(ctx, "git", argv...)
	cmd.Env = []string{"PATH=" + "/usr/local/bin:/usr/bin:/bin", "GIT_TERMINAL_PROMPT=0", "GIT_CONFIG_NOSYSTEM=1", "LC_ALL=C"}
	var stdout limitedBuffer
	stdout.max = maxOutput
	var stderr limitedBuffer
	stderr.max = 64 << 10
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	err := cmd.Run()
	if stdout.exceeds || stderr.exceeds {
		return nil, ErrLimit
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, fmt.Errorf("repotree: git read failed: %w", err)
	}
	return stdout.b.Bytes(), nil
}

func (LocalGit) catType(ctx context.Context, root, commit string) error {
	if !commitRE.MatchString(commit) {
		return ErrInvalid
	}
	raw, err := runGit(ctx, root, 64, nil, "cat-file", "-t", commit)
	if err != nil {
		return err
	}
	if string(bytes.TrimSpace(raw)) != "commit" {
		return ErrInvalid
	}
	return nil
}

func (LocalGit) catBlob(ctx context.Context, root, oid string, max int64) ([]byte, error) {
	if !oidRE.MatchString(oid) || max <= 0 || max > blobMaxBytes+1 {
		return nil, ErrInvalid
	}
	return runGit(ctx, root, int(max), nil, "cat-file", "blob", oid)
}

func (LocalGit) fetchStaging(ctx context.Context, root string, gen uint64) error {
	if gen == 0 {
		return ErrInvalid
	}
	prefix := "refs/dw-staging/" + strconv.FormatUint(gen, 10)
	_, err := runGit(ctx, root, 1<<20, nil, "fetch", "--prune", "--no-tags", "origin", "+refs/heads/*:"+prefix+"/heads/*", "+refs/tags/*:"+prefix+"/tags/*")
	return err
}

func (LocalGit) listRefs(ctx context.Context, root, prefix string) ([]gitRef, error) {
	if !strings.HasPrefix(prefix, "refs/dw-staging/") {
		return nil, ErrInvalid
	}
	raw, err := runGit(ctx, root, lsTreeMaxBytes, nil, "for-each-ref", "--format=%(refname)%00%(objectname)", prefix)
	if err != nil {
		return nil, err
	}
	var out []gitRef
	for _, line := range bytes.Split(raw, []byte{'\n'}) {
		if len(line) == 0 {
			continue
		}
		parts := bytes.SplitN(line, []byte{0}, 2)
		if len(parts) != 2 || !utf8.Valid(parts[0]) || !commitRE.Match(parts[1]) {
			return nil, ErrInvalid
		}
		name, oid := string(parts[0]), string(parts[1])
		if !strings.HasPrefix(name, prefix) || strings.ContainsAny(name, " \t\r\n") {
			return nil, ErrInvalid
		}
		out = append(out, gitRef{Name: name, OID: oid})
		if len(out) > maxManifestRefs {
			return nil, ErrLimit
		}
	}
	return out, nil
}

func (LocalGit) deleteRefs(ctx context.Context, root string, refs []gitRef) error {
	if len(refs) == 0 {
		return nil
	}
	if len(refs) > maxManifestRefs {
		return ErrLimit
	}
	var in strings.Builder
	for _, ref := range refs {
		if !strings.HasPrefix(ref.Name, "refs/dw-staging/") || strings.ContainsAny(ref.Name, " \t\r\n\x00") {
			return ErrInvalid
		}
		in.WriteString("delete ")
		in.WriteString(ref.Name)
		in.WriteByte('\n')
	}
	_, err := runGit(ctx, root, 64<<10, []byte(in.String()), "update-ref", "--stdin")
	return err
}

type treeEntry struct {
	Mode string `json:"mode"`
	Type string `json:"type"`
	OID  string `json:"oid"`
	Size int64  `json:"size"`
	Name string `json:"name"`
}

func parseTree(raw []byte, allowSlash bool) ([]treeEntry, error) {
	if len(raw) > lsTreeMaxBytes {
		return nil, ErrLimit
	}
	chunks := bytes.Split(raw, []byte{0})
	if len(chunks) > 0 && len(chunks[len(chunks)-1]) == 0 {
		chunks = chunks[:len(chunks)-1]
	}
	if len(chunks) > maxDirectoryItems {
		return nil, ErrLimit
	}
	out := make([]treeEntry, 0, len(chunks))
	for _, chunk := range chunks {
		tab := bytes.IndexByte(chunk, '\t')
		if tab <= 0 {
			return nil, ErrInvalid
		}
		fields := strings.Fields(string(chunk[:tab]))
		if len(fields) != 4 || !utf8.Valid(chunk[tab+1:]) {
			return nil, ErrInvalid
		}
		name := string(chunk[tab+1:])
		if name == "" || strings.ContainsAny(name, "\x00\r\n") || !allowSlash && strings.Contains(name, "/") {
			return nil, ErrInvalid
		}
		var size int64 = -1
		if fields[3] != "-" {
			var err error
			size, err = strconv.ParseInt(fields[3], 10, 64)
			if err != nil || size < 0 {
				return nil, ErrInvalid
			}
		}
		entry := treeEntry{Mode: fields[0], Type: fields[1], OID: fields[2], Size: size, Name: name}
		if !oidRE.MatchString(entry.OID) || entry.Type != "blob" && entry.Type != "tree" && entry.Type != "commit" {
			return nil, ErrInvalid
		}
		out = append(out, entry)
	}
	return out, nil
}

func (LocalGit) listTree(ctx context.Context, root, commit, dir string, exact bool) ([]treeEntry, error) {
	if !commitRE.MatchString(commit) {
		return nil, ErrInvalid
	}
	args := []string{"ls-tree", "-l", "-z", "--full-tree", commit}
	if dir != "" {
		if exact {
			args = append(args, "--", dir)
		} else {
			args = append(args, "--", dir+"/")
		}
	}
	raw, err := runGit(ctx, root, lsTreeMaxBytes, nil, args...)
	if err != nil {
		return nil, err
	}
	entries, err := parseTree(raw, true)
	if err != nil {
		return nil, err
	}
	if !exact && dir != "" {
		for i := range entries {
			prefix := dir + "/"
			if !strings.HasPrefix(entries[i].Name, prefix) {
				return nil, ErrInvalid
			}
			entries[i].Name = strings.TrimPrefix(entries[i].Name, prefix)
			if entries[i].Name == "" || strings.Contains(entries[i].Name, "/") {
				return nil, ErrInvalid
			}
		}
	}
	if exact {
		for i := range entries {
			// Exact blob reads use a full path, unlike one-tree directory listings.
			if entries[i].Name != dir {
				return nil, ErrInvalid
			}
		}
		if len(entries) > 1 {
			return nil, ErrInvalid
		}
	}
	return entries, nil
}

func validRelativePath(path string, directory bool) error {
	if path == "" {
		if directory {
			return nil
		}
		return ErrInvalid
	}
	if len(path) > 2048 || !utf8.ValidString(path) || strings.HasPrefix(path, "/") || strings.HasPrefix(path, "-") || strings.HasSuffix(path, "/") {
		return ErrInvalid
	}
	if strings.ContainsAny(path, "\\%\x00\r\n\t?#:") {
		return ErrInvalid
	}
	for _, r := range path {
		if r < 0x20 || r == 0x7f {
			return ErrInvalid
		}
	}
	parts := strings.Split(path, "/")
	for _, part := range parts {
		if part == "" || part == "." || part == ".." {
			return ErrInvalid
		}
	}
	clean := strings.Join(parts, "/")
	if clean != path {
		return ErrInvalid
	}
	return nil
}

func readAllLimited(r io.Reader, max int64) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(r, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) > max {
		return nil, ErrLimit
	}
	return raw, nil
}
