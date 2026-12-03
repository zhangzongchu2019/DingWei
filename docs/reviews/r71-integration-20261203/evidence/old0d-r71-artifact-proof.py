from pathlib import Path
import subprocess,json,hashlib
source='0d7efe247bb47b098f3de19d0e641ce34818b097';out=Path('/tmp/r71-integration-evidence-20261203');art=Path('/tmp/r71-artifacts-0d7efe24-20261203');go='/tmp/coder-r63-official-toolchain-cache/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64/bin/go';rows=[]
for name in ['workpulse','fcs','file-service','nodeagent']:
 p=art/name;info=subprocess.check_output([go,'version','-m',str(p)],text=True);assert 'go1.22.2' in info.splitlines()[0] and '-dirty' not in info,name
 for setting in ['CGO_ENABLED=0','GOARCH=amd64','GOOS=linux']:assert setting in info
 (out/(name+'-go-version-m.txt')).write_text(info);rows.append({'name':name,'sha256':hashlib.sha256(p.read_bytes()).hexdigest(),'bytes':p.stat().st_size,'source':source,'go':'go1.22.2','platform':'linux/amd64','cgo':False})
log=(out/'gates/fixed/build/raw.log').read_text();assert 'commit='+source+'\n' in log and '-dirty' not in log
for r in rows:assert r['sha256']+'  '+str(art/r['name']) in log
v=subprocess.check_output([str(art/'workpulse'),'version'],text=True);assert v.strip()=='0.2.3.56 '+source; (out/'workpulse-version.txt').write_text(v)
(out/'ARTIFACTS.json').write_text(json.dumps(rows,indent=2)+'\n');(out/'ARTIFACT-SHA256SUMS').write_text(''.join(r['sha256']+'  '+r['name']+'\n' for r in rows));print(json.dumps(rows))
