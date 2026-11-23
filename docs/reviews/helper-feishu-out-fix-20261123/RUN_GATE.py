import os,subprocess,tempfile,time,json,datetime
from pathlib import Path
root=Path(__file__).resolve().parents[3];ev=Path(__file__).resolve().parent/'evidence'
env={k:v for k,v in os.environ.items() if not k.startswith(('SH_','DINGWEI_','WORKPULSE_','CLAUDE_','CODEX_'))}
env.update(PATH='/tmp/coder-0232-locked-venv/bin:'+env.get('PATH',''),HOME=tempfile.mkdtemp(prefix='coder-feishu-fix-home-'),OPENSPEC_TELEMETRY='0',GOCACHE='/home/dev/.cache/go-build',GOMODCACHE='/home/dev/go/pkg/mod',GOTOOLCHAIN='local')
t=time.monotonic();start=datetime.datetime.now(datetime.timezone.utc).isoformat()
with (ev/'canonical.log').open('w') as f:r=subprocess.run(['sh','scripts/run-build-tests.sh'],cwd=root,env=env,stdout=f,stderr=subprocess.STDOUT)
meta={'source':subprocess.check_output(['git','rev-parse','HEAD'],cwd=root).decode().strip(),'uid':os.getuid(),'cmd':['sh','scripts/run-build-tests.sh'],'home':env['HOME'],'rc':r.returncode,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat(),'seconds':time.monotonic()-t}
(ev/'CANONICAL.json').write_text(json.dumps(meta,indent=2)+'\n');print(json.dumps(meta),flush=True)
