# S-R65-INTEGRATION 候选集成交件

范围仅三件：飞书外发B、外部MCP目标修复、MCP指南令牌桥接。自组长核收的r64c结项main `adbd9451bc8104761832db27f4e775536c41cb12` 起建 `coder56solzzc/r65-integration-20261125`，不并其它候选，不部署、不推main、不升级任何席位，不接真实飞书。B／EXT原交件分支不变。EXT独立复核由qwen继续，本件自测不冒充该独立结论。

## 合入顺序、父提交和冲突处理

|顺序|提交|父提交／冻结来源|处理|
|---|---|---|---|
|1|7a886cfcd86cd1b2dba745c5782de4523d452472|adbd9451bc8104761832db27f4e775536c41cb12 ＋ d6adb377bda558519828d01fac5047d16fade9af|no-ff合EXT；d6已含B d8b83ee440160e0dc82e1c3c74eb6283dba8e681，不重复cherry-pick。无文本冲突。|
|2|5241ce6ef02c528882fe7473f26b79096bae1103|7a886cfc… ＋ 181d2464b227bbe502cbd2be339a4aa1b3f8a48c|no-ff合MCP指南，8文件均docs（包含可执行示例/测试）。无文本冲突。|
|3|48a4affa929038f4b71fc5c1cc36b9227af84340|5241ce6ef02c528882fe7473f26b79096bae1103|独立版本提交，root／Go／helper恢复同号0.2.3.47。|

最终产品/测试源码锚 `48a4affa929038f4b71fc5c1cc36b9227af84340`，tree `99b02a4b5dd9d3414def2eeb5b378807ed9d9bbb`；交件tip另含证据和任务交接，以回信及ls-remote原行为准，不改写来源。语义核：main相对EXT分叉只多docs/OpenSpec清账；指南只改docs；集成的非docs/OpenSpec产品/测试相对冻结EXT只差下列8个版本/断言文件，没有再手工揉合B和EXT的recovery/receipt。View全目录、runtime lock原字节不变。`MERGES.json`、`SOURCE-SCOPE.json`与完整版本diff可复核。

B独立PASS以组长指定 `48c4ab9595ffdb697336ac3fe949036e4351c33f` 为据（review/qwen38mvb4/feishu-addr-b-review-20261125），不以该分支后续docs tip替换被审实现。EXT复核未有组长核定新结论时保持待定。

## 版本接线与删除面

独立提交仅8文件：`VERSION`、`internal/version/version.go`、`internal/version/helper_0233_test.go`、`internal/version/version_test.go`、`tools/sessionhelper/sessionhelper/__init__.py`、`tools/sessionhelper/tests/test_sessionhelper.py`、`tools/sessionhelper/tests/test_setup.py`、`tests/pilot-project-context/local_context_roundtrip.py`。未向页面源码写版本串。

- root／Go／helper及随版helper正式钉值均为0.2.3.47；显式恢复相等，保留helper不得高于Hub、四段格式及lock SHA。lastReleased更新为真实上一版Hub0.2.3.46。
- `TestHubOnlyHelperProductBlobsUnchanged`仍固定审计r64c交件5c64fdb5相对r64b434e1518的历史，不把当前新helper错误限制回旧版。
- B路径审计原9文件继续保持；只加两个版本测试文件的例外。`__init__.py`单独严格核为旧锚仅替换版本字面值，其余字节必须相同。生命周期/lock/其它产品路径不可因本次抬号任意改动，不允许env绕过。
- Python两测试及真实MCP探针恢复同号，原CLI子进程/退出码/无环境读取/无stderr/工具存在/真实Hub schema和投影断言保留；没有删动作或放松到“任意版本可用”。
- 首次focused版本门被go vet拒绝（复合 `got != bundled || got != Version`），已将相等校验拆为两条正式断言，保留首轮原文；没有关vet。修后版本包rc0，再进入本次独立版本提交及全部门。

七把版本/审计刀在隔离48a4工作树：helper版本回退、Go版本回退、随版常量回退、版本文件多一字节、lock改字节、生命周期模块改字节、历史锚改为当前源，全部rc1且红于目标断言，未以编译/vet失败冒充；初始和最终恢复均rc0，工作树恢复洁净。`evidence/version-knives/MATRIX.json`列每刀红句。

## 四代helper兼容

复用正式 `TestExternalTargetOldAndNewHelperPG` 全部原断言，以fixture overlay扩为四版本，产品不替换。旧helper来自不可变Git源：.41=`4a349ee59a1d8d7b8b9c562c462bded2f8b0f192`，.44=`81b52f2fb157d4f76a69bdecb5cf23532981f2b9`，.45=`434e151837100ff262ccfa994677940f6bafb2da`；新helper取当前.47。每个子进程断言实际`__version__`，不是仅改WS版本参数。隔离真实PG身份/授权/跨owner外部Agent、实际WS、helper目录/恢复、PG check/Wait/Ack、同source摘要冲突和撤权守卫均保留。

|真实helper|普通合法跨owner MCP目标结果|同source行为|
|---|---|---|
|.41|PASS；对方可check，旧发送方如实unknown|现有恢复三次，PG只一项；不伪称确认|
|.44|PASS；对方可check，旧发送方如实unknown|同上|
|.45|PASS；对方可check，旧发送方如实unknown|同上|
|.47|PASS；hub_durable_queued、合法dw-ext_回执；真实CLI --status rc0、MCP一致|不再重投正文；同source异正文仍拒|

**既有边界原样记录**：第一轮沿用正式fixture的`ou_`前缀MCP名字，.41与.47绿，.44/.45在helper本地`invalid_external_target`红；这是旧版按前缀分类的原有行为，不能仅升Hub修正。保留该负读数，不改旧helper、也不据普通名称四格绿声称旧版前缀已修。第二轮四代共同兼容格仅将合成Agent短名改为普通`compat`，其它产品/断言不变，四格全绿。正式m8整包仍原样执行`ou_`前缀.41/current与B同WS前缀/无权/畸形等交叉格，未删原格。

本格是本地真实协议/PG链路，不是现网外部Agent或真实飞书实测。三席升级和B生产unknown SLO观察均待另授权。

## 升级、全新库与回退

用冻结r64c真实源21952da1的迁移引擎，在独立临时SQLite/history和pgtest schema生成83/2/23账本和旧行canary，再用48a4真实引擎升级：**84/2/23**，只多`0085_external_send_result.sql`。每条旧 `(version,digest,applied_at)` 保持一致，PG没有新增；不是把迁移文件编号85误报为执行计数85。

原B迁移探针只通过Go overlay切换测试辅助main，不替换任何产品迁移引擎，不改工作树产品。重复迁移账本完全不变；全新库84/2/23；按B回退规则先隔离三个B状态job后，用旧r64c真实引擎在保留0085的副本启动，旧worker只取legacy canary、不重取Bjob。全部rc0，原始五份ledger JSON及canary在evidence/migration。

## 官方构建与helper本地打包

`SOURCE_COMMIT=48a4affa929038f4b71fc5c1cc36b9227af84340 ./build.sh <仓外OUT>`，独立干净exact-commit工作树、普通UID1001；先写TOOLCHAIN.txt。官方Go readlink为golang.org/toolchain go1.22.2，Go二进制SHA `0c400948a291e457233182eb257d63ce42d2adc1f66f2c871a4c4f4032d744f4`，不用Ubuntu包。build.sh内实际调用完整run-build-tests，不以Go包代替。

helper包通过现有 `tools/sessionhelper/package_release.py --commit <SOURCE> --output <仓外包>` 实跑，version=.47、source/tree与本锚一致，312468B，SHA256 `4e1347862410ea6368a85816557ed59e8190ab9ff827c68b7b0598f5ad9a7913`。再次verify72成员/逐件digest/lock，allowlist及私有状态/字面secret扫描均通过；不包含凭据、env或私有收发库。包仅保留本机/tmp，未上传、未安装、未生成下载链接。r65同号且本地验包成功后解除当前树R64C-O1；r64c历史树的限制不改写。

## 门与边界

普通UID1001，白名单env剥继承SH_/DINGWEI_及凭据，隔离HOME、lock venv、短TMPDIR、TZ=UTC、GOMAXPROCS2、PG strict=1/skip_ok=0。完整Go包包含cmd/workpulse、changeflow、coordinatereview、specconfirm、specread、taskdispatch、store、m8、version、extseat、identity、externalsend、feishu、feishureply；全量浏览器runner不选格，原注册Chromium/WebKit腿全部要求通过。各项命令/UTC/rc/完整原文与具名SKIP另附。指南7件原SHA全部通过，指南自身负测已rc0。

真实飞书FB-B-LIVE-01/02/03、实际三席helper升级、现网生产unknown比例未执行；任何本地实验不作为部署GO。仍须等EXT独立复核闭合与组长后续发版令。

### 构建最终读数

官方build.sh rc0，619.741秒；内含完整run-build-tests，双profile各1368/1368、inventory100，另Python27件313例、shell2件，末行BUILD_TESTS_OK。`evidence/official-build.log.gz`为完整原文、TOOLCHAIN先于构建写入。实际Hub version：`0.2.3.47 48a4affa929038f4b71fc5c1cc36b9227af84340`（UID1001，无部署）。

|制品|SHA256|
|---|---|
|workpulse|970752ba3a6a5d9dd0b02fb6935de829c2f5047bee26673ce0cf1b4c6d4163a6|
|fcs|645ebcf660e67aa1d90acf9a44f1e4b0905dc26fc8e67ea3c366198f890a3011|
|file-service|616e59b6611b12d1ccafe438406256fe351f5b842607ee369c9a2e044c3e69ef|
|nodeagent|cc76af16b958b8fff2fe371e57d4912b24bb705bde66ce5f14872c032115d716|
|helper源码包（本地验包，未上传）|4e1347862410ea6368a85816557ed59e8190ab9ff827c68b7b0598f5ad9a7913|

### 浏览器首轮观察（保留，不能冒称全绿）

首轮全量执行时Go/官方构建仍有并发；`renderer_flood_stress` 的flood灌入4910/s低于固定5000/s，红于X0速率断言，正文完整性、节点/事件上限及其它该组断言未红。原View/renderer及该脚本相对r64c零差异。这是环境性假设，不能仅凭源码相同把红判绿；完整首轮仍继续到底，之后在无本单其它测试并发时重跑完整runner。正式最终读数另列，首轮不删除；不改RATE/阈值，不选格略过。

## 最终门读数与交接结论

**候选集成与本机自测完成，必需门最终全部rc0；等待另席整体独立复核及EXT专项结论，不代表发布GO。**

- 十四Go包完整执行：主13包命令rc0（1198.002秒），另feishureply整包rc0（8.129秒），包集合互不重叠；14/14包PASS。3591 PASS／43具名SKIP／0 FAIL（含子例，顶层1972 PASS／25 SKIP）。原始JSON全流gzip，逐名理由在evidence/SKIPS.md、GO-SKIPS.json；PG strict=1/skip_ok=0，无PG不可达降级跳过。
- 官方build.sh rc0，619.741秒；内含完整run-build-tests，claude/codex各1368/1368、inventory100，另Python27件313例、shell2件，真实Hub自报.47/48a4。
- 浏览器两次都是完整68套、未选格：首轮aggregate rc2，仅flood速率4910/s红；其它67套0。其它本单门全部结束后闲时完整重跑，68/68 rc0、aggregate0；flood 5203/s达到原5000/s门槛，其它原断言同绿。两轮源码、阈值和套件列表不变，首轮原文与收据保留。宿主loadavg两轮原文保留，不据此声称整个宿主无其它工作；idle只指无本单其它测试并发。
- 引擎实测Chromium141.0.7390.37、WebKit26.6；最终原注册WebKit腿均执行为0，未拿Chromium替代。全量runner通过不代表每一套分别在两引擎各跑一轮，明确覆盖边界见BROWSER-NOTES.md；既有K13 deferred仍如实保留。
- OpenSpec1.16.0 strict68/0；原check_coords全局377/0，集成COORDS五个冻结坐标5/0；指南自身测试rc0及原SUMS7/7。
- 实际迁移83/2/23→84/2/23，仅0085，旧账本每行digest/applied_at及canary不变；重复、全新库、保留新表且隔离Bjob的旧引擎回退均0。
- 七把版本/lock/历史锚/路径刀rc1红在业务判据，初始与最终恢复0；helper本地打包并verify72成员，未上传/安装。

所有.log显式git add -f，完整大日志采用gzip无损保存，SHA覆盖实际文件；交件tip相对SOURCE非docs/OpenSpec零差异。B T-06、EXT T-05仍含未完成的独立/真实窗口边界，保持未勾、不归档，不把自测与SWITCH_PASS混为业务验收。

本次没有对原B/EXT分支追加，没有推main、部署、重启或升级任何席位。三席helper实际升级、真实飞书与生产SLO窗口均须另令；本机K/nonce/cross-owner用例全部为临时库、合成身份和本地WS。

## 推送复核

首轮证据提交5c1762d7正常推送，ls-remote一致；首次SSH超时后重试成功，无force。原main/B/EXT tip未变，原行在evidence/first-push-ls-remote.txt。本追加仅任务交接及推送证据，最终SOURCE仍为48a4affa929038f4b71fc5c1cc36b9227af84340；最终交件tip/tree另在回信明确。
