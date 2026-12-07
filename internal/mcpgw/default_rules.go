package mcpgw

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/zhangzongchu2019/dingwei/internal/defaultrules"
	"github.com/zhangzongchu2019/dingwei/internal/extseat"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

// Optional; deployments without an approved release keep the original tools.
// Authentication is still performed by mcp() before either codec calls this.
type RulesProvider interface {
	Get(context.Context, repo.AccessCtx, defaultrules.Selection) (defaultrules.Offer, error)
	Accept(context.Context, repo.AccessCtx, string, string, []byte) (defaultrules.Observation, error)
}

func rulesTool(name string) bool { return name == "get_default_rules" || name == "report_rules_loaded" }
func rulesAccess(seat extseat.Seat) (repo.AccessCtx, error) {
	if seat.AgentID == "" || seat.Principal.TenantKey == "" {
		return repo.AccessCtx{}, defaultrules.ErrForbidden
	}
	return repo.NewAccessCtx(seat.Principal.TenantKey, seat.AgentID)
}
func (g *Gateway) rulesCall(ctx context.Context, seat extseat.Seat, name string, raw json.RawMessage) (any, error) {
	a, e := rulesAccess(seat)
	if e != nil {
		return nil, e
	}
	if len(raw) == 0 {
		raw = json.RawMessage(`{}`)
	}
	if name == "get_default_rules" {
		var q defaultrules.Selection
		if defaultrules.Decode(raw, &q, defaultrules.ReportMax) != nil {
			return nil, defaultrules.ErrIntegrity
		}
		offer, e := g.cfg.Rules.Get(ctx, a, q)
		return offer, e
	}
	// A fresh authenticated token/seat generation is the server binding; no body
	// field can impersonate another token, helper or client instance.
	binding := "mcp:" + seat.ID + ":" + strconv.FormatInt(seat.Generation, 10) + ":" + strconv.FormatInt(seat.AuthGeneration, 10) + ":" + seat.TokenID
	obs, err := g.cfg.Rules.Accept(ctx, a, binding, "mcp", raw)
	if err == nil {
		binder, ok := g.cfg.Rules.(interface {
			BindObservation(repo.AccessCtx, string, string, func(context.Context) error)
		})
		recheck, can := g.cfg.Seats.(interface {
			Recheck(context.Context, extseat.Seat) error
		})
		if ok && can {
			binder.BindObservation(a, binding, obs.Report.ClientInstance, func(ctx context.Context) error { return recheck.Recheck(ctx, seat) })
		}
	}
	return obs, err
}
func (g *Gateway) rulesIntroduction(ctx context.Context, seat extseat.Seat) map[string]any {
	a, e := rulesAccess(seat)
	if e != nil {
		return map[string]any{"status": "unavailable"}
	}
	offer, e := g.cfg.Rules.Get(ctx, a, defaultrules.Selection{})
	if e != nil {
		return map[string]any{"status": defaultrules.FixedCode(e)}
	}
	out := map[string]any{"status": "available", "manifest": offer.Manifest, "activation_seq": offer.ActivationSeq, "cache_scope": offer.CacheScope, "summary": string(offer.Files["TEAM_COLLABORATION.md"]), "load_evidence": "offered_only", "next": "get_default_rules with this version/manifest_hash; verify both documents, then report_rules_loaded; self report does not prove compliance"}
	if offer.Overlay != nil {
		out["overlay"] = map[string]any{"scope": offer.Overlay.Scope, "manifest": offer.Overlay.Manifest, "activation_seq": offer.Overlay.ActivationSeq, "summary": string(offer.Overlay.Files["TEAM_COLLABORATION.md"])}
	}
	return out
}
func (g *Gateway) defaultRulesTools(ctx context.Context, seat extseat.Seat) []any {
	out := toolDefinitions(g.cfg.SendReplyMax)
	if g.cfg.Rules == nil {
		return out
	}
	intro, _ := json.Marshal(g.rulesIntroduction(ctx, seat))
	text := func() any { return map[string]any{"type": "string"} }
	schema := func(p map[string]any, req ...string) any {
		if req == nil {
			req = []string{}
		}
		return map[string]any{"type": "object", "properties": p, "required": req, "additionalProperties": false}
	}
	get := map[string]any{"name": "get_default_rules", "description": "已认证席位的同源默认规则；精确传入介绍的版本与摘要；有 overlay 时同时固定 overlay。介绍：" + string(intro), "inputSchema": schema(map[string]any{"version": text(), "manifest_hash": text(), "project_ref": text(), "overlay_version": text(), "overlay_hash": text()}), "annotations": map[string]any{"readOnlyHint": true, "idempotentHint": true, "openWorldHint": false}}
	overlay := schema(map[string]any{"scope": text(), "version": text(), "manifest_hash": text(), "activation_seq": text()}, "scope", "version", "manifest_hash", "activation_seq")
	report := map[string]any{"name": "report_rules_loaded", "description": "报告本客户端加载阶段；仅观测、自报，不证明模型遵守，也不授予业务权限。每秒最多一次，180秒后失效。", "inputSchema": schema(map[string]any{"client_instance": text(), "helper_boot": text(), "cli_FAKE000000": text(), "project_ref": text(), "version": text(), "manifest_hash": text(), "activation_seq": text(), "cache_scope": text(), "overlay": overlay, "state": map[string]any{"type": "string", "enum": []string{"fetching", "verified", "configured", "loader_confirmed", "degraded_cache", "blocked", "update_pending"}}, "confidence": map[string]any{"type": "string", "enum": []string{"none", "adapter_configured", "loader_confirmed", "client_reported"}}, "pending_seq": text(), "using_cache": map[string]any{"type": "boolean"}, "cache_age_sec": map[string]any{"type": "integer", "minimum": 0, "maximum": 86400}, "reason": text()}, "client_instance", "helper_boot", "cli_FAKE000000", "state", "confidence", "using_cache", "cache_age_sec"), "annotations": map[string]any{"readOnlyHint": false, "destructiveHint": false, "idempotentHint": true, "openWorldHint": false}}
	return append(out, get, report)
}
