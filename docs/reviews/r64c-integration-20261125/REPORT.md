# S-R64C-INTEGRATION 交件

状态：READY_FOR_REVIEW；全部必需门通过，非生产GO/独立验收。工蜂wego-ai/dingwei，分支coder56solzzc/r64c-integration-20261125。

## 源码与顺序

基main642815479a346a41c48d9b68da08e689ed675cbc，仅并冻结A291896a0c9c15dd4684b1c4722ed99f98ac26412（独立PASS c773a5facc422fa3d475e5601cebf9a90692d317）。
no-ff合并b601d4eeeea6ca1ef30edfaf2abd86eee4ccad97，父依次main/A，实际ort零冲突。main相对A基434只有docs/OpenSpec，A产品/测试逐blob未改，无语义取舍或其它候选。

独立版本7bfa763dabea5ea7c15f1a125aa832dd8092681f：根VERSION/Go常量同升.46，helper仍.45，页面/注释无新增版本串。6eba0c0bdc54f2be28690131a8e39108a72a8f62落实四测试例外与说明；21952da1ea9401c0ff8697dda4a2870953170fe9落实第5例外。
最终SOURCE_COMMIT=21952da1ea9401c0ff8697dda4a2870953170fe9，tree=1d737925051a4c65e38d796ec28fdd9c77571c72。交件docs尾不是构建源，最终tip/tree/ls-remote另在回信给出。

原helper整目录零差异由组长最终裁定收窄为仅两测试例外：tools/sessionhelper/tests/test_sessionhelper.py、tools/sessionhelper/tests/test_setup.py。其余helper产品/lock/测试各blob全部等434e1518，原文stat在HELPER-DIFF-STAT.txt。另三测试例外为internal/version/helper_0233_test.go、internal/version/version_test.go、tests/pilot-project-context/local_context_roundtrip.py。
除根/Go元数据与这5测试外，非docs/OpenSpec增量严格等冻结A，见SCOPE-FINAL.json；无B回执/新依赖/迁移/renderer改动。

## 版本契约与删除面

root=Go .46；显式随版helper版本.45，不高于Go；下次带helper发布恢复同号。保留root/Go同步、lock SHA、CLI返回/输出/无凭据环境读取、真实MCP子进程/无stderr/工具/Hub schema/投影以及逐文件缺项负测。
新增磁盘blob守卫枚举434路径和当前路径，只排除获准两测试，逐文件hash-object；dirty产品一字节也红。5文件原函数无删除，断言/失败调用未减少，原MCP错误标签全保留，见TEST-EDIT-AUDIT.json。inventory/entrypoints与434同字节（99件）。

4把版本刀均rc1且业务红：helper改.46、Go留.45、随版常量改.46、helper产品一字节；恢复internal/version整包rc0。MCP原样改前rc1 PC_REAL_MCP_VERSION_DRIFT、改后rc0，错helper版本真实链路0/1/0。详VERSION-BOUNDARY.md及原始日志。

## 最终门

统一UID1001、白名单env、隔离HOME、lock venv、短TMPDIR、TZ=UTC、PG strict1/skip_ok0。Go9显式lock DW_DESKTOP_INTEGRATION_PYTHON，真实跨运行时不是SKIP。源均21952，命令/UTC/环境/耗时在JSON，日志原样gzip，不截断。

|门|结果|
|---|---|
|派单八包加internal/version九包整包|rc0，829.765s；9/9包PASS；3146 pass/42具名skip/0 fail，含子用例；顶层1754 pass/24 skip。SKIP逐名原因见SKIPS.md，不计通过。|
|完整run-build-tests|rc0，565.343s；claude/codex各1344/1344，inventory99；Python27文件313用例，shell2脚本，BUILD_TESTS_OK。|
|官方build.sh内置完整canonical及四件|rc0，604.648s；非手写go build，SOURCE21952。|
|OpenSpec1.16.0 strict|66/0。|
|原check_coords与继承任务来源|192/0缺、191/0缺；新增5/0缺，精确核㊿-补172。|
|r64b升级与repeat|rc0，SQLite83/history2/PG23，完整version/digest/applied_at不变，PG新应用0，三canary保留。|
|原生正式全量浏览器|rc0，1024.626s，完整68/68套全绿；Chromium141.0.7390.37＋真WebKit26.6正式注册腿，不选格。|

## 官方制品

先readlink核golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64。go SHA0c400948a291e457233182eb257d63ce42d2adc1f66f2c871a4c4f4032d744f4；compile/link/asm路径/SHA见TOOLCHAIN.txt，非Ubuntu包。独立干净worktree避免并行canonical短暂.esc.err抢到清洁检查；没有绕过构建检查。

|产物|SHA256|字节|
|---|---|---|
|workpulse|3a0188c136428bb2428154d18852b773cd2659d1141a96efad41862cf62c585c|44146840|
|fcs|0bb35737a49fe2ead68170077ad0c66a2cf0ed3a65a76472dbbd9e40f3a4a144|15610008|
|file-service|ad146f51861d9294e3c16b6c36d7e44019871882cde48d03e092b47dc8b9e5b5|9420952|
|nodeagent|7149bee6c522316c087235545a879e6d1d989a78c1d96e347dae711864dd49d0|6099096|

普通本机运行用户dev（UID1001）实跑workpulse version，rc0、stderr空，原文：

    0.2.3.46 21952da1ea9401c0ff8697dda4a2870953170fe9

子命令在服务/配置/注册前退出，没有起Hub或访问现网；四件只留本机仓外，未上传二进制或helper包。go version -m逐件确认go1.22.2，独立复打须检出SOURCE21952。

## 首轮、观察和边界

迁移探针导入真实434/21952引擎，用临时库先建83/2/23及合成canary，再新件两次Migrate逐行比较；非现网数据副本。首轮探针引号语法错保留，修后绿。
首轮同号契约helper每profile3红、Go版本包2红；四测试例外后profile绿但实际MCP剩余耦合红，build在同门停止无制品；第5例外后绿，全部首轮/修后并列。首次新TABLE格式未被原checker识别也保留，按原格式修正为5/0，未替换检查器。

首轮原生runner全68仅flood X0速率4558/s<5000红，其它67绿；当时与额外WebKit并行，须idle全量重跑。额外强转所有Chromium API套到WebKit的完整68（等价锚7bfa）与实际434同机各59绿/9红、逐格rc相同，见EXTRA-WEBKIT-COMPARE.json；有老API/权限/隐藏iframe假设及既有WebKit高负载限制，非原生正式登记契约。两份原文分列，不能冒称所有68套原生WebKit已全绿；本单不修这些旧面。

R64C-O1（组长指定）：r64c树禁止生产/冻结helper包，会把.45代码标成.46；下次携带helper发布恢复同号时解除。3包装脚本未作r64c真实发版入口；既有隔离fixture验包单元/负测仍跑，脚本未改。
会话版本兼容仅比较前两段（hub.go:6252），.41/.44/.45和新Hub均属0.2，不因本次补丁号不同强制升级。

真实飞书、预发/现网、实际生产服务账户及业主目视未执行，待组长授权窗口；本机原文与既有发布/作者证据分开。未部署/重启/推main/升任何席位helper。独立复核由组长另派，本席只交集成和可复核门。

最终idle正式runner全量68/68 rc0，flood 5328/s（首轮4558/s），同一renderer SHA21233dc0…，受试框架/断言/阈值未改；当时无并行重测试/构建。无需再触发“idle仍红时434对照同格”的分支。原生两个完整回合与额外WebKit候选/基线两个完整回合都保留。浏览器SKIP为0；42条Go SKIP逐名及原因见SKIPS.md，真实飞书/现网等具名边界见下文。

## 具名未执行验收

- LIVE-FEISHU-PRIVATE-ADDRESS：真实飞书个人来信在真实CLI看到可信完整头，待组长授权窗口。
- LIVE-FEISHU-SEND-ADDRESS：用该地址在现网显式外发，待组长授权；旧helper .41主动外发限制仍按原诊断，本单不升级。
- LIVE-FEISHU-REPLY-TOOLS：reply工具不是A范围，未冒称支持。
- LIVE-PRODUCTION-SERVICE-ACCOUNT：实际现网服务账户执行版本/重启/切换由ops授权窗口执行；本席只用本机UID1001 version子命令核二进制。
- LIVE-OWNER-VISUAL：业主目视/生产验收未代签。

门源21952后只追加本目录文档/证据与A tasks交接，非docs/OpenSpec源码0差异；没有归档其它变更。最终tip/tree/ls-remote见回信；独立复核另派。

离线包检查首轮误把SQLite JSON canary当作普通old-row串，按实际probe原始值修正检查器（SQLite为带preserve键的JSON串，PG/history为普通串）；原失败日志保留。迁移实跑本身始终按原值比较通过，未改fixture/产品，也未借此重跑洗绿。
