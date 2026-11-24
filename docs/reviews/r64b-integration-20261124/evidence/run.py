from pathlib import Path
import json,subprocess,datetime,time,os
G=Path('/tmp/r64b-integration-gates');R=Path('/tmp/wt-coder-r64b-integration-20261124');home=G/'home';home.mkdir(exist_ok=True);(home/'.cache').mkdir(exist_ok=True)
for n,s in [('.embedded-postgres-go','/home/dev/.embedded-postgres-go'),('.cache/dingwei-pgtest','/home/dev/.cache/dingwei-pgtest')]:
 p=home/n
 if not p.exists():p.symlink_to(s,target_is_directory=True)
e={'PATH':'/tmp/coder-0232-locked-venv/bin:/usr/local/bin:/usr/bin:/bin','HOME':str(home),'TMPDIR':'/tmp','GOCACHE':'/home/dev/.cache/go-build','GOMODCACHE':'/home/dev/go/pkg/mod','GOPATH':'/home/dev/go','GOTOOLCHAIN':'local','HUB_TEST_PG_STRICT':'1','HUB_TEST_PG_SKIP_OK':'0','GOMAXPROCS':'2','OPENSPEC_TELEMETRY':'0','LANG':'C.UTF-8'};e.update({'NODE_PATH':'/tmp/pwa-review-gates/chromium/node_modules','PLAYWRIGHT_BROWSERS_PATH':'/home/dev/.cache/ms-playwright'});(G/'ENV.json').write_text(json.dumps(e,indent=2))
mode=os.sys.argv[1];packages=['./cmd/workpulse','./internal/m8','./internal/store','./internal/version']
cmd={'go':['go','test','-json',*packages,'-count=1','-p','1','-timeout','90m'],'helper':['sh','scripts/run-build-tests.sh'],'browser':['python3','tools/run-browser-regressions.py','--receipt',str(G/'browser.receipt')],'browser-webkit':['python3','tools/run-browser-regressions.py','--receipt',str(G/'browser-webkit.receipt')],'strict':['/tmp/coder56solzzc-openspec-1.16.0/node_modules/.bin/openspec','validate','--all','--strict','--no-interactive']}[mode]
if mode=='browser-webkit':e['NODE_PATH']='/tmp/pwa-review-gates/webkit/node_modules'
start=datetime.datetime.now(datetime.timezone.utc).isoformat();t=time.monotonic();source=subprocess.check_output(['git','rev-parse','HEAD'],cwd=R).decode().strip()
with(G/(mode+'.log')).open('w')as f:rc=subprocess.run(cmd,cwd=R,env=e,stdout=f,stderr=subprocess.STDOUT).returncode
(G/(mode+'.json')).write_text(json.dumps({'source':source,'cmd':cmd,'uid':os.getuid(),'rc':rc,'utc_start':start,'utc_end':datetime.datetime.now(datetime.timezone.utc).isoformat(),'seconds':time.monotonic()-t},indent=2));print(mode,rc,flush=True)
raise SystemExit(rc)
