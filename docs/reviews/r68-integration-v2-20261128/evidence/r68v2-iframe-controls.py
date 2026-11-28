from pathlib import Path
import subprocess,json
rows=[]
for i in range(1,11):
 label='iframe-repeat-'+str(i).zfill(2)
 r=subprocess.run(['python3','/tmp/r68v2-run.py','base',label,'node','view-service/renderer-in-console-iframe-regression.js'],stdout=subprocess.DEVNULL)
 p=Path('/tmp/r68v2-gates/base')/label
 text=(p/'raw.log').read_text();rows.append({'round':i,'rc':r.returncode,'red_lines':[s for s in text.splitlines() if '🔴 iframe-' in s]})
Path('/tmp/r68v2-gates/base/IFRAME-REPEATS.json').write_text(json.dumps(rows,ensure_ascii=False,indent=2)+'\n');print(json.dumps(rows,ensure_ascii=False))
