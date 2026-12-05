// Package kbpocdemo is an isolated synthetic K3 demo, never registered with Hub.
package kbpocdemo

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/kbpoc"
)

//go:embed fixtures/*.json
var fixtures embed.FS

// FrozenAnswers returns the pre-retrieval Git-frozen evaluation input.
func FrozenAnswers() []byte { b, _ := fixtures.ReadFile("fixtures/answers.json"); return b }

func localGit(root string, input string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, "/usr/bin/git", args...)
	c.Dir = root
	c.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + root, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_NO_REPLACE_OBJECTS=1", "GIT_TERMINAL_PROMPT=0", "GIT_AUTHOR_NAME=fixture", "GIT_AUTHOR_EMAIL=fixture@example.invalid", "GIT_COMMITTER_NAME=fixture", "GIT_COMMITTER_EMAIL=fixture@example.invalid", "GIT_AUTHOR_DATE=2026-11-20T00:00:00Z", "GIT_COMMITTER_DATE=2026-11-20T00:00:00Z", "TZ=UTC"}
	c.Stdin = strings.NewReader(input)
	b, err := c.Output()
	return strings.TrimSpace(string(b)), err
}

type gitTree map[string]any

func writeTree(root string, tree gitTree) (string, error) {
	names := []string{}
	for n := range tree {
		names = append(names, n)
	}
	sort.Strings(names)
	var rows strings.Builder
	for _, n := range names {
		switch v := tree[n].(type) {
		case gitTree:
			id, e := writeTree(root, v)
			if e != nil {
				return "", e
			}
			fmt.Fprintf(&rows, "040000 tree %s\t%s\n", id, n)
		case string:
			fmt.Fprintf(&rows, "100644 blob %s\t%s\n", v, n)
		}
	}
	return localGit(root, rows.String(), "mktree")
}

// Build only accepts a fresh private sandbox and embedded fixed synthetic inputs.
// It never reads a real repository, user HOME, credentials or network.
func Build(root string) (*Demo, error) {
	real, e := filepath.EvalSymlinks(root)
	st, se := os.Stat(root)
	if e != nil || se != nil || real != root || !strings.HasPrefix(root, "/tmp/") || !st.IsDir() || st.Mode().Perm() != 0700 {
		return nil, fmt.Errorf("private /tmp sandbox required")
	}
	entries, e := os.ReadDir(root)
	if e != nil || len(entries) != 0 {
		return nil, fmt.Errorf("fresh empty sandbox required")
	}
	var corpus map[string]map[string]string
	var pins map[string]string
	b, _ := fixtures.ReadFile("fixtures/corpus.json")
	if json.Unmarshal(b, &corpus) != nil {
		return nil, fmt.Errorf("fixture corpus")
	}
	b, _ = fixtures.ReadFile("fixtures/pins.json")
	if json.Unmarshal(b, &pins) != nil {
		return nil, fmt.Errorf("fixture pins")
	}
	bare := filepath.Join(root, "reader.git")
	if e = os.Mkdir(bare, 0700); e != nil {
		return nil, e
	}
	if _, e = localGit(bare, "", "init", "--bare", "--template="); e != nil {
		return nil, e
	}
	if e = os.WriteFile(filepath.Join(bare, "config"), []byte("[core]\n\trepositoryformatversion = 0\n\tfilemode = true\n\tbare = true\n"), 0600); e != nil {
		return nil, e
	}
	refs := []string{kbpoc.RefMain, kbpoc.RefPreprod, kbpoc.RefRulings, kbpoc.RefTasks}
	for _, ref := range refs {
		tree := gitTree{}
		for path, body := range corpus[ref] {
			id, e := localGit(bare, body, "hash-object", "-w", "--stdin")
			if e != nil {
				return nil, e
			}
			parts := strings.Split(path, "/")
			t := tree
			for _, name := range parts[:len(parts)-1] {
				if t[name] == nil {
					t[name] = gitTree{}
				}
				t = t[name].(gitTree)
			}
			t[parts[len(parts)-1]] = id
		}
		tid, e := writeTree(bare, tree)
		if e != nil {
			return nil, e
		}
		id, e := localGit(bare, "K3 frozen synthetic corpus\n", "commit-tree", tid)
		if e != nil || id != pins[ref] {
			return nil, fmt.Errorf("frozen fixture commit mismatch")
		}
		if _, e = localGit(bare, "", "update-ref", "refs/heads/"+ref, id); e != nil {
			return nil, e
		}
	}
	reader, e := kbpoc.NewGitReader(kbpoc.ReaderConfig{Sandbox: root, Bare: bare, RepositoryID: "k3-fixture-repo", Pins: pins})
	if e != nil {
		return nil, e
	}
	now := func() time.Time { return time.Date(2026, 12, 2, 16, 0, 0, 0, time.UTC) }
	index := filepath.Join(root, "index")
	if e = os.Mkdir(index, 0700); e != nil {
		return nil, e
	}
	builder, e := kbpoc.NewBuilder(root, index, "fixture-enterprise", "k3-fixture-repo", kbpoc.DefaultBudget(), now)
	if e != nil {
		return nil, e
	}
	policy, e := kbpoc.NewSandboxPolicy("fixture-enterprise", "k3-synthetic-v1", map[string][]kbpoc.Grant{
		"alpha": {{OwnerKey: "fixture-owner", DomainLevel: "D1", Visibility: "restricted"}},
		"beta":  {{OwnerKey: "fixture-owner", DomainLevel: "D1", Visibility: "restricted"}, {OwnerKey: "private-owner", DomainLevel: "D2", Visibility: "restricted"}},
	})
	if e != nil {
		return nil, e
	}
	audit, e := openAudit(filepath.Join(root, "audit.jsonl"))
	if e != nil {
		return nil, e
	}
	d := &Demo{providers: map[string]*kbpoc.Provider{}, sessions: map[string]session{}, audit: audit}
	fail := true
	defer func() {
		if fail {
			audit.Close()
		}
	}()
	for _, ref := range refs {
		snap, e := reader.ResolveLocal(context.Background(), ref)
		if e != nil {
			return nil, e
		}
		tree, e := reader.ListTree(context.Background(), snap)
		if e != nil {
			return nil, e
		}
		trust := kbpoc.TrustedMetadata{Enterprise: "fixture-enterprise", Owners: map[string]string{"fixture-owner": "fixture-enterprise", "private-owner": "fixture-enterprise"}, OwnerDomains: map[string]string{"fixture-owner": "D1", "private-owner": "D2"}, Types: map[string]bool{"spec": true}, Documents: map[string]kbpoc.Meta{}}
		for _, entry := range tree {
			if ok, _ := kbpoc.CheckPath(ref, entry.Path, entry.Mode); !ok {
				continue
			}
			owner, domain := "fixture-owner", "D1"
			if entry.Path == "docs/private.md" {
				owner, domain = "private-owner", "D2"
			}
			trust.Documents[kbpoc.MetadataKey(snap, entry.Path)] = kbpoc.Meta{OwnerKey: owner, DomainLevel: domain, Visibility: "restricted", Type: "spec", Version: snap.Commit, UpdatedAt: snap.UpdatedAt, State: "active", Anchors: []kbpoc.Anchor{{Type: "artifact", Ref: ref, Commit: snap.Commit, Path: entry.Path, BlobID: entry.BlobID}}}
		}
		gate, e := kbpoc.NewAdmissionGate(snap, tree, trust)
		if e != nil {
			return nil, e
		}
		if e = builder.RebuildLocal(context.Background(), snap, reader, gate); e != nil {
			return nil, e
		}
		provider, e := kbpoc.NewProvider(builder, ref, policy.Resolve, audit, now)
		if e != nil {
			return nil, e
		}
		d.providers[ref] = provider
	}
	// Bind only once in trusted startup. HTTP input never calls SandboxPolicy.Bind.
	for _, name := range []string{"alpha", "beta"} {
		ctx, e := policy.Bind(context.Background(), name)
		if e != nil {
			return nil, e
		}
		token, e := randomToken()
		if e != nil {
			return nil, e
		}
		d.sessions[token] = session{name, ctx}
	}
	fail = false
	return d, nil
}
