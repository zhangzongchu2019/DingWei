package specread

import (
	"context"
	"errors"
	"testing"
)

// N1: the legacy OpenSpec path policy remains narrow; repotree has an
// independent validator instead of widening this function.
func TestRepoTreeN1LegacyValidPathPolicyUnchanged(t *testing.T) {
	for _, path := range []string{"README.md", "docs/spec.md", "openspec/spec.txt", "openspec/../secret.md", "openspec//spec.md", "openspec/\x00.md", "openspec/\r.md", "openspec/\n.md", "openspec/\t.md"} {
		if ValidPath(path) {
			t.Errorf("legacy policy accepted %q", path)
		}
	}
	if !ValidPath("openspec/changes/example/spec.md") {
		t.Fatal("legacy valid OpenSpec markdown rejected")
	}
}

// N2: no repo_grants value is an input to this API. In particular, an
// unrelated repository content grant cannot replace the GitHub binding and
// provider authorization required by specread.
func TestRepoTreeN2LegacyReadStillRequiresBinding(t *testing.T) {
	svc := &Service{Providers: map[string]Provider{"github:github.com": GongFeng{}}, Repositories: map[string]bool{"github:github.com:42": true}}
	_, err := svc.Read(context.Background(), "member", Coordinate{Provider: "github", Instance: "github.com", Repository: "42", Commit: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", Path: "openspec/spec.md"}, "")
	if !errors.Is(err, ErrUnavailable) { // nil Bindings fails closed before any provider read
		t.Fatal("legacy read bypassed its independent binding fence", err)
	}
}
