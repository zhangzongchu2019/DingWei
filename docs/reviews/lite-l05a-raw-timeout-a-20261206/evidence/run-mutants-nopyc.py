from pathlib import Path
import json,subprocess,sys
E=Path(__file__).resolve().parent
W=Path('/data/ai-dev-data/c56-lite-l05a-raw-a-scratch/knives')
P=W/'tools/sessionhelper/sessionhelper/lite_terminal.py'
original=P.read_bytes();source=original.decode()
CASES=[
 ('deadline-3s', [('RAW_HOLD_SECONDS = 2.0','RAW_HOLD_SECONDS = 3.0',1)], 'raw_a_review_probe.RawAProbe.test_deadline_returns_each_key_at_two_seconds','L05_RAW_HARD_2S_EACH_SEQ_RETURNED'),
 ('expired-replay', [("for record in tuple(self._raw_pending.values()):\n            self._finish_raw_locked(record, 'not_applied', reason)","for record in tuple(self._raw_pending.values()):\n            self._writer(record.payload)\n            self._finish_raw_locked(record, 'not_applied', reason)",1)], 'raw_a_review_probe.RawAProbe.test_expired_enter_is_not_written_by_timeout_or_late_finish','L05_RAW_EXPIRED_ENTER_NEVER_REPLAYED'),
 ('unknown-to-unapplied', [('record.state, record.reason = state, reason', "record.state, record.reason = ('not_applied' if state == 'unknown' else state), reason",1)], 'test_lite_terminal.RawKernelTests.test_started_write_unknown_queued_keys_unapplied_and_late_success_stays_unknown', 'L05_RAW_STARTED_TIMEOUT_IS_UNKNOWN'),
 ('late-success-overwrites', [('        if record.state in self.RAW_FINAL:\n            return',"        if record.state in self.RAW_FINAL and state != 'applied':\n            return",1)],'test_lite_terminal.RawKernelTests.test_started_write_unknown_queued_keys_unapplied_and_late_success_stays_unknown','L05_RAW_LATE_SUCCESS_CANNOT_REWRITE_UNKNOWN'),
 ('buffer-8k', [('RAW_BUFFER_BYTES = 4096','RAW_BUFFER_BYTES = 8192',1)], 'test_lite_terminal.RawKernelTests.test_four_kib_limit_does_not_silently_discard_existing_keys','L05_RAW_MAX_4096_BYTES'),
 ('claim-replay', [("if row != (hashlib.sha256(payload).digest(), 'prepared'):","if row is None or row[0] != hashlib.sha256(payload).digest():",1)], 'test_lite_terminal.LedgerTests.test_unknown_enter_never_reclaimed', 'L05_UNKNOWN_ENTER_NO_REPLAY'),
 ('claim-hash', [("if row != (hashlib.sha256(payload).digest(), 'prepared'):","if row is None or row[1] != 'prepared':",1)], 'test_lite_terminal.LedgerTests.test_payload_hash_checked_at_claim','L05_SEQ_BODY_IMMUTABLE'),
 ('no-independent-timer', [('self._raw_timer = self._schedule(self.RAW_HOLD_SECONDS, expire)','self._raw_timer = None',1)],'test_lite_terminal.RawKernelTests.test_real_timer_returns_held_keys_without_polling','L05_RAW_TIMER_EXPIRES_WITHOUT_POLL'),
 ('mode-crossing', [("b'\\x01' + payload","b'\\x00' + payload",2)],'test_lite_terminal.RawKernelTests.test_mode_is_immutable_for_same_seq','L05_RAW_MODE_CHANGE_NOT_AUTHORITY'),
]
(E/'MUTANT-CASES-NOPYC.json').write_text(json.dumps(CASES,indent=2)+'\n')
env={'PYTHONDONTWRITEBYTECODE':'1','PYTHONPYCACHEPREFIX':str(E/'isolated-bytecode-never-written'),'PYTHONPATH':str(E)+':'+str(W/'tools/sessionhelper')+':'+str(W/'tools/sessionhelper/tests')}
def run(label,args):
 (E/(label+'.extra.json')).write_text(json.dumps(env))
 subprocess.run([sys.executable,str(E/'run.py'),label,'knives','python3','-m','unittest','-v']+args,check=True)
 return json.loads((E/(label+'.RUN.json')).read_text())['rc'],(E/(label+'.log')).read_text()
assert run('independent-probes-nopyc-source',['raw_a_review_probe.RawAProbe'])[0]==0
results=[]
try:
 for name,replacements,test,marker in CASES:
  mutated=source
  for old,new,count in replacements:
   assert mutated.count(old)==count,(name,mutated.count(old),count)
   mutated=mutated.replace(old,new)
  P.write_text(mutated)
  rc,log=run('mutant-nopyc-'+name,[test])
  valid=rc==1 and marker in log and 'AssertionError' in log and 'FAILED (errors=' not in log
  results.append({'name':name,'test':test,'marker':marker,'rc':rc,'business_red':valid})
  P.write_bytes(original)
  if not valid:raise RuntimeError('invalid mutant '+name)
finally:
 P.write_bytes(original)
 (E/'MUTANTS-NOPYC.json').write_text(json.dumps(results,indent=2)+'\n')
assert len(results)==9
assert run('restored-all-nopyc-source',['test_lite_terminal','raw_a_review_probe.RawAProbe'])[0]==0
