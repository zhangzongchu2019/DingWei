#!/usr/bin/env python3
"""Add a test overlay to the immutable old C worktree; no production file edits."""
import argparse,json,pathlib,subprocess,sys
p=argparse.ArgumentParser();p.add_argument('--baseline',type=pathlib.Path,required=True);p.add_argument('--env',type=pathlib.Path,required=True);p.add_argument('--output',type=pathlib.Path,required=True);a=p.parse_args()
base=a.baseline.resolve();source='5c64fdb5a602bef8fd6b9e1af605bedf5c3c43c7'
if subprocess.check_output(['git','rev-parse','HEAD'],cwd=base,text=True).strip()!=source:raise SystemExit('exact immutable C checkout required')
a.output.mkdir(parents=True,exist_ok=True)
rel='internal/m8/agent_ws_test.go';old=subprocess.check_output(['git','show',source+':'+rel],cwd=base,text=True)
if old.count('import (')!=1:raise SystemExit('fixture import target drift')
extra=pathlib.Path(__file__).with_name('old-c-fallback.go.txt').read_text();extra=extra[extra.index('func TestFrozenC'):]
imports=''.join('\n "github.com/zhangzongchu2019/dingwei/internal/'+n+'"' for n in ('bus','model','store'))
file=a.output/'old-c-agent-ws-with-probe.go';file.write_text(old.replace('import (','import ('+imports,1)+'\n'+extra)
overlay=a.output/'overlay.json';overlay.write_text(json.dumps({'Replace':{str(base/rel):str(file.resolve())}}))
e=json.load(a.env.open());cmd=['go','test','-overlay='+str(overlay.resolve()),'./internal/m8','-run','^TestFrozenCOldHubAcceptsNewFalseFallbackAsLegacyOneShot$','-count=30','-v','-timeout=3m']
with (a.output/'run.log').open('w') as f:r=subprocess.run(cmd,cwd=base,env=e,stdout=f,stderr=subprocess.STDOUT)
(a.output/'metadata.json').write_text(json.dumps({'source':source,'command':cmd,'rc':r.returncode,'production_source_replaced':False,'original_test_fixtures_preserved':True},indent=2)+'\n');print('old C compatibility rc',r.returncode);sys.exit(r.returncode)
