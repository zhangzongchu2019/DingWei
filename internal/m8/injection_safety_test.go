package m8

import (
	"bytes"
	"encoding/json"
	"github.com/coder/websocket"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestInjectionSafetyViewBarrierAndConnectionScope(t *testing.T) {
	e := newAgentEnv(t)
	conn, _, _ := e.dial(e.cred, "version=0.2.3.50")
	if conn == nil {
		t.Fatal("peer missing")
	}
	defer conn.Close(websocket.StatusNormalClosure, "done")
	discardInitialAgentNetworkSkill(t, e.ctx, conn)
	waitSessionOnline(t, e.hub, "u_zzc", "agentalpha167")
	e.hub.mu.Lock()
	c := e.hub.sessionClients["u_zzc"]["agentalpha167"]
	st := e.hub.terminalForSession("u_zzc", "agentalpha167")
	st.writerPage = "page-one"
	st.writerToken = "synthetic-writer"
	st.writerUntil = time.Now().Add(time.Minute)
	e.hub.mu.Unlock()
	c.stateMu.Lock()
	c.inputSafetyV1 = true
	c.stateMu.Unlock()
	// Bootstrap is derived from the authenticated helper, not caller headers.
	var seen string
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.Header.Get("X-DW-Inject-Safety-Verified")
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()
	for _, enabled := range []bool{false, true} {
		c.stateMu.Lock()
		c.inputSafetyV1 = enabled
		c.stateMu.Unlock()
		request := httptest.NewRequest(http.MethodGet, "/view/agentalpha167.zzc/", nil)
		request.Header.Set("X-DW-Inject-Safety-Verified", "1")
		response := httptest.NewRecorder()
		if !e.hub.proxyToViewService(response, request, "agentalpha167.zzc", backend.URL) {
			t.Fatal("IS_BOOTSTRAP_PROXY")
		}
		if (seen == "1") != enabled {
			t.Fatalf("IS_BOOTSTRAP_AUTHENTICATED: enabled=%v header=%q", enabled, seen)
		}
	}
	route := func(page string, req viewInjectionSafetyRequest) (map[string]any, error) {
		return e.hub.routeInjectionSafetyControl(e.ctx, "agentalpha167.zzc", page, &req)
	}
	if _, err := route("page-one", viewInjectionSafetyRequest{Action: "register"}); err != nil {
		t.Fatal(err)
	}
	if _, err := route("page-two", viewInjectionSafetyRequest{Action: "register"}); err != nil {
		t.Fatal(err)
	}
	tx, epoch := strings.Repeat("a", 32), strings.Repeat("b", 32)
	event := func(stage string) {
		raw, _ := json.Marshal(map[string]any{"kind": "injection_safety", "data": map[string]string{"stage": stage, "transaction": tx, "epoch": epoch, "source": "other.zzc"}})
		if !e.hub.handleInjectionSafetyEvent(e.ctx, c, string(raw)) {
			t.Fatal("control not handled")
		}
	}
	event("prepare")
	if _, err := route("page-one", viewInjectionSafetyRequest{Action: "prepared", Transaction: tx, Epoch: epoch}); err != nil {
		t.Fatal(err)
	}
	c.stateMu.Lock()
	granted := c.inputSafety.active.granted
	c.stateMu.Unlock()
	if granted {
		t.Fatal("IS_ALL_WRITERS_BARRIER: first writer released second")
	}
	if _, err := route("page-two", viewInjectionSafetyRequest{Action: "prepared", Transaction: tx, Epoch: strings.Repeat("c", 32)}); err == nil {
		t.Fatal("IS_EPOCH_BINDING")
	}
	if r, err := route("page-new", viewInjectionSafetyRequest{Action: "register"}); err != nil || r["state"] != "busy" {
		t.Fatal("IS_NEW_WRITER_IN_FLIGHT", r, err)
	}
	if _, err := route("page-two", viewInjectionSafetyRequest{Action: "prepared", Transaction: tx, Epoch: epoch}); err != nil {
		t.Fatal(err)
	}
	grant := readEnvelopeOfType(t, e.ctx, conn, "injection_safety_control")
	if grant.Meta["stage"] != "grant" || grant.Meta["transaction"] != tx {
		t.Fatal("IS_GRANT_EXACT_TRANSACTION", grant.Meta)
	}
	event("commit")
	if _, err := route("page-one", viewInjectionSafetyRequest{Action: "prepared", Transaction: tx, Epoch: epoch}); err == nil {
		t.Fatal("IS_COMPLETED_CANNOT_REPLAY")
	}
	// Existing writer authorization must precede the new control path.
	body, _ := json.Marshal(viewInputRequest{ViewerID: "page-one", Token: "wrong-token", InputSafety: &viewInjectionSafetyRequest{Action: "register"}})
	req := httptest.NewRequest(http.MethodPost, "/internal/view/agentalpha167.zzc/input", bytes.NewReader(body))
	req.SetPathValue("session", "agentalpha167.zzc")
	rr := httptest.NewRecorder()
	e.hub.HandleInternalViewInput(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatal("IS_READONLY_CONTROL_DENIED", rr.Code)
	}
}

func TestInjectionSafetyBackgroundActivityHints(t *testing.T) {
	e := newAgentEnv(t)
	conn, _, _ := e.dial(e.cred, "version=0.2.3.50")
	defer conn.Close(websocket.StatusNormalClosure, "done")
	discardInitialAgentNetworkSkill(t, e.ctx, conn)
	waitSessionOnline(t, e.hub, "u_zzc", "agentalpha167")
	e.hub.mu.Lock()
	c := e.hub.sessionClients["u_zzc"]["agentalpha167"]
	e.hub.mu.Unlock()
	c.stateMu.Lock()
	c.inputSafetyV1 = true
	c.stateMu.Unlock()
	epoch := strings.Repeat("d", 32)
	raw, _ := json.Marshal(map[string]any{"kind": "injection_safety", "data": map[string]string{"stage": "available", "epoch": epoch}})
	e.hub.handleInjectionSafetyEvent(e.ctx, c, string(raw))
	var version float64
	check := func(want bool) {
		t.Helper()
		v := readEnvelopeOfType(t, e.ctx, conn, "injection_safety_control")
		if v.Meta["stage"] != "view_state" || v.Meta["epoch"] != epoch || v.Meta["active"] != want {
			t.Fatalf("IS_ACTIVITY_HINT: %+v want=%v", v.Meta, want)
		}
		n, ok := v.Meta["version"].(float64)
		if !ok || n <= version {
			t.Fatal("IS_ACTIVITY_MONOTONIC", v.Meta)
		}
		version = n
	}
	route := func(page string, active bool) {
		t.Helper()
		if _, err := e.hub.routeInjectionSafetyControl(e.ctx, "agentalpha167.zzc", page, &viewInjectionSafetyRequest{Action: "register", Active: &active}); err != nil {
			t.Fatal(err)
		}
	}
	check(false) // no View
	route("empty", false)
	check(false)
	route("draft", true)
	check(true)
	route("empty", false)
	check(true) // neighbor empty never hides another draft
	if _, err := e.hub.routeInjectionSafetyControl(e.ctx, "agentalpha167.zzc", "draft", &viewInjectionSafetyRequest{Action: "release"}); err != nil {
		t.Fatal(err)
	}
	check(false)
	route("legacy", true)
	check(true)
	c.stateMu.Lock()
	c.inputSafety.writers["legacy"] = time.Now().Add(-time.Second)
	c.stateMu.Unlock()
	hraw, _ := json.Marshal(map[string]any{"kind": "injection_safety", "data": map[string]string{"stage": "available", "epoch": epoch}})
	e.hub.handleInjectionSafetyEvent(e.ctx, c, string(hraw))
	check(false)
	route("fresh", false)
	check(false)
	c.stateMu.Lock()
	_, orphan := c.inputSafety.activity["legacy"]
	c.stateMu.Unlock()
	if orphan {
		t.Fatal("IS_EXPIRED_ACTIVITY_RECLAIMED")
	}

}
