package m8

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/zhangzongchu2019/dingwei/internal/extshared"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"strings"
	"time"
)

// A resolution is an identity hint, not permission to deliver. Recoverable
// outbound admission rechecks the pinned ID in the queue transaction.
func (h *Hub) handleTargetResolve(ctx context.Context, c *sessionClient, env model.Envelope) bool {
	typ := metaString(env.Meta, "type")
	if !strings.HasPrefix(typ, "target_resolve_") {
		return false
	}
	if typ != "target_resolve_request_v1" || c == nil {
		return true
	}
	nonce := metaString(env.Meta, "nonce")
	if _, e := hex.DecodeString(nonce); e != nil || len(nonce) != 32 {
		return true
	}
	c.stateMu.Lock()
	ready := c.targetResolveNonce != "" && c.targetResolveNonce == metaString(env.Meta, "cap_nonce")
	if time.Since(c.targetResolveWindow) >= time.Second {
		c.targetResolveWindow = time.Now()
		c.targetResolveCount = 0
	}
	c.targetResolveCount++
	limited := c.targetResolveCount > 16
	c.stateMu.Unlock()
	if !ready {
		return true
	}
	result := identity.SendTargetResult{Status: "invalid_target"}
	if limited {
		result.Status = "target_rate_limited"
	} else if env.Body == "" && h.Identity != nil && c.metricsAgentID != "" && env.To == sessionAddress(systemAddressName, c.keyID) && metaString(env.Meta, "sender_agent_id") == c.metricsAgentID {
		queryCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		source, e := h.Identity.Store.GetAgent(queryCtx, c.metricsAgentID)
		if e == nil && source.State == identity.AgentActive && source.Origin != identity.OriginExternal {
			choice := extshared.Routing{Mode: "direct"}
			// Explicit group selection is never inferred from an alias.
			if raw, exists := env.Meta["routing"]; exists {
				data, err := json.Marshal(raw)
				if err != nil {
					return true
				}
				d := json.NewDecoder(bytes.NewReader(data))
				d.DisallowUnknownFields()
				if d.Decode(&choice) != nil {
					choice.Mode = "invalid"
				}
			}
			if choice.Valid() {
				var err error
				result, err = h.resolveSendTarget(queryCtx, c.metricsAgentID, metaString(env.Meta, "input"), choice)
				if err != nil {
					result = identity.SendTargetResult{Status: err.Error()}
				}
			}
		} else {
			result.Status = "target_directory_unavailable"
		}
	}
	metadata := map[string]any{"type": "target_resolve_result_v1", "version": 1, "nonce": nonce, "cap_nonce": metaString(env.Meta, "cap_nonce"), "sender_agent_id": c.metricsAgentID, "result": result, "system": true, "no_mirror": true}
	_ = c.write(ctx, model.Envelope{ID: randomHex(16), From: sessionAddress(systemAddressName, c.keyID), To: sessionAddress(c.sessionName, c.keyID), TS: time.Now().Unix(), Meta: metadata})
	return true
}

// Shared by selectors and ordinary Agent routing. Legacy internal prefixes are
// attempted by the caller only after the scoped exact set has no match.
func (h *Hub) resolveAgentAlias(ctx context.Context, from address, env model.Envelope, input string) (string, error) {
	// A lookup capability belongs to this authenticated connection, never to
	// the address text or a different live connection with the same name.
	client, _ := ctx.Value(subAgentClientKey{}).(*sessionClient)
	if client == nil || from.Kind != addressSession || client.keyID != from.KeyID || client.sessionName != from.SessionName {
		return "", nil
	}
	h.mu.Lock()
	current := h.sessionClients[client.keyID][client.sessionName] == client
	h.mu.Unlock()
	if !current {
		return "", nil
	}
	client.stateMu.Lock()
	negotiated := client.targetResolveNonce != ""
	client.stateMu.Unlock()
	if !negotiated {
		return "", nil
	}
	if h.Identity == nil || recoveryIntent(ctx) != nil || strings.ContainsAny(input, ".#@") {
		return "", nil
	}
	endpoint, ok, e := h.sourceAgentIdentity(ctx, from, env)
	if e != nil {
		return "", e
	}
	if !ok {
		return "", nil
	}
	source, ok := h.newPlatformAgentAt(ctx, endpoint.KeyID, endpoint.SessionName)
	if !ok {
		return "", nil
	}
	choice := extshared.Routing{Mode: "direct"}
	if raw, ok := env.Meta["routing"]; ok {
		b, e := json.Marshal(raw)
		if e != nil {
			return "", errors.New("invalid_routing")
		}
		d := json.NewDecoder(bytes.NewReader(b))
		d.DisallowUnknownFields()
		if d.Decode(&choice) != nil || !choice.Valid() {
			return "", errors.New("invalid_routing")
		}
	}
	result, e := h.resolveSendTarget(ctx, source.ID, input, choice)
	if e != nil {
		return "", e
	}
	if result.Status == "unique" {
		return result.Target.FullName, nil
	}
	if result.Status == "target_not_found" {
		return "", nil
	}
	if result.Status == "target_ambiguous" {
		names := []string{}
		for _, c := range result.Candidates {
			names = append(names, c.FullName)
		}
		return "", errors.New("target_ambiguous: " + strings.Join(names, ", "))
	}
	return "", errors.New(result.Status)
}

// Prefix compatibility is limited to currently authorized, same-owner online
// INTERNAL identities. External names remain exact-only in every entrypoint.
func (h *Hub) resolveSendTarget(ctx context.Context, sourceID, input string, choice extshared.Routing) (identity.SendTargetResult, error) {
	result, e := h.Identity.ResolveSendTarget(ctx, sourceID, input, choice)
	if e != nil || result.Status != "target_not_found" || len(input) < 3 || !identity.ValidAgentName(input) {
		return result, e
	}
	source, e := h.Identity.Store.GetAgent(ctx, sourceID)
	if e != nil {
		return result, identity.ErrSendTargetUnavailable
	}
	user, e := h.Identity.Store.GetUser(ctx, source.OwnerLC)
	if e != nil {
		return result, identity.ErrSendTargetUnavailable
	}
	candidates, e := h.Identity.SendTargets(ctx, sourceID, choice)
	if e != nil {
		return result, e
	}
	matches := []identity.SendTarget{}
	for _, target := range candidates {
		if target.Origin != identity.OriginExternal && strings.HasSuffix(strings.ToLower(target.FullName), "."+strings.ToLower(user.ShortName)) && strings.HasPrefix(strings.ToLower(target.Name), strings.ToLower(input)) && h.AgentOnline(target.AgentID) {
			matches = append(matches, target)
		}
	}
	if len(matches) == 1 {
		return identity.SendTargetResult{Status: "unique", Target: &matches[0]}, nil
	}
	if len(matches) > 1 {
		n := len(matches)
		if n > identity.SendTargetCandidateLimit {
			matches = matches[:identity.SendTargetCandidateLimit]
		}
		return identity.SendTargetResult{Status: "target_ambiguous", Candidates: matches, Total: n}, nil
	}
	return result, nil
}
