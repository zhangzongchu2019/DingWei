import subprocess,json
from pathlib import Path
rows=[]
for engine,args in [('chromium',[]),('webkit',['--webkit'])]:
 for knife in ['dissolved-hint','dissolved-reason','expiry-criterion','temp-refresh-apply','dissolved-priority']:
  label='knife-'+engine+'-'+knife
  result=subprocess.run(['python3','/tmp/r68v2-run.py','rework',label,'node','view-service/console-hide-dissolved-regression.js',*args,'--mutate='+knife])
  log=(Path('/tmp/r68v2-gates/rework')/label/'raw.log').read_text()
  fails=[line for line in log.splitlines() if line.startswith('FAIL HD')]
  assert result.returncode==2 and fails,(label,result.returncode,log)
  if knife=='dissolved-priority':assert any('FAIL HD7' in x and 'override stale online' in x for x in fails)
  rows.append({'engine':engine,'knife':knife,'rc':result.returncode,'business_failures':fails})
 for suffix in ['restored']:
  result=subprocess.run(['python3','/tmp/r68v2-run.py','rework',suffix+'-'+engine,'node','view-service/console-hide-dissolved-regression.js',*args]);assert result.returncode==0
Path('/tmp/r68v2-gates/rework/BROWSER-KNIVES.json').write_text(json.dumps(rows,indent=2)+'\n')
