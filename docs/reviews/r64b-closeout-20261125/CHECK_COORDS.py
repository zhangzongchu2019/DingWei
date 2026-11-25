from pathlib import Path
import importlib.util,json,subprocess
D=Path(__file__).resolve().parent;R=D.parents[2]
spec=importlib.util.spec_from_file_location('canonical_check_coords',R/'docs/reviews/openspec-tasks-reconcile/check_coords.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m);m.TABLE=D/'TABLE.md'
assert m.main()==0
ruling=subprocess.run(['git','grep','-F','㊿-补169','402d6378b477ba9e57c798aa5703bc28d7cc10a8','--','docs/rulings'],cwd=R,text=True,capture_output=True)
assert ruling.returncode==0 and ruling.stdout.strip()
x=json.loads((D/'TASK-AUDIT.json').read_text());count=0
for row in x['rows']:
 source=subprocess.check_output(['git','show',row['source_commit']+':'+row['source_path']],cwd=R,text=True).splitlines()
 if row['source_line'] is not None:assert source[row['source_line']-1]==row['original'],row
 p=R/row['source_path']
 if not p.exists():
  found=list((R/'openspec/changes/archive').glob('*-'+row['change']+'/tasks.md'));assert len(found)==1,found;p=found[0]
 current=p.read_text().splitlines()
 expected=row['original'].replace('[ ]','[x]',1)if row['after']else row['original']
 if row['source_line'] is not None:assert current[row['source_line']-1]==expected,row
 else:assert expected in current,row
 count+=1
print('TASK_SOURCE_COORDS checked='+str(count)+' missing=0')
