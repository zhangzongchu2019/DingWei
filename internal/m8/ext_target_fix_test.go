package m8

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/externalsend"
	"github.com/zhangzongchu2019/dingwei/internal/extseat"
	"github.com/zhangzongchu2019/dingwei/internal/extshared"
	"github.com/zhangzongchu2019/dingwei/internal/feishureply"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
	"github.com/zhangzongchu2019/dingwei/internal/store/pgtest"
	"github.com/zhangzongchu2019/dingwei/internal/tempgroup"
)

func TestExternalTargetOldAndNewHelperPG(t *testing.T) {
	v := newViewEnv(t)
	ctx := v.ctx
	pool := pgtest.Pool(t)
	access, err := repo.NewAccessCtx("external-target-fix", "isolated helper to MCP inbox fixture")
	if err != nil {
		t.Fatal(err)
	}
	extseatDDL, err := os.ReadFile("../store/migrate/migrations/0105_extseat.sql")
	if err != nil {
		t.Fatal(err)
	}
	groupDDL, err := os.ReadFile("../store/migrate/migrations/0106_tempgroup.sql")
	if err != nil {
		t.Fatal(err)
	}
	policyDDL, err := os.ReadFile("../store/migrate/migrations/0110_extseat_expect_reply.sql")
	if err != nil {
		t.Fatal(err)
	}
	copyDDL, err := os.ReadFile("../store/migrate/migrations/0111_extseat_feishu_copy.sql")
	if err != nil {
		t.Fatal(err)
	}
	routeDDL, err := os.ReadFile("../store/migrate/migrations/0113_extseat_groups.sql")
	if err != nil {
		t.Fatal(err)
	}
	copyUpgradeDDL, err := os.ReadFile("../store/migrate/migrations/0114_agent_feishu_summary_copy.sql")
	if err != nil {
		t.Fatal(err)
	}
	ddl := `CREATE TABLE audit_log(id bigserial PRIMARY KEY,actor text,action text,target text,after_json text,ts timestamptz);` + identity.PGSchemaSQL + string(extseatDDL) + string(policyDDL) + string(copyDDL) + string(groupDDL) + string(routeDDL) + string(copyUpgradeDDL)
	if _, err = pool.Exec(ctx, access, ddl); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	target, err := v.svc.Store.GetAgent(ctx, v.agID)
	if err != nil {
		t.Fatal(err)
	}

	if _, err = pool.Exec(ctx, access, `INSERT INTO np_user(user_id_lc,user_id,short_name,short_name_lc,display_name,type,state,created_at) VALUES('zzc','zzc','zzc','zzc','业主显示名','member','active',$1)`, now); err != nil {
		t.Fatal(err)
	}

	if _, err = pool.Exec(ctx, access, `INSERT INTO np_agent(id,owner_lc,name,name_lc,origin,state,credential_hash,created_at) VALUES($1,'zzc',$2,$3,'selfhost','active',$4,$5)`, target.ID, target.Name, strings.ToLower(target.Name), target.CredentialHash, now); err != nil {
		t.Fatal(err)
	}
	pgIdentity := identity.NewService(identity.NewPGStore(pool), func() time.Time { return now }, nil)
	groups := &tempgroup.Service{Pool: pool, Access: access, Now: func() time.Time { return now }}
	pgIdentity.CommunicationTenantKey = "tenant-e2e"
	seats := &extseat.Service{Pool: pool, Access: access, Identity: pgIdentity, Groups: groups, TenantKey: "tenant-e2e", Resource: "https://dw123.ai/mcp", Now: func() time.Time { return now }}
	principal := extshared.Principal{Provider: "feishu", TenantKey: "tenant-e2e", Issuer: "fixture-app", Subject: "mcp-agentassist", DisplayName: "MCP 授权人"}
	targetFullName := v.svc.FullName(ctx, target)
	_, seat, seatGroup, err := seats.IssueToken(ctx, principal, "ou", targetFullName)
	if err != nil {
		t.Fatalf("issue external seat: %v", err)
	}
	v.hub.Identity = pgIdentity
	v.hub.ExternalSeats = seats
	// Advertise the real optional B capability on the very same WS as Agent
	// recovery. No Feishu API is invoked by this target test.
	v.hub.FeishuReplies = &feishureply.Controller{Domains: map[string]feishureply.Domain{"fixture-bot": {AppID: "cli_FAKE_TEST_812adf3da5", Tenant: "FEISHU_ID_FAKE_TEST_d8db6d6c78", Epoch: "epoch1"}}, CheckDomain: func(context.Context, feishureply.Scope) error { return nil }}
	cfgB := externalsend.DefaultConfig()
	cfgB.Enabled = true
	if err = v.hub.ConfigureExternalSend(ctx, cfgB, []byte(strings.Repeat("k", 32))); err != nil {
		t.Fatal(err)
	}

	// Every user/Agent/capability here is synthetic in an isolated PG schema.
	// External owner is independently minted by IssueToken, not source zzc.
	if seat.OwnerLC == target.OwnerLC {
		t.Fatal("EXT_TARGET_CROSS_OWNER fixture must differ")
	}
	t.Logf("synthetic cross-owner source=%s external=%s", target.OwnerLC, seat.OwnerLC)
	var sourceIDs []string
	for _, version := range []string{"0.2.3.41", "0.2.3.47", "current", "resolve-full", "resolve-short", "resolve-ag", "resolve-display"} {
		t.Run(version, func(t *testing.T) {
			home := t.TempDir()
			root, err := filepath.Abs("../../tools/sessionhelper")
			if err != nil {
				t.Fatal(err)
			}
			if strings.HasPrefix(version, "0.2.") {
				root = exportExternalTargetVersionHelper(t, home, version)
			}
			cfg := map[string]string{"url": v.wsURL("tool=codex"), "credential": v.cred, "target": seat.FullName, "home": home, "version": version}
			cfg["canonical"] = seat.FullName
			switch version {
			case "resolve-short":
				cfg["target"] = seat.Name
			case "resolve-ag":
				cfg["target"] = seatGroup
			case "resolve-display":
				cfg["target"] = principal.DisplayName
			}
			raw, _ := json.Marshal(cfg)
			cmd := exec.CommandContext(ctx, "python3", "-c", externalTargetHelperProbe)
			cmd.Stdin = bytes.NewReader(raw)
			cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + home, "TMPDIR=" + home, "TZ=UTC", "LANG=C.UTF-8", "PYTHONPATH=" + root}
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("EXT_TARGET_HELPER_ROUNDTRIP %s %v %s", version, err, output)
			}
			t.Logf("EXT_TARGET_HELPER_ROUNDTRIP %s %s", version, output)
			var result struct {
				SourceID string `json:"source_id"`
			}
			lines := strings.Split(strings.TrimSpace(string(output)), "\n")
			if err = json.Unmarshal([]byte(lines[len(lines)-1]), &result); err != nil || len(result.SourceID) != 32 {
				t.Fatalf("invalid synthetic helper source %v %s", err, output)
			}
			sourceIDs = append(sourceIDs, result.SourceID)
			checked, err := seats.Check(ctx, seat)
			if err != nil || len(checked) != 1 {
				t.Fatalf("EXT_TARGET_CHECK_ONE %s rows=%d err=%v", version, len(checked), err)
			}
			ds, err := seats.Wait(ctx, seat, 0)
			if err != nil || len(ds) != 1 || ds[0].Body != "synthetic external MCP reply" || ds[0].From != targetFullName {
				t.Fatalf("EXT_TARGET_BODY %v %#v", err, ds)
			}
			if err = seats.Ack(ctx, seat, ds[0].ID, int(ds[0].Generation)); err != nil {
				t.Fatal(err)
			}
		})
	}

	w := subWire(t, v.agentEnv)
	for _, id := range sourceIDs {
		env := model.Envelope{ID: id, To: seat.FullName + "#enrolled", Body: "changed body must not replace original", Meta: map[string]any{"type": "agent_route", outboundRecoveryKey: true, outboundReceiptRequestKey: true, outboundReceiptNonceKey: strings.Repeat("c", 32), "outbound_sender_id": target.ID, "outbound_target_id": seat.AgentID}}
		w.send(env)
		receipt := w.typ("outbound_receipt")
		if metaString(receipt.Meta, "state") == "queued" {
			t.Fatal("EXT_TARGET_DIGEST_CONFLICT queued changed body")
		}
		row, e := pool.QueryRow(ctx, access, `SELECT count(*),min(body) FROM np_extseat_inbox WHERE source_agent_id=$1 AND source_message_id=$2`, target.ID, id)
		if e != nil {
			t.Fatal(e)
		}
		var n int
		var body string
		if e = row.Scan(&n, &body); e != nil || n != 1 || body != "synthetic external MCP reply" {
			t.Fatalf("EXT_TARGET_DIGEST_CONFLICT count=%d body=%q err=%v", n, body, e)
		}
	}
	// A pinned ID must not be allowed under a different public full name.
	w.send(model.Envelope{ID: strings.Repeat("d", 32), To: "other.zzc#enrolled", Body: "wrong public name", Meta: map[string]any{"type": "agent_route", outboundRecoveryKey: true, outboundReceiptRequestKey: true, outboundReceiptNonceKey: strings.Repeat("c", 32), "outbound_sender_id": target.ID, "outbound_target_id": seat.AgentID}})
	mismatch := w.typ("outbound_receipt")
	if metaString(mismatch.Meta, "state") != "rejected" || metaString(mismatch.Meta, "reason") != "target_identity_changed" {
		t.Fatalf("EXT_TARGET_STABLE_NAME %#v", mismatch.Meta)
	}
	// A queued request must be checked against current consent again. Dissolving
	// the actual paired AG (not merely its directory mirror) revokes consent.
	if _, err = pool.Exec(ctx, access, `UPDATE np_temp_group SET dissolved_at=$2,dissolve_reason='test revoke' WHERE code=$1`, seatGroup, now); err != nil {
		t.Fatal(err)
	}
	w.send(model.Envelope{ID: "ext-denied-caps", Meta: map[string]any{"type": "session_capabilities", outboundReceiptRequestKey: true, "outbound_receipt_cap_nonce": strings.Repeat("a", 32), externalSendCapability: true, "external_send_cap_nonce": strings.Repeat("f", 32)}})
	cap := w.typ("outbound_capabilities")
	targets, _ := cap.Meta["targets"].([]any)
	for _, row := range targets {
		if m, ok := row.(map[string]any); ok && m["agent_id"] == seat.AgentID {
			t.Fatal("EXT_TARGET_UNAUTHORIZED_DIRECTORY")
		}
	}
	env := model.Envelope{ID: strings.Repeat("e", 32), To: seat.FullName + "#enrolled", Body: "must not enter external inbox", Meta: map[string]any{"type": "agent_route", outboundRecoveryKey: true, ipcBodyAMRMetaKey: true, outboundReceiptRequestKey: true, outboundReceiptNonceKey: strings.Repeat("b", 32), "outbound_sender_id": target.ID, "outbound_target_id": seat.AgentID}}
	w.send(env)
	denied := w.typ("outbound_receipt")
	if metaString(denied.Meta, "state") != "rejected" || metaString(denied.Meta, "reason") != "permission_denied" {
		t.Fatalf("EXT_TARGET_UNAUTHORIZED_SEND %#v", denied.Meta)
	}
	var rows int
	row, err := pool.QueryRow(ctx, access, `SELECT count(*) FROM np_extseat_inbox WHERE source_message_id=$1`, env.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err = row.Scan(&rows); err != nil || rows != 0 {
		t.Fatalf("EXT_TARGET_REVOKED_ZERO_NEW rows=%d err=%v", rows, err)
	}
}

func exportExternalTargetOldHelper(t *testing.T, home string) string {
	return exportExternalTargetVersionHelper(t, home, "0.2.3.41")
}
func exportExternalTargetVersionHelper(t *testing.T, home, version string) string {
	t.Helper()
	// Immutable r61 .41 source from Git, never an installed online helper.
	ref := "4a349ee59a1d8d7b8b9c562c462bded2f8b0f192"
	if version == "0.2.3.47" {
		ref = "48a4affa929038f4b71fc5c1cc36b9227af84340"
	}
	cmd := exec.Command("git", "archive", ref, "tools/sessionhelper/sessionhelper")
	cmd.Dir = "../.."
	data, err := cmd.Output()
	if err != nil {
		root, _ := filepath.Abs("../..")
		probe := exec.Command("git", "-C", root, "cat-file", "-e", ref+"^{commit}")
		if probe.Run() != nil {
			t.Skip("parentless OSS snapshot intentionally omits pinned helper history")
		}
		t.Fatal("pinned helper Git object unavailable despite source history being present")
	}
	tr := tar.NewReader(bytes.NewReader(data))
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		if !strings.HasPrefix(h.Name, "tools/sessionhelper/sessionhelper/") || strings.Contains(h.Name, "..") {
			t.Fatal("unsafe historical archive")
		}
		p := filepath.Join(home, h.Name)
		if err = os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			t.Fatal(err)
		}
		body, e := io.ReadAll(tr)
		if e != nil {
			t.Fatal(e)
		}
		if err = os.WriteFile(p, body, 0600); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(home, "tools/sessionhelper")
}

const externalTargetHelperProbe = `
import asyncio,json,sys,os,sqlite3
import websockets
from sessionhelper.outbound_receipt import OutboundReceiptBroker
from sessionhelper.outbound_recovery import OutboundRecovery
cfg=json.load(sys.stdin)
from sessionhelper import __version__
if cfg['version'].startswith('0.2.'):
 assert __version__==cfg['version'],__version__
class ShortBroker(OutboundReceiptBroker):
 async def send(self,*args,**kwargs):
  kwargs['timeout']=.1 if cfg['version']=='0.2.3.41' else 3
  return await super().send(*args,**kwargs)
async def main():
 async with websockets.connect(cfg['url']+'&version='+__version__,additional_headers={'Authorization':'Bearer '+cfg['credential']}) as ws:
  broker=ShortBroker(['agentalpha167','agentalpha167.zzc'],**({'resolve_targets':True} if cfg['version'].startswith('resolve-') else {}))
  cap=broker.prepare(ws)
  await ws.send(json.dumps({'id':'probe-cap','from':'agentalpha167#enrolled','to':'workpulse#enrolled','body':'','meta':dict(cap,type='session_capabilities',delivery_ack_v1=True)}))
  async def receive():
   async for raw in ws:broker.receive(ws,json.loads(raw))
  reader=asyncio.create_task(receive())
  try:
   for _ in range(200):
    if broker.recovery and (cfg['version']!='current' or broker.external.ready(ws)):break
    await asyncio.sleep(.01)
   assert broker.recovery, 'EXT_TARGET_CAPABILITY'
   if cfg['version'].startswith('resolve-'):assert broker.resolver.negotiated,'SAR_REAL_NEGOTIATION'
   if cfg['version']=='current':assert broker.external.ready(ws),'EXT_TARGET_B_CAPABILITY'
   rows=broker.recovery['targets']
   assert any(r['full_name'].lower()==cfg['canonical'].lower() for r in rows),'EXT_TARGET_DIRECTORY'
   worker=OutboundRecovery(os.path.join(cfg['home'],'outbound.db'),broker,lambda:'agentalpha167#enrolled')
   await worker.step()
   handler=worker.handler()
   result=await handler.submit_request(cfg['target'],'synthetic external MCP reply',{'ipc_body_amr_v1':True},'synthetic-'+cfg['version'])
   assert result['phase']=='local_queued',('EXT_TARGET_LOCAL_ADMISSION',result)
   await worker.step()
   result=worker.queue.status('synthetic-'+cfg['version'],actor_id=broker.recovery['sender_id'])
   if cfg['version']=='current':
    assert result['phase']=='hub_durable_queued',('EXT_TARGET_NEW_CONFIRM',result)
    assert result['delivery_id'].startswith('dw-ext_') and len(result['delivery_id'])==71,result
    await worker.step()
    from sessionhelper.ipc_listener import serve_ipc
    sock=os.path.join(cfg['home'],'ipc.sock')
    bound=asyncio.Event()
    server=asyncio.create_task(serve_ipc(sock,handler,bound=bound,allowed_socket_dir=cfg['home']))
    try:
     await asyncio.wait_for(bound.wait(),2)
     child=await asyncio.create_subprocess_exec(sys.executable,'-m','sessionhelper.send_dingwei','--status','synthetic-current',env=dict(os.environ,SH_MCP_IPC_SOCK=sock),stdout=asyncio.subprocess.PIPE,stderr=asyncio.subprocess.PIPE)
     stdout,stderr=await child.communicate()
     assert child.returncode==0 and not stderr,('EXT_TARGET_CLI_CONFIRM',child.returncode,stdout,stderr)
     assert json.loads(stdout)['phase']=='hub_durable_queued',('EXT_TARGET_CLI_CONFIRM',stdout)
     os.environ['SH_MCP_IPC_SOCK']=sock
     os.environ['DINGWEI_MCP_IPC_SOCK']=sock
     from sessionhelper import mcp_shim
     status=await asyncio.to_thread(mcp_shim._send_status,{'request_id':'synthetic-current'})
     assert status['phase']=='hub_durable_queued',('EXT_TARGET_MCP_CONFIRM',status)
    finally:
     server.cancel()
     try:await server
     except asyncio.CancelledError:pass
   elif cfg['version']=='0.2.3.47' or cfg['version'].startswith('resolve-'):
    assert result['phase']=='hub_durable_queued',('SAR_OLD47_OR_RESOLVED_FULL_COMPAT',result)
   else:
    assert result['phase']=='unknown',('EXT_TARGET_OLD_HONEST_UNKNOWN',result)
    # Force only the existing bounded recovery scheduler's due time. Source ID,
    # body, pinned target and real WS/recovery implementation remain unchanged.
    for _ in range(2):
     with sqlite3.connect(worker.queue.path) as db:db.execute('UPDATE outbound_request SET next_attempt=0')
     await worker.step()
   print(json.dumps({'version':cfg['version'],'phase':result['phase'],'delivery_id':result.get('delivery_id'),'source_id':result.get('source_message_id')}))
  finally:
   reader.cancel()
   try:await reader
   except asyncio.CancelledError:pass
asyncio.run(main())
`

func TestExternalTargetBPrefixScopeProbe(t *testing.T) {
	h, _, ctx := newTestHub(t)
	c := &sessionClient{externalSendRequired: true}
	for _, name := range []string{"ou_AG17.owner", "oc_AG17.owner", "ou_EX1234.owner"} {
		env := model.Envelope{To: name + "#enrolled", Body: "ordinary authenticated Agent recovery", Meta: map[string]any{"type": "agent_route", outboundRecoveryKey: true, ipcBodyAMRMetaKey: true}}
		if h.handleExternalSend(ctx, c, env) {
			t.Fatalf("EXT_TARGET_B_PREFIX_SCOPE Agent recovery hijacked as Feishu: %s", name)
		}
	}
}

func TestExternalTargetRecoveryCannotDowngradeToFeishu(t *testing.T) {
	e, w, db := externalHubFixture(t)
	for n, flag := range []any{true, false, "malformed"} {
		id := strings.Repeat(string(rune('a'+n)), 32)
		env := model.Envelope{ID: id, To: "ou_FAKE4#u_zzc#ExampleBot_FAKE_TEST_ONLY", Body: "must not become legacy Feishu send", Meta: map[string]any{"type": "agent_route", outboundRecoveryKey: flag, outboundReceiptRequestKey: true, outboundReceiptNonceKey: strings.Repeat("b", 32), "outbound_sender_id": e.agID, "outbound_target_id": e.agID, ipcBodyAMRMetaKey: true}}
		w.send(env)
		receipt := w.typ("outbound_receipt")
		if metaString(receipt.Meta, "state") != "rejected" || metaString(receipt.Meta, "reason") != "outbound_recovery_unsupported" {
			t.Fatalf("EXT_TARGET_NO_FAILURE_FALLBACK %#v", receipt.Meta)
		}
		if message, err := db.GetExternalSendPayload(e.ctx, id); err != nil || message != nil {
			t.Fatalf("EXT_TARGET_NO_FAILURE_FALLBACK queued=%t err=%v", message != nil, err)
		}
	}
}
