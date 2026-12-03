from pathlib import Path
import hashlib,json,subprocess,sys
p=Path(__file__).resolve().parent;root=p.parents[2]
rows=(p/'SHA256SUMS').read_text().splitlines()
for row in rows:
 digest,name=row.split('  ',1);f=p/name
 assert not f.is_symlink() and p in f.resolve().parents,name
 assert hashlib.sha256(f.read_bytes()).hexdigest()==digest,name
v=json.loads((p/'SOURCE-INPUTS.json').read_text())
for name,digest in v['sha256'].items():
 assert hashlib.sha256(subprocess.check_output(['git','show',v['source']+':'+name],cwd=root)).hexdigest()==digest,name
count=0
if '--reviews' in sys.argv:
 for x in json.loads((p/'evidence/INDEPENDENT-REVIEWS.json').read_text()):
  raw=subprocess.check_output(['git','show',x['tip']+':'+x['path']],cwd=root)
  assert hashlib.sha256(raw).hexdigest()==x['sha256'],x['stage']
  count+=1
print('SHA256SUMS_OK',len(rows),'SOURCE_INPUTS_OK',len(v['sha256']),'INDEPENDENT_REVIEWS_OK',count)
