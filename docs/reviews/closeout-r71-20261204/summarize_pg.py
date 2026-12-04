import json,re,sys
from pathlib import Path
p=Path(sys.argv[1]); lines=p.read_text(errors='replace').splitlines()
counts={k:{'top':0,'all':0} for k in ('PASS','SKIP','FAIL')}; skips=[]; current_skip=None
for i,line in enumerate(lines):
    m=re.match(r'^(---) (PASS|SKIP|FAIL): (\S+)',line)
    if m:
        kind,name=m.group(2),m.group(3);counts[kind]['top']+=1;counts[kind]['all']+=1
        if kind=='SKIP':
            reason=''
            for previous in reversed(lines[max(0,i-8):i]):
                mm=re.match(r'^\s+(\S+_test\.go:\d+:.*)$',previous)
                if mm: reason=mm.group(1).strip();break
            skips.append({'name':name,'reason':reason})
        continue
    m=re.match(r'^\s+--- (PASS|SKIP|FAIL): (\S+)',line)
    if m: counts[m.group(1)]['all']+=1
out={'counts':counts,'top_level_skips':skips}
Path(sys.argv[2]).write_text(json.dumps(out,ensure_ascii=False,indent=2)+'\n')
print(json.dumps(out['counts'],ensure_ascii=False))
