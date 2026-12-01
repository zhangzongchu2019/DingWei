import os,sys,tempfile,time,subprocess,json
from pathlib import Path
root=Path(tempfile.mkdtemp(prefix='is-cdx-draft-'));work=root/'w';work.mkdir();sock=root/'s';sock.mkdir(mode=0o700);home=root/'cdx';home.mkdir()
env={'HOME':str(root),'CODEX_HOME':str(home),'TMUX_TMPDIR':str(sock),'PATH':'/usr/local/bin:/usr/bin:/bin','TERM':'xterm-256color','LANG':'C.UTF-8','FIXTURE_API_KEY':'synthetic-loopback-only','BROWSER':'/bin/false'}
(home/'config.toml').write_text('model="fixture-model"\nmodel_provider="fixture"\ncli_auth_credentials_store="file"\n[model_providers.fixture]\nname="Local fixture"\nbase_url="http://127.0.0.1:9/v1"\nwire_api="responses"\nrequires_openai_auth=false\nenv_key="FIXTURE_API_KEY"\n[projects.'+json.dumps(str(work))+']\ntrust_level="trusted"\n')
os.environ.clear();os.environ.update(env)
sys.path.insert(0,'/tmp/wt-coder-inject-safety-fix-20261201/tools/sessionhelper')
from sessionhelper.cli import CLIAdapter
from sessionhelper.config import Config
from sessionhelper.injection_safety import InjectionHeld
a=CLIAdapter(Config(session_name='draft-only',key_id='fixture-local',secret='fixture',cli_name='codex',cli_launch='tmux',cli_cmd=['/home/dev/.local/bin/codex'],cli_cwd=str(work),cli_ready_timeout=8,cli_settle_seconds=.3))
try:
 a.start();time.sleep(2)
 prior_status=subprocess.check_output(['tmux','show-options','-v','-t',a.tmux_session,'status-right'],text=True)
 a.safety_pending=2
 raw=subprocess.check_output(['tmux','capture-pane','-p','-e','-t',a.tmux_session],text=True)
 (root/'empty.txt').write_text(raw);print('ROOT',root);print('EMPTY_REASON',a.input_safety_reason());print('EMPTY',repr(raw[-1300:]));print('CURSOR',subprocess.check_output(['tmux','display-message','-p','-t',a.tmux_session,'#{cursor_x}:#{cursor_y}'],text=True))
 subprocess.run(['tmux','send-keys','-t',a.tmux_session,'-l','HUMAN_DRAFT_ONLY'],check=True);time.sleep(.3)
 end=time.monotonic()+5
 while time.monotonic()<end and a.input_safety_reason()!='draft':time.sleep(.1)
 print('DRAFT_REASON',a.input_safety_reason())
 assert a.input_safety_reason()=='draft','IS_REAL_STATUS_DRAFT'
 try:a.inject_text('DELIVERY_MUST_NOT_SEND')
 except InjectionHeld:print('HELD')
 wait_start=time.monotonic();deadline=wait_start+70
 while time.monotonic()<deadline:
  assert not a.is_idle(),'IS_REAL_STATUS_NO_FORCE'
  time.sleep(.5)
  status_now=subprocess.check_output(['tmux','show-options','-v','-t',a.tmux_session,'status-right'],text=True)
  if '等待超时' in status_now:break
 elapsed=time.monotonic()-wait_start
 print('ACTUAL_WAIT_SECONDS',round(elapsed,3))
 status=subprocess.check_output(['tmux','show-options','-v','-t',a.tmux_session,'status-right'],text=True)
 assert '2' in status and '等待超时' in status,'IS_REAL_TMUX_TIMEOUT_STATUS'
 assert 'DELIVERY_MUST_NOT_SEND' not in a.capture_tmux(),'IS_REAL_TMUX_TIMEOUT_NO_INJECTION'
 a.set_safety_pending(0)
 restored=subprocess.check_output(['tmux','show-options','-v','-t',a.tmux_session,'status-right'],text=True)==prior_status
 assert restored,'IS_REAL_TMUX_STATUS_RESTORED'
 print('PASS real tmux 60s threshold + 5s status refresh wait, pending=2, timeout reminder, zero injection, original status restored')
finally:a.stop();subprocess.run(['tmux','kill-server'],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
