package mcpgw

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/defaultrules"
	"github.com/zhangzongchu2019/dingwei/internal/extseat"
	"github.com/zhangzongchu2019/dingwei/internal/extshared"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

type rulesSeatFake struct{ *seatsFake }

func (s rulesSeatFake) Authenticate(ctx context.Context, token string) (extseat.Seat, error) {
	a, e := s.seatsFake.Authenticate(ctx, token)
	if e != nil {
		return a, e
	}
	a.AgentID = "authoritative-agent"
	a.Principal.TenantKey = "FEISHU_ID_FAKE_TEST_5cb52b0a6d"
	a.Generation = 2
	a.AuthGeneration = 3
	return a, nil
}

type ruleProviderFake struct {
	getCalls, reportCalls int
	selected              defaultrules.Selection
	access                repo.AccessCtx
	err                   error
	offer                 defaultrules.Offer
	source, binding       string
}

func (f *ruleProviderFake) Get(_ context.Context, a repo.AccessCtx, q defaultrules.Selection) (defaultrules.Offer, error) {
	f.getCalls++
	f.access = a
	f.selected = q
	return f.offer, f.err
}
func (f *ruleProviderFake) Accept(_ context.Context, a repo.AccessCtx, binding, source string, raw []byte) (defaultrules.Observation, error) {
	f.reportCalls++
	f.access = a
	f.source = source
	f.binding = binding
	var r defaultrules.Report
	if defaultrules.Decode(raw, &r, defaultrules.ReportMax) != nil {
		return defaultrules.Observation{}, defaultrules.ErrIntegrity
	}
	r.Confidence = "client_reported"
	return defaultrules.Observation{Report: r}, f.err
}
func TestRulesBothCodecsKeepAuthPinMetadataAndBusinessBoundaries(t *testing.T) {
	g, seats, mux := fixture(t)
	f := &ruleProviderFake{offer: defaultrules.Offer{Manifest: defaultrules.Manifest{Version: "fixture-A", SHA256: strings.Repeat("a", 64)}, ActivationSeq: "9007199254740993", Files: map[string][]byte{"TEAM_COLLABORATION.md": []byte("合成启动摘要 A")}}}
	g.cfg.Rules = f
	g.cfg.Seats = rulesSeatFake{seats}
	for _, r := range []*http.Request{requestCompat("initialize", ""), rpcRequestFor("server/discover", "", "")} {
		w := serve(mux, r)
		if w.Code != 200 || !strings.Contains(w.Body.String(), "合成启动摘要 A") || !strings.Contains(w.Body.String(), "9007199254740993") {
			t.Fatal("DRD_MCP_INTRO", w.Code, w.Body)
		}
	}
	for _, r := range []*http.Request{requestCompat("tools/list", ""), rpcRequestFor("tools/list", "", "")} {
		w := serve(mux, r)
		if w.Code != 200 || !strings.Contains(w.Body.String(), "get_default_rules") || !strings.Contains(w.Body.String(), "report_rules_loaded") {
			t.Fatal("DRD_MCP_TOOLS", w.Code, w.Body)
		}
		var env map[string]any
		json.Unmarshal(w.Body.Bytes(), &env)
		result := env["result"].(map[string]any)
		if r.Header.Get("MCP-Protocol-Version") == CompatProtocolVersion {
			if _, ok := result["ttlMs"]; ok {
				t.Fatal("legacy acquired cache metadata")
			}
		} else if result["cacheScope"] != "private" || result["ttlMs"].(float64) <= 0 {
			t.Fatal("private codec lost positive scoped cache")
		}
	}
	args := `{"version":"fixture-A","manifest_hash":"` + strings.Repeat("a", 64) + `"}`
	for _, r := range []*http.Request{requestCompat("tools/call", `{"name":"get_default_rules","arguments":`+args+`}`), rpcRequestFor("tools/call", "get_default_rules", args)} {
		w := serve(mux, r)
		if w.Code != 200 || f.selected.Version != "fixture-A" || f.access.Principal() != "authoritative-agent" || f.access.Org() != "authoritative-tenant" {
			t.Fatal("DRD_MCP_EXACT_AUTH", w.Code, w.Body)
		}
	}
	for _, args := range []string{`{"version":"fixture-A","version":"evil"}`, `{"From":"other-seat"}`, `{"Version":"fixture-A"}`} {
		w := serve(mux, rpcRequestFor("tools/call", "get_default_rules", args))
		if w.Code != 400 {
			t.Fatal("DRD_MCP_STRICT_ARGUMENTS", w.Code, w.Body)
		}
	}
	prior := f.getCalls
	seats.authErr = extshared.ErrTokenRevoked
	for _, r := range []*http.Request{requestCompat("initialize", ""), rpcRequestFor("tools/call", "get_default_rules", `{}`)} {
		if w := serve(mux, r); w.Code != 401 {
			t.Fatal("DRD_MCP_REAUTH", w.Code)
		}
	}
	if prior != f.getCalls {
		t.Fatal("revoked request reached rules")
	}
	seats.authErr = nil
	f.err = defaultrules.ErrUnavailable
	if w := serve(mux, requestCompat("initialize", "")); w.Code != 200 || !strings.Contains(w.Body.String(), "unavailable") {
		t.Fatal("unavailable rules silently replaced")
	}
	if w := serve(mux, rpcRequestFor("tools/call", "list_online", `{}`)); w.Code != 200 {
		t.Fatal("D4 introduced a business rules-receipt gate", w.Code, w.Body)
	}
	if w := serve(mux, rpcRequestFor("tools/call", "get_default_rules", `{}`)); w.Code != 503 {
		t.Fatal("missing snapshot did not fail explicitly", w.Code)
	}
	if !errors.Is(f.err, defaultrules.ErrUnavailable) {
		t.Fatal("fixture error changed")
	}
}
