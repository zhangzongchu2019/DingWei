import json,subprocess,pathlib,datetime
A=pathlib.Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/live-targets-20261119')
env=json.loads((A/'checkpoint2-final-env.json').read_text())
steps=[('checkpoint2-policy-frozen',['./internal/consenttargets/','./internal/extseat/','-run','LiveTargets|ConsentPolicy','-count=3']),('checkpoint2-http-login-frozen',['./internal/feishulogin/','./internal/identity/httpapi/','./internal/extwire/','-count=3']),('checkpoint2-wiring-frozen',['./cmd/workpulse/','./internal/m8/','-run','TestR53|TestNewPlatform|TestWireNewPlatform|TestLiveTargets','-count=1'])]
for name,args in steps:
 cmd=['go','test','-json','-p','1','-timeout','30m']+args
 with (A/(name+'.jsonl')).open('w') as out:r=subprocess.run(cmd,env=env,stdout=out,stderr=subprocess.STDOUT)
 print(name,r.returncode,flush=True)
 (A/(name+'.result.json')).write_text(json.dumps({'command':cmd,'rc':r.returncode,'source':env['SOURCE_COMMIT'],'utc':datetime.datetime.now(datetime.timezone.utc).isoformat()}))
 if r.returncode:break

if r.returncode==0:
 cmd=['/tmp/coder56solzzc-openspec-1.16.0/node_modules/.bin/openspec','validate','--all','--strict']
 with (A/'checkpoint2-strict.log').open('w') as out:r=subprocess.run(cmd,env=env,stdout=out,stderr=subprocess.STDOUT)
 (A/'checkpoint2-strict.result.json').write_text(json.dumps({'command':cmd,'rc':r.returncode,'source':env['SOURCE_COMMIT'],'utc':datetime.datetime.now(datetime.timezone.utc).isoformat()}))
 print('strict',r.returncode,flush=True)
