package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/bus"
	"github.com/zhangzongchu2019/dingwei/internal/externalsend"
	"github.com/zhangzongchu2019/dingwei/internal/feishureply"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/store"
)

// Real MCP process -> production local IPC -> helper writer/broker -> real
// authenticated WS Hub -> production native worker -> independent local HTTP
// API ledger. Drop the first result frame, reauthenticate, then query only.
// The CLI/model and real Feishu are deliberately never started/contacted.
func TestExternalRealMCPHelperHubNativeQueryRoundTrip(t *testing.T) {
	python := os.Getenv("DW_DESKTOP_INTEGRATION_PYTHON")
	if python == "" {
		t.Fatal("DW_DESKTOP_INTEGRATION_PYTHON required for external result roundtrip")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	h := newplatHub(t)
	st := h.Repo.(*store.SQLite)
	ids := identity.NewMemStore()
	if e := ids.CreateUser(ctx, identity.User{UserID: "zzc", ShortName: "zzc", State: identity.UserActive}); e != nil {
		t.Fatal(e)
	}
	svc := identity.NewService(ids, nil, nil)
	h.Identity = svc
	digest, e := identity.PairingDigest("000102030405060708090a0b0c0d0e0f", "123456")
	if e != nil {
		t.Fatal(e)
	}
	app, e := svc.Apply(ctx, identity.ApplyRequest{OwnerUserID: "zzc", PairingSalt: "000102030405060708090a0b0c0d0e0f", PairingDigest: digest, DeviceFingerprint: "synthetic-local-B", ClientVersion: "synthetic", SourceIP: "127.0.0.1"})
	if e != nil {
		t.Fatal(e)
	}
	if _, _, e = svc.Approve(ctx, "zzc", app.ApplicationID, "123456", "fixture", ""); e != nil {
		t.Fatal(e)
	}
	credential, e := svc.Poll(ctx, app.ApplicationID, app.PollToken)
	if e != nil || credential.Credential == "" {
		t.Fatal(e)
	}
	if e = ids.CreateRegistrationCode(ctx, "zzc", "synthetic-registration", time.Now().Add(time.Hour)); e != nil {
		t.Fatal(e)
	}
	if _, e = ids.RedeemRegistrationCode(ctx, "synthetic-registration", identity.Identity{Provider: "feishu", Issuer: "devplatform", Subject: "ou_FAKE00005"}, time.Now()); e != nil {
		t.Fatal(e)
	}
	h.RegisterBot("devplatform", "ExampleBot_FAKE_TEST_ONLY")
	queue := bus.NewDBQueue(st, model.DirectionOut)
	h.Outbound = queue
	h.FeishuReplies = &feishureply.Controller{Latch: st, Key: []byte(strings.Repeat("k", 32)), Domains: map[string]feishureply.Domain{"devplatform": {AppID: "cli_FAKE_TEST_5733768853", Tenant: "FEISHU_ID_FAKE_TEST_84d4f69941", Epoch: "synthetic-epoch"}}, CheckDomain: func(context.Context, feishureply.Scope) error { return nil }}
	cfg := externalsend.DefaultConfig()
	cfg.Enabled = true
	if e = h.ConfigureExternalSend(ctx, cfg, []byte(strings.Repeat("b", 32))); e != nil {
		t.Fatal(e)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ws/agent", h.HandleAgentWS)
	server := httptest.NewServer(mux)
	defer server.Close()
	defer func() {
		stop, c := context.WithTimeout(context.Background(), 2*time.Second)
		defer c()
		if err := h.CloseContext(stop); err != nil {
			t.Error(err)
		}
	}()
	ledger := &externalHTTPLedger{Accepted: map[string]int{}}
	api := httptest.NewServer(ledger)
	defer api.Close()
	gateway := &externalHTTPWindowGateway{URL: api.URL, Client: api.Client(), Returned: map[string]time.Time{}}
	workerCtx, stopWorker := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		runOutboundLoopGuarded(workerCtx, slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)), queue, gateway, 2*time.Millisecond, nil, h.FeishuReplies, h.ExternalSends)
	}()
	defer func() { stopWorker(); <-done }()
	scratch := t.TempDir()
	script := filepath.Join(scratch, "roundtrip.py")
	if e = os.WriteFile(script, []byte(externalMCPPython), 0600); e != nil {
		t.Fatal(e)
	}
	root, e := filepath.Abs("../..")
	if e != nil {
		t.Fatal(e)
	}
	b, _ := json.Marshal(map[string]string{"url": "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/agent?tool=codex&version=synthetic", "credential": credential.Credential})
	command := exec.CommandContext(ctx, python, "-B", script)
	command.Dir = root
	command.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + scratch, "TMPDIR=/tmp", "TZ=UTC", "LANG=C.UTF-8", "PYTHONPATH=" + filepath.Join(root, "tools/sessionhelper")}
	command.Stdin = bytes.NewReader(b)
	output, e := command.CombinedOutput()
	if e != nil {
		t.Fatalf("local external result roundtrip: %v\n%s", e, output)
	}
	if !bytes.Contains(output, []byte("EXTERNAL_REAL_ROUNDTRIP_PASS")) {
		t.Fatalf("roundtrip did not reach final assertions: %s", output)
	}
	ledger.mu.Lock()
	accepted := 0
	for _, n := range ledger.Accepted {
		accepted += n
	}
	ledger.mu.Unlock()
	if accepted != 1 {
		t.Fatalf("helper reconnect/query replayed API: accepted=%d", accepted)
	}
	t.Logf("%s independent local API acceptances=%d; no real Feishu", output, accepted)
}

const externalMCPPython = `import asyncio,json,os,subprocess,sys,tempfile
from pathlib import Path
import websockets
from sessionhelper.config import Config
from sessionhelper.app import SessionHelper
from sessionhelper.outbound_recovery import OutboundRecovery

async def main():
 config=json.load(sys.stdin)
 assert config['url'].startswith('ws://127.0.0.1:'),'LOCAL_FIXTURE_ONLY'
 with tempfile.TemporaryDirectory(prefix='b-rt-',dir='/tmp') as scratch:
  root=Path(scratch);home=root/'home';home.mkdir(mode=0o700);state=root/'state';state.mkdir(mode=0o700)
  os.environ['HOME']=str(home)
  cfg=Config('fixture','enrolled','SYNTHETIC',mode='driver',cli_FFE=str(root),state_dir=str(state),codex_home=str(home/'.codex'),inbox_db=str(state/'inbox.sqlite'),mcp_ipc_sock=str(root/'mcp.sock'))
  helper=SessionHelper(cfg);broker=helper.outbound_receipts
  writer=OutboundRecovery(str(state/'outbox.sqlite'),broker,lambda:'fixture#enrolled',lambda:{},require_writer=True)
  writer_task=asyncio.create_task(writer.run())
  while writer._writer_fd is None:await asyncio.sleep(.001)
  ipc=asyncio.create_task(helper._ipc_server(None,writer.handler()))
  await asyncio.wait_for(helper.ipc_bound.wait(),3)
  async def mcp(name,args):
   env=dict(os.environ);env['DINGWEI_MCP_IPC_SOCK']=cfg.mcp_ipc_sock
   requests=[{'jsonrpc':'2.0','id':1,'method':'initialize','params':{}},{'jsonrpc':'2.0','id':2,'method':'tools/call','params':{'name':name,'arguments':args}}]
   p=await asyncio.to_thread(subprocess.run,[sys.executable,'-B','-m','sessionhelper','--mcp'],input=''.join(json.dumps(r)+'\n' for r in requests),env=env,cwd=root,text=True,capture_output=True,timeout=10)
   assert p.returncode==0 and not p.stderr,'MCP_PROCESS_FAILED'
   replies={r['id']:r for r in map(json.loads,p.stdout.splitlines()) if 'id' in r}
   result=replies[2]['result'];return result,json.loads(result['content'][0]['text'])
  writes=[];dropped=[]
  class CountWS:
   def __init__(self,ws):self.ws=ws
   async def send(self,raw):writes.append(json.loads(raw));await self.ws.send(raw)
  async def connect(drop):
   ws=await websockets.connect(config['url'],additional_headers={'Authorization':'Bearer '+config['credential']})
   wrapped=CountWS(ws);caps=broker.prepare(wrapped)
   async def read():
    async for raw in ws:
     frame=json.loads(raw);meta=frame.get('meta') or {}
     if drop and meta.get('type')=='external_send_receipt_v1' and meta.get('state')=='external_sent':dropped.append(True);continue
     broker.receive(wrapped,frame)
   reader=asyncio.create_task(read())
   await wrapped.send(json.dumps({'meta':{'type':'session_capabilities',**caps}}))
   assert await broker.external.wait_capability(wrapped),'B_CAP_NOT_NEGOTIATED'
   return ws,wrapped,reader
  ws=wrapped=reader=None
  try:
   ws,wrapped,reader=await connect(True)
   args={'to':'ou_FAKE00005#u_zzc#ExampleBot_FAKE_TEST_ONLY','body':'local synthetic API body','request_id':'external-real-roundtrip'}
   first,result=await mcp('send_message',args)
   assert first.get('isError') and result['phase']=='unknown' and dropped,('LOST_RECEIPT_FALSE_CONFIRMATION',result,{'dropped':len(dropped),'business':len([e for e in writes if e.get('body')])})
   source=result['source_message_id']
   broker.abort(wrapped);await ws.close();await reader
   ws,wrapped,reader=await connect(False)
   second,result=await mcp('dw_send_status',{'request_id':args['request_id']})
   assert not second.get('isError') and result['phase']=='external_sent' and result['confirmation']=='api_accepted','REAUTH_QUERY_LOST_API_FACT'
   assert result['source_message_id']==source and result['external_message_id'].startswith('om_'),'CORRELATION_ID_DRIFT'
   from sessionhelper import send_dingwei
   cli_FFY=dict(os.environ);cli_FFY['SH_MCP_IPC_SOCK']=cfg.mcp_ipc_sock
   async def cli(arguments):
    return await asyncio.to_thread(subprocess.run,[sys.executable,'-B',send_dingwei.__file__,*arguments],env=cli_FFY,cwd=root,text=True,capture_output=True,timeout=10)
   confirmed=await cli(['--status',args['request_id']])
   assert confirmed.returncode==0 and not confirmed.stderr and json.loads(confirmed.stdout)['phase']=='external_sent','CLI_STATUS_TRUE_API_RC0_LOST'
   missing=await cli(['--status','missing-external-request'])
   assert missing.returncode==2 and json.loads(missing.stdout)['phase']=='unknown','CLI_UNKNOWN_RC2_LOST'
   conflict=await cli([args['to'],'--request-id',args['request_id'],'changed synthetic body'])
   assert conflict.returncode==1 and json.loads(conflict.stdout)['reason']=='idempotency_conflict','CLI_REJECTED_RC1_LOST'
   third,again=await mcp('send_message',args)
   assert not third.get('isError') and again['phase']=='external_sent','DUPLICATE_CALLER_NOT_SETTLED'
   business=[e for e in writes if e.get('body')]
   queries=[e for e in writes if (e.get('meta') or {}).get('type')=='external_send_status_query_v1']
   assert len(business)==1 and len(queries)==1 and queries[0].get('body','')=='','RECONNECT_OR_QUERY_RESENT_BODY'
   assert business[0]['id']==source and not broker.external.pending,'SOURCE_OR_PENDING_DRIFT'
   print(json.dumps({'result':'EXTERNAL_REAL_ROUNDTRIP_PASS','business_frames':len(business),'query_frames':len(queries),'receipt_dropped':len(dropped)}))
  finally:
   if wrapped is not None:broker.abort(wrapped)
   if ws is not None:await ws.close()
   for task in (reader,ipc,writer_task):
    if task is None:continue
    task.cancel()
    try:await task
    except asyncio.CancelledError:pass
   writer.release_writer_lock()
asyncio.run(main())
`
