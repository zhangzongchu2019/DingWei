from pathlib import Path
import json,subprocess,re,hashlib,shutil,ast
root=Path('/tmp/wt-coder56-kb-k3-20261202')
out=Path('/tmp/kb-k4-evidence-20261202')
b=out/'bundle'
source='0cb82e59921e9ad25fda055d03cdc7f6ce79c842'
a=json.loads((b/'RESULT.json').read_text())
assert a.get('rc')==0 and a['private_removed'] and a['status_after']==''
assert len(a['stages'])==10 and all(x['rc']==0 for x in a['stages'])
assert not subprocess.check_output(['git','status','--porcelain'],cwd=root)
s=(b/'canonical.log').read_text()
assert 'BUILD_TESTS_OK helper_profiles=2 python=27 shell=2' in s
h=[json.loads(x.split(' ',1)[1]) for x in s.splitlines() if x.startswith('HELPER_GATE_RESULT ')]
assert len(h)==2 and all(x['rc']==0 and x['actual']==x['expected']==1368 and x['files']==100 for x in h)
tail=s[s.index('TEST python '):]
parts=re.split(r'^TEST (python|shell) (.+)$',tail,flags=re.M)
tailrows=[dict(kind=parts[i],file=parts[i+1],cases=[int(x) for x in re.findall(r'^Ran (\d+) tests? in ',parts[i+2],re.M)]) for i in range(1,len(parts),3)]
assert sum(sum(x['cases']) for x in tailrows if x['kind']=='python')==316
pglog=[json.loads(x) for x in (b/'pg/datad.log').read_text().splitlines()]
pgcounts={level:{act:sum(bool(x.get('Test')) and ('/' in x['Test'])==(level=='sub') and x.get('Action')==act for x in pglog) for act in ('pass','fail','skip')} for level in ('top','sub')}
pgcounts['packages_pass']=sum(not x.get('Test') and x.get('Action')=='pass' for x in pglog)
(out/'GATE-COUNTS.json').write_text(json.dumps(dict(helper=h,tail=tailrows,pg=pgcounts,canonical_rc=0),indent=2)+'\n')
m=json.loads((out/'KNIFE-MATRIX.json').read_text())
tree=ast.parse((root/'tools/kb-poc/test-k2-mutations.py').read_text())
cuts=next(ast.literal_eval(x.value) for x in tree.body if isinstance(x,ast.Assign) and any(isinstance(y,ast.Name) and y.id=='CUTS' for y in x.targets))
for row in m['rows']:
 if row['group']=='K2':row['assertion']=next(x[6] for x in cuts if x[0]==row['id'])
(out/'KNIFE-MATRIX.json').write_text(json.dumps(m,ensure_ascii=False,indent=2)+'\n')
d=root/'docs/reviews/kb-poc-k4-20261202'
d.mkdir(parents=True)
shutil.copytree(out,d/'evidence')
shutil.copyfile('/tmp/kb-k4-prepare.py',d/'evidence/k4-prepare.py')
shutil.copyfile('/tmp/kb-k4-run.py',d/'evidence/k4-gate-invoker.py')
shutil.copyfile('/tmp/kb-k4-finalize.py',d/'evidence/k4-finalize.py')
shutil.copyfile('/tmp/kb-k4-formal-checklist.md',d/'FORMAL-PHASE1-CHECKLIST.md')
matrix='''# 六类核心与增补刀矩阵

本轮共34把：7路径＋15K1＋9K2＋3K3。Go基线为同一SOURCE完整相关包绿；policy/K1恢复为完整包绿，K2逐刀三相，K3逐刀浏览器恢复。所有变异日志均实际命中业务断言，不是编译/依赖失败。锚计数不符拒绝；额外的故意缺锚探针raw rc1只证明验证器拒空转，不计刀数。

|核心类|组/刀|结果|
|---|---|---|
'''
for name,(group,id) in m['core'].items():matrix+=f'|{name}|{group}/{id}|baseline0 → 业务红1 → restore0|\n'
matrix+='\n|组|刀|目标测试/断言|三相rc|原始日志（相对evidence）|\n|---|---|---|---|---|\n'
for row in m['rows']:
 matrix+=f"|{row['group']}|{row['id']}|{row.get('test','browser')}: {row['assertion']}|0/1/0|{row['log']}|\n"
matrix+='\nK3三刀在Chromium执行，专项另外在Chromium/WebKit各跑7格，未把三刀说成两引擎各三刀。完整结构化读数及anchor信息见evidence/KNIFE-MATRIX.json。\n'
(d/'MUTATION-MATRIX.md').write_text(matrix)
reviews=json.loads((out/'INDEPENDENT-REVIEWS.json').read_text())
report=f'''# 知识库 PoC K4 隔离演示整包候选

- 分支 coder56solzzc/kb-poc-k1-20261126；K4前锚5eebdb14f7523a307be59da5addf7cc83ef43352。
- 测试SOURCE {source}；整包启动{a['start']}，结束{a['end']}。全程干净SOURCE，UID1001。
- 作者交候选，独立复核另派；不自验收、不接现网、不部署、不改Console/PWA/Hub/helper。

## 交付与范围
新增两份真实Go回归、单命令run-k4-bundle.py、README-K4与OpenSpec change。K1/K2/K3原文件和三份冻结输入零改；SOURCE相对K3前锚恰8个新增文件（evidence/ADDITIONS-ONLY.txt）。后续仅追加本报告/证据及本次新change的任务写回。Git坐标交付，不制源码压缩包或上传对象存储。

原开工件第86行K4全部按隔离口径执行。运行期Build仍只收新空0700 sandbox；已有索引重开帮助函数只在Go测试中，不新增绕过入口。

## 新空、已有、恢复三次复算
TestK4FreshExistingAndRestoredSandbox：以原Build从空sandbox建立四ref，关闭后以新Builder/Provider重开原索引；再损坏CURRENT确认拒绝，恢复本次已核合成快照后重开。三次20题的坐标/命中/漏召回/误报逐项完全相同，Git对象与索引文件SHA不变。evidence/TWENTY-REPLAY.json保留60行测量，即20道固定题的三次测量，不是60道不同题。

每次正例Top5 **14/18=77.78%**；全20题14命中、4漏召回、0误报、2正确排除。四个自然语言改写Q15～Q18仍漏召回，不改题、不改期望、不把字面查询结果叫语义检索。原输入先冻于b6bbf7f813b97eb09dcbd5f7a56328d701789548；四ref不可变commit/path/chunk均保留。

身份矩阵三次都验证：beta私有canary正控1命中；alpha0命中；跨身份Fetch统一拒绝；hidden与missing HTTP404正文相同；query自报identity不生效；未知会话404。Go逐项日志K4_IDENTITY与原双引擎身份专项互证。K2 Source/fetch不新增首次query绑定要求，沿用d47646ca更正后的契约。

TestK4ExistingSandboxRebuildAndFailedPublish：同一原sandbox重新开Builder并重建，CURRENT逐字相同；提交点失败返回错误，旧代suspect、阶段目录清空、Provider拒服务；按同一可信源重建后CURRENT恢复一致。没有把suspect或不可用源伪装成可读缓存。

## 核心与增补刀
六类ref/raw/Meta/deploy/先过滤/统一拒绝均实际撤保护、业务红、恢复绿。完整34刀矩阵见MUTATION-MATRIX.md；结构化原始记录见evidence/KNIFE-MATRIX.json及各mutant日志。7把policy逐段核了对应named Go FAIL；15把K1均named业务FAIL；9把K2与3把K3原验证器分别核三相和唯一业务断言。缺锚验证器反例明确未计作业务刀。

## 门与清理
|门|实际读数|
|---|---|
|完整单命令整包|10阶段rc0；任一红即停，未截取测试格|
|相关Go（2包）|49顶层PASS、40子用例PASS、1具名SKIP，0失败|
|SKIP补核|唯一TestK2AuditDedicatedPostgres无DSN条件跳过；专用临时PG随后127 PASS、0 FAIL、0 SKIP（顶层/子例/包数拆分见evidence/GATE-COUNTS.json），该格实过|
|双引擎专项|Chromium141.0.7390.37 7/7；WebKit26.6 7/7；0 SKIP；两边serverExited=true|
|K1合成演示|四ref候选/来源链演示与清理过；其candidate-questions不是K3搜索问答，未混入Top5指标|
|OpenSpec1.16 strict|75 passed/0 failed|
|完整run-build-tests|rc0；Claude/Codex各1368/1368、100文件；其余Python316例/27文件，shell2；无SKIP；BUILD_TESTS_OK终标记|
|正常/失败真实演示|两个原K3进程实际回环GET200/no-store；成功或就绪后人为失败均server_rc0、已wait退出、自有sandbox删除|
|PG收尾|owned postgres残留0、私有根删除；角色/DSN和原PG私有日志未导出|
|整包收尾|private_removed=true；源码git status前后空，未改旧文件|

Go1.22.2与锁定Python；所需缓存/工具为已准备环境，未安装系统包。入口重建HOME/WP/短TMPDIR并剥继承SH_/DINGWEI_，只留工具路径白名单。df-before与GO-VERSION原文在evidence/bundle。Go和浏览器门均使用真实原K1/K2/K3，未mock返回结果。

## 独立复核证据与交接
'''
report+='|阶段|已有独立结论|不可变tip与报告|\n|---|---|---|\n'
for r in reviews:report+=f"|{r['stage']}|PASS（K2取更正后重判；K3说明项不返工）|{r['tip']} : {r['path']}|\n"
report+='''
这些是K1～K3已有独立结论，不是K4自验收。evidence/INDEPENDENT-REVIEWS.json记录Git blob与SHA，independent/保留从这些Git坐标原样取出的报告；K2原FAIL及更正记录未删。K4待另席复核。

## 正式一期与边界
FORMAL-PHASE1-CHECKLIST.md列出FSGrep关闭或改造2～4人日、真实四ref3～5、真实授权映射4～7、正式Console3～6、部署配置3～5，及Meta/审计/容量验收配套。区间是粗估，审批/真实资料未就绪，不作为上线承诺。

无真实NP/SP3身份映射、无真实四ref索引、无生产接线/部署、无语义检索。O-2仍未做浏览器磁盘/OS缓存取证；O-3仍保留四个自然语言漏召回，不将说明项说成已修。

## 复跑与校验
完整Git克隆检出候选tip，按tools/kb-poc/README-K4.md准备已批准的锁定工具/缓存，运行run-k4-bundle.py的完整命令，证据放源码树外的新空目录。SOURCE用于标明测试源；报告/证据提交不改变源实现。

python3 docs/reviews/kb-poc-k4-20261202/VERIFY.py校验全部证据及SOURCE相关文件。SHA256SUMS包含强制入Git的原始.log。复核报告来源可先独立fetch对应三条review分支，再加--reviews核原Git blob；校验器不自动联网。候选交件后原分支等待复核，不推main。
'''
(d/'REPORT.md').write_text(report)
inputs={}
paths=subprocess.check_output(['git','ls-tree','-r','--name-only',source,'internal/kbpoc','internal/kbpocdemo','tools/kb-poc','go.mod','go.sum','scripts/run-build-tests.sh','scripts/run-helper-build-tests.py','scripts/helper-test-files.txt','tools/sessionhelper/tests/test_guide_staging.py'],cwd=root,text=True).splitlines()
for path in paths:
 inputs[path]=hashlib.sha256(subprocess.check_output(['git','show',source+':'+path],cwd=root)).hexdigest()
(d/'SOURCE-INPUTS.json').write_text(json.dumps(dict(source=source,sha256=inputs),indent=2)+'\n')
verify='''from pathlib import Path
import hashlib,json,subprocess,sys
p=Path(__file__).resolve().parent;root=p.parents[2]
rows=(p/'SHA256SUMS').read_text().splitlines()
for row in rows:
 digest,name=row.split('  ',1);f=p/name
 assert not f.is_symlink() and p in f.resolve().parents,name
 assert hashlib.sha256(f.read_bytes()).hexdigest()==digest,name
v=json.loads((p/'SOURCE-INPUTS.json').read_text())
for name,digest in v['sha256'].items():
 assert hashlib.sha256(subprocess.check_output(['git','show',v['source']+':'+name],cwd=root)).hexdigest()==digest,name
count=0
if '--reviews' in sys.argv:
 for x in json.loads((p/'evidence/INDEPENDENT-REVIEWS.json').read_text()):
  raw=subprocess.check_output(['git','show',x['tip']+':'+x['path']],cwd=root)
  assert hashlib.sha256(raw).hexdigest()==x['sha256'],x['stage']
  count+=1
print('SHA256SUMS_OK',len(rows),'SOURCE_INPUTS_OK',len(v['sha256']),'INDEPENDENT_REVIEWS_OK',count)
'''
(d/'VERIFY.py').write_text(verify)
tasks=root/'openspec/changes/kb-poc-k4/tasks.md'
text=tasks.read_text()
for x in ('T-04','T-05','T-06'):text=text.replace('- [ ] '+x,'- [x] '+x)
text+='\n2026-12-02 coder56solzzc：SOURCE '+source+'，完整整包10阶段rc0；34刀业务红恢复绿、六类核心齐；两引擎各7/7，专用PG127/0/0补核具名SKIP，strict75/0、canonical双profile各1368且全尾段过；三个sandbox阶段20题/身份一致，PID及私有根均收尾，旧源零改。正式一期清单、既有独立报告与SHA已归档。本候选推送/新克隆核过后发信，K4独立复核仍另派。\n'
tasks.write_text(text)
rows=[hashlib.sha256(f.read_bytes()).hexdigest()+'  '+f.relative_to(d).as_posix() for f in sorted(d.rglob('*')) if f.is_file() and f.name!='SHA256SUMS']
(d/'SHA256SUMS').write_text('\n'.join(rows)+'\n')
subprocess.check_call(['python3',str(d/'VERIFY.py'),'--reviews'],cwd=root)
print('FINALIZATION_PREPARED',len(rows),'files; inspect before commit')
