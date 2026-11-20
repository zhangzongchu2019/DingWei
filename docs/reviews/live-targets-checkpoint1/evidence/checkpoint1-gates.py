import pathlib,subprocess,json,datetime,hashlib
A=pathlib.Path(__file__).parent
W=pathlib.Path('/data/ai-dev-data/wt-coder-live-targets')
E=json.loads((A/'env.json').read_text());E['SOURCE_COMMIT']=subprocess.check_output(['git','rev-parse','HEAD'],cwd=W,text=True).strip()
(A/'checkpoint1-env.json').write_text(json.dumps(E,indent=2)+'\n')
records=[]
def run(name,args):
 start=datetime.datetime.now(datetime.timezone.utc).isoformat()
 with (A/(name+'.jsonl')).open('w') as out:r=subprocess.run(['go','test',*args,'-p','1','-v','-json','-timeout=20m'],cwd=W,env=E,stdout=out,stderr=subprocess.STDOUT)
 log=A/(name+'.jsonl');text=log.read_text()
 actions=[json.loads(l) for l in text.splitlines() if l.startswith('{')]
 record={'name':name,'args':args,'rc':r.returncode,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat(),'sha256':hashlib.sha256(log.read_bytes()).hexdigest(),'pass':[v.get('Test') for v in actions if v.get('Action')=='pass' and v.get('Test')],'fail':[v.get('Test') for v in actions if v.get('Action')=='fail' and v.get('Test')],'skip':[v.get('Test') for v in actions if v.get('Action')=='skip' and v.get('Test')],'build_failed':'[build failed]' in text or 'panic:' in text}
 records.append(record);(A/'checkpoint1-gates.json').write_text(json.dumps(records,indent=2)+'\n');print(name,'rc',r.returncode,'pass',len(record['pass']),'fail',record['fail'],flush=True);return record
for name,args in [('policy3',['./internal/consenttargets','-count=3']),('migration3',['./internal/store/migrate','-count=3'])]:
 if run(name,args)['rc']:raise SystemExit(1)
p=W/'internal/consenttargets/store.go';orig=p.read_bytes();s=orig.decode()
mutations=[
 ('M1-role-type', 'kind != string(identity.UserPlatformAdmin)', 'false', 'TestLiveTargetsRoleRecheckAndAuditFailClosed'),
 ('M2-transaction-role', 'if err := admin(ctx, tx, actor); err != nil {', 'if err := error(nil); err != nil {', 'TestLiveTargetsRoleRecheckAndAuditFailClosed'),
 ('M3-tenant-read', 'WHERE m.tenant_key=$1 ORDER BY m.position', 'WHERE $1::text IS NOT NULL ORDER BY m.position', 'TestLiveTargetsTenantIsolationRevisionAndEmptyState'),
 ('M4-seed-overwrite', 'if old.Initialized {', 'if false && old.Initialized {', 'TestLiveTargetsSeedAtomicIdempotentAndDoesNotOverwriteAdmin'),
 ('M5-audit-optional', 'func audit(ctx context.Context, tx repo.Tx, actor, tenant, op, target string, old, next int64, reason string, at time.Time) error {', 'func audit(ctx context.Context, tx repo.Tx, actor, tenant, op, target string, old, next int64, reason string, at time.Time) error {\n if op == "replace" { return nil }', 'TestLiveTargetsRoleRecheckAndAuditFailClosed'),
 ('M6-cap-65', 'const MaxTargets = 64', 'const MaxTargets = 65', 'TestLiveTargetsCapacityConstantAndAtomicRejection'),
]
meta=[]
for name,old,new,test in mutations:
 assert s.count(old)==1,(name,s.count(old))
 try:
  p.write_text(s.replace(old,new,1));r=run(name,['./internal/consenttargets','-run','^'+test+'$','-count=1'])
 finally:p.write_bytes(orig)
 assert r['rc']!=0 and r['fail'] and not r['build_failed'],name
 restored=run(name+'-restored',['./internal/consenttargets','-run','^'+test+'$','-count=1'])
 assert restored['rc']==0,name
 meta.append({'name':name,'old':old,'new':new,'test':test,'original_sha256':hashlib.sha256(orig).hexdigest(),'restored_sha256':hashlib.sha256(p.read_bytes()).hexdigest()})
 (A/'checkpoint1-mutations.json').write_text(json.dumps(meta,indent=2)+'\n')
print('CHECKPOINT1_GATES_OK mutations',len(meta),flush=True)
