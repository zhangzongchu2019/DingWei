from pathlib import Path
import json,hashlib,datetime,collections
E=Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/lite-helper-l03-20261204');plan=json.loads((E/'race-exhaustive-shard-plan.json').read_text());source=plan['SOURCE'];completed=set(plan['completed_original_count3_packages']);results=[];failures=[]
for p in plan['plans']:
 name='race-shard-'+p['name'];row=json.loads((E/(name+'.RUN.json')).read_text());assert row['SOURCE']==source and row['rc']in(0,1)and row['coverage_exact_three']and not row['status_after'],row;results.append(row)
 for line in(E/(name+'.log')).read_text().splitlines():
  try:x=json.loads(line)
  except ValueError:continue
  if x.get('Action')=='fail':failures.append({'shard':p['name'],'package':x.get('Package'),'test':x.get('Test')})
original=E/'standard-tmp-race-three.log';selected=[]
for line in original.read_bytes().splitlines(keepends=True):
 try:x=json.loads(line)
 except ValueError:continue
 if x.get('Package')in completed:selected.append(line)
original_proof=[]
for pkg in sorted(completed):
 es=[json.loads(l)for l in selected if json.loads(l).get('Package')==pkg]
 assert len([x for x in es if x.get('Action')=='pass'and'Test'not in x])==1
 assert not any(x.get('Action')=='fail'for x in es)
 runs=collections.Counter(x['Test']for x in es if x.get('Action')=='run'and'Test'in x and'/'not in x['Test'])
 ends=collections.Counter(x['Test']for x in es if x.get('Action')in('pass','skip')and'Test'in x and'/'not in x['Test'])
 assert runs and runs==ends and set(runs.values())=={3},(pkg,runs,ends)
 original_proof.append({'package':pkg,'native_package_pass':True,'top_level_distinct':len(runs),'each_top_run_and_terminal_exact_three':True})
(E/'race-original-five-coverage.json').write_text(json.dumps(original_proof,indent=2)+'\n')
inputs=[{'file':original.name,'sha256':hashlib.sha256(original.read_bytes()).hexdigest(),'selection':'only original fully completed package PASS streams','completed_packages':sorted(completed)}];output=b''.join(selected)
for p in plan['plans']:
 f=E/('race-shard-'+p['name']+'.log');output+=f.read_bytes();inputs.append({'file':f.name,'sha256':hashlib.sha256(f.read_bytes()).hexdigest(),'selection':'all original bytes including native failures'})
f=E/'race-three.log'
if f.exists():
 target=E/'source4-data-alias-race-three.log';assert not target.exists();f.rename(target)
for f in E.glob('race-three-*.txt'):
 target=E/('source4-data-alias-'+f.name);assert not target.exists();f.rename(target)
(E/'race-three.log').write_bytes(output);allzero=all(x['rc']==0 for x in results);row={'kind':'derived complete-coverage aggregate; not a native combined process result','SOURCE':source,'tree':plan['tree'],'rc':0 if allzero else 1,'original_native_batch_exit_rc':143,'original_native_batch_complete':False,'native_complete_count3_package_PASS':sorted(completed),'exhaustive_shard_count':len(results),'exhaustive_top_level_count':sum(len(p['tests'])for p in plan['plans']),'all_shards_native_rc0':allzero,'all_shards_exactly_three_runs_each':True,'shard_failures':failures,'inputs':inputs,'derived_log_sha256':hashlib.sha256(output).hexdigest(),'end':datetime.datetime.now(datetime.timezone.utc).isoformat(),'status_after':''};(E/'race-three.RUN.json').write_text(json.dumps(row,indent=2)+'\n');print(json.dumps({'rc':row['rc'],'coverage_three':True,'failures':failures}),flush=True)
