import json, os, pathlib, shutil, subprocess, tempfile
ROOT=pathlib.Path('/home/is3/work/k31-delivery-backlog-p2d-20261204')
OUT=pathlib.Path('/home/is3/evidence/p2d-ab-r2-20261205/mutations'); OUT.mkdir(exist_ok=True)
SOURCE='b260fe257470d513870ab83734af9652bc3b7f4c'
BASE_ENV={'PATH':'/opt/dingwei/sessionhelper-venv/bin:/usr/local/bin:/usr/bin:/bin','HOME':'/home/is3','GOPATH':'/home/is3/go','GOCACHE':'/tmp/k31p2dr2c.cHUM0H','HUB_TEST_PG_STRICT':'1','HUB_TEST_PG_SKIP_OK':'0','HUB_TEST_PG_EMBEDDED':'1'}
KNIVES=[
 dict(name='F01-new-state-before-immutable-check',file='internal/m8/inbox_lag.go',old='''\tif !legacyWithoutProvenance && !deliveryOriginalIdentitiesMatch(delivery, source.ID, target.ID) {
\t\treturn denied
\t}
''',new='',test='TestReviewP2dRebuiltIdentityCannotReadNewState',marker='P2D_REBUILT_IDENTITY_MUST_MATCH_UNKNOWN'),
 dict(name='F02-ack-ignores-original-target',file='internal/m8/delivery_withdraw.go',old='''\ttarget, ok := h.newPlatformAgentAt(ctx, c.keyID, c.sessionName)
\tif !ok || delivery.TargetAgentID == "" || delivery.TargetAgentID != target.ID {
\t\treturn true
\t}
\ttargetID := target.ID
''',new='''\ttargetID := delivery.TargetAgentID
\tif targetID == "" {
\t\tif target, ok := h.newPlatformAgentAt(ctx, c.keyID, c.sessionName); ok {
\t\t\ttargetID = target.ID
\t\t}
\t}
''',test='TestReviewP2dRebuiltTargetCannotSettleOrResumeWithdrawal',marker='P2D_REBUILT_TARGET_ACK_SETTLED'),
 dict(name='F03-result-ignores-original-source',file='internal/m8/delivery_withdraw.go',old='''\t\t\tsource, sourceOK := h.newPlatformAgentAt(ctx, from.KeyID, from.SessionName)
\t\t\ttarget, targetOK := h.newPlatformAgentAt(ctx, delivery.KeyID, delivery.SessionName)
\t\t\tif sourceOK && targetOK && deliveryOriginalIdentitiesMatch(delivery, source.ID, target.ID) {
\t\t\t\tallowed, aclErr := h.Identity.AgentsCanCommunicate(ctx, source, target)
\t\t\t\tif aclErr == nil && allowed {
\t\t\t\t\th.writeDeliveryWithdrawResult(ctx, sender, id, nonce, status)
\t\t\t\t}
\t\t\t}
''',new='''\t\t\th.writeDeliveryWithdrawResult(ctx, sender, id, nonce, status)
''',test='TestReviewP2dRebuiltSourceCannotReceiveWithdrawResult',marker='P2D_REBUILT_SOURCE_WITHDRAW_RESULT_LEAK'),
 dict(name='F04-resume-and-send-ignore-original-target',file='internal/m8/delivery_withdraw.go',old2='''\ttarget, ok := h.newPlatformAgentAt(ctx, c.keyID, c.sessionName)\n\tif !ok || delivery.TargetAgentID == "" || delivery.TargetAgentID != target.ID || intent.TargetAgentID != target.ID {\n\t\treturn errDeliveryWithdrawUnavailable\n\t}\n''',new2='',old='''\t\t\ttarget, ok := h.newPlatformAgentAt(bounded, c.keyID, c.sessionName)
\t\t\tif !ok || delivery.TargetAgentID == "" || delivery.TargetAgentID != target.ID || intent.TargetAgentID != target.ID {
\t\t\t\tcontinue
\t\t\t}
''',new='''\t\t\t_, ok := h.newPlatformAgentAt(bounded, c.keyID, c.sessionName)
\t\t\tif !ok {
\t\t\t\tcontinue
\t\t\t}
''',test='TestReviewP2dRebuiltTargetCannotSettleOrResumeWithdrawal',marker='P2D_REBUILT_TARGET_RESUME_SENT'),
 dict(name='B02-offline-first-withdraw-drops-intent',file='internal/m8/delivery_withdraw.go',old='''\t// Only a present helper known to be old is rejected before creating an
\t// intent. Offline capability is unknowable: persist first, then resume on
\t// the next capable connection instead of losing a long-offline withdrawal.
\tif (delivery.State == "sent" || delivery.State == "delivered") && targetClient != nil && !capable {
''',new='''\tif (delivery.State == "sent" || delivery.State == "delivered") && targetClient == nil {
\t\th.writeDeliveryWithdrawResult(bounded, c, id, nonce, "unknown")
\t\treturn true
\t}
\tif (delivery.State == "sent" || delivery.State == "delivered") && !capable {
''',test='TestReviewP2dOfflineWithdrawalIntentMustPersist',marker='P2D_OFFLINE_WITHDRAWAL_INTENT_MUST_PERSIST'),
]
results=[]
for k in KNIVES:
    work=pathlib.Path(tempfile.mkdtemp(prefix='k31-p2da-f01-knife-',dir='/tmp'))
    tmp=tempfile.mkdtemp(prefix='k31p2damt.',dir='/tmp')
    try:
        subprocess.run(['git','worktree','add','--detach',str(work),SOURCE],cwd=ROOT,check=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
        p=work/k['file']; original=p.read_text()
        assert original.count(k['old'])==1,(k['name'],original.count(k['old']))
        mutated=original.replace(k['old'],k['new'],1)
        if 'old2' in k:
            assert mutated.count(k['old2'])==1,(k['name'],'old2',mutated.count(k['old2']))
            mutated=mutated.replace(k['old2'],k['new2'],1)
        p.write_text(mutated)
        diff=subprocess.run(['git','diff','--',k['file']],cwd=work,check=True,stdout=subprocess.PIPE,text=True).stdout
        (OUT/(k['name']+'.diff')).write_text(diff)
        env=dict(BASE_ENV,TMPDIR=tmp)
        run=subprocess.run(['go','test','-p=1','-count=1','-timeout=8m','./internal/m8','-run','^'+k['test']+'$'],cwd=work,env=env,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,timeout=600)
        log=f'SOURCE={SOURCE}\nMUTATION={k["name"]}\nRC={run.returncode}\nMARKER={k["marker"]}\n\n'+run.stdout
        (OUT/(k['name']+'.log')).write_text(log)
        accepted=run.returncode!=0 and k['marker'] in run.stdout
        result={x:k[x] for x in ('name','test','marker')}|{'rc':run.returncode,'marker_found':k['marker'] in run.stdout,'accepted':accepted}
        results.append(result); print(json.dumps(result),flush=True)
    finally:
        subprocess.run(['git','worktree','remove','--force',str(work)],cwd=ROOT,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
        if work.exists(): shutil.rmtree(work)
        shutil.rmtree(tmp,ignore_errors=True)
(OUT/'results.json').write_text(json.dumps({'source':SOURCE,'results':results},indent=2)+'\n')
raise SystemExit(0 if len(results)==len(KNIVES) and all(x['accepted'] for x in results) else 1)
