#!/usr/bin/env python3
import json,sys
from collections import Counter
from pathlib import Path
result={}
for arg in sys.argv[1:]:
    p=Path(arg)
    values={}
    for line in p.read_text().splitlines():
        if '=' in line:
            k,v=line.split('=',1);values[k]=v
    suites={k[len('suite.'):-len('.rc')]:int(v) for k,v in values.items() if k.startswith('suite.') and k.endswith('.rc')}
    result[p.name]={
      'commit_sha':values.get('commit_sha'),
      'aggregate_rc':int(values.get('aggregate_rc','-1')),
      'suite_count':len(suites),
      'rc_counts':dict(sorted(Counter(suites.values()).items())),
      'nonzero':{k:v for k,v in suites.items() if v},
      'flood_loadavg':{k:v for k,v in values.items() if k.startswith('flood_loadavg.')},
    }
print(json.dumps(result,ensure_ascii=False,indent=2))
