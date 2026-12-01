import os,sys,subprocess,tempfile,datetime,json,shutil,hashlib
from pathlib import Path
phase,label=sys.argv[1:3];cmd=sys.argv[3:]
roots={'lease':'/tmp/wt-coder-inject-safety-lease-20261201','startup':'/tmp/wt-coder-inject-safety-startup-20261201','tree':'/tmp/wt-coder-view-file-tree-design-20261201','fix':'/tmp/wt-coder-inject-safety-fix-20261201','final':'/tmp/wt-coder-inject-safety-final-20261201','baseline':'/tmp/wt-coder-r691-baseline-20261201','target':'/tmp/wt-coder-ext-addr-resolve-20261130','frozen':'/tmp/wt-coder-ext-addr-source-20261130','fast':'/tmp/wt-coder-inject-safety-20261201','display':'/tmp/wt-coder-ext-addr-fast-display-20261130'}
root=Path(roots[phase]);out=Path('/tmp/inject-safety-gates-20261201')/phase/label;out.mkdir(parents=True,exist_ok=True)
home=Path(tempfile.mkdtemp(prefix='drd.'));env={'PATH':'/tmp/coder-r63-official-toolchain-cache/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64/bin:/tmp/coder-0232-locked-venv/bin:/usr/local/bin:/usr/bin:/bin','HOME':str(home),'TMPDIR':str(home),'WP_DB_PATH':str(home/'main.db'),'WP_ADDR':'127.0.0.1:0','WP_INTERNAL_ADDR':'127.0.0.1:0','GOTOOLCHAIN':'local','GOCACHE':'/home/dev/.cache/go-build','GOMODCACHE':'/home/dev/go/pkg/mod','GOPATH':'/home/dev/go','TZ':'UTC','LANG':'C.UTF-8','OPENSPEC_TELEMETRY':'0','HUB_TEST_PG_STRICT':'1','HUB_TEST_PG_SKIP_OK':'0','PGTEST_BIN':'/tmp/hio-pgtest','NODE_PATH':'/tmp/coder-view-idle-h2-tls/node_modules','PLAYWRIGHT_BROWSERS_PATH':'/home/dev/.cache/ms-playwright','PW_WEBKIT_EXECUTABLE':'/tmp/coder-view-idle-h2-tls/webkit266-tls-run.sh','GIO_EXTRA_MODULES':'/tmp/coder-view-idle-h2-tls/gio','GOFLAGS':'-mod=readonly','GOMAXPROCS':'2'}
env['PYTHONPATH']=str(root/'tools/sessionhelper')+':'+str(root/'tools/sessionhelper/tests')+':'+str(root/'view-service')
env.update({k:'/tmp/coder-0232-locked-venv/bin/python3' for k in ['DW_DESKTOP_INTEGRATION_PYTHON','DW_HELPER_TEST_PYTHON']})
env['SOURCE']=subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip()
if True:env['SOURCE_COMMIT']=subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip()
meta={'command':cmd,'phase':phase,'label':label,'uid':os.getuid(),'start':datetime.datetime.now(datetime.timezone.utc).isoformat(),'source':subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip(),'dirty':bool(subprocess.check_output(['git','status','--porcelain'],cwd=root)),'input_diff_sha256':hashlib.sha256(subprocess.check_output(['git','diff','HEAD'],cwd=root)).hexdigest(),'environment':'allowlist; explicit WP/HOME/short TMPDIR; no inherited SH/DINGWEI or production credentials; explicit synthetic test paths; inject safety isolated tests; isolated local PG; no direct production access','short_tmpdir':str(home)}
meta['untracked_hashes']={p:hashlib.sha256((root/p).read_bytes()).hexdigest() for p in subprocess.check_output(['git','ls-files','--others','--exclude-standard'],cwd=root,text=True).splitlines() if (root/p).is_file()}
meta['status_before']=subprocess.check_output(['git','status','--porcelain'],cwd=root,text=True)
(out/'START.json').write_text(json.dumps(meta,indent=2)+'\n')
(out/'df-before.txt').write_text(subprocess.check_output(['df','-h',str(root),'/tmp'],text=True))
with (out/'raw.log').open('w') as f:r=subprocess.run(cmd,cwd=root,env=env,stdout=f,stderr=subprocess.STDOUT)
meta['status_after']=subprocess.check_output(['git','status','--porcelain'],cwd=root,text=True)
meta.update(rc=r.returncode,end=datetime.datetime.now(datetime.timezone.utc).isoformat());(out/'RUN.json').write_text(json.dumps(meta,indent=2)+'\n');print(json.dumps({k:meta[k] for k in ['source','dirty','rc','start','end']}));
if r.returncode==0:shutil.rmtree(home)
else:print('FAILED_RUN_TEMP_PRESERVED='+str(home))
sys.exit(r.returncode)
