#!/usr/bin/env python3
import hashlib,json,pathlib,subprocess
ROOT=pathlib.Path(__file__).resolve().parents[3];HERE=pathlib.Path(__file__).resolve().parent
rows=(HERE/'SHA256SUMS').read_text().splitlines()
for row in rows:
 digest,rel=row.split('  ',1);p=HERE/rel
 assert p.is_file() and p.resolve().is_relative_to(HERE) and hashlib.sha256(p.read_bytes()).hexdigest()==digest,rel
source=json.loads((HERE/'evidence/SOURCE-FILES.json').read_text())
for rel,digest in source['files'].items():assert hashlib.sha256((ROOT/rel).read_bytes()).hexdigest()==digest,rel
changes=subprocess.check_output(['git','diff','--name-status',source['base'],'HEAD'],cwd=ROOT,text=True).splitlines();assert all(x.startswith('A\t') for x in changes),'existing paths changed'
for path in subprocess.check_output(['git','diff','--name-only',source['source'],'HEAD'],cwd=ROOT,text=True).splitlines():assert path.startswith(('docs/','openspec/')) or path=='tools/kb-poc/README-K3.md',path
q=json.loads((HERE/'evidence/TWENTY-RESULT.json').read_text());assert len(q['rows'])==20 and q['hit']==14 and q['miss']==4 and q['false_positive']==0 and q['correct_exclusion']==2
print(json.dumps({'verified_evidence_files':len(rows),'verified_source_inputs':len(source['files']),'only_additions':len(changes),'head':subprocess.check_output(['git','rev-parse','HEAD'],cwd=ROOT,text=True).strip(),'twenty':{'hit':14,'miss':4,'false_positive':0,'correct_exclusion':2}},indent=2))
