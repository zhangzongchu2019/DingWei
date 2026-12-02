from pathlib import Path
import hashlib,json,subprocess
p=Path(__file__).resolve().parent
root=p.parents[2]
rows=(p/'SHA256SUMS').read_text().splitlines()
for row in rows:
 digest,name=row.split('  ',1);f=p/name
 assert not f.is_symlink() and p in f.resolve().parents,(name,'unsafe path')
 assert hashlib.sha256(f.read_bytes()).hexdigest()==digest,name
v=json.loads((p/'SOURCE-INPUTS.json').read_text())
for name,digest in v['sha256'].items():
 assert hashlib.sha256(subprocess.check_output(['git','show',v['source']+':'+name],cwd=root)).hexdigest()==digest,name
print('SHA256SUMS_OK',len(rows),'SOURCE_INPUTS_OK',len(v['sha256']))
