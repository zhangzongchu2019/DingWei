import sys,json,collections
from pathlib import Path
p=Path(sys.argv[1]);events=[];output=collections.defaultdict(list)
for line in p.read_text().splitlines():
 try:x=json.loads(line)
 except ValueError:continue
 events.append(x)
 if x.get('Test') and x.get('Output'):output[(x['Package'],x['Test'])].append(x['Output'])
counts=collections.defaultdict(collections.Counter);top=collections.defaultdict(collections.Counter);packages=[];skip=[];fails=[]
for x in events:
 action=x.get('Action');test=x.get('Test');pkg=x.get('Package')
 if action not in ['pass','fail','skip']:continue
 if not test:packages.append({'package':pkg,'action':action});continue
 counts[pkg][action]+=1
 if '/' not in test:top[pkg][action]+=1
 if action=='skip':skip.append({'package':pkg,'test':test,'output':''.join(output[(pkg,test)])})
 if action=='fail':fails.append({'package':pkg,'test':test,'output':''.join(output[(pkg,test)])})
a={'all_test_events':dict(sum(counts.values(),collections.Counter())),'top_level':dict(sum(top.values(),collections.Counter())),'per_package':{k:dict(v) for k,v in counts.items()},'package_outcomes':packages,'skip':skip,'failures':fails}
p.with_name('PARSED.json').write_text(json.dumps(a,indent=2)+'\n');print(json.dumps({k:v for k,v in a.items() if k not in ('skip','failures')},indent=2))
