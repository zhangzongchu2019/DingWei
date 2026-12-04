from pathlib import Path
import datetime, hashlib, json, os, subprocess, tempfile
root=Path(os.environ.get('CLOSEOUT_ROOT', '/home/is3/work/k31-closeout-r71-20261204'))
source=subprocess.check_output(['git','-C',str(root),'rev-parse','HEAD'],text=True).strip()
status=subprocess.check_output(['git','-C',str(root),'status','--porcelain'],text=True)
assert not status, status
scratch=Path(tempfile.mkdtemp(prefix='k31r71.',dir='/tmp'))
home=scratch/'home'; tmp=Path(tempfile.mkdtemp(prefix='c71.',dir='/tmp')); home.mkdir()
out=Path('/tmp/k31-r71-pg-gate-short-tmp'); out.mkdir(exist_ok=True)
cmd=['go','test','-v','-count=1','-p=1','-timeout=60m','./cmd/workpulse','./internal/changeflow','./internal/coordinatereview','./internal/specconfirm','./internal/specread','./internal/taskdispatch','./internal/store','./internal/m8']
env={
 'PATH':'/opt/dingwei/sessionhelper-venv/bin:/usr/local/bin:/usr/bin:/bin',
 'HOME':str(home),'TMPDIR':str(tmp),'WP_DB_PATH':str(home/'main.db'),
 'WP_ADDR':'127.0.0.1:0','WP_INTERNAL_ADDR':'127.0.0.1:0',
 'GOPATH':'/home/is3/go','GOMODCACHE':'/home/is3/go/pkg/mod','GOCACHE':'/home/is3/.cache/go-build',
 'GOTOOLCHAIN':'local','GOFLAGS':'-mod=readonly','GOMAXPROCS':'2',
 'HUB_TEST_PG_STRICT':'1','HUB_TEST_PG_SKIP_OK':'0',
 'DW_DESKTOP_INTEGRATION_PYTHON':'/opt/dingwei/sessionhelper-venv/bin/python3',
 'PYTHONPATH':str(root/'tools/sessionhelper')+':'+str(root/'tools/sessionhelper/tests')+':'+str(root/'view-service'),
 'LANG':'C.UTF-8','TZ':'UTC',
}
start=datetime.datetime.now(datetime.timezone.utc)
df=subprocess.run(['df','-h','/tmp','/data'],text=True,capture_output=True)
(out/'df-before.txt').write_text(df.stdout+df.stderr)
meta={'command':cmd,'source':source,'start':start.isoformat(),'status_before':status,'uid':os.getuid(),'short_tmpdir':str(tmp),'environment':'allowlist only; no inherited SH_*/DINGWEI_*/DW_*/DATAD_*; isolated HOME/WP/TMPDIR; embedded temporary PG; no production DSN or live access','loadavg_start':os.getloadavg(),'df_before_rc':df.returncode}
(out/'START.json').write_text(json.dumps(meta,ensure_ascii=False,indent=2)+'\n')
print('PG_GATE_START',source,start.isoformat(),'scratch',scratch,flush=True)
with (out/'raw.log').open('w') as log:
 p=subprocess.Popen(cmd,cwd=root,env=env,stdout=log,stderr=subprocess.STDOUT,start_new_session=True)
 (out/'PROCESS.json').write_text(json.dumps({'pid':p.pid,'pgid':p.pid,'command':cmd,'source':source},indent=2)+'\n')
 rc=p.wait()
end=datetime.datetime.now(datetime.timezone.utc)
meta.update({'rc':rc,'end':end.isoformat(),'elapsed_seconds':(end-start).total_seconds(),'loadavg_end':os.getloadavg(),'status_after':subprocess.check_output(['git','-C',str(root),'status','--porcelain'],text=True)})
(out/'RUN.json').write_text(json.dumps(meta,ensure_ascii=False,indent=2)+'\n')
(out/'raw.rc').write_text(str(rc)+'\n')
print('PG_GATE_END',rc,end.isoformat(),flush=True)
raise SystemExit(rc)
