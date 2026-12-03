from pathlib import Path
import subprocess,json
r=Path('/tmp/wt-coder56-helper-progress-cuts-20261203');source='1778f224194cd0c8a9f4cdd0bfecebc405518312'
results=[]
cases=[
 ('settled-hpc-active-pin','internal/m8/inbox_lag.go','if stage != "unknown" && stage != "disk_received" && stage != "adapter_queued" && stage != "dispatching" {','if true || (stage != "unknown" && stage != "disk_received" && stage != "adapter_queued" && stage != "dispatching") {', ['go','test','./internal/m8','-run','^TestInboxProgressCompletionBoundAndFreshness$','-count=1','-v'],'HPC_ACTIVE_COMPLETION_MUST_NOT_REAPPEAR_AFTER_CACHE_FLOOD'),
 ('settled-hpc-deadline','view-service/renderer-canary-sse.html','const deadline=sameSample?Math.min(old.deadline,start+sample.remaining_fresh_ms):start+sample.remaining_fresh_ms;','const deadline=start+sample.remaining_fresh_ms;', ['node','/tmp/hpc-deadline-probe.cjs'],'HPC_PROJECTION_AFTER_UNKNOWN_MUST_NOT_RENEW_ORIGINAL_DEADLINE'),
 ('settled-hpc-unknown-early','tools/sessionhelper/sessionhelper/inbox_lifecycle.py',"observe(getattr(self, 'progress', None), delivery_id, 'unknown')",'pass', ['python3','-m','unittest','-v','test_inbox_progress.InboxProgressTest.test_unknown_receipt_early_return_closes_progress_without_replay'],'HPC_UNKNOWN_EARLY_RETURN_MUST_CLOSE_PROGRESS'),
 ('settled-hpc-native-early','tools/sessionhelper/sessionhelper/driver_adapter.py',"observe(getattr(self, 'delivery_progress', None), command.delivery_id, 'terminal')",'pass', ['python3','-m','unittest','-v','test_inbox_progress.InboxProgressTest.test_native_processed_early_return_closes_observational_progress'],'HPC_NATIVE_EARLY_RETURN_MUST_CLOSE_PROGRESS'),
 ('settled-hpc-shared-projection','tools/sessionhelper/sessionhelper/inbox_progress.py',"WHEN i.state IN ('admission_unknown','admitted') THEN 'unknown'",'', ['python3','-m','unittest','-v','test_inbox_progress.InboxProgressTest.test_lifecycle_projection_does_not_call_old_unknown_model_work'],'HPC_OLD_UNKNOWN_NOT_PENDING'),
 ('settled-hpc-live-hook','internal/m8/terminal.go','h.observeInboxCompletion(c, event)','// withdrawn completion observation', ['go','test','./internal/m8','-run','^TestInboxProgressCompletionIsSameIDAndDisplayOnly$','-count=1','-v'],'HPC_SAME_ID_COMPLETION_ONCE'),
 ('settled-hpc-cohort','internal/m8/inbox_lag.go','if int64(unknownEntries) != s.Unknown {','if false && int64(unknownEntries) != s.Unknown {', ['go','test','./internal/m8','-run','^TestInboxProgressTruncationAndLegacyRemainConservative$','-count=1','-v'],'HPC_TRUNCATED_COHORT_NO_GUESSED_COUNT'),
 ('settled-hpc-view-projection','view-service/renderer-canary-sse.html','sample.sample_seq<old.seq||\n            (sample.sample_seq===old.seq&&projection<=old.projection)','sample.sample_seq<=old.seq', ['node','view-service/inbox-lag-regression.js'],'AssertionError'),
 ('settled-hpc-old-hub','tools/sessionhelper/sessionhelper/app.py',"if headers.get('X-DW-Inbox-Projection') == 'inbox-projection/v1':",'if True:', ['python3','-m','unittest','-v','test_inbox_progress.InboxProjectionNegotiationTest'],'HPC_OLD_HUB_MUST_NOT_RECEIVE_NEW_SCHEMA'),
]
for label,path,a,b,cmd,assertion in cases:
 p=r/path;old=p.read_bytes()
 try:
  text=old.decode();assert text.count(a)==1,(label,text.count(a));p.write_text(text.replace(a,b,1))
  assert subprocess.check_output(['git','diff','--name-only'],cwd=r,text=True).splitlines()==[path]
  rc=subprocess.run(['python3','/tmp/helper-progress-cut-run.py',source,label]+cmd).returncode
  raw=(Path('/tmp/helper-progress-close-evidence-20261203/gates')/label/'raw.log').read_text()
  valid=rc!=0 and assertion in raw and '[build failed]' not in raw and 'ImportError' not in raw
  results.append({'label':label,'rc':rc,'business_red':valid,'assertion':assertion,'source':source})
  print(json.dumps(results[-1]),flush=True)
 finally:p.write_bytes(old)
 Path('/tmp/helper-progress-close-evidence-20261203/MUTATIONS-SETTLED.json').write_text(json.dumps(results,indent=2)+'\n')
assert len(results)==len(cases) and all(x['business_red'] for x in results)
