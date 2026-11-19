import json,subprocess,pathlib,datetime
A=pathlib.Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/live-targets-20261119')
env=json.loads((A/'checkpoint2-current-env.json').read_text())
steps=[('checkpoint2-policy-final',['./internal/consenttargets/','./internal/extseat/','-run','LiveTargets|ConsentPolicy','-count=3']),('checkpoint2-http-login-final',['./internal/feishulogin/','./internal/identity/httpapi/','./internal/extwire/','-count=3']),('checkpoint2-wiring-final',['./cmd/workpulse/','./internal/m8/','-run','TestR53|TestNewPlatform|TestWireNewPlatform|TestLiveTargetsConsoleMetadata','-count=1'])]
for name,args in steps:
 cmd=['go','test','-json','-p','1','-timeout','30m']+args
 with (A/(name+'.jsonl')).open('w') as out:r=subprocess.run(cmd,env=env,stdout=out,stderr=subprocess.STDOUT)
 print(name,r.returncode,flush=True)
 (A/(name+'.result.json')).write_text(json.dumps({'command':cmd,'rc':r.returncode,'source':env['SOURCE_COMMIT'],'utc':datetime.datetime.now(datetime.timezone.utc).isoformat()}))
 if r.returncode:break
