#!/usr/bin/env python3
import json,sys
from pathlib import Path

def load(path):
    values={}
    for line in Path(path).read_text().splitlines():
        if '=' in line:
            k,v=line.split('=',1);values[k]=v
    return values,{k[6:-3]:int(v) for k,v in values.items() if k.startswith('suite.') and k.endswith('.rc')}
base_meta,base=load(sys.argv[1]);cand_meta,cand=load(sys.argv[2])
names=sorted(set(base)|set(cand))
rows=[]
for name in names:
    b=base.get(name);c=cand.get(name)
    if b!=c:rows.append({'suite':name,'baseline':b,'candidate':c})
out={
 'baseline_commit':base_meta.get('commit_sha'),'candidate_commit':cand_meta.get('commit_sha'),
 'baseline_suites':len(base),'candidate_suites':len(cand),
 'changed':rows,
 'candidate_only':{name:cand[name] for name in sorted(set(cand)-set(base))},
 'candidate_nonzero_unchanged':{name:cand[name] for name in sorted(set(base)&set(cand)) if cand[name] and base[name]==cand[name]},
}
print(json.dumps(out,ensure_ascii=False,indent=2))
