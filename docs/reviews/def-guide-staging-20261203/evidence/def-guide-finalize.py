import json,subprocess,hashlib,shutil,re,sys
from pathlib import Path
root=Path('/tmp/wt-coder56-def-guide-staging-20261203')
out=Path('/tmp/def-guide-staging-evidence-20261203')
source='c73fcac75a8a6a545b0036425b062dbd4c1499ba'
assert subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip()==source
assert not subprocess.check_output(['git','status','--porcelain'],cwd=root)
rounds=[]
for n in [1,2,3]:
 d=out/'gates/fixed'/('canonical-'+str(n))
 a=json.loads((d/'RUN.json').read_text());s=(d/'raw.log').read_text()
 assert a['rc']==0 and 'BUILD_TESTS_OK helper_profiles=2 python=27 shell=2' in s
 h=[json.loads(x.split(' ',1)[1]) for x in s.splitlines() if x.startswith('HELPER_GATE_RESULT ')]
 assert len(h)==2 and {x['profile'] for x in h}=={'claude','codex'}
 assert all(x['rc']==0 and x['actual']==x['expected']==1485 and x['files']==109 for x in h)
 assert not re.search(r'^(?:FAIL|ERROR): ',s,re.M)
 blocks=re.split(r'^TEST (python|shell) (.+)$',s[s.index('TEST python '):],flags=re.M)
 tail=[dict(kind=blocks[i],file=blocks[i+1],cases=[int(x) for x in re.findall(r'^Ran (\d+) tests? in ',blocks[i+2],re.M)]) for i in range(1,len(blocks),3)]
 row=dict(round=n,rc=0,start=a['start'],end=a['end'],source=a['source'],dirty_at_start=a['dirty'],helper=h,python_files=sum(x['kind']=='python' for x in tail),python_cases=sum(sum(x['cases']) for x in tail if x['kind']=='python'),shell_files=sum(x['kind']=='shell' for x in tail),skip_lines=[x for x in s.splitlines() if re.search(r'\.\.\. skipped|^OK \(skipped=|^SKIP',x)])
 assert row['python_files']==27 and row['python_cases']==319 and row['shell_files']==2 and not row['skip_lines']
 if n>1:assert a['source']==source and not a['dirty'] and a['status_after']==''
 rounds.append(row)
(out/'CANONICAL-COUNTS.json').write_text(json.dumps(rounds,indent=2)+'\n')
# Preserve every failed/exploratory run as well as final successful gates.
report=root/'docs/reviews/def-guide-staging-20261203';report.mkdir(parents=True)
shutil.copytree(out,report/'evidence')
(report/'evidence'/'def-guide-finalize.py').write_bytes(Path(__file__).read_bytes())
text=Path('/tmp/def-guide-report-draft.md').read_text()
table='\n|轮|启动—结束 UTC|整门|helper（每 profile）|其余|源码|\n|---|---|---|---|---|---|\n'
for a in rounds:
 table+=f"|{a['round']}|{a['start']}—{a['end']}|rc0|1485/1485，109文件|Python 319/27文件；shell 2；SKIP0|{a['source'][:12]}，dirty={a['dirty_at_start']}|\n"
text=text.replace('待逐轮 RUN.json 填表，不以定向读数替代完整门。',table+'\n第一轮在修复工作树、提交前启动，INPUT.diff 与 untracked OpenSpec 哈希原样保留；该轮测试文件字节与 SOURCE '+source+' 一致，产品文件均未改。第一轮不是干净检出；不能把其基坐标 b8f440c3 写成“原版全绿”。后两轮明确在干净 SOURCE 上运行，前后状态为空。此处只用保留补丁证明第一轮的实际输入，不伪改历史 receipt。详见 FIRST-RUN-SOURCE-PROVENANCE.json。')
text=text.replace('OpenSpec strict 93/0（最终归档前复核实际输出）。','OpenSpec strict 93/0。')
text+='\n## 可复跑\n\n在完整 Git 克隆中检出 SOURCE '+source+'，使用锁定 Python 与隔离 HOME/TMPDIR、剥掉继承席位环境，在仓库根设置 PYTHONPATH=tools/sessionhelper:tools/sessionhelper/tests 后执行 `python3 docs/reviews/def-guide-staging-20261203/evidence/def-guide-check.py fixed codex 20`。交件后的证据提交不改变测试 SOURCE。mode=baseline 会从不可变 b8f440c3 取原测试并只加入相同的首帧屏障/80ms延迟；mode=mutant 仅撤掉 Claude 绑定。baseline codex 和 mutant codex 的验证器 rc0 表示它确认单元测试业务红，不是把单元测试红换算为绿；各轮单元读数在 MATRIX/ROUND 行。整门则原命令 `sh scripts/run-build-tests.sh`，两 profile 不拆分、不选格。\n\n本地环境记录见 evidence/def-guide-run.py（历史调用器含本机固定工作树路径，不是通用安装脚本）。SHA 校验 `python3 docs/reviews/def-guide-staging-20261203/VERIFY.py`。独立复核尚未给出结论。\n'
(report/'REPORT.md').write_text(text)
inputs={}
for file in ['tools/sessionhelper/tests/test_guide_staging.py','tools/sessionhelper/sessionhelper/driver_adapter.py','tools/sessionhelper/sessionhelper/claudeDriver.py','tools/sessionhelper/sessionhelper/config.py','tools/sessionhelper/tests/_suite_isolation.py','scripts/test-helper-suite.py','scripts/run-helper-build-tests.py','scripts/run-build-tests.sh']:
 inputs[file]=hashlib.sha256(subprocess.check_output(['git','show',source+':'+file],cwd=root)).hexdigest()
(report/'SOURCE-INPUTS.json').write_text(json.dumps(dict(source=source,sha256=inputs),indent=2)+'\n')
verify=r"""from pathlib import Path
import hashlib,json,subprocess
p=Path(__file__).resolve().parent
root=p.parents[2]
rows=(p/'SHA256SUMS').read_text().splitlines()
for row in rows:
 digest,name=row.split('  ',1);f=p/name
 assert not f.is_symlink() and p in f.resolve().parents,(name,'unsafe path')
 assert hashlib.sha256(f.read_bytes()).hexdigest()==digest,name
v=json.loads((p/'SOURCE-INPUTS.json').read_text())
for name,digest in v['sha256'].items():
 assert hashlib.sha256(subprocess.check_output(['git','show',v['source']+':'+name],cwd=root)).hexdigest()==digest,name
print('SHA256SUMS_OK',len(rows),'SOURCE_INPUTS_OK',len(v['sha256']))
"""
(report/'VERIFY.py').write_text(verify)
# Do not claim that independent review/deployment has happened.
tasks=root/'openspec/changes/def-guide-staging/tasks.md'
s=tasks.read_text().replace('- [ ] T-03','- [x] T-03').replace('- [ ] T-04','- [x] T-04')
s+='\n2026-12-02 coder56solzzc：SOURCE '+source+'；同延迟修前codex3/3业务红、claude3/3绿；修后两profile各连续20绿，撤修业务红、恢复绿；完整run-build-tests三轮rc0（首轮提交前输入明确留证，后两轮干净SOURCE），每轮双profile各1485例、其余319例/27文件与shell2，无SKIP；strict93/0。证据 docs/reviews/def-guide-staging-20261203/REPORT.md；独立复核与集成未执行。T-05 推送后再写回。\n'
tasks.write_text(s)
manifest=[]
for f in sorted(report.rglob('*')):
 if f.is_file() and f.name!='SHA256SUMS':manifest.append(hashlib.sha256(f.read_bytes()).hexdigest()+'  '+f.relative_to(report).as_posix())
(report/'SHA256SUMS').write_text('\n'.join(manifest)+'\n')
subprocess.check_call(['python3',str(report/'VERIFY.py')],cwd=root)
print('FINALIZATION_PREPARED',len(manifest),'files; review diff before committing/pushing')
