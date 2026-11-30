import subprocess,datetime,json,hashlib,re
from pathlib import Path
root=Path.cwd();out=Path('/tmp/menu-groups-gates/knives-inner');out.mkdir(parents=True,exist_ok=True);source=(root/'internal/m8/console_auth.go').read_bytes();records=[]
for engine in ['chromium','webkit']:
 for kind,mutation in [('baseline',''),('mutant-dissolved','dissolved'),('mutant-expired','expired'),('mutant-filter','filter'),('restored','')]:
  cmd=['node','view-service/console-temp-group-menu-regression.js']+(['--webkit']if engine=='webkit'else[])+(['--mutate='+mutation]if mutation else[])
  start=datetime.datetime.now(datetime.timezone.utc).isoformat();p=subprocess.run(cmd,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
  name=engine+'-'+kind;(out/(name+'.log')).write_text(p.stdout);row={'engine':engine,'kind':kind,'mutation':mutation,'command':cmd,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat(),'rc':p.returncode,'business_red':'HG01 MENU_INACTIVE_VISIBLE'in p.stdout,'assertion_failure':'AssertionError'in p.stdout,'raw_sha256':hashlib.sha256(p.stdout.encode()).hexdigest()};records.append(row);(out/'RESULTS.json').write_text(json.dumps(records,indent=2)+'\n')
  assert p.returncode==1 and row['business_red']and row['assertion_failure'] if mutation else p.returncode==0,(row,p.stdout)
  print(name,p.returncode,flush=True)
assert(root/'internal/m8/console_auth.go').read_bytes()==source
