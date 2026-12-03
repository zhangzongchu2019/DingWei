from pathlib import Path
import os, subprocess
root=Path('/home/is3/work/dingwei-r53-review')
out=Path('/tmp/k31-repotree-gates/final-5435ecb0-pg-strict.log')
env={k:v for k,v in os.environ.items() if not k.startswith(('SH_','DINGWEI_','DATAD_','DW_'))}
env.update({
 'PATH':'/opt/dingwei/sessionhelper-venv/bin:'+env.get('PATH','/usr/local/bin:/usr/bin:/bin'),
 'HOME':'/home/is3',
 'HUB_TEST_PG_STRICT':'1',
 'HUB_TEST_PG_SKIP_OK':'0',
 'DW_DESKTOP_INTEGRATION_PYTHON':'/opt/dingwei/sessionhelper-venv/bin/python3',
})
cmd=['go','test','-v','-count=1','-p=2','-timeout=60m','./internal/repotree','./internal/store','./internal/store/migrate','./internal/specread','./internal/m8','./cmd/workpulse']
with out.open('w') as log:
 r=subprocess.run(cmd,cwd=root,env=env,stdout=log,stderr=subprocess.STDOUT)
Path(str(out)+'.rc').write_text(str(r.returncode)+'\n')
raise SystemExit(r.returncode)
