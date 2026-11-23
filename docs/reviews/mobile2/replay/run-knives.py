#!/usr/bin/env python3
"""Replay the registered mutations, preserving every business assertion.
Only fixture path resolution and stop-after-first-failure change in the temporary copy.
Supply the normal browser test environment; --webkit-executable is optional.
"""
from pathlib import Path
import argparse,hashlib,json,subprocess,tempfile
p=argparse.ArgumentParser();p.add_argument('--output',type=Path,required=True);p.add_argument('--webkit-executable');a=p.parse_args()
W=Path(__file__).resolve().parents[4];D=Path(__file__).resolve().parents[1]
cases=json.loads((D/'evidence/knives/summary.json').read_text());a.output.mkdir(parents=True,exist_ok=True)
s=(W/'view-service/console-mobile-regression.js').read_text().replace('__dirname',repr(str(W/'view-service'))).replace("require('./fixture-agents')",f"require('{W}/view-service/fixture-agents')")
s=s.replace('console.log(`  FAIL ${name}: ${error && error.message}`);','console.log(`  FAIL ${name}: ${error && error.message}`); if(MUTATION)throw error;')
assert 'if(MUTATION)throw error;' in s
with tempfile.TemporaryDirectory(prefix='mobile2-knives-') as t:
 script=Path(t)/'registered-suite.js';script.write_text(s);results=[]
 for c in cases:
  cmd=['node',str(script),'--mutate='+c['name']]
  if c['engine']=='webkit':
   cmd+=['--webkit']
   if a.webkit_executable:cmd+=['--webkit-executable='+a.webkit_executable]
  r=subprocess.run(cmd,cwd=W,stdout=subprocess.PIPE,stderr=subprocess.STDOUT);raw=r.stdout;name=c['engine']+'-'+c['name'];(a.output/(name+'.log')).write_bytes(raw)
  ok=r.returncode==1 and c['expected'] in raw.decode(errors='replace');results.append({'name':name,'rc':r.returncode,'expected':c['expected'],'business_red':ok,'sha256':hashlib.sha256(raw).hexdigest()});print(name,'BUSINESS_RED' if ok else 'INVALID',flush=True)
 (a.output/'summary.json').write_text(json.dumps(results,indent=2)+'\n')
raise SystemExit(0 if all(c['business_red'] for c in results) else 1)
