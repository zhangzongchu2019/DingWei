package m8

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/repotree"
)

type fakeRepoTreeReader struct {
	allowed bool
	actor   repotree.Actor
	blobs   map[string]repotree.Blob
	reads   []string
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
func (f *fakeRepoTreeReader) ReadBlob(_ context.Context, actor repotree.Actor, _, _, filePath string) (repotree.Blob, error) {
	if err := f.check(actor); err != nil {
		return repotree.Blob{}, err
	}
	f.reads = append(f.reads, filePath)
	if blob, ok := f.blobs[filePath]; ok {
		return blob, nil
	}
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

func TestRepoTreePreviewImageClosureAndDownload(t *testing.T) {
	commit := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	markdown := "![one](pixel.png)\n![one again](pixel.png)"
	png := testRepoTreePNG(t, 1, 1)
	animatedMarkdown := "![animated](anim.gif)"
	animatedAPNGMarkdown := "![animated](anim.png)"
	reader := &fakeRepoTreeReader{allowed: true, blobs: map[string]repotree.Blob{
		"README.md":   {OID: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", Size: int64(len(markdown)), Data: []byte(markdown)},
		"animated.md": {Size: int64(len(animatedMarkdown)), Data: []byte(animatedMarkdown)},
		"apng.md":     {Size: int64(len(animatedAPNGMarkdown)), Data: []byte(animatedAPNGMarkdown)},
		"pixel.png":   {OID: "cccccccccccccccccccccccccccccccccccccccc", Size: int64(len(png)), Data: png},
		"anim.gif":    {OID: "dddddddddddddddddddddddddddddddddddddddd", Size: int64(len(testRepoTreeAnimatedGIF(t))), Data: testRepoTreeAnimatedGIF(t)},
		"anim.png":    {OID: "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee", Size: int64(len(testRepoTreeAPNG(t))), Data: testRepoTreeAPNG(t)},
	}}
	h := &Hub{RepoTree: reader, RepoTreeTenant: "tenant-test"}
	preview := repotree.BuildPreview("dingwei", commit, "README.md", reader.blobs["README.md"])
	if len(preview.Images) != 1 {
		t.Fatal(preview.Images)
	}
	w := httptest.NewRecorder()
	h.HandleRepoTreePreview(w, repoTreeRequest(http.MethodGet, "/api/console/repo-preview?repo=dingwei&commit="+commit+"&path=README.md"))
	if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatal(w.Code, w.Header(), w.Body.String())
	}
	var decoded repotree.Preview
	if err := json.Unmarshal(w.Body.Bytes(), &decoded); err != nil || decoded.Text != markdown || len(decoded.Images) != 1 {
		t.Fatal(decoded, err)
	}
	w = httptest.NewRecorder()
	h.HandleRepoTreeImage(w, repoTreeRequest(http.MethodGet, "/api/console/repo-image?repo=dingwei&commit="+commit+"&path=README.md&image_id="+preview.Images[0].ID))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"data_url":"data:image/png;base64,`) {
		t.Fatal(w.Code, w.Body.String())
	}
	animatedPreview := repotree.BuildPreview("dingwei", commit, "animated.md", reader.blobs["animated.md"])
	w = httptest.NewRecorder()
	h.HandleRepoTreeImage(w, repoTreeRequest(http.MethodGet, "/api/console/repo-image?repo=dingwei&commit="+commit+"&path=animated.md&image_id="+animatedPreview.Images[0].ID))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"animated":true`) || strings.Contains(w.Body.String(), "data_url") {
		t.Fatalf("animation entered inline data path: %d %s", w.Code, w.Body.String())
	}
	apngPreview := repotree.BuildPreview("dingwei", commit, "apng.md", reader.blobs["apng.md"])
	w = httptest.NewRecorder()
	h.HandleRepoTreeImage(w, repoTreeRequest(http.MethodGet, "/api/console/repo-image?repo=dingwei&commit="+commit+"&path=apng.md&image_id="+apngPreview.Images[0].ID))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"animated":true`) || strings.Contains(w.Body.String(), "data_url") {
		t.Fatalf("P2_ANIMATION_DOWNLOAD_ONLY: APNG entered inline data path: %d %s", w.Code, w.Body.String())
	}
	before := len(reader.reads)
	w = httptest.NewRecorder()
	h.HandleRepoTreeImage(w, repoTreeRequest(http.MethodGet, "/api/console/repo-image?repo=dingwei&commit="+commit+"&path=README.md&image_id="+strings.Repeat("f", 64)))
	if w.Code != http.StatusNotFound || len(reader.reads) != before+1 {
		t.Fatalf("outside image ID reached object read: code=%d reads=%v", w.Code, reader.reads)
	}
	w = httptest.NewRecorder()
	h.HandleRepoTreeDownload(w, repoTreeRequest(http.MethodGet, "/api/console/repo-download?repo=dingwei&commit="+commit+"&path=anim.gif"))
	if w.Code != http.StatusOK || w.Body.String() != string(reader.blobs["anim.gif"].Data) || !strings.HasPrefix(w.Header().Get("Content-Disposition"), "attachment") || w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal(w.Code, w.Header(), w.Body.Bytes())
	}
	reader.allowed = false
	for _, tc := range []struct {
		name    string
		target  string
		handler func(http.ResponseWriter, *http.Request)
	}{
		{name: "preview", target: "/api/console/repo-preview?repo=dingwei&commit=" + commit + "&path=README.md", handler: h.HandleRepoTreePreview},
		{name: "image", target: "/api/console/repo-image?repo=dingwei&commit=" + commit + "&path=README.md&image_id=" + preview.Images[0].ID, handler: h.HandleRepoTreeImage},
		{name: "download", target: "/api/console/repo-download?repo=dingwei&commit=" + commit + "&path=anim.gif", handler: h.HandleRepoTreeDownload},
	} {
		w = httptest.NewRecorder()
		tc.handler(w, repoTreeRequest(http.MethodGet, tc.target))
		if w.Code != http.StatusForbidden || strings.Contains(w.Body.String(), "data_url") || w.Body.String() == string(reader.blobs["anim.gif"].Data) {
			t.Fatalf("revoked %s returned repository bytes: %d %s", tc.name, w.Code, w.Body.String())
		}
	}
}

func TestRepoTreeImageRejectsOversizedGIFFrame(t *testing.T) {
	commit := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	markdown := "![large](large.gif)"
	reader := &fakeRepoTreeReader{allowed: true, blobs: map[string]repotree.Blob{
		"README.md": {Size: int64(len(markdown)), Data: []byte(markdown)},
		"large.gif": {Size: 100, Data: testRepoTreeOversizedGIFFrame(t)},
	}}
	h := &Hub{RepoTree: reader, RepoTreeTenant: "tenant-test"}
	preview := repotree.BuildPreview("dingwei", commit, "README.md", reader.blobs["README.md"])
	w := httptest.NewRecorder()
	h.HandleRepoTreeImage(w, repoTreeRequest(http.MethodGet, "/api/console/repo-image?repo=dingwei&commit="+commit+"&path=README.md&image_id="+preview.Images[0].ID))
	if w.Code != http.StatusRequestEntityTooLarge || strings.Contains(w.Body.String(), "data_url") {
		t.Fatalf("P2_REAL_FRAME_DIMENSION_BUDGET: oversized GIF frame reached response: %d %s", w.Code, w.Body.String())
	}
}

func TestRepoTreeImageRejectsLargeRealHeader(t *testing.T) {
	commit := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	markdown := "![large](large.png)"
	reader := &fakeRepoTreeReader{allowed: true, blobs: map[string]repotree.Blob{
		"README.md": {Size: int64(len(markdown)), Data: []byte(markdown)},
		"large.png": {Size: 100, Data: testRepoTreePNG(t, 9000, 1)},
	}}
	h := &Hub{RepoTree: reader, RepoTreeTenant: "tenant-test"}
	preview := repotree.BuildPreview("dingwei", commit, "README.md", reader.blobs["README.md"])
	w := httptest.NewRecorder()
	h.HandleRepoTreeImage(w, repoTreeRequest(http.MethodGet, "/api/console/repo-image?repo=dingwei&commit="+commit+"&path=README.md&image_id="+preview.Images[0].ID))
	if w.Code != http.StatusRequestEntityTooLarge || strings.Contains(w.Body.String(), "data_url") {
		t.Fatalf("large real header reached response: %d %s", w.Code, w.Body.String())
	}
}
