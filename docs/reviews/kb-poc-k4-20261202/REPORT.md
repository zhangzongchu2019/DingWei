# 知识库 PoC K4 隔离演示整包候选

- 分支 coder56solzzc/kb-poc-k1-20261126；K4前锚5eebdb14f7523a307be59da5addf7cc83ef43352。
- 测试SOURCE 0cb82e59921e9ad25fda055d03cdc7f6ce79c842；整包启动2026-12-02T18:21:46.574342+00:00，结束2026-12-02T18:32:55.731669+00:00。全程干净SOURCE，UID1001。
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
|阶段|已有独立结论|不可变tip与报告|
|---|---|---|
|K1|PASS（K2取更正后重判；K3说明项不返工）|4b22472bab9bb08e65bf0339e8f88213992de679 : docs/reviews/kb-k1-review-20261126/REVIEW.md|
|K2|PASS（K2取更正后重判；K3说明项不返工）|d47646ca15a69271c133ac8a150306c8c2e1fe11 : docs/reviews/kb-poc-k2-review-20261129/REPORT.md|
|K3|PASS（K2取更正后重判；K3说明项不返工）|c8f01b49058138f04b8cc33f8f0085c6f24e649f : docs/reviews/kb-k3-review-20261202/REPORT.md|

这些是K1～K3已有独立结论，不是K4自验收。evidence/INDEPENDENT-REVIEWS.json记录Git blob与SHA，independent/保留从这些Git坐标原样取出的报告；K2原FAIL及更正记录未删。K4待另席复核。

## 正式一期与边界
FORMAL-PHASE1-CHECKLIST.md列出FSGrep关闭或改造2～4人日、真实四ref3～5、真实授权映射4～7、正式Console3～6、部署配置3～5，及Meta/审计/容量验收配套。区间是粗估，审批/真实资料未就绪，不作为上线承诺。

无真实NP/SP3身份映射、无真实四ref索引、无生产接线/部署、无语义检索。O-2仍未做浏览器磁盘/OS缓存取证；O-3仍保留四个自然语言漏召回，不将说明项说成已修。

## 复跑与校验
完整Git克隆检出候选tip，按tools/kb-poc/README-K4.md准备已批准的锁定工具/缓存，运行run-k4-bundle.py的完整命令，证据放源码树外的新空目录。SOURCE用于标明测试源；报告/证据提交不改变源实现。

python3 docs/reviews/kb-poc-k4-20261202/VERIFY.py校验全部证据及SOURCE相关文件。SHA256SUMS包含强制入Git的原始.log。复核报告来源可先独立fetch对应三条review分支，再加--reviews核原Git blob；校验器不自动联网。候选交件后原分支等待复核，不推main。

## 已知构建边界交接
本原分支的helper/guide测试仍与K3前锚逐字相同。DEF-GUIDE-STAGING-001另交27efefd53049fdc3d174b8bc6fd1142cfd776a33（修复SOURCE c73fcac75a8a6a545b0036425b062dbd4c1499ba），没有为了K4门改旧文件或叠入该修复。本宿主本轮完整canonical确为rc0，不表示旧夹具时序缺陷已在本分支消失；别席若复现同一既有红，保留原文并报组长，不自行换算rc0或豁免。此前K3复核O-1与本单DEF定因已有独立Git坐标可对照。
