from pathlib import Path
import subprocess,json,shutil
r=Path('/tmp/wt-coder-selfhost-send-sock-cuts-20261201');g=Path('/tmp/selfhost-send-sock-gates-20261201/fast');source=subprocess.check_output(['git','rev-parse','HEAD'],cwd=r,text=True).strip()
for n in ['focused-release','strict-release']:
 m=json.loads((g/n/'RUN.json').read_text());assert m['rc']==0 and not m['dirty'] and not m['status_after']
cases=[
 ('export','tools/sessionhelper/sessionhelper/app.py','os.environ.update(SH_MCP_IPC_SOCK=endpoint, DINGWEI_MCP_IPC_SOCK=endpoint,','os.environ.update(DINGWEI_MCP_IPC_SOCK=endpoint,','test_selfhost_real_helper_cli_send','SOCK_ENV'),
 ('discovery','tools/sessionhelper/sessionhelper/send_dingwei.py','address=discovery.resolve(_IPC_ENV)','address=""','test_container_real_helper_cli_send','SOCK_DISCOVERY_BUSINESS'),
 ('ancestor','tools/sessionhelper/sessionhelper/ipc_discovery.py',"if ancestors.get(item['helper_pid'])!=item.get('helper_start'):continue","if item['helper_pid'] in ancestors and ancestors.get(item['helper_pid'])!=item.get('helper_start'):continue",'test_discovery_private_record_and_stale_or_other_process_rejected','SOCK_FOREIGN'),
 ('private-mode','tools/sessionhelper/sessionhelper/ipc_discovery.py',' or info.st_mode&0o077','', 'test_discovery_private_record_and_stale_or_other_process_rejected','SOCK_STALE_OR_PRIVATE'),
 ('unique','tools/sessionhelper/sessionhelper/ipc_discovery.py','if len(matches)==1:return matches[0]','if matches:return matches[0]','test_ambiguous_and_symlink_records_do_not_pick_a_seat','EndpointUnavailable not raised'),
 ('symlink','tools/sessionhelper/sessionhelper/ipc_discovery.py',"getattr(os,'O_NOFOLLOW',0)",'0','test_ambiguous_and_symlink_records_do_not_pick_a_seat','EndpointUnavailable not raised'),
 ('tmux','tools/sessionhelper/sessionhelper/cli.py','command = ["env", *ipc_env, *self.command]','command = self.command','test_tmux_command_carries_only_endpoint_settings','SOCK_TMUX'),
 ('help','tools/sessionhelper/sessionhelper/send_dingwei.py',"if isinstance(resp.get('error'),str) and resp['error'].startswith('IPC socket unavailable;'):print(resp['error'],file=sys.stderr)","if False:print('disabled',file=sys.stderr)",'test_send_missing_socket_prints_help_and_keeps_unknown','SOCK_HELP')]
results=[]
for label,name,old,new,test,marker in cases:
 assert not subprocess.check_output(['git','status','--porcelain'],cwd=r)
 p=r/name;original=p.read_bytes();s=original.decode();assert s.count(old)==1,(label,s.count(old));p.write_text(s.replace(old,new)+'\n# controlled mutation '+label+'\n')
 try:
  dest=g/('cut-release-'+label);dest.mkdir(parents=True,exist_ok=True);(dest/'mutant-source.py').write_bytes(p.read_bytes())
  cmd=['python3','/tmp/selfhost-send-sock-cuts-run.py','fast','cut-release-'+label,'/tmp/coder-0232-locked-venv/bin/python3','-m','unittest','-v','test_selfhost_send_sock.SelfhostSendSocket.'+test]
  run=subprocess.run(cmd,cwd=r,capture_output=True,text=True);raw=(dest/'raw.log').read_text();valid=run.returncode==1 and 'FAIL:' in raw and marker in raw and 'SyntaxError' not in raw and 'ImportError' not in raw
  results.append({'cut':label,'test':test,'marker':marker,'rc':run.returncode,'valid':valid,'source':source});print(json.dumps(results[-1]),flush=True)
 finally:p.write_bytes(original)
(g/'MUTATION-RELEASE-MATRIX.json').write_text(json.dumps(results,indent=2)+'\n');assert all(x['valid'] for x in results),'invalid cut preserved; inspect'
