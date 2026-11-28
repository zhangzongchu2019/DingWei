from pathlib import Path
import json,subprocess,sys
root=Path('/tmp/wt-coder-r68-integration-v2-20261128');out=Path('/tmp/r68v2-gates/integration');out.mkdir(parents=True,exist_ok=True)
def git(*a):return subprocess.check_output(['git',*a],cwd=root,text=True).strip()
base='3ee430cfc95f11b1543e060eb227d0e4793241aa';first='752feec8e24274135c1a483ee775d9168b9f4204';second=sys.argv[1];source=git('rev-parse','HEAD');merges=git('log','--first-parent','--merges','--format=%H',base+'..HEAD').splitlines();assert len(merges)==2
m2,m1=merges;assert git('show','-s','--format=%P',m1).split()==[base,first];assert git('show','-s','--format=%P',m2).split()==[m1,second]
def names(a,b):return set(git('diff','--name-only',a,b).splitlines())
a=names(base,first);b=names(base,second);merged=names(base,m2);assert a|b==merged and not a&b
for ref,paths in [(first,a),(second,b)]:
 for p in paths:assert git('rev-parse',ref+':'+p)==git('rev-parse',m2+':'+p),p
old='daf8a6d1d1be7e830104587e9accccb48c1b5532';d=names(old,source);nondoc=sorted(p for p in d if not p.startswith(('docs/','openspec/')));assert nondoc==['internal/m8/console_auth.go','view-service/console-hide-dissolved-regression.js'],nondoc
vf=sorted(names(m2,source));expected=sorted(names('f38efec3^','f38efec3'));assert vf==expected and len(vf)==8
for p in vf:assert git('rev-parse',source+':'+p)==git('rev-parse','f38efec3:'+p),p
for p in nondoc:assert git('rev-parse',source+':'+p)==git('rev-parse',second+':'+p),p
assert not git('diff','--name-only',base,source,'--','*.sql')
x={'base':base,'first':first,'second':second,'merge1':m1,'merge2':m2,'source':source,'tree':git('rev-parse','HEAD^{tree}'),'source_version':git('show',source+':VERSION'),'first_files':len(a),'second_files':len(b),'overlap':sorted(a&b),'merged_union_files':len(merged),'source_blob_mismatches':[],'version_files':vf,'version_blobs_equal_old_r68':True,'old_tip':old,'old_non_doc_differences':nondoc,'old_all_differences':sorted(d),'sql_changes':[]}
(out/'STRUCTURE.json').write_text(json.dumps(x,indent=2)+'\n');print(json.dumps(x,indent=2))
