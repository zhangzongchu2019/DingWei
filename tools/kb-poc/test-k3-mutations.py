#!/usr/bin/env python3
"""Go overlays only: three K3 safeguards must fail browser business assertions."""
import argparse,json,os,pathlib,subprocess,tempfile,shutil
ROOT=pathlib.Path(__file__).resolve().parents[2]
CUTS=(('K3-XSS','func escaped(value string) any { return value }','func escaped(value string) any { return template.HTML(value) }','K3_XSS_ESCAPE'),('K3-CACHE','w.Header().Set("Cache-Control", "no-store")','// mutation: omit no-store','K3_NO_STORE'),('K3-READONLY','if r.Method != http.MethodGet && r.Method != http.MethodHead {','if false {','K3_READONLY'))
def main():
 p=argparse.ArgumentParser();p.add_argument('--out',required=True,type=pathlib.Path);a=p.parse_args();a.out.mkdir(parents=True,exist_ok=True);rows=[]
 source=ROOT/'internal/kbpocdemo/server.go';original=source.read_text();private=pathlib.Path(tempfile.mkdtemp(prefix='k3-cut-'))
 def run(target,overlay=None):
  target.mkdir(parents=True,exist_ok=True);env=dict(os.environ);env.pop('K3_GO_OVERLAY',None)
  if overlay:env['K3_GO_OVERLAY']=str(overlay)
  with (target/'raw.log').open('w') as log:r=subprocess.run(['node',str(ROOT/'tools/kb-poc/k3-browser-regression.js'),'--evidence='+str(target.resolve())],cwd=ROOT,env=env,stdout=log,stderr=subprocess.STDOUT)
  return r.returncode,json.loads((target/'RESULT.json').read_text()) if (target/'RESULT.json').exists() else {}
 try:
  base,_=run(a.out/'baseline');assert base==0,'baseline browser must pass'
  for name,before,after,assertion in CUTS:
   assert original.count(before)==1,'mutation anchor changed: '+name
   mutant=private/(name+'.go');mutant.write_text(original.replace(before,after));overlay=private/(name+'.json');overlay.write_text(json.dumps({'Replace':{str(source):str(mutant)}}))
   rc,result=run(a.out/name/'mutant',overlay)
   failed=[x['name'] for x in result.get('checks',[]) if not x['pass']]
   assert rc==1 and failed==[assertion],f'{name}: not exactly a business assertion failure: {rc} {failed}'
   restore,_=run(a.out/name/'restore');assert restore==0,'restore must pass'
   rows.append({'knife':name,'baseline_rc':base,'mutant_rc':rc,'failed_assertions':failed,'restore_rc':restore})
 finally:
  assert source.read_text()==original,'source changed during overlay'
  shutil.rmtree(private)
  (a.out/'RESULT.json').write_text(json.dumps(rows,indent=2)+'\n')
 print(json.dumps(rows));return 0
if __name__=='__main__':raise SystemExit(main())
