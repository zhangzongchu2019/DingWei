package m8

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/zhangzongchu2019/dingwei/internal/defaultrules"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
	"github.com/zhangzongchu2019/dingwei/internal/store/pgtest"
)

func rulesHubEnv(t *testing.T) (*agentEnv, *defaultrules.Store, repo.AccessCtx, *atomic.Int64) {
	t.Helper()
	e := newAgentEnv(t)
	ctx := e.ctx
	dsn := pgtest.DSN(t)
	admin, err := repo.OpenPG(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Close() })
	schema := fmt.Sprintf("ruleshub_%d", time.Now().UnixNano())
	if _, err = admin.Exec(ctx, repo.SystemCtx(), `CREATE SCHEMA `+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Exec(context.Background(), repo.SystemCtx(), `DROP SCHEMA `+schema+` CASCADE`) })
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	pool, err := repo.OpenPG(ctx, dsn+sep+"search_path="+schema, repo.MaxOpenConns(8), repo.MaxIdleConns(8))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close() })
	for _, name := range []string{"0100_identity_baseline.sql", "0106_tempgroup.sql", "0120_default_rules_distribution.sql"} {
		raw, err := os.ReadFile("../store/migrate/migrations/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = pool.Exec(ctx, repo.SystemCtx(), string(raw)); err != nil {
			t.Fatal(err)
		}
	}
	a, _ := repo.NewAccessCtx("fixture-tenant", "zzc")
	if _, err = pool.Exec(ctx, a, `INSERT INTO np_user(user_id_lc,user_id,short_name,short_name_lc,type,state,created_at) VALUES('zzc','zzc','zzc','zzc','platform_admin','active',now())`); err != nil {
		t.Fatal(err)
	}
	if _, err = pool.Exec(ctx, a, `INSERT INTO np_agent(id,owner_lc,name,name_lc,origin,state,created_at) VALUES($1,'zzc','Opus50TS','opus50ts','selfhost','active',now())`, e.agID); err != nil {
		t.Fatal(err)
	}
	store := &defaultrules.Store{Pool: pool}
	clock := &atomic.Int64{}
	clock.Store(time.Now().UnixNano())
	e.hub.NowFunc = func() time.Time { return time.Unix(0, clock.Load()) }
	resolver, err := defaultrules.NewResolver(store, "https://fixture.invalid", a.Org(), e.hub.now)
	if err != nil {
		t.Fatal(err)
	}
	e.hub.DefaultRules = defaultrules.NewService(resolver)
	release, err := defaultrules.Build("fixture-rules-A", strings.Repeat("a", 40), map[string][]byte{"TEAM_COLLABORATION.md": []byte("合成启动摘要"), "DINGWEI-COLLABORATION-RULES.md": []byte("合成完整版")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.Publish(ctx, a, "platform", release, 0, "fixture-approved", e.hub.now()); err != nil {
		t.Fatal(err)
	}
	return e, store, a, clock
}
func readRulesReply(t *testing.T, ctx context.Context, conn *websocket.Conn, kind string) model.Envelope {
	t.Helper()
	bounded, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	for {
		_, raw, err := conn.Read(bounded)
		if err != nil {
			t.Fatal(err)
		}
		var env model.Envelope
		if json.Unmarshal(raw, &env) != nil {
			t.Fatal("bad reply")
		}
		if metaString(env.Meta, "type") == kind {
			return env
		}
	}
}
func TestDefaultRulesNegotiatedCredentialControlsAreNotBusiness(t *testing.T) {
	e, store, admin, clock := rulesHubEnv(t)
	headers := http.Header{"Authorization": []string{"Bearer " + e.cred}, rulesCapabilityHeader: []string{rulesCapability}}
	conn, response, err := websocket.Dial(e.ctx, e.wsURL(""), &websocket.DialOptions{HTTPHeader: headers})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	if response.Header.Get(rulesCapabilityHeader) != rulesCapability || response.Header.Get("X-DW-Default-Rules-Source") != "workpulse#u_zzc" {
		t.Fatal("DRD_NEGOTIATION", response.Header)
	}
	send := func(kind, body string) model.Envelope {
		clock.Add(int64(2 * time.Second))
		env := model.Envelope{From: "spoofed#other", Body: body, Meta: map[string]any{"type": kind, "nonce": strings.Repeat("b", 32)}}
		raw, _ := json.Marshal(env)
		if err := conn.Write(e.ctx, websocket.MessageText, raw); err != nil {
			t.Fatal(err)
		}
		reply := strings.Replace(kind, "_v1", "_result_v1", 1)
		return readRulesReply(t, e.ctx, conn, reply)
	}
	got := send("rules_get_v1", `{}`)
	if got.Meta["ok"] != true {
		t.Fatal("DRD_AUTHENTICATED_GET", got.Meta)
	}
	raw, _ := json.Marshal(got.Meta["result"])
	var offer defaultrules.Offer
	if defaultrules.Decode(raw, &offer, defaultrules.ResponseMax) != nil || offer.Manifest.Version != "fixture-rules-A" {
		t.Fatal("DRD_SNAPSHOT_BYTES", string(raw))
	}
	c := waitHeartbeatClient(t, e, "u_zzc")
	access, ok := e.hub.rulesAccess(e.ctx, c)
	if !ok || access.Principal() != e.agID {
		t.Fatal("client From changed authenticated identity")
	}
	report := defaultrules.Report{ClientInstance: strings.Repeat("c", 16), HelperBoot: strings.Repeat("d", 16), CLIGeneration: "1", Version: offer.Manifest.Version, ManifestHash: offer.Manifest.SHA256, ActivationSeq: offer.ActivationSeq, CacheScope: offer.CacheScope, State: "configured", Confidence: "adapter_configured"}
	body, _ := json.Marshal(report)
	got = send("rules_report_v1", string(body))
	if got.Meta["ok"] != true {
		t.Fatal("DRD_REPORT_CONTROL", got.Meta)
	}
	// Unknown/private fields are rejected without closing the socket or routing.
	got = send("rules_get_v1", `{"headers":"not allowed"}`)
	if got.Meta["code"] != "integrity_failed" {
		t.Fatal("DRD_CONTROL_SHAPE", got.Meta)
	}
	if !e.hub.handleDefaultRules(e.ctx, c, model.Envelope{Meta: map[string]any{"type": "rules_unknown"}}, nil) {
		t.Fatal("reserved control reached business")
	}
	if err = store.Revoke(e.ctx, admin, "platform", offer.Manifest.Version, "fixture-revoke", e.hub.now()); err != nil {
		t.Fatal(err)
	}
	got = send("rules_get_v1", `{}`)
	if got.Meta["code"] != "revoked" {
		t.Fatal("DRD_CURRENT_REVOCATION", got.Meta)
	}
	if observations := e.hub.DefaultRules.Visible(e.ctx, access, c.metricsGeneration); len(observations) != 0 {
		t.Fatal("revoked report stayed valid")
	}
}

func TestDefaultRulesHandshakeOffUnknownAndSharedKeyStayReserved(t *testing.T) {
	h, c, _ := diskEnv(t)
	for _, kind := range []string{"rules_get_v1", "rules_report_v1", "rules_unknown"} {
		if !h.handleDefaultRules(context.Background(), c, model.Envelope{Body: "private-control", Meta: map[string]any{"type": kind}}, nil) {
			t.Fatal("DRD_RESERVED_OFF", kind)
		}
	}
	if h.handleDefaultRules(context.Background(), c, model.Envelope{Body: "ordinary", Meta: map[string]any{"type": "session_event"}}, nil) {
		t.Fatal("ordinary event swallowed")
	}
	h.DefaultRules = defaultrules.NewService(nil)
	r := httptest.NewRequest("GET", "http://fixture/ws", nil)
	r.Header.Set(rulesCapabilityHeader, rulesCapability)
	for _, a := range []sessionAdmission{{}, {credentialIdentity: true}, {metricsAgentID: "claimed"}} {
		w := httptest.NewRecorder()
		if h.configureDefaultRulesHandshake(w, r, a) || w.Header().Get(rulesCapabilityHeader) != "" {
			t.Fatal("shared key gained rules capability")
		}
	}
	if identity.AgentActive != "active" {
		t.Fatal("fixture identity contract drift")
	}
}
