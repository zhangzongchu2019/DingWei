from pathlib import Path
import subprocess,sys,json
E=Path(__file__).resolve().parent
for n in ['pg-full-changed-and-dependents','related-race-count3','canonical','strict']:assert (E/(n+'.RUN.json')).exists(),n
subprocess.run([sys.executable,str(E/'run.py'),'same-probes-before','before','go','test','-json','-p=1','-count=1','-run','TestLiteExt|TestL03ExternalRoutesRequireBoth','./cmd/workpulse','./internal/m8'],check=True)
j=json.loads((E/'same-probes-before.RUN.json').read_text());log=(E/'same-probes-before.log').read_text();assert j['rc']==1 and '[build failed]'not in log
passed=[]
for line in log.splitlines():
 try: event=json.loads(line)
 except ValueError: continue
 if event.get('Action')=='pass' and event.get('Test','').endswith('/enabled'):passed.append(event['Test'])
assert len(passed)==2,passed
for m in ['LITE_EXT_DEFAULT_OFF_MAIN_ROUTE_TABLE','LITE_EXT_FAILED_ASSEMBLY_ROUTES_ZERO','LITE_EXT_PARTIAL_ASSEMBLY_ROUTES_ZERO']:assert m in log,m
subprocess.run([sys.executable,str(E/'mutations.py')],check=True)
extra={'NODE_PATH':'/tmp/coder-view-idle-h2-tls/node_modules','PLAYWRIGHT_BROWSERS_PATH':'/home/dev/.cache/ms-playwright','PW_WEBKIT_EXECUTABLE':'/tmp/coder-view-idle-h2-tls/webkit266-tls-run.sh'}
for engine,args in [('chromium',[]),('webkit',['--webkit'])]:
 label='browser-'+engine;(E/(label+'.extra.json')).write_text(json.dumps(extra))
 subprocess.run([sys.executable,str(E/'run.py'),label,'target','node','view-service/lite-external-console-regression.js',*args],check=True)
 assert json.loads((E/(label+'.RUN.json')).read_text())['rc']==0,label
subprocess.run([sys.executable,str(E/'run.py'),'o-inc01-source','target','python3','docs/reviews/lite-helper-l02-20261204/F-L02-EVID-01-VALIDATION/VERIFY.py'],check=True)
assert json.loads((E/'o-inc01-source.RUN.json').read_text())['rc']==0
print('ORIGINAL_RED_NINE_KNIVES_BROWSER_TWO_COMPLETE',flush=True)
