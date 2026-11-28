from pathlib import Path
import subprocess,json,hashlib
root=Path('/tmp/wt-coder-hide-knives-20261128');p1='internal/identity/httpapi/httpapi.go';p2='internal/identity/console_visibility.go';original={p:(root/p).read_bytes() for p in [p1,p2]}
mutations=[('hide-filter',p1,'if hidden[ag.ID] {','if false && hidden[ag.ID] {'),('expiry-criterion',p2,'AND (g.dissolved_at IS NOT NULL OR g.expires_at<=$2)','AND (g.dissolved_at IS NOT NULL OR g.expires_at<=$2 AND false)'),('regular-group-guard',p2,'\t\t  AND NOT EXISTS (SELECT 1 FROM np_group_member gm WHERE gm.agent_id=m.agent_id\n\t\t      AND NOT EXISTS (SELECT 1 FROM np_temp_group t WHERE t.code=gm.code))',''),('owner-scope',p2,'a.owner_lc=$1','a.owner_lc<>$1'),('boundary-exclusive',p2,'g.expires_at<=$2','g.expires_at<$2')];rows=[]
try:
 for name,p,a,b in mutations:
  data=original[p].decode();assert data.count(a)==1;(root/p).write_text(data.replace(a,b))
  label='go-'+name
  run=subprocess.run(['python3','/tmp/r68v2-run.py','knives',label,'go','test','-json','-count=1','-p','1','-timeout=15m','./internal/identity/','-run','TestDissolvedTempGroupOnlyAgentIDsPG|TestConsoleAgentsEndpointHidesDissolvedPG'])
  log=Path('/tmp/r68v2-gates/knives')/label/'raw.log';events=[]
  for line in log.read_text().splitlines():
   try:events.append(json.loads(line))
   except ValueError:pass
  fails=[x['Test'] for x in events if x.get('Action')=='fail' and x.get('Test')];assert run.returncode!=0 and fails,(name,run.returncode)
  rows.append({'knife':name,'rc':run.returncode,'business_failures':fails})
  for path,body in original.items():(root/path).write_bytes(body)
 result=subprocess.run(['python3','/tmp/r68v2-run.py','knives','go-restored','go','test','-json','-count=1','-p','1','-timeout=15m','./internal/identity/','-run','TestDissolvedTempGroupOnlyAgentIDsPG|TestConsoleAgentsEndpointHidesDissolvedPG']);assert result.returncode==0
finally:
 for path,body in original.items():(root/path).write_bytes(body)
Path('/tmp/r68v2-gates/knives/GO-KNIVES.json').write_text(json.dumps({'results':rows,'restored_sha256':{p:hashlib.sha256(b).hexdigest() for p,b in original.items()}},indent=2)+'\n')
