package m8

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/zhangzongchu2019/dingwei/internal/defaultrules"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

// Registered behind the existing Console principal+Origin guard. The body never
// supplies the actor, a repository path, document text or an arbitrary URL.
func (h *Hub) HandleDefaultRulesManagement(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	if h.DefaultRules == nil || h.DefaultRules.Resolver == nil || h.DefaultRulesGitDir == "" {
		http.NotFound(w, r)
		return
	}
	if r.Method != "POST" {
		w.WriteHeader(405)
		return
	}
	if h.Onboarding == nil || platformPrincipal(r) == "" {
		w.WriteHeader(403)
		return
	}
	access, e := repo.NewAccessCtx(h.DefaultRules.Resolver.Tenant, platformPrincipal(r))
	if e != nil {
		w.WriteHeader(403)
		return
	}
	var q struct {
		Operation string `json:"operation"`
		Scope     string `json:"scope"`
		Version   string `json:"version,omitempty"`
		Commit    string `json:"source_commit,omitempty"`
		Expected  string `json:"expected_seq,omitempty"`
		Approval  string `json:"approval_ref,omitempty"`
		User      string `json:"user,omitempty"`
		Enabled   bool   `json:"enabled,omitempty"`
		Group     string `json:"group,omitempty"`
	}
	raw, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 4096))
	if e != nil || defaultrules.Decode(raw, &q, 4096) != nil {
		w.WriteHeader(400)
		json.NewEncoder(w).Encode(map[string]string{"code": "integrity_failed"})
		return
	}
	store := h.DefaultRules.Resolver.Store
	now := h.now()
	var result any
	switch q.Operation {
	case "publish":
		if e = store.AuthorizePublisher(r.Context(), access, q.Scope); e != nil {
			break
		}
		n, err := strconv.ParseInt(q.Expected, 10, 64)
		if err != nil || n < 0 || strconv.FormatInt(n, 10) != q.Expected {
			e = defaultrules.ErrIntegrity
			break
		}
		var release defaultrules.Release
		release, e = defaultrules.ReadGit(r.Context(), h.DefaultRulesGitDir, q.Version, q.Commit)
		if e == nil {
			result, e = store.Publish(r.Context(), access, q.Scope, release, n, q.Approval, now)
		}
		if e == nil {
			pin := result.(defaultrules.Pin)
			result = map[string]any{"manifest": pin.Release.Manifest, "activation_seq": pin.ActivationSeq}
		}
	case "revoke":
		e = store.Revoke(r.Context(), access, q.Scope, q.Version, q.Approval, now)
	case "publisher":
		e = store.SetPublisher(r.Context(), access, q.Scope, q.User, q.Enabled, now)
	case "project_binding":
		n, err := strconv.ParseInt(q.Expected, 10, 64)
		if err != nil || n < 0 || strconv.FormatInt(n, 10) != q.Expected {
			e = defaultrules.ErrIntegrity
			break
		}
		e = store.BindProject(r.Context(), access, q.Scope, q.Group, n, now)
	default:
		e = defaultrules.ErrIntegrity
	}
	if e != nil {
		code := defaultrules.FixedCode(e)
		status := 400
		switch code {
		case "auth_failed", "scope_changed", "revoked":
			status = 403
		case "publish_conflict":
			status = 409
		case "unavailable":
			status = 503
		}
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(map[string]string{"code": code})
		return
	}
	json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": result})
}
