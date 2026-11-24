from pathlib import Path
import json,gzip,subprocess,shutil
G=Path('/tmp/r64a-closeout-gates');R=Path('/tmp/wt-coder-r64a-closeout-20261124');D=R/'docs/reviews/r64a-closeout-20261124';E=D/'evidence';P=D/'probe';E.mkdir(exist_ok=True);P.mkdir(exist_ok=True)
for p in G.iterdir():
 if not p.is_file():continue
 if p.suffix=='.log':(E/(p.name+'.gz')).write_bytes(gzip.compress(p.read_bytes(),mtime=0))
 elif p.suffix in['.json','.txt']and not p.name.startswith('A-'):(E/p.name).write_bytes(p.read_bytes())
for name in ['run.py','reconcile.py','collect.py']:(P/name).write_bytes((G/name).read_bytes())
stats={};out={}
for line in(G/'go.log').read_text().splitlines():
 try:x=json.loads(line)
 except:continue
 pkg=x.get('Package');a=x.get('Action');t=x.get('Test')
 if not pkg:continue
 s=stats.setdefault(pkg,{'pass':0,'skip':0,'fail':0,'skips':[],'package_rc':None})
 if t and a=='output':out.setdefault((pkg,t),[]).append(x['Output'])
 if t and a in['pass','skip','fail']:s[a]+=1
 if a=='skip':s['skips'].append({'test':t,'reason':''.join(out.get((pkg,t),[]))})
 if not t and a in['pass','fail']:s['package_rc']=a
assert len(stats)==8 and all(s['package_rc']=='pass'for s in stats.values())
(E/'GO-STATS-SKIPS.json').write_text(json.dumps(stats,ensure_ascii=False,indent=2)+'\n')
helper=(G/'helper.log').read_text();summary=[l for l in helper.splitlines()if any(k in l for k in ['HELPER_GATE_RESULT','HELPER_INVENTORY_OK','BUILD_TESTS_OK'])];(E/'HELPER-SUMMARY.txt').write_text('\n'.join(summary)+'\n')
source=subprocess.check_output(['git','rev-parse','d362a6cc5'],cwd=R).decode().strip();(E/'SOURCE.json').write_text(json.dumps({'gate_source':source,'base':'57c3e86700ec3faba706b4e658c12ab235a9c80f','protected_paths':['cmd','internal','view-service','tools','scripts','deploy','VERSION','build.sh','go.mod','go.sum'],'product_test_delta':subprocess.check_output(['git','diff','--name-only','57c3e867',source,'--','cmd','internal','view-service','tools','scripts','deploy','VERSION','build.sh','go.mod','go.sum'],cwd=R).decode().splitlines()},indent=2)+'\n')
print('packages',[(k.split('/')[-1],v['pass'],v['skip'])for k,v in stats.items()]);print('\n'.join(summary))
