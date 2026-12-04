from pathlib import Path
import datetime,json,os,subprocess,tempfile
root=Path('/home/is3/work/k31-closeout-r71-20261204')
source=subprocess.check_output(['git','-C',str(root),'rev-parse','HEAD'],text=True).strip()
scratch=Path(tempfile.mkdtemp(prefix='k31r71s.',dir='/tmp')); home=scratch/'home';home.mkdir();tmp=Path(tempfile.mkdtemp(prefix='c71s.',dir='/tmp'))
out=Path('/tmp/k31-r71-spec-e2e');out.mkdir(exist_ok=True)
cmd=['go','test','-v','-count=1','-p=1','-timeout=10m','./internal/m8','-run','^(TestGroupReplyMCP|TestSpecMCPEndToEnd)$']
env={'PATH':'/opt/dingwei/sessionhelper-venv/bin:/usr/local/bin:/usr/bin:/bin','HOME':str(home),'TMPDIR':str(tmp),'WP_DB_PATH':str(home/'main.db'),'WP_ADDR':'127.0.0.1:0','WP_INTERNAL_ADDR':'127.0.0.1:0','GOPATH':'/home/is3/go','GOMODCACHE':'/home/is3/go/pkg/mod','GOCACHE':'/home/is3/.cache/go-build','GOTOOLCHAIN':'local','GOFLAGS':'-mod=readonly','GOMAXPROCS':'2','HUB_TEST_PG_STRICT':'1','HUB_TEST_PG_SKIP_OK':'0','DW_DESKTOP_INTEGRATION_PYTHON':'/opt/dingwei/sessionhelper-venv/bin/python3','DW_SPEC_E2E_PYTHON':'/opt/dingwei/sessionhelper-venv/bin/python3','PYTHONPATH':str(root/'tools/sessionhelper')+':'+str(root/'tools/sessionhelper/tests')+':'+str(root/'view-service'),'LANG':'C.UTF-8','TZ':'UTC'}
start=datetime.datetime.now(datetime.timezone.utc)
df=subprocess.run(['df','-h','/tmp','/data'],text=True,capture_output=True);(out/'df-before.txt').write_text(df.stdout+df.stderr)
meta={'command':cmd,'source':source,'start':start.isoformat(),'short_tmpdir':str(tmp),'environment':'allowlist with locked DW_SPEC_E2E_PYTHON; isolated temporary PG; no inherited live environment'}
(out/'START.json').write_text(json.dumps(meta,indent=2)+'\n')
with (out/'raw.log').open('w') as log: rc=subprocess.run(cmd,cwd=root,env=env,stdout=log,stderr=subprocess.STDOUT).returncode
meta.update({'rc':rc,'end':datetime.datetime.now(datetime.timezone.utc).isoformat()});(out/'RUN.json').write_text(json.dumps(meta,indent=2)+'\n');(out/'raw.rc').write_text(str(rc)+'\n')
print('SPEC_E2E_RC',rc)
raise SystemExit(rc)
