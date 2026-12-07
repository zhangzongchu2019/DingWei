#!/usr/bin/env python3
"""本机隔离PTY/tmux的基线配对延迟；无账号/Hub/外部网络。"""
import ast,json,os,statistics,subprocess,sys,tempfile,textwrap,time
from pathlib import Path
from unittest.mock import patch
root=Path(__file__).resolve().parents[1]
sys.path.insert(0,str(root/'tools/sessionhelper'))
from sessionhelper.cli import CLIAdapter
from sessionhelper.config import Config
BASE='edb83a8345e4599caf938b65c36b38e453fdd9fd'
source=subprocess.check_output(['git','show',BASE+':tools/sessionhelper/sessionhelper/cli.py'],cwd=root,text=True)
cls=next(n for n in ast.parse(source).body if isinstance(n,ast.ClassDef) and n.name=='CLIAdapter')
fn=next(n for n in cls.body if isinstance(n,ast.FunctionDef) and n.name=='inject_text')
ns={'time':time};exec(textwrap.dedent(ast.get_source_segment(source,fn)),ns);baseline=ns['inject_text']
out=Path(sys.argv[1]);out.mkdir(parents=True,exist_ok=True)
rows=[]
def percent(v,p):return sorted(v)[max(0,int(len(v)*p+.999999)-1)]
for mode in ('pty','tmux'):
 with tempfile.TemporaryDirectory(prefix='is-lat-') as tmp:
  d=Path(tmp);(d/'sock').mkdir(mode=0o700)
  program=d/'echo.py';program.write_text("import sys\nsys.stdout.write('> ');sys.stdout.flush()\nfor line in sys.stdin:\n sys.stdout.write('> ');sys.stdout.flush()\n")
  env={k:v for k,v in os.environ.items() if not k.startswith(('SH_','DINGWEI_'))}
  env.update(HOME=tmp,TMUX_TMPDIR=str(d/'sock'),WP_DB_PATH=str(d/'main.db'),WP_ADDR='127.0.0.1:0',WP_INTERNAL_ADDR='127.0.0.1:0')
  with patch.dict(os.environ,env,clear=True):
   a=CLIAdapter(Config(session_name='latency',key_id='fixture-local',secret='fixture',cli_FFFK='claude',cli_FAKE03=mode,cli_FFA=[sys.executable,str(program)],cli_FFE=tmp,cli_FAKE0_0000000=4,cli_FAKE00_0000001=.1))
   try:
    assert a.start(),'IS_LATENCY_CLI_START'
    time.sleep(.4)
    a.injection_safety.connect()
    for active in (None,False):
     state='no-view' if active is None else 'empty-view'
     if active is not None:a.injection_safety.receive({'stage':'view_state','epoch':a.injection_safety.epoch,'active':False,'version':1})
     samples=[]
     for n in range(20):
      times={}
      for name,call in ((('baseline',baseline),('candidate',CLIAdapter.inject_text)) if n%2==0 else (('candidate',CLIAdapter.inject_text),('baseline',baseline))):
       end=time.monotonic()+1
       while a.input_safety_reason() and time.monotonic()<end:time.sleep(.01)
       assert a.input_safety_reason()=='','IS_LATENCY_EMPTY_INPUT'
       began=time.perf_counter();call(a,'LATENCY_FIXTURE');times[name]=(time.perf_counter()-began)*1000
       time.sleep(.025)
      samples.append(dict(round=n,**times,extra=times['candidate']-times['baseline']))
     assert a.injection_safety.events.empty(),'IS_LATENCY_NO_CONTROL_ROUNDTRIP'
     extra=[r['extra'] for r in samples]
     row={'mode':mode,'state':state,'n':len(samples),'extra_ms_p50':statistics.median(extra),'extra_ms_p95':percent(extra,.95),'baseline_ms_p50':statistics.median(r['baseline'] for r in samples),'candidate_ms_p50':statistics.median(r['candidate'] for r in samples),'samples':samples}
     rows.append(row);print(json.dumps({k:v for k,v in row.items() if k!='samples'}),flush=True)
   finally:
    a.stop()
    if mode=='tmux':subprocess.run(['tmux','kill-server'],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
result={'source':subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip(),'baseline':BASE,'baseline_method':'exact inject_text AST from frozen baseline; same adapter and isolated synthetic echo CLI, alternating order; existing 150ms settle retained','scope':'real local PTY/tmux synthetic CLI, not actual model response or production network','rows':rows}
(out/'RESULTS.json').write_text(json.dumps(result,indent=2)+'\n')
