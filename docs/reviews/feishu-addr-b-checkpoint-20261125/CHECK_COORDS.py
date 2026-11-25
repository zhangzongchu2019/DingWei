from pathlib import Path
import importlib.util,subprocess,json
D=Path(__file__).resolve().parent;R=D.parents[2]
spec=importlib.util.spec_from_file_location('canonical',R/'docs/reviews/openspec-tasks-reconcile/check_coords.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m);m.TABLE=D/'TABLE.md'
assert m.main()==0
p=subprocess.run(['git','grep','-F','㊿-补173','83aaaa587c64b39ffc099bd98ba2a3e7b1661dee','--','docs/rulings'],cwd=R,text=True,capture_output=True)
assert p.returncode==0 and p.stdout.strip()
anchors=json.loads((D/'raw/SOURCE-ANCHORS.json').read_text())
for label,x in anchors['files'].items():
 got=subprocess.check_output(['git','rev-parse',anchors['base']+':'+x['path']],cwd=R,text=True).strip()
 assert got==x['blob'],label
print('EXACT_RULING_AND_SOURCE checked='+str(1+len(anchors['files']))+' missing=0')
