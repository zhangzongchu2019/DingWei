#!/usr/bin/env python3
"""Reproduce seven named cuts in a disposable, clean SOURCE checkout only."""
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile

SOURCE = '366910b3e16e3b881b8ed8c0a8171f2dc2d447df'
CASES = [('claim-once', "if row != (hashlib.sha256(payload).digest(), 'prepared'):", 'if row is None or row[0] != hashlib.sha256(payload).digest():', 'LedgerTests.test_unknown_enter_never_reclaimed', 'L05_UNKNOWN_ENTER_NO_REPLAY'), ('claim-hash', "if row != (hashlib.sha256(payload).digest(), 'prepared'):", "if row is None or row[1] != 'prepared':", 'LedgerTests.test_payload_hash_checked_at_claim', 'L05_SEQ_BODY_IMMUTABLE'), ('first-snapshot', 'if not self.connected or not self._snapshot_ready:', 'if not self.connected:', 'BoundKernelTests.test_first_activity_snapshot_required', 'L05_UNKNOWN_ACTIVITY_NOT_FAST_PERMISSION'), ('control-gap', "if stage != 'view_state' and seq != self._last_control_seq + 1:", 'if False:', 'BoundKernelTests.test_control_gap_closes_unknown_activity_but_full_snapshot_can_jump', 'L05_CONTROL_GAP_NO_FAST_GUESS'), ('rotation-lock', 'with self.write_lock:\n            with self.coordinator.condition:\n                self.coordinator.disconnect()', 'with threading.Lock():\n            with self.coordinator.condition:\n                self.coordinator.disconnect()', 'BoundKernelTests.test_rotation_waits_for_claimed_io_and_never_moves_old_bytes', 'L05_WRITER_ROTATION_USES_PHYSICAL_LOCK'), ('post-probe-current', "if self.coordinator.current is not None:\n                    return self._reply(epoch, seq, 'deferred', 'injection_pending')\n                if not self._ledger.claim_for_write", "if False:\n                    return self._reply(epoch, seq, 'deferred', 'injection_pending')\n                if not self._ledger.claim_for_write", 'BoundKernelTests.test_probe_starting_delivery_defers_human_before_first_byte', 'L05_NEW_DELIVERY_DURING_PROBE_DEFERRED'), ('coordinator-epoch', 'self.coordinator.connected and self.coordinator.epoch == self._epoch and', 'self.coordinator.connected and', 'BoundKernelTests.test_original_coordinator_rotation_writes_no_old_input', 'L05_EXTERNAL_RECONNECT_OLD_INPUT_ZERO_BYTES')]

def main():
    root = Path(sys.argv[1]).resolve()
    out = Path(sys.argv[2]).resolve()
    python = sys.argv[3] if len(sys.argv) > 3 else sys.executable
    assert root not in out.parents and root != out, 'output must be outside checkout'
    assert subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip() == SOURCE
    assert not subprocess.check_output(['git','status','--porcelain'],cwd=root,text=True)
    out.mkdir(parents=True, exist_ok=True)
    assert not any(out.iterdir()), 'immutable nonempty output directory'
    module = root/'tools/sessionhelper/sessionhelper/lite_terminal.py'
    original = module.read_bytes()
    source = original.decode()
    results = []
    with tempfile.TemporaryDirectory(prefix='repro-home-',dir=out) as home:
        env = {k:v for k,v in os.environ.items() if k in ('PATH','LANG','LC_ALL','TZ','TERM')}
        env.update(HOME=home, TMPDIR=home, GOMAXPROCS='2', WP_DB_PATH=home+'/fake.db',
                   PYTHONDONTWRITEBYTECODE='1', PYTHONPATH=str(root/'tools/sessionhelper')+os.pathsep+str(root/'tools/sessionhelper/tests'))
        try:
            for name,old,new,test,marker in CASES:
                assert source.count(old)==1, name
                module.write_text(source.replace(old,new))
                run = subprocess.run([python,'-m','unittest','-v','test_lite_terminal.'+test],
                                     cwd=root, env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=30)
                (out/(name+'.log')).write_bytes(run.stdout)
                text = run.stdout.decode(errors='replace')
                valid = run.returncode==1 and marker in text and 'AssertionError' in text and 'FAILED (errors=' not in text
                results.append({'cut':name,'rc':run.returncode,'assertion':marker,'business_red':valid})
                module.write_bytes(original)
                assert valid, name
        finally:
            module.write_bytes(original)
            (out/'mutations.json').write_text(json.dumps(results,indent=2)+'\n')
        restored = subprocess.run([python,'-m','unittest','discover','-s','tools/sessionhelper/tests','-p','test_lite_terminal.py','-v'],
                                  cwd=root,env=env,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,timeout=30)
        (out/'restored.log').write_bytes(restored.stdout)
        assert restored.returncode==0
    assert not subprocess.check_output(['git','status','--porcelain'],cwd=root,text=True)
    print('REPRO_OK business_red=7 restored=25')

if __name__ == '__main__':
    main()
