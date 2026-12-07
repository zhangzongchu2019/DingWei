package m8

import (
	"context"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/defaultrules"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

const rulesCapabilityHeader = "X-DW-Default-Rules"
const rulesCapability = "default-rules/v1"

var rulesNonceRE = regexp.MustCompile(`^[0-9a-f]{32}$`)

func (h *Hub) rulesAccess(ctx context.Context, c *sessionClient) (repo.AccessCtx, bool) {
	if h.DefaultRules == nil || h.DefaultRules.Resolver == nil || c == nil || !c.defaultRulesV1 {
		return repo.AccessCtx{}, false
	}
	if _, ok := h.metricsBinding(ctx, c); !ok {
		return repo.AccessCtx{}, false
	}
	h.mu.Lock()
	current := h.sessionClients[c.keyID][c.sessionName] == c
	h.mu.Unlock()
	if !current {
		return repo.AccessCtx{}, false
	}
	a, e := repo.NewAccessCtx(h.DefaultRules.Resolver.Tenant, c.metricsAgentID)
	return a, e == nil
}

// Reserved messages are always consumed, including malformed/unsupported ones.
// They never enter history, AMR, native CLI input, delivery or business ACK code.
func (h *Hub) handleDefaultRules(ctx context.Context, c *sessionClient, env model.Envelope, raw []byte) bool {
	kind := metaString(env.Meta, "type")
	if !strings.HasPrefix(kind, "rules_") {
		return false
	}
	if kind != "rules_get_v1" && kind != "rules_report_v1" {
		return true
	}
	if h.DefaultRules == nil || c == nil || !c.defaultRulesV1 {
		return true
	}
	nonce := metaString(env.Meta, "nonce")
	if !rulesNonceRE.MatchString(nonce) {
		return true
	}
	now := h.now()
	h.mu.Lock()
	if h.sessionClients[c.keyID][c.sessionName] != c || (!c.lastRulesAttempt.IsZero() && now.Sub(c.lastRulesAttempt) < time.Second) {
		h.mu.Unlock()
		return true
	}
	c.lastRulesAttempt = now
	h.mu.Unlock()
	code := "integrity_failed"
	var result any
	var parsed model.Envelope
	if len(env.Body) <= defaultrules.ReportMax && defaultrules.Decode(raw, &parsed, defaultrules.ReportMax+4096) == nil {
		if access, ok := h.rulesAccess(ctx, c); ok {
			bounded, cancel := context.WithTimeout(ctx, 3*time.Second)
			defer cancel()
			var e error
			if kind == "rules_get_v1" {
				var q defaultrules.Selection
				if defaultrules.Decode([]byte(env.Body), &q, defaultrules.ReportMax) == nil {
					result, e = h.DefaultRules.Get(bounded, access, q)
				} else {
					e = defaultrules.ErrIntegrity
				}
			} else {
				result, e = h.DefaultRules.Accept(bounded, access, c.metricsGeneration, "helper", []byte(env.Body))
			}
			if e == nil {
				code = ""
			} else {
				code = defaultrules.FixedCode(e)
			}
		} else {
			code = "auth_failed"
		}
	}
	h.mu.Lock()
	current := h.sessionClients[c.keyID][c.sessionName] == c
	h.mu.Unlock()
	if !current {
		return true
	}
	replyType := "rules_get_result_v1"
	if kind == "rules_report_v1" {
		replyType = "rules_report_result_v1"
	}
	meta := map[string]any{"type": replyType, "nonce": nonce, "no_mirror": true, "system": true, "ok": code == ""}
	if code != "" {
		meta["code"] = code
	} else {
		meta["result"] = result
	}
	bounded, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	_ = c.write(bounded, model.Envelope{ID: randomHex(16), From: sessionAddress(systemAddressName, c.keyID), To: sessionAddress(c.sessionName, c.keyID), TS: now.Unix(), Meta: meta})
	return true
}

func (h *Hub) configureDefaultRulesHandshake(w http.ResponseWriter, r *http.Request, a sessionAdmission) bool {
	enabled := h.DefaultRules != nil && a.credentialIdentity && a.metricsAgentID != "" && len(r.Header.Values(rulesCapabilityHeader)) == 1 && r.Header.Get(rulesCapabilityHeader) == rulesCapability
	if enabled {
		w.Header().Set(rulesCapabilityHeader, rulesCapability)
		w.Header().Set("X-DW-Default-Rules-Source", sessionAddress(systemAddressName, a.keyID))
	}
	return enabled
}

func (h *Hub) defaultRulesForClient(ctx context.Context, c *sessionClient) any {
	a, ok := h.rulesAccess(ctx, c)
	if !ok {
		return map[string]any{"status": "unknown"}
	}
	available, e := h.DefaultRules.Get(ctx, a, defaultrules.Selection{})
	out := map[string]any{"source": "helper_self_report", "observations": h.DefaultRules.Snapshot(ctx, a, c.metricsGeneration)}
	if e == nil {
		out["available"] = map[string]any{"version": available.Manifest.Version, "manifest_hash": available.Manifest.SHA256, "activation_seq": available.ActivationSeq}
	} else {
		out["available_status"] = defaultrules.FixedCode(e)
	}
	return out
}
