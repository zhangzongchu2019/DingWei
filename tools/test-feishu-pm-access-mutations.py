#!/usr/bin/env python3
"""Run business-assertion mutations only in an owned detached worktree."""
import argparse,datetime,json,subprocess,tempfile,hashlib,os
from pathlib import Path
p=argparse.ArgumentParser();p.add_argument('--out',required=True);p.add_argument('--source',default='HEAD');a=p.parse_args()
root=Path(__file__).resolve().parents[1];out=Path(a.out).resolve();out.mkdir(parents=True,exist_ok=True)
driver_source=subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip()
source=subprocess.check_output(['git','rev-parse','--verify',a.source+'^{commit}'],cwd=root,text=True).strip()
driver_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest()
child_env={k:v for k,v in os.environ.items() if not k.startswith(('SH_','DINGWEI_'))};child_env.update(SOURCE=source,SOURCE_COMMIT=source)
work=Path(tempfile.mkdtemp(prefix='fpm-mutations-'))
subprocess.run(['git','worktree','add','--detach',str(work),source],cwd=root,check=True,stdout=subprocess.DEVNULL)
I='internal/identity/feishu_contacts.go';H='internal/m8/feishu_contacts.go';S='internal/m8/hub.go'
def go(package,test):return ['go','test',package,'-run',test,'-count=1','-v','-timeout=3m']
cases=[
 ('code-expiry',I,'!now.Before(i.Expires) || ','',go('./internal/identity','^TestFPMCodePG/expiry-boundary$'),'FPM_CODE_REJECT'),
 ('code-single-use',I,'i.Used || ','',go('./internal/identity','^TestFPMCodePG/replay$'),'FPM_CODE_REJECT'),
 ('tenant-scope',I,'i.Scope != p.ContactScope || ','',go('./internal/identity','^TestFPMCodePG/tenant$'),'FPM_CODE_REJECT'),
 ('active-target',I,'agentState != "active" || ','',go('./internal/identity','^TestFPMCodePG/inactive-agent$'),'FPM_CODE_REJECT'),
 ('owner-scope',I,'actual != owner || ','',go('./internal/identity','^TestFPMCodePG/wrong-owner$'),'FPM_OWNER_SCOPE'),
 ('revoke-authority',I,'if g.Revoked {','if false && g.Revoked {',go('./internal/identity','^TestFPMOutboxRevokeAndRegrantPG$'),'FPM_REVOKED_INBOUND'),
 ('audit-atomic',I,'_, e := tx.Exec(ctx, `INSERT INTO np_feishu_contact_audit(action,actor_hash,target_id,at) VALUES($1,$2,$3,$4)`, action, ContactDigest(actor), target, now)\n\treturn e','return nil',go('./internal/identity','^TestFPMAuditAtomicPG$'),'FPM_AUDIT_FAIL_CLOSED'),
 ('physical-fence',I,"WHERE state='queued' ORDER BY created_at,id LIMIT 1 FOR UPDATE","WHERE state IN ('queued','admitted','unknown') ORDER BY created_at,id LIMIT 1 FOR UPDATE",go('./internal/identity','^TestFPMOutboxPhysicalFencePG$'),'FPM_NO_RETRY_AFTER_CRASH'),
 ('source-attestation',H,'if _, known := h.newPlatformAgentAt(ctx, from.KeyID, from.SessionName); known {','if _, known := h.newPlatformAgentAt(ctx, from.KeyID, from.SessionName); false && known {',go('./internal/m8','^TestFPMSourceContextAndAddressOverridePG$'),'FPM_MISSING_SOURCE_ATTESTATION'),
 ('final-recipient',S,'if replyTo, ok := replySourceAddress(env.Meta); ok {\n\t\tto.OpenID = replyTo\n\t}','',go('./internal/m8','^TestFPMSourceContextAndAddressOverridePG$'),'FPM_FINAL_RECIPIENT_OVERRIDE_BYPASS'),
 ('proof-content',H,'if digest != expected {','if digest != expected && false {',go('./internal/m8','^TestFPMProductionAsyncProofAndCodePrivacyPG$'),'FPM_PROOF_CONTENT_SUBSTITUTION'),
 ('code-storage-privacy','internal/redact/redact.go','out, _ := redactContactCodes(s)','out := s',go('./internal/m8','^TestFPMProductionAsyncProofAndCodePrivacyPG$'),'FPM_CODE_DURABLE_PRIVACY'),
 ('dedicated-outbox',H,'return true, s.EnqueueContactJob(ctx, j, h.now())','_ = j\n return false,nil',go('./internal/m8','^TestFPMHubBidirectionalRealWSPG$'),'FPM_AGENT_TO_PM_NOT_QUEUED'),
 ('inbound-freeze',I,'if oldGrant != grant || oldDigest != digest {','if false && (oldGrant != grant || oldDigest != digest) {',go('./internal/m8','^TestFPMSelectionAndFrozenInboundPG$'),'FPM_REPLAY_TARGET_CHANGED'),
 ('frozen-return-authority',H,'if frozen != \"\" {','if false && frozen != \"\" {',go('./internal/m8','^TestFPMFrozenGrantCannotBorrowLaterGroupPermissionPG$'),'FPM_FROZEN_RETURN_BORROWED_GROUP'),
 ('binding-throttle',I,'if count >= 20 {\n\t\t\treturn ErrContactDenied\n\t\t}\n\t\treturn contactAudit(ctx, tx, \"binding_attempt\"','if false && count >= 20 {\n\t\t\treturn ErrContactDenied\n\t\t}\n\t\treturn contactAudit(ctx, tx, \"binding_attempt\"',go('./internal/identity','^TestFPMThrottleAndSuspendedRevokePG$'),'FPM_BINDING_RATE_LIMIT'),
 ('console-instructions','internal/m8/console_feishu_contacts.go',"$('contactCode').textContent=d.command+","$('contactCode').textContent='wrong-command'+",['node','view-service/feishu-contact-regression.js'],'FPM_BROWSER_CODE_INSTRUCTIONS'),
]
results=[];clean=False
try:
 baseline=out/'positive.log'
 with baseline.open('w') as f:r=subprocess.run(['go','test','./internal/identity','./internal/m8','-run','^TestFPM','-count=1','-v','-timeout=5m'],cwd=work,env=child_env,stdout=f,stderr=subprocess.STDOUT)
 if r.returncode:raise RuntimeError('positive identity/Hub controls failed; not a valid mutation run')
 with (out/'positive-browser.log').open('w') as f:r=subprocess.run(['node','view-service/feishu-contact-regression.js'],cwd=work,env=child_env,stdout=f,stderr=subprocess.STDOUT)
 if r.returncode:raise RuntimeError('positive browser control failed; not a valid mutation run')
 for name,file,before,after,cmd,marker in cases:
  target=work/file;original=target.read_text()
  if before not in original:raise RuntimeError('mutation anchor missing: '+name)
  target.write_text(original.replace(before,after,-1 if name=='dedicated-outbox' else 1));start=datetime.datetime.now(datetime.timezone.utc).isoformat()
  try:
   with (out/(name+'.log')).open('w') as f:r=subprocess.run(cmd,cwd=work,env=child_env,stdout=f,stderr=subprocess.STDOUT)
  finally:target.write_text(original)
  log=(out/(name+'.log')).read_text(errors='replace')
  valid=r.returncode!=0 and marker in log and '[build failed]' not in log and 'undefined:' not in log and 'SyntaxError:' not in log
  results.append(dict(name=name,source=source,driver_source=driver_source,driver_sha256=driver_sha256,file=file,command=cmd,start=start,end=datetime.datetime.now(datetime.timezone.utc).isoformat(),rc=r.returncode,assertion=marker,business_red=valid))
  print(json.dumps(results[-1]),flush=True)
  (out/'MATRIX.json').write_text(json.dumps(results,indent=2)+'\n')
  if not valid:raise RuntimeError('not a business assertion failure: '+name)
 clean=True
finally:
 if clean:subprocess.run(['git','worktree','remove',str(work)],cwd=root,check=True)
 else:print('FAILED_MUTATION_WORKTREE_PRESERVED='+str(work),flush=True)
if len(results)!=len(cases) or not all(r['business_red'] for r in results):raise SystemExit(2)
print('FPM_MUTATIONS_OK cuts='+str(len(results)))
