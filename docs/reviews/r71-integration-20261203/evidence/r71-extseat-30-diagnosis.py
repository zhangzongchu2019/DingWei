from pathlib import Path
import os,subprocess,json,tempfile,time,datetime,threading,hashlib,collections
OUT=Path('/tmp/r71-integration-evidence-20261203/extseat-30');OUT.mkdir(parents=True,exist_ok=True)
C=Path('/tmp/wt-coder56-r71-integration-20261203');B=Path('/tmp/wt-coder56-r71-main-baseline-20261203');CS='0d7efe247bb47b098f3de19d0e641ce34818b097';BS='1d5941bc690182d7c54250833e665229f9614cb5';GO='/tmp/coder-r63-official-toolchain-cache/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64/bin';PY='/tmp/coder-0232-locked-venv/bin'
for root,source in [(C,CS),(B,BS)]:
 assert subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip()==source
 assert not subprocess.check_output(['git','status','--porcelain'],cwd=root)
assert Path('/tmp/r71-integration-evidence-20261203/STOP').exists(),'release pipeline must remain stopped'
for label in ['build','pg-packages']:assert Path('/tmp/r71-integration-evidence-20261203/gates/fixed',label,'RUN.json').exists(),'single-run diagnosis waits for release gates to finish'
files=['internal/m8/extseat_sender_e2e_test.go','internal/extseat/inbox.go','internal/extseat/service.go'];hashes={str(r):{f:hashlib.sha256((r/f).read_bytes()).hexdigest() for f in files} for r in [C,B]};assert hashes[str(C)]==hashes[str(B)]
plan={'candidate':CS,'main':BS,'case_count_each':30,'test_timeout':'10m','order':['candidate-single','main-single','candidate-parallel'],'parallel_peers':['same SOURCE build.sh --test-only (canonical two profiles)','same SOURCE cmd/workpulse PG strict whole package'],'sampling_seconds':1,'environment':'same official Go1.22.2, locked Python, GOMAXPROCS2, PG cache and strict; explicit fresh HOME/WP/short TMPDIR; no inherited SH/DINGWEI','source_hashes':hashes,'original_failure_exact_loadavg':'UNKNOWN; no sample at 15:36:45, source gate start/end loads only; do not invent','release_pipeline':'STOP retained; no code/time-limit/assertion edits; these groups never replace red whole gate','old_dirty_baseline_not_reused':'/tmp/wt-coder56-p2a-baseline-window-20261203 retained unchanged; fresh detached main used'};(OUT/'PLAN.json').write_text(json.dumps(plan,indent=2)+'\n')
def env_for(root,tag):
 h=Path(tempfile.mkdtemp(prefix='r71d.'));e={'PATH':GO+':'+PY+':/usr/local/bin:/usr/bin:/bin','HOME':str(h),'TMPDIR':str(h),'WP_DB_PATH':str(h/'main.db'),'WP_ADDR':'127.0.0.1:0','WP_INTERNAL_ADDR':'127.0.0.1:0','GOTOOLCHAIN':'local','GOCACHE':'/home/dev/.cache/go-build','GOMODCACHE':'/home/dev/go/pkg/mod','GOPATH':'/home/dev/go','GOMAXPROCS':'2','GOFLAGS':'-mod=readonly','HUB_TEST_PG_STRICT':'1','HUB_TEST_PG_SKIP_OK':'0','PGTEST_BIN':'/tmp/hio-pgtest','TZ':'UTC','LANG':'C.UTF-8','SOURCE':CS if root==C else BS,'SOURCE_COMMIT':CS if root==C else BS,'PYTHONPATH':str(root/'tools/sessionhelper')+':'+str(root/'tools/sessionhelper/tests')+':'+str(root/'view-service')}
 for k in ['DW_DESKTOP_INTEGRATION_PYTHON','DW_HELPER_TEST_PYTHON','DW_SPEC_E2E_PYTHON']:e[k]=PY+'/python3'
 return e
summary=[]
for label,root,loaded in [('candidate-single',C,False),('main-single',B,False),('candidate-parallel',C,True)]:
 d=OUT/label;d.mkdir(exist_ok=True);jobs=[];meta={'label':label,'source':CS if root==C else BS,'start':datetime.datetime.now(datetime.timezone.utc).isoformat(),'loadavg_start':os.getloadavg(),'dirty_before':bool(subprocess.check_output(['git','status','--porcelain'],cwd=root)),'sample':'load-samples.jsonl','jobs':[]}
 assert not meta['dirty_before']
 commands=[]
 if loaded:commands=[('peer-canonical',['sh','build.sh','--test-only']),('peer-workpulse',['go','test','./cmd/workpulse','-count=1','-timeout=30m','-json'])]
 commands.append(('target',['go','test','./internal/m8','-run','^TestExternalSeatSenderReplyRoundTripPGAndHub$','-count=30','-timeout=10m','-json']))
 try:
  for role,cmd in commands:
   f=(d/(role+'.log')).open('w');env=env_for(root,role);p=subprocess.Popen(cmd,cwd=root,env=env,stdout=f,stderr=subprocess.STDOUT,start_new_session=True);jobs.append((role,p,f));meta['jobs'].append({'role':role,'pid':p.pid,'pgid':os.getpgid(p.pid),'command':cmd,'isolated_home':env['HOME']})
  (d/'START.json').write_text(json.dumps(meta,indent=2)+'\n')
  with (d/'load-samples.jsonl').open('w') as s:
   while any(p.poll() is None for _,p,_ in jobs):
    s.write(json.dumps({'utc':datetime.datetime.now(datetime.timezone.utc).isoformat(),'loadavg':os.getloadavg(),'job_rcs':{r:p.poll() for r,p,_ in jobs}})+'\n');s.flush();time.sleep(1)
  rc={r:p.wait() for r,p,_ in jobs};meta.update(rc=rc,end=datetime.datetime.now(datetime.timezone.utc).isoformat(),loadavg_end=os.getloadavg(),status_after=subprocess.check_output(['git','status','--porcelain'],cwd=root,text=True))
 finally:
  for r,p,f in jobs:
   if p.poll() is None:p.terminate()
   try:p.wait(timeout=30)
   except subprocess.TimeoutExpired:p.kill();p.wait()
   f.close()
 events=[]
 for l in (d/'target.log').read_text().splitlines():
  try:events.append(json.loads(l))
  except ValueError:pass
 target='TestExternalSeatSenderReplyRoundTripPGAndHub';c=collections.Counter(r['Action'] for r in events if r.get('Test')==target and r.get('Action') in ['run','pass','fail','skip']);fail_text=[]
 for r in events:
  if r.get('Test')==target and r.get('Action')=='output' and ('extseat_sender_e2e_test.go:' in r.get('Output','') or 'commit failed' in r.get('Output','')):fail_text.append(r['Output'].strip())
 meta.update(target_counts=dict(c),failure_assertions=fail_text,diagnostic_only=True);(d/'RUN.json').write_text(json.dumps(meta,indent=2)+'\n');summary.append(meta);(OUT/'SUMMARY.json').write_text(json.dumps(summary,indent=2)+'\n');print(json.dumps({'label':label,'counts':dict(c),'rc':rc,'assertions':fail_text}),flush=True)
 assert c['run']==30 and c['pass']+c['fail']==30 and not c['skip'],'invalid/incomplete group; do not pretend thirty cases'
 assert not meta['status_after'],'source changed during diagnostic'
print('DIAGNOSIS_GROUPS_COMPLETE_NOT_RELEASE_PASS',flush=True)
