#!/usr/bin/env python3
# 本地隔离撤修：不改工作树，不连接现网，不发送数据。
import argparse,datetime,hashlib,json,os,pathlib,shutil,subprocess,tempfile
p=argparse.ArgumentParser();p.add_argument('--root',type=pathlib.Path,default=pathlib.Path.cwd());p.add_argument('--go',default=shutil.which('go'));p.add_argument('--only',default='');p.add_argument('--out',type=pathlib.Path,required=True);a=p.parse_args();a.out.mkdir(parents=True,exist_ok=True);root=a.root.resolve()
private=pathlib.Path(tempfile.mkdtemp(prefix='hiom.'));os.chmod(private,0o700)
env={'PATH':str(pathlib.Path(a.go).resolve().parent)+':/usr/local/bin:/usr/bin:/bin','HOME':str(private),'TMPDIR':str(private),'WP_DB_PATH':str(private/'main.db'),'WP_ADDR':'127.0.0.1:0','WP_INTERNAL_ADDR':'127.0.0.1:0','GOTOOLCHAIN':'local','GOCACHE':str(pathlib.Path.home()/'.cache/go-build'),'GOMODCACHE':str(pathlib.Path.home()/'go/pkg/mod'),'TZ':'UTC','LANG':'C.UTF-8'}
assert not subprocess.check_output(['git','diff','HEAD','--','internal/m8','internal/store'],cwd=root),'tracked runtime/test source must be clean'
source=subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip()
cases=[
 ('no_lanes','internal/m8/session_ingress.go','f.event = kind == terminalSessionEventType && pure','f.event = false && kind == terminalSessionEventType && pure','TestHIOBusinessContinuesWhileCanonicalCommitBlocked','HIO separated business lane stalled behind canonical history commit'),
 ('no_group_commit','internal/m8/session_event_batch.go','p.results = h.SessionHistory.AppendBatch(ctx, p.rows)','p.results = make([]store.SessionHistoryAppendResult,len(p.rows));for i,row:=range p.rows{cursor,err:=h.SessionHistory.Append(ctx,row.Owner,row.Agent,row.Session,row.EventID,row.EventType,row.Payload,row.Now);p.results[i]=store.SessionHistoryAppendResult{Cursor:cursor,Err:err}}','TestHIO4096EventsBusinessAndACKStayConnected','HIO-S001:'),
 ('ack_crosses_prefix','internal/m8/session_ingress.go','if err := q.waitUntil(ctx, f.eventPrefix); err != nil {','if err := q.waitUntil(ctx, 0); err != nil {','TestHIOACKWaitsForCanonicalAndLedgerCommit','HIO ACK crossed uncommitted event barrier'),
 ('diagnostic_body','internal/m8/session_diag.go','data["queue_items"] = q.items','data["queue_items"] = q.items;data["body"] = string(q.activeFrame.data)','TestHIODiagnosticsPrivacySourceAndAccounting','HIO diagnostic leaked body/identity data'),
]
results=[]
try:
 for name,path,old,new,test,marker in cases:
  if a.only and name not in a.only.split(','):continue
  original=(root/path).read_text();assert original.count(old)==1,(name,'mutation anchor not unique')
  changed=private/(name+'.go');changed.write_text(original.replace(old,new,1));overlay=private/(name+'.json');overlay.write_text(json.dumps({'Replace':{str(root/path):str(changed)}}))
  row={'name':name,'source':source,'file':path,'original_sha256':hashlib.sha256(original.encode()).hexdigest(),'mutant_sha256':hashlib.sha256(changed.read_bytes()).hexdigest(),'criterion':test,'required_assertion':marker,'runs':[]}
  for stage in ['baseline','mutant','restore']:
   cmd=[a.go,'test'];
   if stage=='mutant':cmd+=['-overlay='+str(overlay)]
   cmd+=['./internal/m8','-run','^'+test+'$','-count=1','-v','-timeout=60s']
   run={'stage':stage,'command':cmd,'start':datetime.datetime.now(datetime.timezone.utc).isoformat()}
   log=a.out/(name+'-'+stage+'.log')
   with log.open('w') as f:r=subprocess.run(cmd,cwd=root,env=env,stdout=f,stderr=subprocess.STDOUT)
   run.update(rc=r.returncode,end=datetime.datetime.now(datetime.timezone.utc).isoformat(),log=log.name,sha256=hashlib.sha256(log.read_bytes()).hexdigest());row['runs'].append(run)
   print(json.dumps({'name':name,'stage':stage,'rc':r.returncode}),flush=True)
  text=(a.out/(name+'-mutant.log')).read_text()
  row['assertion_red']=row['runs'][0]['rc']==0 and row['runs'][1]['rc']==1 and row['runs'][2]['rc']==0 and marker in text and '[build failed]' not in text and 'panic:' not in text
  results.append(row);(a.out/'RESULTS.json').write_text(json.dumps(results,indent=2)+'\n')
  assert row['assertion_red'],name+' did not establish valid assertion-red'
finally:
 shutil.rmtree(private)
print('MUTATIONS_OK count='+str(len(results)),flush=True)
