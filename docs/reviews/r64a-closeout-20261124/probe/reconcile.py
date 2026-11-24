from pathlib import Path
import re,json,subprocess
R=Path('/tmp/wt-coder-r64a-closeout-20261124');D=R/'docs/reviews/r64a-closeout-20261124';D.mkdir();base=subprocess.check_output(['git','rev-parse','57c3e867'],cwd=R).decode().strip();q='7f33add5aa4d75bb8af26a6098c0f7af3038dc4f'
proofs={
'mobile2':[('docs/reviews/mobile2/REPORT.md',base),('docs/reviews/mobile2-followup-20261122/REPORT.md',base)],
'composer-bottom-fix':[('docs/reviews/r64a-composer-float-20261124/REPORT.md',base),('docs/reviews/prodops-r64a-renderer-hotfix-20261124/FINAL.md','54d7bba33f13f57af446cd4adf931fa175f8fba8')],
'helper-feishu-out-send':[('docs/reviews/helper-feishu-out-fix-20261123/REPORT.md',base),('docs/reviews/helper-feishu-out-fix-review-20261123/REVIEW.md',q)],
'r64a-integration-stage1':[('docs/reviews/r64a-integration-20261123/REPORT.md',base)],
'r64a-reply-identity-archive-readonly':[('docs/reviews/r64a-fix-20261123/REPORT.md',base)]}
for group in proofs.values():
 for path,sha in group:subprocess.run(['git','cat-file','-e',sha+':'+path],cwd=R,check=True)
rows=[];added=[];pending={};archive=['helper-feishu-out-send','r64a-integration-stage1','r64a-reply-identity-archive-readonly'];table=(R/'docs/reviews/openspec-tasks-reconcile/TABLE.md').read_text()+'\n\n## r64a逐条复核（基57c3e867）\n\n| change | 任务 | 原状态 | 本次状态 | 证据与未完成边界 |\n|---|---|---|---|---|\n'
for d in sorted((R/'openspec/changes').iterdir()):
 if d.name=='archive'or not d.is_dir():continue
 path=d/'tasks.md';text=path.read_text();before=text
 if d.name=='helper-feishu-out-send':text=text.replace('- [ ] T-06 独立复核','- [x] T-06 独立复核')
 extra=None
 if d.name=='mobile2':extra='- [ ] T-10 业主在真实iPhone/预发或现网完成手机目视验收并回写证据；当前交接明记未完成，不以WebKit替代。'
 if d.name=='composer-bottom-fix':extra='- [ ] T-07 业主完成现网桌面/手机目视验收并回写；热修运维门PASS不代替该实际目视，FINAL.md仍记pending。'
 if extra:text+='\n'+extra+'\n';added.append({'change':d.name,'task':extra})
 group=proofs.get(d.name,[('docs/reviews/r63-closeout-20261123/REPORT.md','2c16b482f210a4a454032aff9353a113cf5510fc')]);coord='; '.join(p+' @ '+s for p,s in group)
 original=[(i,m.group(1)=='x',m.group(2))for i,l in enumerate(before.splitlines(),1)if(m:=re.match(r'^\s*- \[([ x])\]\s*(.*)$',l))]
 after=[m.group(1)=='x'for l in text.splitlines()if(m:=re.match(r'^\s*- \[([ x])\]\s*(.*)$',l))]
 for j,(line,old,desc)in enumerate(original):
  new=after[j];task=(re.match(r'T-\d+(?:\.\d+)?',desc)or re.match(r'.*',desc))[0];task=task[:80]
  rows.append({'change':d.name,'source_path':str(path.relative_to(R)),'line':line,'description':desc,'before':old,'after':new,'proofs':group})
  table+=f'| {d.name} | {task} | {"x"if old else "未勾"} | {"x"if new else "未勾"} | {coord} |\n'
 todos=[m.group(2)for l in text.splitlines()if(m:=re.match(r'^\s*- \[([ x])\]\s*(.*)$',l))and m.group(1)==' '];pending[d.name]=todos
 doneids=[(re.match(r'T-\d+(?:\.\d+)?',desc)or re.match(r'.*',desc))[0][:70]for j,(_,_,desc)in enumerate(original)if after[j]]
 text+='\n## r64a清账交接（2026-11-24）\n\n- 执行者coder56solzzc.zzc；发布Hub源81b52f2f、热修源'+base+'；本次清账commit以本分支Git为准，不自引用。\n- 完成：逐条核本文件任务；原已勾项保持其实现/设计/自测层次。已完成项 '+', '.join(doneids)+' 的证据：'+coord+'。历史项沿用r63逐条核收坐标，不据本次上线冒称补齐真实提供方验收。\n- 本次补勾：'+('T-06，qwen独立PASS；真实飞书未执行仍SKIP，reply另单。'if d.name=='helper-feishu-out-send'else'无。')+'\n- 阻塞／未完成：'+('；'.join(t[:250]for t in todos)if todos else'本change定义的任务已全勾；不代表未纳入范围的现场动作已经完成。')+'\n- 下一步：'+('全部任务已勾，按runbook归档；仅做第1～3步，不推main。'if d.name in archive else'保留本change与未勾项，待责任方补证后再复核；本次不归档。')+'\n'
 path.write_text(text)
assert all(not pending[n]for n in archive)
(D/'TABLE.md').write_text(table);(D/'MANIFEST.json').write_text(json.dumps({'base':base,'rows':rows,'added_pending':added,'proofs':proofs,'archive_candidates':archive,'retained':{k:v for k,v in pending.items()if k not in archive}},ensure_ascii=False,indent=2)+'\n')
# Exact established checker, only TABLE path moved by location.
(D/'check_coords.py').write_bytes((R/'docs/reviews/openspec-tasks-reconcile/check_coords.py').read_bytes())
print('changes',len(pending),'baseline_tasks',len(rows),'new_checked',sum(not r['before']and r['after']for r in rows),'added_pending',len(added),'archive',archive,'retained',len(pending)-len(archive))
