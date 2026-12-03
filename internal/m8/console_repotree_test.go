package m8

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/repotree"
)

type fakeRepoTreeReader struct {
	allowed bool
	actor   repotree.Actor
}

func (f *fakeRepoTreeReader) check(actor repotree.Actor) error {
	f.actor = actor
	if !f.allowed {
		return repotree.ErrForbidden
	}
	return nil
}
func (f *fakeRepoTreeReader) Repositories(_ context.Context, actor repotree.Actor) ([]string, error) {
	if err := f.check(actor); err != nil {
		return nil, err
	}
	return []string{"dingwei"}, nil
}
func (f *fakeRepoTreeReader) Branches(_ context.Context, actor repotree.Actor, _ string) ([]repotree.Branch, error) {
	if err := f.check(actor); err != nil {
		return nil, err
	}
	return []repotree.Branch{{Name: "main", Commit: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}}, nil
}
func (f *fakeRepoTreeReader) ListDir(_ context.Context, actor repotree.Actor, _, commit, dir, _ string, _ int) (repotree.DirPage, error) {
	if err := f.check(actor); err != nil {
		return repotree.DirPage{}, err
	}
	return repotree.DirPage{Commit: commit, Dir: dir}, nil
}
func (f *fakeRepoTreeReader) ReadBlob(context.Context, repotree.Actor, string, string, string) (repotree.Blob, error) {
	return repotree.Blob{}, repotree.ErrUnavailable
}

func repoTreeRequest(method, target string) *http.Request {
	r := httptest.NewRequest(method, target, nil)
	return r.WithContext(context.WithValue(r.Context(), consolePrincipalContextKey{}, "member"))
}

func TestRepoTreeHTTPUsesConsolePrincipalAndPrivateNoStore(t *testing.T) {
	reader := &fakeRepoTreeReader{allowed: true}
	h := &Hub{RepoTree: reader, RepoTreeTenant: "tenant-test"}
	r := repoTreeRequest(http.MethodGet, "/api/console/repos")
	w := httptest.NewRecorder()
	h.HandleRepoTreeRepositories(w, r)
	if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatal(w.Code, w.Header(), w.Body.String())
	}
	if reader.actor.PrincipalID != "member" || reader.actor.TenantKey != "tenant-test" || reader.actor.External {
		t.Fatal("wrong actor", reader.actor)
	}
	var body map[string][]string
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || len(body["repositories"]) != 1 {
		t.Fatal(body, err)
	}
}

func TestRepoTreeNotFoundAndForbiddenErrorBodies(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		status int
		body   string
	}{
		{name: "unregistered", err: repotree.ErrNotFound, status: http.StatusNotFound, body: "{\"error\":\"ERR_REPO_NOT_FOUND\"}\n"},
		{name: "registered without grant", err: repotree.ErrForbidden, status: http.StatusForbidden, body: "{\"error\":\"ERR_REPO_FORBIDDEN\"}\n"},
	} {
		w := httptest.NewRecorder()
		repoTreeError(w, tc.err)
		if w.Code != tc.status || w.Body.String() != tc.body {
			t.Fatalf("%s response leaks beyond its public error: %d %q", tc.name, w.Code, w.Body.String())
		}
	}
}

func TestRepoTreeHTTPAuthorizationPrecedesConditional304(t *testing.T) {
	reader := &fakeRepoTreeReader{allowed: true}
	h := &Hub{RepoTree: reader, RepoTreeTenant: "tenant-test"}
	target := "/api/console/repo-tree?repo=dingwei&commit=aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa&dir="
	first := httptest.NewRecorder()
	h.HandleRepoTreeList(first, repoTreeRequest(http.MethodGet, target))
	if first.Code != http.StatusOK || first.Header().Get("ETag") == "" {
		t.Fatal(first.Code, first.Header(), first.Body.String())
	}
	reader.allowed = false
	second := httptest.NewRecorder()
	r := repoTreeRequest(http.MethodGet, target)
	r.Header.Set("If-None-Match", first.Header().Get("ETag"))
	h.HandleRepoTreeList(second, r)
	if second.Code != http.StatusForbidden {
		t.Fatalf("revoked conditional request became %d, want 403", second.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(second.Body.Bytes(), &body); err != nil || body["error"] != "ERR_REPO_FORBIDDEN" {
		t.Fatal(body, err)
	}
}

func TestRepoTreeHTTPCursorErrorsAndUnavailable(t *testing.T) {
	h := &Hub{RepoTreeTenant: "tenant-test"}
	w := httptest.NewRecorder()
	h.HandleRepoTreeRepositories(w, repoTreeRequest(http.MethodGet, "/api/console/repos"))
	if w.Code != http.StatusServiceUnavailable {
		t.Fatal("unconfigured service did not fail closed", w.Code)
	}
	for _, tc := range []struct {
		err    error
		status int
		code   string
	}{{repotree.ErrCursorMalformed, 400, "ERR_CURSOR_MALFORMED"}, {repotree.ErrCursorIntegrity, 400, "ERR_CURSOR_INTEGRITY"}, {repotree.ErrCursorContext, 409, "ERR_CURSOR_CONTEXT"}, {repotree.ErrCursorExpired, 410, "ERR_CURSOR_EXPIRED"}} {
		w := httptest.NewRecorder()
		repoTreeError(w, tc.err)
		if w.Code != tc.status {
			t.Errorf("%v status=%d", tc.err, w.Code)
		}
		var body map[string]string
		if json.Unmarshal(w.Body.Bytes(), &body) != nil || body["error"] != tc.code {
			t.Errorf("%v body=%v", tc.err, body)
		}
	}
}

func TestRepoTreeGrantMutationRequiresSameOriginJSON(t *testing.T) {
	for _, tc := range []struct {
		name        string
		origin      string
		contentType string
		fetchSite   string
		target      string
	}{
		{"cross_site_origin", "https://attacker.invalid", "application/json", "", "/api/console/repo-grants"},
		{"cross_site_fetch_metadata", "", "application/json", "cross-site", "/api/console/repo-grants"},
		{"wrong_content_type", "", "text/plain", "", "/api/console/repo-grants"},
		{"unexpected_query", "", "application/json", "", "/api/console/repo-grants?unexpected=1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := &Hub{RepoTreeTenant: "tenant-test"}
			r := repoTreeRequest(http.MethodPost, tc.target)
			origin := tc.origin
			if origin == "" {
				origin = "http://" + r.Host
			}
			r.Header.Set("Origin", origin)
			r.Header.Set("Content-Type", tc.contentType)
			if tc.fetchSite != "" {
				r.Header.Set("Sec-Fetch-Site", tc.fetchSite)
			}
			w := httptest.NewRecorder()
			h.HandleRepoTreeGrants(w, r)
			if w.Code != http.StatusForbidden {
				t.Fatalf("unsafe mutation reached status %d, want 403", w.Code)
			}
		})
	}
	// A same-origin JSON request passes the transport guard and then fails
	// closed at the deliberately unconfigured store, proving the test can
	// distinguish the guard from an unrelated 503.
	h := &Hub{RepoTreeTenant: "tenant-test"}
	r := repoTreeRequest(http.MethodPost, "/api/console/repo-grants")
	r.Header.Set("Origin", "http://"+r.Host)
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.HandleRepoTreeGrants(w, r)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("same-origin control response=%d, want 503", w.Code)
	}
}
