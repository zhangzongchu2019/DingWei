"""Git-only immutable source coordinates and numbered relevant excerpts."""
import json,subprocess
from pathlib import Path
root=Path(__file__).resolve().parents[3];p=Path(__file__).parent/'evidence';p.mkdir(exist_ok=True)
def git(*args):return subprocess.check_output(['git',*args],cwd=root,text=True)
refs=['eb1d47a6','81b52f2f','12cc1df950','f4d9e04b5','4f35f5b42','a9ad1ef54','2e6a1df5d','2985ef7c3','627dc70cc','3391e7d61','1702b051a','18f0b0e7c','965fdd5d9','4b79ff024','18ed77b1e'];out={}
for ref in refs:
 c=git('rev-parse',ref).strip();out[ref]={'commit':c,'tree':git('rev-parse',c+'^{tree}').strip(),'renderer_blob':git('rev-parse',c+':view-service/renderer-canary-sse.html').strip()}
(p/'SOURCE.json').write_text(json.dumps(out,indent=2)+'\n')
chunks=[]
for ref,path,ranges in [('81b52f2f','view-service/renderer-canary-sse.html',[(45,65),(289,298),(880,901),(5576,5645),(5680,5780),(2802,2813)]),('eb1d47a6','view-service/renderer-canary-sse.html',[(49,63),(5660,5685)]),('965fdd5d9','view-service/renderer-canary-sse.html',[(5608,5656),(5695,5747),(5770,5858)]),('81b52f2f','internal/m8/console_auth.go',[(349,371),(688,708)]),('81b52f2f','internal/m8/terminal.go',[(286,360),(610,625),(683,709)])]:
 lines=git('show',ref+':'+path).splitlines();chunks.append('\n'+ref+' '+path+'\n')
 for a,b in ranges:chunks.append('\n'.join(f'{n}: {lines[n-1]}' for n in range(a,min(b,len(lines))+1))+'\n')
(p/'SOURCE-LINES.txt').write_text(''.join(chunks))
