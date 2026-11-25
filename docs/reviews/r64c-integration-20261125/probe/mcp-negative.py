from pathlib import Path
import subprocess,json
import sys
R=Path(sys.argv[1]).resolve();C=Path(sys.argv[2]).resolve();E=json.loads(Path(sys.argv[3]).read_text());G=Path(sys.argv[4]).resolve();G.mkdir(parents=True,exist_ok=True);E['DW_DESKTOP_INTEGRATION_PYTHON']='/tmp/coder-0232-locked-venv/bin/python3';probe=R/'tests/pilot-project-context/local_context_roundtrip.py';old=probe.read_bytes();helper=R/'tools/sessionhelper/sessionhelper/__init__.py';b=helper.read_bytes();matrix=[]
cmd=['go','test','-json','./internal/m8','-run','^TestProjectContextAcrossRealHTTPHelperIPCMCP$','-count=1']
try:
 probe.write_bytes((C/'tests/pilot-project-context/local_context_roundtrip.py').read_bytes())
 for mode in ['positive','wrong-helper-version','restore']:
  if mode=='wrong-helper-version':assert b.count(b'__version__ = "0.2.3.45"')==1;helper.write_bytes(b.replace(b'__version__ = "0.2.3.45"',b'__version__ = "0.2.3.46"'))
  else:helper.write_bytes(b)
  p=subprocess.run(cmd,cwd=R,env=E,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT);(G/('mcp-negative-'+mode+'.log')).write_text(p.stdout)
  if mode=='wrong-helper-version':assert p.returncode!=0 and 'PC_REAL_MCP_VERSION_DRIFT'in p.stdout
  else:assert p.returncode==0,p.stdout[-3000:]
  matrix.append({'mode':mode,'rc':p.returncode,'cmd':cmd,'probe_source':'21952da1ea9401c0ff8697dda4a2870953170fe9','isolated_checkout_source':subprocess.check_output(['git','rev-parse','HEAD'],cwd=R,text=True).strip()})
finally:probe.write_bytes(old);helper.write_bytes(b)
(G/'MCP-NEGATIVE.json').write_text(json.dumps(matrix,indent=2)+'\n');print(json.dumps(matrix));assert not subprocess.check_output(['git','status','--porcelain'],cwd=R).strip()
