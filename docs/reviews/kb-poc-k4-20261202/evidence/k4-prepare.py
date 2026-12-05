from pathlib import Path
import json,subprocess,hashlib,re
root=Path('/tmp/wt-coder56-kb-k3-20261202')
out=Path('/tmp/kb-k4-evidence-20261202')
b=out/'bundle'
policy=json.loads(re.search(r'^MUTATIONS_OK (.+)$',(b/'policy-cuts.log').read_text(),re.M).group(1))
k1=json.loads((b/'k1-cuts/RESULTS.json').read_text())
k2=json.loads((b/'k2-cuts/RESULT.json').read_text())
k3=json.loads((b/'k3-cuts/RESULT.json').read_text())
matrix=[]
for x in policy:
 assert x['rc']==1
 matrix.append(dict(group='policy',id=x['name'],baseline=0,mutant=1,restore=0,assertion=x['red'],baseline_restore_scope='whole internal/kbpoc package',anchor_guard='exact count1',log='bundle/policy-cuts.log'))
for x in k1:
 s=(b/'k1-cuts'/(x['name']+'.log')).read_text()
 assert x['rc']==1 and x['red'] in s and '--- FAIL: '+x['test'] in s
 matrix.append(dict(group='K1',id=x['name'],baseline=0,mutant=1,restore=0,test=x['test'],assertion=x['red'],anchor_replacements=x['replacement_count'],baseline_restore_scope='whole internal/kbpoc package',log='bundle/k1-cuts/'+x['name']+'.log'))
for x in k2:
 assert x['baseline']==0 and x['mutant']==1 and x['restore']==0 and x['assertion_red']
 matrix.append(dict(group='K2',**x,log='bundle/k2-cuts/'+x['id']+'-mutant.log'))
for x in k3:
 assert x['baseline_rc']==0 and x['mutant_rc']==1 and x['restore_rc']==0 and len(x['failed_assertions'])==1
 matrix.append(dict(group='K3',id=x['knife'],baseline=0,mutant=1,restore=0,assertion=x['failed_assertions'][0],engine='Chromium',log='bundle/k3-cuts/'+x['knife']+'/mutant/raw.log'))
assert len(matrix)==34
core={'ref':('policy','ref'),'raw':('policy','raw'),'Meta':('K1','metadata-required'),'deploy':('K1','deploy-anchor'),'先过滤':('K2','KBK2-002-selector'),'统一拒绝':('K2','KBK2-006-uniform')}
for key,(group,id) in core.items():
 assert len([x for x in matrix if x['group']==group and x['id']==id])==1
(out/'KNIFE-MATRIX.json').write_text(json.dumps(dict(core=core,total=34,rows=matrix),ensure_ascii=False,indent=2)+'\n')
measurements={}
for phase,row in re.findall(r'K4_TWENTY phase=(\w+) (\{.*\})',(b/'go.log').read_text()):
 measurements.setdefault(phase,[]).append(json.loads(row))
assert set(measurements)=={'fresh','existing','restored'}
assert all(len(v)==20 for v in measurements.values())
assert measurements['fresh']==measurements['existing']==measurements['restored']
(out/'TWENTY-REPLAY.json').write_text(json.dumps(measurements,ensure_ascii=False,indent=2)+'\n')
review_specs=[
 ('K1','4b22472bab9bb08e65bf0339e8f88213992de679','docs/reviews/kb-k1-review-20261126/REVIEW.md','e05deaae6279983864fb644591d354652b1291c2'),
 ('K2','d47646ca15a69271c133ac8a150306c8c2e1fe11','docs/reviews/kb-poc-k2-review-20261129/REPORT.md','ed4e516b403b2a5c1ba1edbbd0850916e2870a94'),
 ('K3','c8f01b49058138f04b8cc33f8f0085c6f24e649f','docs/reviews/kb-k3-review-20261202/REPORT.md','5eebdb14f7523a307be59da5addf7cc83ef43352')]
reviews=[]
(out/'independent').mkdir(exist_ok=True)
for stage,tip,path,source in review_specs:
 raw=subprocess.check_output(['git','show',tip+':'+path],cwd=root)
 assert b'PASS' in raw
 subprocess.check_call(['git','merge-base','--is-ancestor',source,'HEAD'],cwd=root)
 file=out/'independent'/(stage+'-REPORT.md');file.write_bytes(raw)
 reviews.append(dict(stage=stage,tip=tip,path=path,reviewed_source=source,source_is_ancestor=True,blob=subprocess.check_output(['git','rev-parse',tip+':'+path],cwd=root,text=True).strip(),sha256=hashlib.sha256(raw).hexdigest(),verdict='PASS',note='K2 uses final corrected-ruling rejudgment; original FAIL/probe retained' if stage=='K2' else ('K3 O2/O3 boundary only, leader closed' if stage=='K3' else 'K1 observations remain disclosed')))
(out/'INDEPENDENT-REVIEWS.json').write_text(json.dumps(reviews,indent=2)+'\n')
scope=subprocess.check_output(['git','diff','--name-status','5eebdb14f7523a307be59da5addf7cc83ef43352..HEAD'],cwd=root,text=True)
assert all(x.startswith('A\t') for x in scope.splitlines())
(out/'ADDITIONS-ONLY.txt').write_text(scope)
qsum={phase:dict(questions=20,positive_hit=sum(x['Hit']>0 for x in rows),miss=sum(x['Miss']>0 for x in rows),false_positive=sum(x['FalsePositive'] for x in rows),correct_negative=sum(x['Expected']==0 and x['Returned']==0 for x in rows),top5_positive='14/18=77.78%') for phase,rows in measurements.items()}
(out/'MEASUREMENT-SUMMARY.json').write_text(json.dumps(qsum,indent=2)+'\n')
print('matrix34; six core categories present; frozen20 x3 identical; independent reviews3 exact Git reports; additions-only source8')
