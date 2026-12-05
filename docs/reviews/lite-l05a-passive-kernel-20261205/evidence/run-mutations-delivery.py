from pathlib import Path
import json, subprocess, sys
E=Path(__file__).resolve().parent
W=Path('/data/ai-dev-data/c56-lite-l05a-scratch/knives')
P=W/'tools/sessionhelper/sessionhelper/lite_terminal.py'
original=P.read_bytes(); source=original.decode()
cases=[
 ('claim-once', "if row != (hashlib.sha256(payload).digest(), 'prepared'):", "if row is None or row[0] != hashlib.sha256(payload).digest():", 'LedgerTests.test_unknown_enter_never_reclaimed', 'L05_UNKNOWN_ENTER_NO_REPLAY'),
 ('claim-hash', "if row != (hashlib.sha256(payload).digest(), 'prepared'):", "if row is None or row[1] != 'prepared':", 'LedgerTests.test_payload_hash_checked_at_claim', 'L05_SEQ_BODY_IMMUTABLE'),
 ('first-snapshot', 'if not self.connected or not self._snapshot_ready:', 'if not self.connected:', 'BoundKernelTests.test_first_activity_snapshot_required', 'L05_UNKNOWN_ACTIVITY_NOT_FAST_PERMISSION'),
 ('control-gap', "if stage != 'view_state' and seq != self._last_control_seq + 1:", 'if False:', 'BoundKernelTests.test_control_gap_closes_unknown_activity_but_full_snapshot_can_jump', 'L05_CONTROL_GAP_NO_FAST_GUESS'),
 ('rotation-lock', 'with self.write_lock:\n            with self.coordinator.condition:\n                self.coordinator.disconnect()', 'with threading.Lock():\n            with self.coordinator.condition:\n                self.coordinator.disconnect()', 'BoundKernelTests.test_rotation_waits_for_claimed_io_and_never_moves_old_bytes', 'L05_WRITER_ROTATION_USES_PHYSICAL_LOCK'),
 ('post-probe-current', "if self.coordinator.current is not None:\n                    return self._reply(epoch, seq, 'deferred', 'injection_pending')\n                if not self._ledger.claim_for_write", "if False:\n                    return self._reply(epoch, seq, 'deferred', 'injection_pending')\n                if not self._ledger.claim_for_write", 'BoundKernelTests.test_probe_starting_delivery_defers_human_before_first_byte', 'L05_NEW_DELIVERY_DURING_PROBE_DEFERRED'),
]
cases.append(('coordinator-epoch', 'self.coordinator.connected and self.coordinator.epoch == self._epoch and', 'self.coordinator.connected and', 'BoundKernelTests.test_original_coordinator_rotation_writes_no_old_input', 'L05_EXTERNAL_RECONNECT_OLD_INPUT_ZERO_BYTES'))
results=[]
try:
 for name,old,new,test,marker in cases:
  assert source.count(old)==1, (name,source.count(old))
  P.write_text(source.replace(old,new))
  label='delivery-mutant-'+name
  (E/(label+'.extra.json')).write_text(json.dumps({'PYTHONPATH':str(W/'tools/sessionhelper')+':'+str(W/'tools/sessionhelper/tests')}))
  subprocess.run([sys.executable,str(E/'run.py'),label,'knives','python3','-m','unittest','-v','test_lite_terminal.'+test],check=True)
  receipt=json.loads((E/(label+'.RUN.json')).read_text());log=(E/(label+'.log')).read_text()
  valid=receipt['rc']==1 and marker in log and 'AssertionError' in log and 'FAILED (errors=' not in log
  results.append({'name':name,'test':test,'assertion':marker,'rc':receipt['rc'],'business_red':valid})
  P.write_bytes(original)
  if not valid: raise RuntimeError('invalid mutation '+name)
finally:
 P.write_bytes(original)
 (E/'delivery-mutations.json').write_text(json.dumps(results,indent=2)+'\n')
assert len(results)==7
