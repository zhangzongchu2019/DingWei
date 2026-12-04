from pathlib import Path
import subprocess,json,datetime,os
R=Path('/tmp/wt-coder56-delivery-backlog-p2bc-20261203')
E=Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/p2bc-r2-followup-20261204')
assert (E/'ALL_GATES_DONE').exists() and (E/'POST_PG_DONE').exists()
env=json.loads((E/'env.json').read_text())
assert subprocess.check_output(['git','rev-parse','HEAD'],cwd=R,text=True).strip()==env['SOURCE_COMMIT']
assert subprocess.check_output(['git','status','--porcelain'],cwd=R)==b''
env['NODE_PATH']='/tmp/coder-mobile2-pw163/node_modules'
for k in ['PW_WEBKIT_EXECUTABLE','GIO_MODULE_DIR','GIO_EXTRA_MODULES','LD_LIBRARY_PATH','PLAYWRIGHT_SKIP_VALIDATE_HOST_REQUIREMENTS']:
    env.pop(k,None)
rows=[]
for name,script in [('native-console_pwa_webkit','view-service/console-pwa-regression.js'),('native-console_pwa_real_webkit','view-service/console-pwa-real-console-regression.js')]:
    cmd=['node',script,'--webkit'];start=datetime.datetime.now(datetime.timezone.utc).isoformat()
    print('START',name,start,flush=True)
    with (E/(name+'.log')).open('w')as f:
        rc=subprocess.call(cmd,cwd=R,env=env,stdout=f,stderr=subprocess.STDOUT)
    rows.append({'name':name,'source':env['SOURCE_COMMIT'],'cmd':cmd,'rc':rc,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat(),'NODE_PATH':env['NODE_PATH'],'custom_executable_override':False,'custom_library_override':False})
    (E/'native-webkit-results.json').write_text(json.dumps(rows,indent=2)+'\n')
    print('END',name,rc,flush=True)
(E/'NATIVE_WEBKIT_DONE').write_text(datetime.datetime.now(datetime.timezone.utc).isoformat()+'\n')
