package m8

import (
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/zhangzongchu2019/dingwei/internal/defaultrules"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

//go:embed default_rules_console.html
var defaultRulesHTML string

//go:embed default_rules_console.js
var defaultRulesJS string

func (h *Hub) HandleDefaultRulesPage(w http.ResponseWriter, r *http.Request) {
	if h.DefaultRules == nil || h.Onboarding == nil {
		http.NotFound(w, r)
		return
	}
	sum := sha256.Sum256([]byte(defaultRulesJS))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'sha256-"+base64.StdEncoding.EncodeToString(sum[:])+"'; style-src 'unsafe-inline'; connect-src 'self'; base-uri 'none'; frame-ancestors 'self'")
	fmt.Fprint(w, strings.Replace(defaultRulesHTML, "/*RULES_SCRIPT*/", defaultRulesJS, 1))
}

func (h *Hub) HandleDefaultRulesStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	if h.DefaultRules == nil || h.DefaultRules.Resolver == nil || h.Identity == nil || h.Onboarding == nil {
		http.NotFound(w, r)
		return
	}
	owner := platformPrincipal(r)
	if owner == "" {
		w.WriteHeader(401)
		return
	}
	agents, e := h.Identity.ListAgents(r.Context(), owner)
	if e != nil {
		w.WriteHeader(503)
		return
	}
	q := r.URL.Query()
	id := q.Get("agent")
	if len(q) > 1 || len(q["agent"]) > 1 || len(id) > 256 {
		w.WriteHeader(400)
		return
	}
	if id == "" {
		items := []map[string]string{}
		for _, a := range agents {
			if a.State == identity.AgentActive && a.OwnerLC == owner {
				items = append(items, map[string]string{"agent_id": a.ID, "name": a.Name})
			}
		}
		json.NewEncoder(w).Encode(map[string]any{"agents": items})
		return
	}
	var selected *identity.Agent
	for _, a := range agents {
		if a.ID == id && a.OwnerLC == owner && a.State == identity.AgentActive {
			copy := a
			selected = &copy
			break
		}
	}
	if selected == nil {
		w.WriteHeader(404)
		return
	}
	access, e := repo.NewAccessCtx(h.DefaultRules.Resolver.Tenant, selected.ID)
	if e != nil {
		w.WriteHeader(503)
		return
	}
	h.mu.Lock()
	c := h.sessionClients[AgentKeyID(owner)][selected.NameLC()]
	h.mu.Unlock()
	binding := ""
	if _, ok := h.rulesAccess(r.Context(), c); ok {
		binding = c.metricsGeneration
	}
	result := map[string]any{"observations": h.DefaultRules.Visible(r.Context(), access, binding), "status": "unknown"}
	offer, e := h.DefaultRules.Get(r.Context(), access, defaultrules.Selection{})
	if e == nil {
		result["available"] = map[string]any{"version": offer.Manifest.Version, "manifest_hash": offer.Manifest.SHA256, "activation_seq": offer.ActivationSeq}
		result["status"] = "available"
	} else {
		result["status"] = defaultrules.FixedCode(e)
	}
	json.NewEncoder(w).Encode(result)
}
