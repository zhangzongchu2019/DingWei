from pathlib import Path
import argparse,json,subprocess,os,hashlib
p=argparse.ArgumentParser();p.add_argument('--repo',type=Path,required=True);p.add_argument('--out',type=Path,required=True);a=p.parse_args();a.out.mkdir(parents=True,exist_ok=False);P=Path(__file__).parent;baseline=(a.repo/'internal/m8/assets/lite-readonly-view.js').read_text();cuts=json.loads((P/'CUTS.json').read_text());rows=[]
for name,old,new,want in [('normal','','','')]+cuts+[('restored','','','')]:
 assert not old or baseline.count(old)==1
 b=(baseline.replace(old,new) if old else baseline).encode();f=a.out/(name+'.js');f.write_bytes(b)
 for engine in ['chromium','webkit']:
  r=subprocess.run(['node',str(P/'model-harness.js'),str(f),engine,str(a.repo)],capture_output=True,text=True);raw=r.stdout+r.stderr;(a.out/(name+'-'+engine+'.log')).write_text(raw);ok=(r.returncode==1 and want in raw) if want else r.returncode==0;rows.append({'name':name,'engine':engine,'rc':r.returncode,'assertion':want,'valid':ok,'script_sha256':hashlib.sha256(b).hexdigest()});print(name,engine,r.returncode,ok,flush=True);assert ok,raw
(a.out/'REPLAY.json').write_text(json.dumps(rows,indent=2)+'\n');print('REPLAY_PASS business_red=22 normal_restored_green=4')
