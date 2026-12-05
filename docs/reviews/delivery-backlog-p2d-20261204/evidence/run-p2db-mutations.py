#!/usr/bin/env python3
"""Run P2d-b business-assertion mutation knives on detached SOURCE worktrees."""
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[4]
OUT = Path(__file__).resolve().parent / 'mutations'
OUT.mkdir(parents=True, exist_ok=True)
SOURCE = subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=ROOT, text=True).strip()
ENV = {k: v for k, v in os.environ.items() if not k.startswith(('SH_', 'DW_', 'DINGWEI_', 'DATAD_'))}
ENV.update(HOME='/home/is3', GOPATH='/home/is3/go', GOMODCACHE='/home/is3/go/pkg/mod',
           GOCACHE='/home/is3/.cache/go-build', PYTHONDONTWRITEBYTECODE='1')
PYTHON = '/opt/dingwei/sessionhelper-venv/bin/python3'
KNIVES = [
    dict(name='K1-claim-includes-withdrawn', file='internal/store/sqlite.go',
         old="state IN ('queued','sent','delivered')", new="state IN ('queued','sent','delivered','withdrawing','withdrawn')", count=3,
         cmd=['go', 'test', './internal/store', '-run', '^TestDeliveryWithdrawStateMatrixAndNonceFence$', '-count=1'], marker='WITHDRAWN_CLAIMED'),
    dict(name='K2-helper-received-only', file='tools/sessionhelper/sessionhelper/inbox.py',
         old="safe=(state in ('received','processing') and row['dispatch_intent_at'] is None", new="safe=(state == 'received' and row['dispatch_intent_at'] is None", count=1,
         cmd=[PYTHON, '-m', 'unittest', 'test_delivery_withdraw.DeliveryWithdrawInboxTest.test_processing_before_dispatch_intent_can_withdraw'], marker='P2D_PROCESSING_PREDISPATCH', python=True, tests=True),
    dict(name='K3-confirm-ignores-connection', file='internal/store/session_delivery_withdraw.go',
         old='AND withdraw_connection_seq=? AND injected_at IS NULL', new='AND (withdraw_connection_seq=? OR 1=1) AND injected_at IS NULL', count=1,
         cmd=['go', 'test', './internal/store', '-run', '^TestDeliveryWithdrawStateMatrixAndNonceFence$', '-count=1'], marker='STALE_CONNECTION_CONFIRMED'),
    dict(name='K4-confirm-ignores-nonce', file='internal/store/session_delivery_withdraw.go',
         old='AND withdraw_nonce=? AND withdraw_target_agent_id=? AND withdraw_connection_seq=? AND injected_at IS NULL', new='AND (withdraw_nonce=? OR 1=1) AND withdraw_target_agent_id=? AND withdraw_connection_seq=? AND injected_at IS NULL', count=1,
         cmd=['go', 'test', './internal/store', '-run', '^TestDeliveryWithdrawStateMatrixAndNonceFence$', '-count=1'], marker='WRONG_NONCE_CONFIRMED'),
    dict(name='K5-old-helper-capability-bypass', file='internal/m8/delivery_withdraw.go',
         old='return c.deliveryWithdrawV1', new='return true', count=1,
         cmd=['go', 'test', './internal/m8', '-run', '^TestDeliveryWithdrawOldHelperRefusesWithoutStateChange$', '-count=1'], marker='P2D_OLD_HELPER_CAPABILITY'),
    dict(name='K6-resume-regresses-connection', file='internal/store/session_delivery_withdraw.go',
         old='AND ?>=COALESCE(withdraw_connection_seq,0)', new='AND (?>=COALESCE(withdraw_connection_seq,0) OR 1=1)', count=1,
         cmd=['go', 'test', './internal/store', '-run', '^TestDeliveryWithdrawResumeAndAbortNeverRequeue$', '-count=1'], marker='RESUME_REGRESS_FENCE'),
    dict(name='K7-lifecycle-ack-bypasses-withdrawing-guard', file='internal/store/session_delivery_ack.go',
         old='return nil, false, ErrDeliveryACKTransition\n\t}\n\tif d.State == "cancelled"', new='return nil, false, nil\n\t}\n\tif d.State == "cancelled"', count=1,
         cmd=['go', 'test', './internal/store', '-run', '^TestDeliveryWithdrawRejectsLateLifecycleACK$', '-count=1'], marker='WITHDRAWING_LATE_ACK'),
    dict(name='K8-legacy-dead-overwrites-withdrawing', file='internal/store/sqlite.go',
         old="state='dead',last_error=?,next_attempt_at=?,lease_until=NULL,updated_at=? WHERE id=? AND state NOT IN ('processed','dead','cancelled','legacy_received','withdrawing','withdrawn')", new="state='dead',last_error=?,next_attempt_at=?,lease_until=NULL,updated_at=? WHERE id=? AND state NOT IN ('processed','dead','cancelled','legacy_received','withdrawn')", count=1,
         cmd=['go', 'test', './internal/store', '-run', '^TestDeliveryWithdrawRejectsLegacyDeadDuringIntent$', '-count=1'], marker='WITHDRAWING_LEGACY_DEAD'),
    dict(name='K9-stale-resume-drops-current-handoff', file='internal/m8/delivery_withdraw.go',
         old='if replacement != nil && replacement != c && sessionSupportsDeliveryWithdraw(replacement) {', new='if false {', count=1,
         cmd=['go', 'test', './internal/m8', '-run', '^TestDeliveryWithdrawResumeFencesLateNonceAndConnection$', '-count=1'], marker='P2D_STALE_RESUME_DID_NOT_HANDOFF'),
]
results = []
for knife in KNIVES:
    work = Path(tempfile.mkdtemp(prefix='p2db-knife-', dir='/tmp'))
    try:
        subprocess.run(['git', 'worktree', 'add', '--detach', str(work), SOURCE], cwd=ROOT,
                       check=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
        path = work / knife['file']
        text = path.read_text()
        if text.count(knife['old']) != knife['count']:
            raise RuntimeError(f"mutation anchor count {text.count(knife['old'])} != {knife['count']}")
        path.write_text(text.replace(knife['old'], knife['new'], knife['count']))
        env = dict(ENV)
        if knife.get('python'):
            env['PYTHONPATH'] = str(work / 'tools/sessionhelper')
        run = subprocess.run(knife['cmd'], cwd=(work / 'tools/sessionhelper/tests') if knife.get('tests') else work, env=env, text=True,
                             stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=180)
        log = f"SOURCE={SOURCE}\nMUTATION={knife['name']}\nFILE={knife['file']}\nRC={run.returncode}\nMARKER={knife['marker']}\n\n{run.stdout}"
        (OUT / (knife['name'] + '.log')).write_text(log)
        accepted = run.returncode != 0 and knife['marker'] in run.stdout
        results.append(dict(name=knife['name'], rc=run.returncode, marker=knife['marker'],
                            marker_found=knife['marker'] in run.stdout, accepted=accepted))
        print(results[-1], flush=True)
    finally:
        subprocess.run(['git', 'worktree', 'remove', '--force', str(work)], cwd=ROOT,
                       stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
        if work.exists():
            shutil.rmtree(work)
(OUT / 'results.json').write_text(json.dumps({'source': SOURCE, 'results': results}, indent=2) + '\n')
if len(results) != len(KNIVES) or not all(item['accepted'] for item in results):
    sys.exit(1)
