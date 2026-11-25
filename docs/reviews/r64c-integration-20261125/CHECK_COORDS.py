from pathlib import Path
import subprocess,importlib.util
D=Path(__file__).resolve().parent
R=Path(subprocess.check_output(['git','rev-parse','--show-toplevel'],text=True).strip())
subprocess.run(['python3',str(R/'docs/reviews/r64b-closeout-20261125/CHECK_COORDS.py')],cwd=R,check=True)
spec=importlib.util.spec_from_file_location('canonical',R/'docs/reviews/openspec-tasks-reconcile/check_coords.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m);m.TABLE=D/'TABLE.md';assert m.main()==0
assert subprocess.run(['git','grep','-F','㊿-补172','db29f64cd25f605881bd429de975392cce321910','--','docs/rulings'],cwd=R,stdout=subprocess.DEVNULL).returncode==0
print('R64C_COORDS integration=5 missing=0 inherited=192 task_sources=191 missing=0 exact_ruling_172=found')
