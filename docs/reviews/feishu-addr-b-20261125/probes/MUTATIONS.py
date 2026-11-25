#!/usr/bin/env python3
"""Run surgical removals only in a detached, clean copy. Never modifies delivery."""
import argparse, hashlib, json, os, pathlib, subprocess, time

GO=['go','test']
PY310='/tmp/coder-real-py310-review-venv/bin/python3'
PY312='/tmp/coder-0232-locked-venv/bin/python3'
def gotest(package,name):return GO+[package,'-run','^'+name+'$','-count=1','-v','-timeout=1m']
def pycase(name):return ['PYTHON','-m','unittest','tools.sessionhelper.tests.test_external_send_results.ExternalResultTest.'+name,'-v']
CASES=[
 ('K-actor','internal/externalsend/types.go','[]string{k.Sender, k.Owner, k.Source}','[]string{k.Source}',gotest('./internal/store','TestExternalSendConcurrentDurableReservationAndActorKey'),'cross actor source collision'),
 ('semantic-body','internal/externalsend/digest.go','env.To, env.Body, string(canonical)','env.To, "ignored", string(canonical)',gotest('./internal/externalsend','TestServerSemanticBindingCannotTrustClientTag'),'same client tag hid changed body'),
 ('prepare-error','internal/m8/hub.go','if err = h.prepareFeishuReply(ctx, env, &outMessage, to.OpenID); err != nil {','if err = h.prepareFeishuReply(ctx, env, &outMessage, to.OpenID); false {',gotest('./internal/m8','TestExternalHubPGPrepareFailureNeverAdmitsQueue'),'failed Prepare outcome'),
 ('sending-CAS','internal/store/external_send.go',"AND state='queued' AND attempt_token=''", "AND state IN ('queued','sending','external_sent')",gotest('./internal/store','TestExternalSendAtomicQueueRollbackAndOnePhysicalAttempt'),'sending must fence second API attempt'),
 ('signed-payload','cmd/workpulse/external_send.go',' || !externalsend.VerifyPayload(s.Key, *r, out.Text)','',gotest('./cmd/workpulse','TestExternalWorkerResultFailureUnknownAndScopeTamperingZeroAPI'),'unsigned body submitted'),
 ('FULL-sync','internal/store/external_send.go','PRAGMA synchronous=FULL','PRAGMA synchronous=NORMAL',gotest('./internal/store','TestExternalSendCapacityPreservesOldAndFULLCommit'),'wantFULL(2)'),
 ('result-before-confirm','internal/store/external_send.go','func (s *SQLite) CompleteExternalSend(ctx context.Context, job, attempt, msgID string, apiReturnedMS int64) error {','func (s *SQLite) CompleteExternalSend(ctx context.Context, job, attempt, msgID string, apiReturnedMS int64) error {\n if true { return nil }',gotest('./internal/store','TestExternalSendNoOpUpdateIsNotPersistenceAndExpiryIsReadOnly'),'no-op write reported persisted'),
 ('fact-credential','internal/m8/external_send.go',' || old.SenderCredential != r.CredentialHash','',gotest('./internal/m8','TestExternalPGFactRepairRequiresExactImmutableBindings'),'mismatched PG fact confirmed unrelated B result'),
 ('writer-generation','tools/sessionhelper/sessionhelper/outbound_recovery.py','return generation==(self._writer_generation,self._writer_fd) and (not self._require_writer or self._writer_fd is not None)','return True',pycase('test_writer_revocation_after_fence_prevents_any_body_write'),'AssertionError'),
 ('receipt-nonce','tools/sessionhelper/sessionhelper/external_send.py','pending = self.pending.get(nonce) if isinstance(nonce, str) else None','pending = next(iter(self.pending.values()), None)',pycase('test_wrong_nonce_stale_ws_or_weak_success_never_confirm'),'TimeoutError not raised'),
 ('query-body','tools/sessionhelper/sessionhelper/external_send.py',"frame = envelope('workpulse#' + self.owner.authenticated_key_id, '', from_address,","frame = envelope('workpulse#' + self.owner.authenticated_key_id, 'replayed body', from_address,",pycase('test_restart_and_reauthentication_status_only_has_control_frame'),'AssertionError'),
 ('rollback-isolation','internal/store/external_send.go',"error='external_result_rollback_isolated' WHERE direction='out' AND status IN ('queued','processing') AND EXISTS", "error='external_result_rollback_isolated' WHERE 0 AND direction='out' AND status IN ('queued','processing') AND EXISTS",gotest('./internal/store','TestExternalSendRollbackIsolatesAllBJobsWithoutErasingFacts'),'rollback quarantine'),

 ('total-capacity','internal/store/external_send.go','if n >= limits.Total {','if false {',gotest('./internal/store','TestExternalSendCapacityLimitsAreIndependentlyEnforced'),'independent global capacity protection missing'),
 ('sender-capacity','internal/store/external_send.go','if n >= limits.PerSender {','if false {',gotest('./internal/store','TestExternalSendCapacityLimitsAreIndependentlyEnforced'),'independent sender capacity protection missing'),
 ('pending-capacity','internal/store/external_send.go','if n >= limits.Pending {','if false {',gotest('./internal/store','TestExternalSendCapacityLimitsAreIndependentlyEnforced'),'independent pending capacity protection missing'),
 ('permanent-tombstone','internal/store/external_send.go','INSERT INTO external_send_tombstone(key_hash,state) VALUES(?,?)','SELECT ?,?',gotest('./internal/store','TestExternalSendUnknownSurvivesRestartAndPermanentTombstone'),'tombstone query'),
 ('legacy-five-columns','tools/sessionhelper/sessionhelper/outbound_queue.py','sender_address TEXT NOT NULL, digest TEXT NOT NULL, created REAL NOT NULL);',"sender_address TEXT NOT NULL, digest TEXT NOT NULL, created REAL NOT NULL, extra TEXT NOT NULL DEFAULT '');",pycase('test_five_column_old_writer_survives_new_companion_schema'),'AssertionError'),

 ('production-writer-role','tools/sessionhelper/sessionhelper/app.py','retention=self.cfg.outbound_caller_retention_seconds,require_writer=True','retention=self.cfg.outbound_caller_retention_seconds,require_writer=False',pycase('test_production_app_wires_writer_requirement_without_test_environment_switch'),'AssertionError'),
 ('strict-success-shape','tools/sessionhelper/sessionhelper/send_dingwei.py',"valid=(out.get('confirmation')=='api_accepted' and out.get('reason')=='external_api_accepted' and valid_external_message_id(out.get('external_message_id')))","valid=True",pycase('test_standalone_send_script_has_strict_new_success_shape'),'AssertionError'),

 ('API-result-before-ACK','cmd/workpulse/external_send.go','stored = completeExternalFact(s, r, id, apiMS) == nil','ack()\n stored = completeExternalFact(s, r, id, apiMS) == nil',gotest('./cmd/workpulse','TestExternalWorkerPersistsActualAPIIDBeforeAckAndNeverResends'),'Ack preceded durable native API result'),

 ('legacy-parser-shape','internal/m8/external_send.go','if err == nil && (target.Kind == addressFeishu || isAddressableFeishuID(target.SessionName)) {','if err == nil && env.To == strings.TrimSpace(env.To) && (target.Kind == addressFeishu || isAddressableFeishuID(target.SessionName)) {',gotest('./internal/m8','TestExternalHubSupportedConnectionCannotDowngradeToLegacySend'),'new capable connection fell through unguarded legacy queue'),
 ('legacy-action-scope','internal/m8/external_send.go','if required && (explicitFallback || metaBool(env.Meta, ipcBodyAMRMetaKey)) {','if required {',gotest('./internal/m8','TestExternalHubSupportedConnectionCannotDowngradeToLegacySend'),'B captured legacy reply/mirror/producer/control traffic'),
 ('late-fallback-marker','tools/sessionhelper/sessionhelper/outbound_recovery.py',"metadata['external_send_receipt_v1']=False",'pass',pycase('test_legacy_unbound_unknown_is_not_bound_by_missing_hub_result'),"KeyError: 'external_send_receipt_v1'"),
]

def replace_once(text,target,replacement):
 n=text.count(target)
 if n!=1:raise ValueError('mutation target count must equal1, actual='+str(n))
 return text.replace(target,replacement,1)

def main():
 p=argparse.ArgumentParser();p.add_argument('--root',type=pathlib.Path,required=True);p.add_argument('--output',type=pathlib.Path,required=True);p.add_argument('--env',type=pathlib.Path,required=True);p.add_argument('--only');a=p.parse_args()
 root=a.root.resolve();a.output.mkdir(parents=True,exist_ok=True)
 if subprocess.run(['git','symbolic-ref','-q','HEAD'],cwd=root,stdout=subprocess.DEVNULL).returncode==0:raise SystemExit('detached mutation copy required')
 if subprocess.check_output(['git','status','--porcelain'],cwd=root):raise SystemExit('mutation copy must start clean')
 try:replace_once('actual target','nonexistent target','removed')
 except ValueError:pass
 else:raise SystemExit('absent target silently accepted')
 (a.output/'missing-target-selftest.json').write_text(json.dumps({'absent_target_rejected':True,'required_replacements':1})+'\n')
 e=json.load(open(a.env));e['PYTHONPATH']=str(root/'tools/sessionhelper')
 home=a.output/'home';home.mkdir(exist_ok=True);e['HOME']=str(home.resolve())
 rows=[]
 for name,rel,target,replacement,cmd,sentence in CASES:
  if a.only and name!=a.only:continue
  path=root/rel;original=path.read_text();mutated=replace_once(original,target,replacement)
  variants=[('310',PY310),('312',PY312)] if cmd[0]=='PYTHON' else [('go',None)]
  try:
   path.write_text(mutated)
   for runtime,python in variants:
    command=([python]+cmd[1:]) if python else cmd
    start=time.monotonic();r=subprocess.run(command,cwd=root,env=e,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,timeout=90)
    raw=r.stdout;(a.output/(name+'-'+runtime+'.log')).write_bytes(raw)
    valid=r.returncode!=0 and sentence.encode() in raw and b'[build failed]' not in raw and b'SyntaxError:' not in raw
    rows.append({'knife':name,'runtime':runtime,'source_file':rel,'target':target,'replacement':replacement,'replacements':1,'command':command,'rc':r.returncode,'expected_red':sentence,'business_red':valid,'elapsed_s':time.monotonic()-start,'source_sha256':hashlib.sha256(original.encode()).hexdigest()})
    print(name,runtime,'rc',r.returncode,'expected_red',valid,flush=True)
    if not valid:raise RuntimeError('knife did not reach registered business red: '+name)
  finally:path.write_text(original)
  for runtime,python in variants:
   command=([python]+cmd[1:]) if python else cmd
   r=subprocess.run(command,cwd=root,env=e,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,timeout=90)
   (a.output/(name+'-'+runtime+'-restored.log')).write_bytes(r.stdout)
   rows.append({'knife':name,'runtime':runtime,'restored':True,'rc':r.returncode})
   if r.returncode:raise RuntimeError('restored positive failed: '+name)
 (a.output/'matrix.json').write_text(json.dumps(rows,indent=2)+'\n')
 if subprocess.check_output(['git','status','--porcelain'],cwd=root):raise SystemExit('mutation restore left dirty source')
 print('MUTATION_MATRIX_PASS')
if __name__=='__main__':main()
