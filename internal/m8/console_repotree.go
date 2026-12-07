package m8

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	pathpkg "path"
	"strconv"
	"strings"

	"github.com/zhangzongchu2019/dingwei/internal/repo"
	"github.com/zhangzongchu2019/dingwei/internal/repotree"
	"github.com/zhangzongchu2019/dingwei/internal/trustedorigin"
)

type RepoTreeReader interface {
	Repositories(ctx context.Context, actor repotree.Actor) ([]string, error)
	Branches(ctx context.Context, actor repotree.Actor, repoID string) ([]repotree.Branch, error)
	ListDir(ctx context.Context, actor repotree.Actor, repoID, commit, dir, cursor string, limit int) (repotree.DirPage, error)
	ReadBlob(ctx context.Context, actor repotree.Actor, repoID, commit, path string) (repotree.Blob, error)
}

func (h *Hub) repoTreeActor(r *http.Request) (repotree.Actor, repo.AccessCtx, bool) {
	principal := platformPrincipal(r)
	if principal == "" || h.RepoTreeTenant == "" {
		return repotree.Actor{}, repo.AccessCtx{}, false
	}
	access, err := repo.NewAccessCtx(h.RepoTreeTenant, principal)
	if err != nil {
		return repotree.Actor{}, repo.AccessCtx{}, false
	}
	// External lite has no approved Console-principal adapter in this change.
	// It therefore remains fail-closed rather than borrowing this internal actor.
	return repotree.Actor{PrincipalID: principal, TenantKey: h.RepoTreeTenant}, access, true
}

func repoTreeError(w http.ResponseWriter, err error) {
	code, status := "ERR_REPO_UNAVAILABLE", http.StatusServiceUnavailable
	switch {
	case errors.Is(err, repotree.ErrForbidden):
		code, status = "ERR_REPO_FORBIDDEN", http.StatusForbidden
	case errors.Is(err, repotree.ErrNotFound):
		code, status = "ERR_REPO_NOT_FOUND", http.StatusNotFound
	case errors.Is(err, repotree.ErrCursorMalformed):
		code, status = "ERR_CURSOR_MALFORMED", http.StatusBadRequest
	case errors.Is(err, repotree.ErrCursorIntegrity):
		code, status = "ERR_CURSOR_INTEGRITY", http.StatusBadRequest
	case errors.Is(err, repotree.ErrCursorContext):
		code, status = "ERR_CURSOR_CONTEXT", http.StatusConflict
	case errors.Is(err, repotree.ErrCursorExpired):
		code, status = "ERR_CURSOR_EXPIRED", http.StatusGone
	case errors.Is(err, repotree.ErrConflict):
		code, status = "ERR_REPO_CONFLICT", http.StatusConflict
	case errors.Is(err, repotree.ErrLimit):
		code, status = "ERR_REPO_LIMIT", http.StatusRequestEntityTooLarge
	case errors.Is(err, repotree.ErrInvalid):
		code, status = "ERR_REPO_INVALID", http.StatusBadRequest
	case errors.Is(err, context.DeadlineExceeded):
		code, status = "ERR_REPO_DEADLINE", http.StatusGatewayTimeout
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": code})
}

func (h *Hub) repoTreeReady(w http.ResponseWriter, r *http.Request) (repotree.Actor, bool) {
	w.Header().Set("Cache-Control", "private, no-store")
	if h.RepoTree == nil {
		repoTreeError(w, repotree.ErrUnavailable)
		return repotree.Actor{}, false
	}
	actor, _, ok := h.repoTreeActor(r)
	if !ok {
		repoTreeError(w, repotree.ErrForbidden)
	}
	return actor, ok
}

func (h *Hub) HandleRepoTreeRepositories(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.repoTreeReady(w, r)
	if !ok {
		return
	}
	ids, err := h.RepoTree.Repositories(r.Context(), actor)
	if err != nil {
		repoTreeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"repositories": ids})
}

func (h *Hub) HandleRepoTreeBranches(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.repoTreeReady(w, r)
	if !ok {
		return
	}
	branches, err := h.RepoTree.Branches(r.Context(), actor, r.URL.Query().Get("repo"))
	if err != nil {
		repoTreeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"branches": branches})
}

func repoTreeETag(commit, path, cursor string, limit int) string {
	sum := sha256.Sum256([]byte(commit + "\x00" + path + "\x00" + cursor + "\x00" + strconv.Itoa(limit)))
	return `"` + hex.EncodeToString(sum[:]) + `"`
}

func (h *Hub) HandleRepoTreeList(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.repoTreeReady(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	limit := 0
	if raw := q.Get("limit"); raw != "" {
		var err error
		limit, err = strconv.Atoi(raw)
		if err != nil {
			repoTreeError(w, repotree.ErrInvalid)
			return
		}
	}
	page, err := h.RepoTree.ListDir(r.Context(), actor, q.Get("repo"), q.Get("commit"), q.Get("dir"), q.Get("cursor"), limit)
	if err != nil {
		repoTreeError(w, err)
		return
	}
	etag := repoTreeETag(page.Commit, page.Dir, q.Get("cursor"), limit)
	w.Header().Set("ETag", etag)
	if strings.TrimSpace(r.Header.Get("If-None-Match")) == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(page)
}

func (h *Hub) HandleRepoTreeGrants(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if r.Method == http.MethodPost {
		origin, err := url.Parse(r.Header.Get("Origin"))
		if err != nil || !trustedorigin.AuthorityMatches(origin.Host, r.Host, len(h.TrustedOrigins) > 0) || origin.User != nil || origin.RawQuery != "" || origin.Fragment != "" || origin.Path != "" || (origin.Scheme != "https" && origin.Scheme != "http") || !h.originAllowed(r.Header.Get("Origin"), h.PublicOrigin == "" || r.Header.Get("Origin") == h.PublicOrigin, len(r.Header.Values("Origin"))) || r.Header.Get("Sec-Fetch-Site") == "cross-site" || r.Header.Get("Content-Type") != "application/json" || r.URL.RawQuery != "" {
			repoTreeError(w, repotree.ErrForbidden)
			return
		}
	}
	if h.RepoTreeGrants == nil {
		repoTreeError(w, repotree.ErrUnavailable)
		return
	}
	_, access, ok := h.repoTreeActor(r)
	if !ok {
		repoTreeError(w, repotree.ErrForbidden)
		return
	}
	switch r.Method {
	case http.MethodGet:
		grants, err := h.RepoTreeGrants.List(r.Context(), access, r.URL.Query().Get("repo"))
		if err != nil {
			repoTreeError(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"grants": grants})
	case http.MethodPost:
		var input struct {
			Operation         string `json:"operation"`
			RequestID         string `json:"request_id"`
			RepoID            string `json:"repo_id"`
			SubjectKind       string `json:"subject_kind"`
			SubjectID         string `json:"subject_id"`
			SubjectGeneration int64  `json:"subject_generation"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&input); err != nil {
			repoTreeError(w, repotree.ErrInvalid)
			return
		}
		var extra any
		if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
			repoTreeError(w, repotree.ErrInvalid)
			return
		}
		grant := repotree.Grant{RepoID: input.RepoID, SubjectKind: input.SubjectKind, SubjectID: input.SubjectID, SubjectGeneration: input.SubjectGeneration, Permission: "read"}
		var err error
		switch input.Operation {
		case "grant":
			_, err = h.RepoTreeGrants.Grant(r.Context(), access, grant, input.RequestID, h.now().UTC())
		case "revoke":
			err = h.RepoTreeGrants.Revoke(r.Context(), access, grant, input.RequestID, h.now().UTC())
		default:
			err = repotree.ErrInvalid
		}
		if err != nil {
			repoTreeError(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// HandleRepoTreePreview returns the authorized original text and a
// server-derived immutable snippet/image closure. It never returns rendered HTML.
func (h *Hub) HandleRepoTreePreview(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.repoTreeReady(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	blob, err := h.RepoTree.ReadBlob(r.Context(), actor, q.Get("repo"), q.Get("commit"), q.Get("path"))
	if err != nil {
		repoTreeError(w, err)
		return
	}
	preview := repotree.BuildPreview(q.Get("repo"), q.Get("commit"), q.Get("path"), blob)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(preview)
}

// HandleRepoTreeImage recomputes the preview closure on every request before
// reading the referenced object. An injected image ID therefore cannot turn into
// a generic repository-file fetch. Both reads use ReadBlob's dual authorization.
func (h *Hub) HandleRepoTreeImage(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.repoTreeReady(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	previewBlob, err := h.RepoTree.ReadBlob(r.Context(), actor, q.Get("repo"), q.Get("commit"), q.Get("path"))
	if err != nil {
		repoTreeError(w, err)
		return
	}
	preview := repotree.BuildPreview(q.Get("repo"), q.Get("commit"), q.Get("path"), previewBlob)
	if preview.Kind != "markdown" {
		repoTreeError(w, repotree.ErrInvalid)
		return
	}
	imageRef, ok := preview.Image(q.Get("image_id"))
	if !ok {
		repoTreeError(w, repotree.ErrNotFound)
		return
	}
	blob, err := h.RepoTree.ReadBlob(r.Context(), actor, q.Get("repo"), q.Get("commit"), imageRef.Path)
	if err != nil {
		repoTreeError(w, err)
		return
	}
	info, err := repotree.InspectImage(blob.Data)
	if err != nil {
		repoTreeError(w, err)
		return
	}
	response := struct {
		repotree.ImageInfo
		ImageID string `json:"image_id"`
		OID     string `json:"oid"`
		Size    int64  `json:"size"`
		DataURL string `json:"data_url,omitempty"`
	}{ImageInfo: info, ImageID: imageRef.ID, OID: blob.OID, Size: blob.Size}
	if !info.Animated {
		mime := info.MIME
		response.DataURL = "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(blob.Data)
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

func (h *Hub) HandleRepoTreeDownload(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.repoTreeReady(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	blob, err := h.RepoTree.ReadBlob(r.Context(), actor, q.Get("repo"), q.Get("commit"), q.Get("path"))
	if err != nil {
		repoTreeError(w, err)
		return
	}
	name := pathpkg.Base(q.Get("path"))
	disposition := mime.FormatMediaType("attachment", map[string]string{"filename": name})
	if disposition == "" {
		disposition = "attachment"
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", disposition)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Length", strconv.FormatInt(blob.Size, 10))
	_, _ = w.Write(blob.Data)
}
