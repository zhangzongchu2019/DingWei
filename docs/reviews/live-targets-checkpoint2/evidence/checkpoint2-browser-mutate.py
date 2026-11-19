import pathlib,json,subprocess,hashlib,datetime
A=pathlib.Path(__file__).parent;env=json.loads((A/'checkpoint2-eligibility-env.json').read_text());records=[]
for mutation in ['cap','escape','revision','none']:
 cmd=['node','view-service/console-live-targets-regression.js']+(['--mutate='+mutation] if mutation!='none' else [])
 p=A/('checkpoint2-browser-'+mutation+'.log')
 with p.open('w') as f:r=subprocess.run(cmd,env=env,stdout=f,stderr=subprocess.STDOUT)
 raw=p.read_text();rec={'name':mutation,'command':cmd,'rc':r.returncode,'sha256':hashlib.sha256(p.read_bytes()).hexdigest(),'source':env['SOURCE_COMMIT'],'utc':datetime.datetime.now(datetime.timezone.utc).isoformat()};records.append(rec);(A/'checkpoint2-browser-mutations.json').write_text(json.dumps(records,indent=2))
 if mutation=='none':assert r.returncode==0 and 'LIVE_TARGETS_BROWSER_OK cases=7' in raw
 else:assert r.returncode==1 and 'AssertionError' in raw and 'TimeoutError' not in raw,(mutation,raw)
 print(mutation,r.returncode,flush=True)
