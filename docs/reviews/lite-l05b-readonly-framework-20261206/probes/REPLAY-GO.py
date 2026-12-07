from pathlib import Path
import subprocess,json,sys
import argparse,os
ap=argparse.ArgumentParser();ap.add_argument('--repo',type=Path,required=True);ap.add_argument('--out',type=Path,required=True);args=ap.parse_args();S=args.repo.resolve();E=args.out.resolve();E.mkdir(parents=True,exist_ok=False);assert not subprocess.check_output(['git','status','--porcelain'],cwd=S);env=os.environ.copy();p=S/'internal/m8/external_console_auth.go';original=p.read_text();start=original.index('func (h *Hub) HandleExternalConsolePage');end=original.index('\nfunc (h *Hub) HandleExternalConsoleLogout',start);part=original[start:end];rows=[]
unsafe=part.replace('\t_ = externalConsolePage.Execute', '\tw.Header().Set("Content-Security-Policy", "default-src \'none\'; script-src \'unsafe-inline\'; form-action \'self\'; base-uri \'none\'; frame-ancestors \'none\'")\n\t_ = externalConsolePage.Execute');noguard=part.replace('if !ok {','if false && !ok {',1)
for name,new,want in [('unsafe-csp',unsafe,'L05B_ONLY_COMPILED_SCRIPT_HASH_ALLOWED'),('no-server-principal',noguard,'L05B_UNAUTHENTICATED_PAGE_CONTENT_ZERO'),('restored-page',part,'')]:
 try:
  p.write_text(original[:start]+new+original[end:]);result=subprocess.run(['go','test','-p=1','./internal/m8','-run','^TestL05B','-count=1','-v'],cwd=S,env=env,capture_output=True,text=True);raw=result.stdout+result.stderr;(E/(name+'.log')).write_text(raw);r={'rc':result.returncode};ok=r['rc']==1 and want in raw if want else r['rc']==0;rows.append({'name':name,'rc':r['rc'],'assertion':want,'valid':ok});(E/'GO-MUTANTS.json').write_text(json.dumps(rows,indent=2)+'\n');assert ok,raw
 finally:p.write_text(original)
