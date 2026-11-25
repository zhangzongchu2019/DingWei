import argparse,datetime,json,os,pathlib,subprocess
p=argparse.ArgumentParser();p.add_argument('--root',required=True);p.add_argument('--env',required=True);p.add_argument('--output',required=True);p.add_argument('--only',nargs='*');p.add_argument('--python310',default='/tmp/coder-real-py310-review-venv/bin/python');p.add_argument('--python312',default='/tmp/coder-0232-locked-venv/bin/python3');a=p.parse_args()
root=pathlib.Path(a.root);out=pathlib.Path(a.output);out.mkdir(parents=True,exist_ok=True)
env=json.loads(pathlib.Path(a.env).read_text());env['HOME']=str(out/'home');pathlib.Path(env['HOME']).mkdir(mode=0o700,exist_ok=True);env['PYTHONPATH']=str(root/'tools/sessionhelper')
assert not subprocess.check_output(['git','status','--porcelain'],cwd=root,text=True),'use clean disposable worktree'
G=['go','test','-json','-count=1','./internal/m8','-run','^TestExternalTarget']
P=['-m','unittest','discover','-s','tools/sessionhelper/tests','-p','test_outbound_receipt.py','-v']
Q=['-m','unittest','discover','-s','tools/sessionhelper/tests','-p','test_outbound_queue.py','-v']
def case(name):return ['-m','unittest','-v','tools.sessionhelper.tests.test_outbound_queue.ExternalSendCompatibilityTest.'+name]
cases=[
('directory','internal/m8/outbound_receipt.go','for _, candidate := range candidates {','for _, candidate := range candidates {\nif string(candidate.Agent.Origin)=="external" {continue}',G,'EXT_TARGET_DIRECTORY'),
('recovery-target','internal/m8/outbound_recovery.go','if target.State != identity.AgentActive ||','if target.Origin == identity.OriginExternal || target.State != identity.AgentActive ||',G,'EXT_TARGET_OLD_HONEST_UNKNOWN'),
('stable-route','internal/m8/outbound_recovery.go','_, e = h.routeExternalSeatTarget(ctx, AgentKeyID(target.OwnerLC), target.NameLC(), target, env)','env.To = sessionAddress(target.NameLC(), AgentKeyID(target.OwnerLC)); e = h.RouteEnvelope(ctx, env)',G,'EXT_TARGET_CHECK_ONE'),
('consent','internal/m8/outbound_recovery.go','if !allowed {\n\t\treply("rejected", "permission_denied", "")','if false && !allowed {\n\t\treply("rejected", "permission_denied", "")',G,'EXT_TARGET_UNAUTHORIZED_SEND'),
('target-name','internal/m8/outbound_recovery.go',' || !strings.EqualFold(addr.SessionName, target.NameLC()+"."+user.ShortNameLC())',' || false && !strings.EqualFold(addr.SessionName, target.NameLC()+"."+user.ShortNameLC())',G,'EXT_TARGET_STABLE_NAME'),
('receipt','tools/sessionhelper/sessionhelper/outbound_receipt.py',"re.fullmatch(r'dw-(?:dlv_[0-9a-f]{32}|ext_[0-9a-f]{64})',meta['delivery_id'])","re.fullmatch(r'dw-dlv_[0-9a-f]{32}',meta['delivery_id'])",P,'EXT_TARGET_RECEIPT_CONFIRMATION'),
('query','tools/sessionhelper/sessionhelper/outbound_receipt.py',"re.fullmatch(r'dw-(?:dlv_[0-9a-f]{32}|ext_[0-9a-f]{64})', delivery_id)","re.fullmatch(r'dw-dlv_[0-9a-f]{32}', delivery_id)",P,'EXT_TARGET_QUERY_ID'),
('caller','tools/sessionhelper/sessionhelper/send_dingwei.py',"re.fullmatch(r'dw-(?:dlv_[0-9a-f]{32}|ext_[0-9a-f]{64})',out['delivery_id'])","re.fullmatch(r'dw-dlv_[0-9a-f]{32}',out['delivery_id'])",P,'EXT_TARGET_CALLER_CONFIRM'),
('caller-cli','tools/sessionhelper/sessionhelper/send_dingwei.py',"re.fullmatch(r'dw-(?:dlv_[0-9a-f]{32}|ext_[0-9a-f]{64})',out['delivery_id'])","re.fullmatch(r'dw-dlv_[0-9a-f]{32}',out['delivery_id'])",G,'EXT_TARGET_CLI_CONFIRM'),
('agent-protocol','internal/m8/external_send.go','agentRecovery && !requested {','agentRecovery && !requested && false {',G,'EXT_TARGET_B_PREFIX_SCOPE'),
('helper-agent-syntax','tools/sessionhelper/sessionhelper/outbound_queue.py','if len(parts)<=2 and re.fullmatch','if False and len(parts)<=2 and re.fullmatch',Q,'EXT_TARGET_HELPER_PREFIX_SCOPE'),
('three-part-only','tools/sessionhelper/sessionhelper/outbound_queue.py','len(parts)!=3 or not re.fullmatch','len(parts) not in (2,3) or not re.fullmatch',Q,'EXT_TARGET_THREE_PART_ONLY'),
('feishu-three-route','tools/sessionhelper/sessionhelper/outbound_queue.py','            return True\n        if len(parts)>2:', '            return False\n        if len(parts)>2:',case('test_explicit_personal_group_three_part_addresses_write_once'),'EXT_TARGET_FEISHU_THREE_ROUTES'),
('malformed-three','tools/sessionhelper/sessionhelper/outbound_queue.py',"not re.fullmatch(r'(?:ou|oc)_[A-Za-z0-9_-]+',parts[0])","not re.fullmatch(r'(?:ou|oc)_[A-Za-z0-9_.-]+',parts[0])",case('test_static_unsupported_shapes_are_not_retryable'),'EXT_TARGET_MALFORMED_THREE'),
('helper-prefix-consent','tools/sessionhelper/sessionhelper/outbound_queue.py',"            if not sender or not binding: raise QueueRejected('target_identity_unavailable', True)","            binding = binding or db.execute('SELECT * FROM outbound_target LIMIT 1').fetchone()\n            if not sender or not binding: raise QueueRejected('target_identity_unavailable', True)",case('test_prefixed_agent_full_names_use_only_authorized_stable_directory'),'EXT_TARGET_PREFIX_UNAUTHORIZED_DIRECTORY'),
('strict-id','tools/sessionhelper/sessionhelper/outbound_receipt.py',"re.fullmatch(r'dw-(?:dlv_[0-9a-f]{32}|ext_[0-9a-f]{64})',meta['delivery_id'])","re.fullmatch(r'dw-(?:dlv_[0-9a-f]{32}|ext_.+)',meta['delivery_id'])",P,'OutboundReceiptError not raised'),
]
# A misspelled mutation target is an error, never a silently green knife.
def replace(text,needle,new):
 n=text.count(needle)
 if n!=1:raise ValueError('mutation target count='+str(n))
 return text.replace(needle,new)
try:replace('fixture','does-not-exist','cut')
except ValueError:pass
else:raise AssertionError('missing target self-check failed')
if a.only:
 cases=[c for c in cases if c[0] in a.only]
 assert len(cases)==len(set(a.only)), 'unknown or repeated knife name'
rows=[]
def run(name,cmd):
 start=datetime.datetime.now(datetime.timezone.utc).isoformat()
 with (out/(name+'.log')).open('w') as f:r=subprocess.run(cmd,cwd=root,env=env,stdout=f,stderr=subprocess.STDOUT,timeout=300)
 return {'rc':r.returncode,'start_utc':start,'command':cmd,'log':name+'.log'}
for name,path,needle,new,cmd,sentence in cases:
 f=root/path;before=f.read_text();after=replace(before,needle,new)
 for runtime in (['312','310'] if cmd[0]=='-m' else ['go']):
  actual=([(a.python312 if runtime=='312' else a.python310)]+cmd if cmd[0]=='-m' else cmd)
  try:
   f.write_text(after);red=run(name+'-'+runtime+'-red',actual)
  finally:f.write_text(before)
  green=run(name+'-'+runtime+'-restored',actual)
  redtext=(out/red['log']).read_text()
  row={'knife':name,'runtime':runtime,'target_count':1,'expected_red':sentence,'red':red,'restored':green,'red_sentence_present':sentence in redtext}
  rows.append(row);(out/'matrix.json').write_text(json.dumps({'source':subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip(),'missing_target_selfcheck':True,'rows':rows},indent=2)+'\n')
  assert red['rc']!=0 and sentence in redtext and green['rc']==0,row
print(json.dumps({'knives':len(cases),'red_runs':len(rows),'restored_green':len(rows)}))
