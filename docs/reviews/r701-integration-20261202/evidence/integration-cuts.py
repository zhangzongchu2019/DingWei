from pathlib import Path
import subprocess,json
w=Path('/tmp/wt-coder56-r701-trial-20261202');out=Path('/tmp/r701-integration-evidence-20261202');results=[]
cases=[('remove-legacy-receipt-fix','tools/sessionhelper/sessionhelper/app.py',None,None,['go','test','-json','-count=1','-p','1','-timeout=15m','-run','^TestGroupReplyMCP$','./internal/m8'],'group_reply_test.go:119: actual MCP send failed'),('restore-15m-generator','internal/m8/console_feishu_contacts.go','now.Add(identity.ContactInviteTTL)','now.Add(15 * time.Minute)',['go','test','-json','-count=1','-p','1','-timeout=15m','-run','^TestContactInviteConsoleOneHourAndRobotPG$','./internal/m8'],'CCTTL_CONSOLE_EXACT_60')]
for label,name,old,new,cmd,marker in cases:
 p=w/name;s=p.read_bytes()
 try:
  if old is None:p.write_bytes(subprocess.check_output(['git','show','74bd0fbf08bdbfb7a8ab0f4f8d5832af772a52ec:'+name],cwd=w))
  else:
   assert s.decode().count(old)==1;p.write_text(s.decode().replace(old,new))
  r=subprocess.run(['python3','/tmp/r701-run.py','mutations',label,*cmd]);raw=(out/'gates/mutations'/label/'raw.log').read_text();assert r.returncode==1 and marker in raw,(label,r.returncode,raw[-1600:])
  events=[]
  for l in raw.splitlines():
   try:events.append(json.loads(l))
   except ValueError:pass
  assert any(e.get('Action')=='fail' and e.get('Test') for e in events) and '[build failed]' not in raw
  results.append(dict(label=label,rc=1,business_assertion=marker));print('BUSINESS_RED',label,flush=True)
 finally:p.write_bytes(s)
 assert not subprocess.check_output(['git','status','--porcelain'],cwd=w)
(out/'MUTATIONS.json').write_text(json.dumps(results,ensure_ascii=False,indent=2)+'\n');print('ALL_RESTORED_CLEAN')
