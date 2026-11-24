#!/usr/bin/env python3
"""Withdraw protections in an isolated Git worktree; never alter reviewed tree."""
import argparse, datetime, gzip, hashlib, json, os, pathlib, re, subprocess, sys
ROOT = pathlib.Path(__file__).resolve().parents[3]
P = 'internal/feishureply/pg.go'
C = 'internal/feishureply/controller.go'
H = 'internal/m8/feishu_reply_route.go'
S = 'internal/store/feishu_reply.go'
D = 'internal/store/migrate/migrations/0118_feishu_reply_route_phase1.sql'

def once(text, old, new):
    if text.count(old) != 1:
        raise ValueError(f'anchor drift: {old[:100]!r} count={text.count(old)}')
    return text.replace(old, new)

def change(path, old, new):
    return (path, lambda text: once(text, old, new))

def go(package, test):
    return ['go', 'test', package, '-run', test, '-count=1', '-v']

CASES = [
 ('M01_marker', 'FR1-001', [change('internal/store/sqlite.go', 'm.Direction = model.Direction(direction)', 'm.FR1IntentID="";m.Direction=model.Direction(direction)')], go('./internal/store', 'TestFR1SQLiteMarkersAndConflictChecks')),
 ('M02_original_job', 'FR1-002', [change('internal/m8/reply_to_origin.go', 'ctx = withAMRRootSourceIdentity(ctx, amrRootSourceIdentity{agentID: job.sourceAgentID, credential: job.sourceCredential, keyID: job.key.KeyID, sessionName: job.key.Session})', '// original job identity withdrawn')], go('./internal/m8', 'TestFR1ReplyOriginCarriesOriginalJobIdentity')),
 ('M03_proof', 'FR1-003', [change(H, '!r.FR1Verified || ', '')], go('./internal/m8', 'TestFR1HubRoutingAndBoundaries/FR1-003-unverified')),
 ('M03_tenant', 'FR1-003', [change(H, 'r.Tenant != s.Tenant || ', '')], go('./internal/m8', 'TestFR1HubRoutingAndBoundaries/FR1-003-wrong-tenant')),
 ('M04_unknown', 'FR1-004', [change(C, 'if i.State != "prepared" {', 'if false {'), change(P, 'if i.State != "prepared" || !p.now().Before(i.ExpiresAt) {', 'if !p.now().Before(i.ExpiresAt) {')], go('./internal/feishureply', 'TestFR1Journal/FR1-004-unknown-never-resent')),
 ('M04_hmac', 'FR1-004', [change(C, '!hmac.Equal([]byte(i.HMAC), []byte(Signature(c.Key, i.Scope, i.SenderAgentID, i.OwnerLC, p)))', '!hmac.Equal([]byte(i.HMAC), []byte(i.HMAC))')], go('./internal/feishureply', 'TestFR1Journal/FR1-004-single-send')),
 ('M04_capacity', 'FR1-004', [change(P, 'if count >= p.capacity {', 'if false {')], go('./internal/feishureply', 'TestFR1Journal/FR1-004-N2-capacity')),
 ('M05_ref_conflict', 'FR1-005', [change(S, 'if id != d.ID || marker != d.FR1OperationID || key != d.KeyID || session != d.SessionName || envelope != d.Envelope {', 'if false {')], go('./internal/store', 'TestFR1SQLiteMarkersAndConflictChecks')),
 ('M05_missing_accepted', 'FR1-005', [change(H, 'if operation.State == "accepted" {', 'if false {')], go('./internal/m8', 'TestFR1HubRoutingAndBoundaries/FR1-005-accepted-but-missing')),
 ('M06_outgoing_revoke', 'FR1-006', [change(P, 'if e = authorizeTx(ctx, tx, i.SenderAgentID, i.OwnerLC, i.SenderCredential); e != nil {', 'if e = authorizeTx(ctx, tx, i.SenderAgentID, i.OwnerLC, i.SenderCredential); false {')], go('./internal/feishureply', 'TestFR1Journal/FR1-006-revoked-before-outgoing')),
 ('M06_socket_revoke', 'FR1-006', [change(H, 'if e := j.Authorize(ctx, o.TargetAgentID, o.PrincipalLC, c.fr1CredentialHash); e != nil {', 'if e := j.Authorize(ctx, o.TargetAgentID, o.PrincipalLC, c.fr1CredentialHash); false {')], go('./internal/m8', 'TestFR1GuardAfterFeatureOffAndWriteGate')),
 ('M06_generation', 'FR1-006', [change(H, 'if !current || !h.now().Before(o.ExpiresAt) {', 'if !h.now().Before(o.ExpiresAt) {')], go('./internal/m8', 'TestFR1ConnectionReplacementDuringAdmission')),
 ('M07_miss_fallthrough', 'FR1-007', [change('internal/m8/hub.go', 'if result, handled, err := h.dispatchFeishuReply(ctx, msg, text); handled || err != nil {', 'if result, handled, err := h.dispatchFeishuReply(ctx, msg, text); false {')], go('./internal/m8', 'TestFR1HubRoutingAndBoundaries/FR1-007-M0')),
 ('M08_forget_fence', 'FR1-008', [change(P, 'func (p *PG) Cleanup(ctx context.Context, now time.Time, limit int) error {', 'func (p *PG) Cleanup(ctx context.Context, now time.Time, limit int) error {\nif _,e:=p.pool.Exec(ctx,p.access,`DELETE FROM np_fr1_send_fence`);e!=nil{return e}')], go('./internal/feishureply', 'TestFR1Journal/FR1-008-off-cleanup')),
 ('M08_clock', 'FR1-008', [change(P, 'if last.Valid && now.Before(last.Time) {', 'if false {')], go('./internal/feishureply', 'TestFR1Journal/FR1-008-clock-rollback')),
 ('M09_B_schema', 'FR1-009', [(D, lambda text: text+'\nCREATE TABLE np_feishu_account_observation(id text);\n')], go('./internal/feishureply', 'TestFR1Journal/FR1-009-010-no-B-schema')),
 ('M10_B_API', 'FR1-010', [change('cmd/workpulse/main.go', 'fr1 := &feishureply.Controller{Latch: st}', 'fr1 := &feishureply.Controller{Latch: st}\nmux.HandleFunc("GET /console/api/fr1/accounts",func(w http.ResponseWriter,r *http.Request){w.WriteHeader(200)})')], ['python3','docs/reviews/feishu-reply-route-impl-a-20261123/SCOPE_VERIFY.py']),
]

def reverse_locks(text):
    start=text.index('func authorizeTx(')
    end=text.index('func (p *PG) Authorize(',start)
    replacement='func authorizeTx(ctx context.Context,tx repo.Tx,id,owner,credential string)error{\n var gotOwner,state,hash string\n if e:=tx.QueryRow(ctx,`SELECT owner_lc,state,COALESCE(credential_hash,\'\') FROM np_agent WHERE id=$1 FOR SHARE`,id).Scan(&gotOwner,&state,&hash);e!=nil{return e}\n if gotOwner!=owner||state!="active"||hash==""||(credential!=""&&hash!=credential){return ErrDenied}\n if e:=tx.QueryRow(ctx,`SELECT state FROM np_user WHERE user_id_lc=$1 FOR SHARE`,owner).Scan(&state);e!=nil{return e}\n if state!="active"{return ErrDenied};return nil\n}\n'
    return text[:start]+replacement+text[end:]
CASES.append(('M06_N4_reverse_locks','FR1-006',[(P,reverse_locks)],go('./internal/feishureply','TestFR1Journal/FR1-006-owner-Agent-lock-order')))

CASES.append(('M08_latch_reset','FR1-008',[
 ('internal/store/migrations/0083_feishu_reply_route_refs.sql',lambda text:text.split('-- app_config also has generic Console')[0])
],go('./internal/store','TestFR1SQLiteMarkersAndConflictChecks')))

CASES.append(('M08_cleanup_budget','FR1-008',[
 (P,lambda text:once(text,'remaining -= int(n)','remaining -= 0*int(n)',) if text.count('remaining -= int(n)')==1 else text.replace('remaining -= int(n)','remaining -= 0*int(n)'))
],go('./internal/feishureply','TestFR1Journal/FR1-008-total-cleanup-budget')))

CASES.append(('M03_native_runtime','FR1-003',[
 change('cmd/workpulse/feishu_reply_route.go','if !ok || app != s.App {','if !ok || app != app {')
],go('./cmd/workpulse','TestFR1DisabledCaptureStillRequiresNativeTransportForMarkedRows/wrong-app')))

CASES.append(('M05_reconcile_hmac','FR1-005',[
 change(H,'!hmac.Equal([]byte(mac), []byte(o.HMAC))','!hmac.Equal([]byte(mac), []byte(mac))')
],go('./internal/m8','TestFR1ReconciliationRejectsUnboundStoredBody')))
CASES.append(('M05_reconcile_wiring','FR1-005',[
 change(H,'c.Reconcile = h.reconcileFR1Pending','// reconciliation disconnected')
],go('./internal/m8','TestFR1MaintenanceOwnedAndIndependentOfFlags')))

CASES.append(('M05_reconcile_settled','FR1-005',[
 change(H,'settled := o.State == "accepted" && o.DeliveryID == d.ID','settled := false')
],go('./internal/m8','TestFR1ReconciliationWakesAmbiguousAcceptedRow')))
CASES.append(('M05_reconcile_tick','FR1-005',[
 change(C,'_ = c.Reconcile(work)','_ = work')
],go('./internal/feishureply','TestFR1MaintenanceTicksReconcileBeforeCleanup')))

CASES.append(('M03_provenance','FR1-003',[
 change(H,'h.annotateSourceContext(ctx, env.Meta, msg)','_ = msg')
],go('./internal/m8','TestFR1HubRoutingAndBoundaries/FR1-007-hit-dedup')))
CASES.append(('M07_view_observation','FR1-007',[
 change(H,'h.publishInputObservation(d.KeyID, d.SessionName, env, d.ID, "hub_received", "primary", true, target)','// input observation withdrawn')
],go('./internal/m8','TestFR1HubRoutingAndBoundaries/FR1-007-hit-dedup')))

def main():
    parser=argparse.ArgumentParser()
    parser.add_argument('--revision',default='HEAD')
    parser.add_argument('--only',nargs='+',choices=[case[0] for case in CASES])
    parser.add_argument('--worktree',type=pathlib.Path,default=pathlib.Path('/tmp/wt-fr1-mutants-20261123'))
    parser.add_argument('--out',type=pathlib.Path,default=pathlib.Path('/tmp/fr1-gates/mutations'))
    args=parser.parse_args()
    rev=subprocess.check_output(['git','rev-parse',args.revision],cwd=ROOT,text=True).strip()
    if args.worktree.exists():
        if not args.only:raise SystemExit('dedicated mutation worktree must not exist')
        assert subprocess.check_output(['git','rev-parse','HEAD'],cwd=args.worktree,text=True).strip()==rev
        assert subprocess.run(['git','diff','--exit-code','--quiet'],cwd=args.worktree).returncode==0
    else:
        subprocess.run(['git','worktree','add','--detach',str(args.worktree),rev],cwd=ROOT,check=True,stdout=subprocess.DEVNULL)
    args.out.mkdir(parents=True,exist_ok=True)
    env={k:v for k,v in os.environ.items() if not k.startswith(('SH_','DW_','DINGWEI_','DATAD_'))}
    env.update(HOME='/tmp/fr1-gates/home',TMPDIR='/tmp/f1t',GOCACHE='/home/dev/.cache/go-build',GOMODCACHE='/home/dev/go/pkg/mod',GOPATH='/home/dev/go',HUB_TEST_PG_STRICT='1',TZ='UTC')
    rows=json.loads((args.out/'MUTATIONS.json').read_text()) if args.only else []
    assert all(row['revision']==rev for row in rows)
    for name,fr,edits,command in CASES:
        if args.only and name not in args.only:continue
        original={p:(args.worktree/p).read_text() for p,_ in edits}
        try:
            for path,mutator in edits: (args.worktree/path).write_text(mutator((args.worktree/path).read_text()))
            started=datetime.datetime.now(datetime.timezone.utc).isoformat()
            r=subprocess.run(command,cwd=args.worktree,env=env,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,timeout=180)
            # A compiler/environment failure is NOT an effective business mutant.
            effective=(r.returncode!=0 and '[build failed]' not in r.stdout and
                       ('--- FAIL:' in r.stdout if command[0]=='go' else fr+':' in r.stdout))
            log=args.out/(name+'.log.gz')
            with gzip.GzipFile(filename=str(log),mode='wb',mtime=0) as f:f.write(r.stdout.encode())
            red=next((l.strip() for l in r.stdout.splitlines() if re.search(r'(\.go:\d+:|AssertionError:)',l)), '')
            row=dict(name=name,requirement=fr,revision=rev,command=command,utc=started,rc=r.returncode,effective=effective,red=red,log=log.name,sha256=hashlib.sha256(log.read_bytes()).hexdigest())
            rows=[prior for prior in rows if prior['name']!=name]+[row];print(json.dumps(row,ensure_ascii=False),flush=True)
        finally:
            for path,text in original.items():(args.worktree/path).write_text(text)
    (args.out/'MUTATIONS.json').write_text(json.dumps(rows,ensure_ascii=False,indent=2)+'\n')
    if {r['name'] for r in rows}!={case[0] for case in CASES} or any(not r['effective'] for r in rows):return 1
    restored=subprocess.run(['go','test','./internal/feishureply','./internal/m8','./internal/store','./cmd/workpulse','-run','^TestFR1','-count=1'],cwd=args.worktree,env=env,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,timeout=180)
    (args.out/'RESTORED.log').write_text(restored.stdout)
    print('RESTORED_RC='+str(restored.returncode),flush=True)
    return restored.returncode
if __name__=='__main__':sys.exit(main())
