from pathlib import Path
import tempfile,subprocess,json,datetime,hashlib
out=Path('/tmp/r71-integration-evidence-20261203/pwa-layout-diagnosis');out.mkdir(exist_ok=True)
roots=[('main','/tmp/wt-coder56-r71-main-baseline-20261203','1d5941bc690182d7c54250833e665229f9614cb5'),('candidate','/tmp/wt-coder56-r71-integration-20261203','0d7efe247bb47b098f3de19d0e641ce34818b097')]
for label,path,source in roots:
 r=Path(path);d=out/label;d.mkdir(exist_ok=True);assert subprocess.check_output(['git','rev-parse','HEAD'],cwd=r,text=True).strip()==source;assert not subprocess.check_output(['git','status','--porcelain'],cwd=r)
 h=Path(tempfile.mkdtemp(prefix='r71pwa.'));env={'PATH':'/tmp/coder-r63-official-toolchain-cache/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64/bin:/tmp/coder-0232-locked-venv/bin:/usr/local/bin:/usr/bin:/bin','HOME':str(h),'TMPDIR':str(h),'WP_DB_PATH':str(h/'main.db'),'WP_ADDR':'127.0.0.1:0','WP_INTERNAL_ADDR':'127.0.0.1:0','GOMAXPROCS':'2','GOTOOLCHAIN':'local','GOFLAGS':'-mod=readonly','GOCACHE':'/home/dev/.cache/go-build','GOMODCACHE':'/home/dev/go/pkg/mod','GOPATH':'/home/dev/go','NODE_PATH':'/tmp/coder-view-idle-h2-tls/node_modules','PLAYWRIGHT_BROWSERS_PATH':'/home/dev/.cache/ms-playwright','TZ':'UTC','LANG':'C.UTF-8'}
 meta={'source':source,'command':['node','view-service/console-pwa-layout-regression.js'],'start':datetime.datetime.now(datetime.timezone.utc).isoformat(),'environment':'same official Go/Node/Playwright; allowlist no inheritedSH/DINGWEI, freshHOME/WP/shortTMPDIR; Chromium','dirty_before':False};(d/'START.json').write_text(json.dumps(meta,indent=2)+'\n')
 with (d/'raw.log').open('w') as f:p=subprocess.run(meta['command'],cwd=r,env=env,stdout=f,stderr=subprocess.STDOUT,timeout=180)
 meta.update(rc=p.returncode,end=datetime.datetime.now(datetime.timezone.utc).isoformat(),status_after=subprocess.check_output(['git','status','--porcelain'],cwd=r,text=True));(d/'RUN.json').write_text(json.dumps(meta,indent=2)+'\n');print(label,p.returncode,flush=True)
 html=subprocess.check_output(['go','run','./view-service/console-hosted-page-fixture'],cwd=r,env=env);(d/'console.html.txt').write_bytes(html)
 print(label,'toolbar_class',b'id="pwaControls" class="pwa-toolbar-controls"' in html,flush=True)
