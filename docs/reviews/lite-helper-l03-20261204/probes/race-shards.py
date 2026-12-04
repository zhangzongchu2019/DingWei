from pathlib import Path
import subprocess,json,datetime,re,hashlib,concurrent.futures,collections
W=Path('/data/ai-dev-data/wt-coder56-lite-helper-impl-20261204');E=Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/lite-helper-l03-20261204');env=json.loads((E/'env.json').read_text());env.update(PG_TEST_STRICT='1',GOMAXPROCS='4');source=json.loads((E/'SOURCE.json').read_text())['SOURCE'];base='github.com/zhangzongchu2019/dingwei/';packages=['internal/extconsole','internal/extseat','internal/identity','internal/store','internal/m8','internal/store/migrate','internal/extwire','cmd/workpulse'];transition=json.loads((E/'race-exhaustive-shard-transition.json').read_text());completed=set(transition['completed_packages']);plans=[]
assert subprocess.check_output(['git','rev-parse','HEAD'],cwd=W,text=True).strip()==source and not subprocess.check_output(['git','status','--porcelain'],cwd=W,text=True)
for package in packages:
 if base+package in completed:continue
 cmd=['go','test','-race','-list','.','./'+package];r=subprocess.run(cmd,cwd=W,env=env,capture_output=True,text=True);assert r.returncode==0,(package,r.stderr);name=package.replace('/','-');(E/('race-list-'+name+'.log')).write_text(r.stdout+r.stderr);tests=[x for x in r.stdout.splitlines()if re.fullmatch(r'(Test|Fuzz|Example)\w+',x)];assert tests and len(tests)==len(set(tests));assert not any(x.startswith(('Fuzz','Example'))for x in tests),'special runner repetition needs explicit handling'
 count=8 if package=='internal/m8'else 4;shards=[tests[i::count]for i in range(count)];assert sorted(x for a in shards for x in a)==sorted(tests)
 for i,names in enumerate(shards):
  assert names
  plans.append({'package':package,'shard':i+1,'total_shards':count,'tests':names,'name':name+'-'+str(i+1)})
(E/'race-exhaustive-shard-plan.json').write_text(json.dumps({'SOURCE':source,'tree':json.loads((E/'SOURCE.json').read_text())['tree'],'completed_original_count3_packages':sorted(completed),'remaining_packages':[p for p in packages if base+p not in completed],'contract':'race -count=3, exhaustive shards, -timeout90m','parallel_jobs':6,'plans':plans},indent=2)+'\n');print('RACE_EXHAUSTIVE_PLAN',len(plans),'shards',sum(len(p['tests'])for p in plans),'top-level tests',flush=True)
def run(plan):
 regex='^('+'|'.join(re.escape(x)for x in plan['tests'])+')$';cmd=['go','test','-race','-json','-p=1','-count=3','-timeout=90m','./'+plan['package'],'-run',regex];name='race-shard-'+plan['name'];start=datetime.datetime.now(datetime.timezone.utc).isoformat();(E/(name+'-df.txt')).write_text(subprocess.check_output(['df','-B1','/tmp','/data','/data/ai-dev-data'],text=True))
 with(E/(name+'.log')).open('w')as f:r=subprocess.run(cmd,cwd=W,env=env,stdout=f,stderr=subprocess.STDOUT)
 events=[]
 for line in(E/(name+'.log')).read_text().splitlines():
  try:events.append(json.loads(line))
  except ValueError:pass
 observed=collections.Counter(x['Test']for x in events if x.get('Action')=='run'and'Test'in x and '/'not in x['Test']);term=collections.Counter(x['Test']for x in events if x.get('Action')in('pass','skip','fail')and'Test'in x and '/'not in x['Test']);expected={x:3 for x in plan['tests']};coverage=dict(observed)==expected and dict(term)==expected
 row={'SOURCE':source,'package':plan['package'],'shard':plan['shard'],'cmd':cmd,'rc':r.returncode,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat(),'inventory_tests':plan['tests'],'observed_top_level_runs':dict(observed),'observed_top_level_terminals':dict(term),'coverage_exact_three':coverage,'status_after':subprocess.check_output(['git','status','--porcelain'],cwd=W,text=True)};(E/(name+'.RUN.json')).write_text(json.dumps(row,indent=2)+'\n');print('RACE_SHARD_DONE',plan['name'],'rc',r.returncode,'coverage',coverage,flush=True);return row
with concurrent.futures.ThreadPoolExecutor(max_workers=6)as pool:results=list(pool.map(run,plans))
(E/'race-exhaustive-shard-results.json').write_text(json.dumps(results,indent=2)+'\n');assert all(x['rc']==0 and x['coverage_exact_three']and not x['status_after']for x in results),'inspect shard failures/coverage; never infer green'
# Preserve original native batch. Produce a clearly-labelled derived event stream
# containing only its completed package events plus every complete shard stream.
original=E/'standard-tmp-race-three.log';selected=[]
for line in original.read_bytes().splitlines(keepends=True):
 try:x=json.loads(line)
 except ValueError:continue
 if x.get('Package')in completed:selected.append(line)
inputs=[{'file':original.name,'sha256':hashlib.sha256(original.read_bytes()).hexdigest(),'selection':'only packages with native full count3 PASS','completed_packages':sorted(completed)}]
output=b''.join(selected)
for plan in plans:
 p=E/('race-shard-'+plan['name']+'.log');output+=p.read_bytes();inputs.append({'file':p.name,'sha256':hashlib.sha256(p.read_bytes()).hexdigest(),'selection':'all original bytes'})
old=E/'race-three.log'
if old.exists():old.rename(E/'source4-data-alias-race-three.log')
for p in E.glob('race-three-*.txt'):p.rename(E/('source4-data-alias-'+p.name))
(E/'race-three.log').write_bytes(output);row={'kind':'derived aggregate; not a native combined process result','SOURCE':source,'tree':json.loads((E/'SOURCE.json').read_text())['tree'],'rc':0,'original_native_batch_exit_rc':143,'original_native_batch_complete':False,'native_complete_count3_package_PASS':sorted(completed),'exhaustive_shard_count':len(plans),'exhaustive_top_level_count':sum(len(p['tests'])for p in plans),'all_shards_native_rc0':True,'all_shards_exactly_three_runs_each':True,'inputs':inputs,'derived_log_sha256':hashlib.sha256(output).hexdigest(),'end':datetime.datetime.now(datetime.timezone.utc).isoformat(),'status_after':subprocess.check_output(['git','status','--porcelain'],cwd=W,text=True)};(E/'race-three.RUN.json').write_text(json.dumps(row,indent=2)+'\n');print('RACE_EXHAUSTIVE_AGGREGATE_RC0',flush=True)
