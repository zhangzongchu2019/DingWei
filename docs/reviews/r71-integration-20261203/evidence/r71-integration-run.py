import os,sys,subprocess,tempfile,datetime,json,shutil,hashlib
from pathlib import Path
phase,label=sys.argv[1:3];cmd=sys.argv[3:]
if Path('/tmp/r71-integration-evidence-20261203/STOP').exists():raise SystemExit('Leader stop marker present; no next gate started')
root=Path('/tmp/wt-coder56-r71-integration-20261203');out=Path('/tmp/r71-integration-evidence-20261203/gates')/phase/label;out.mkdir(parents=True,exist_ok=True)
home=Path(tempfile.mkdtemp(prefix='r71.'));env={'PATH':'/tmp/coder-r63-official-toolchain-cache/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64/bin:/tmp/coder-0232-locked-venv/bin:/usr/local/bin:/usr/bin:/bin','HOME':str(home),'TMPDIR':str(home),'WP_DB_PATH':str(home/'main.db'),'WP_ADDR':'127.0.0.1:0','WP_INTERNAL_ADDR':'127.0.0.1:0','GOTOOLCHAIN':'local','GOCACHE':'/home/dev/.cache/go-build','GOMODCACHE':'/home/dev/go/pkg/mod','GOPATH':'/home/dev/go','TZ':'UTC','LANG':'C.UTF-8','OPENSPEC_TELEMETRY':'0','HUB_TEST_PG_STRICT':'1','HUB_TEST_PG_SKIP_OK':'0','PGTEST_BIN':'/tmp/hio-pgtest','NODE_PATH':'/tmp/coder-view-idle-h2-tls/node_modules','PLAYWRIGHT_BROWSERS_PATH':'/home/dev/.cache/ms-playwright','PW_WEBKIT_EXECUTABLE':'/tmp/coder-view-idle-h2-tls/webkit266-tls-run.sh','GIO_EXTRA_MODULES':'/tmp/coder-view-idle-h2-tls/gio','GOFLAGS':'-mod=readonly','GOMAXPROCS':'2'}
env['PYTHONPATH']=str(root/'tools/sessionhelper')+':'+str(root/'tools/sessionhelper/tests')+':'+str(root/'view-service')
env.update({k:'/tmp/coder-0232-locked-venv/bin/python3' for k in ['DW_DESKTOP_INTEGRATION_PYTHON','DW_HELPER_TEST_PYTHON','DW_SPEC_E2E_PYTHON']})
env['OUT']=str(out/'artifacts')
env['SOURCE']=subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip()
if True:env['SOURCE_COMMIT']=subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip()
meta={'command':cmd,'phase':phase,'label':label,'uid':os.getuid(),'start':datetime.datetime.now(datetime.timezone.utc).isoformat(),'source':subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip(),'dirty':bool(subprocess.check_output(['git','status','--porcelain'],cwd=root)),'input_diff_sha256':hashlib.sha256(subprocess.check_output(['git','diff','HEAD'],cwd=root)).hexdigest(),'environment':'allowlist; explicit WP/HOME/short TMPDIR; no inherited SH/DINGWEI or production credentials; explicit synthetic test paths; S-R71-INTEGRATION frozen release source gate; no live access; isolated local PG; no direct production access','short_tmpdir':str(home)}
assert meta['source']=='3b8bd09f33403c02d8b4ca41b31465daddf8903f', 'frozen source changed before gate'
assert not meta['dirty'], 'release gate requires clean SOURCE'
pins=(root/'docs/reviews/r71-integration-20261203/TOOLCHAIN.txt').read_text()
assert 'go_sha256='+hashlib.sha256(Path(env['PATH'].split(':')[0]+'/go').read_bytes()).hexdigest() in pins
meta['untracked_hashes']={p:hashlib.sha256((root/p).read_bytes()).hexdigest() for p in subprocess.check_output(['git','ls-files','--others','--exclude-standard'],cwd=root,text=True).splitlines() if (root/p).is_file()}
meta['loadavg_start']=os.getloadavg()
meta['status_before']=subprocess.check_output(['git','status','--porcelain'],cwd=root,text=True)
(out/'INPUT.diff').write_bytes(subprocess.check_output(['git','diff','HEAD'],cwd=root))
(out/'START.json').write_text(json.dumps(meta,indent=2)+'\n')
(out/'df-before.txt').write_text(subprocess.check_output(['df','-h',str(root),'/tmp'],text=True))
with (out/'raw.log').open('w') as f:
 p=subprocess.Popen(cmd,cwd=root,env=env,stdout=f,stderr=subprocess.STDOUT,start_new_session=True)
 (out/'PROCESS.json').write_text(json.dumps(dict(pid=p.pid,pgid=os.getpgid(p.pid),command=cmd,source=meta['source']),indent=2)+'\n')
 rcode=p.wait()
meta['loadavg_end']=os.getloadavg()
meta['status_after']=subprocess.check_output(['git','status','--porcelain'],cwd=root,text=True)
meta.update(rc=rcode,end=datetime.datetime.now(datetime.timezone.utc).isoformat());(out/'RUN.json').write_text(json.dumps(meta,indent=2)+'\n');print(json.dumps({k:meta[k] for k in ['source','dirty','rc','start','end']}));
if rcode!=0:(Path('/tmp/r71-integration-evidence-20261203')/'STOP').write_text(json.dumps({'label':label,'rc':rcode,'source':meta['source'],'log':str(out/'raw.log')})+'\n')
if rcode==0:shutil.rmtree(home)
else:print('FAILED_RUN_TEMP_PRESERVED='+str(home))
sys.exit(rcode)
