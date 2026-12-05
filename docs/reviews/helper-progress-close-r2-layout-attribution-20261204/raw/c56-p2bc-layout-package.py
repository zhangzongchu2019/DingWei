from pathlib import Path
import json,gzip,hashlib
R=Path('/tmp/wt-coder56-delivery-backlog-p2bc-20261203');E=Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/p2bc-layout-attribution-20261204');D=R/'docs/reviews/helper-progress-close-r2-layout-attribution-20261204';raw=D/'raw';raw.mkdir(exist_ok=True);manifest=[]
for p in sorted(E.rglob('*')):
 if not p.is_file()or p.name in ['env.json','OWNER.json']:continue
 b=p.read_bytes();compress=p.suffix=='.log';q=raw/p.relative_to(E);q=q.with_name(q.name+'.gz')if compress else q;q.parent.mkdir(parents=True,exist_ok=True);stored=gzip.compress(b,mtime=0)if compress else b;q.write_bytes(stored);manifest.append({'path':str(q.relative_to(D)),'sha256':hashlib.sha256(stored).hexdigest(),'original_sha256':hashlib.sha256(b).hexdigest(),'gzip':compress})
(D/'MANIFEST.json').write_text(json.dumps(manifest,indent=2)+'\n')
for folder in [D,R/'docs/reviews/helper-progress-close-r2-followup-20261204']:
 (folder/'SHA256SUMS').write_text(''.join(hashlib.sha256(p.read_bytes()).hexdigest()+'  '+str(p.relative_to(folder))+'\n'for p in sorted(folder.rglob('*'))if p.is_file()and p.name!='SHA256SUMS'))
print('packaged',len(manifest),'attribution artifacts')
