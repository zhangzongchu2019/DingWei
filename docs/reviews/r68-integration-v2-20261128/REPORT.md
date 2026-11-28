# r68-v2 重新集成候选

依据组长 S-CONSOLE-HIDE-DISSOLVED-REWORK-20261128 与原 S-R68-INTEGRATION。只集成已指定两项、同步0.2.3.50版本并运行原单质量门；不部署、不推main、不升级席位。第一项Console返工完整门完成、远端核同后才起本分支。

## 输入、合并与版本

- 基 main：3ee430cfc95f11b1543e060eb227d0e4793241aa。
- 输入1：qwen38mvb4/group-comm-any-allow-20261127，752feec8e24274135c1a483ee775d9168b9f4204。
- 输入2：coder56solzzc/console-hide-dissolved-rework-20261128，2600569b6b82ee9753b15494076b014556be95ac；返工产品/测试fec4f5a31，HD7旧红新绿、双引擎各7/7、原9刀＋新优先级刀有效，完整canonical与strict通过。详见该分支docs/reviews/console-hide-dissolved-rework-20261128/REPORT.md，不把原作者漏覆盖的HD3当作HD7证明。
- 集成分支：coder56solzzc/r68-integration-v2-20261128。
- SOURCE：a9b8023dfa06253d43dac7400aa3bfadcb8810ed；tree c14aecc38bbaf91aac86f1580baaa57b6577f2d9。
- no-ff merge1 ac6c926a44fdb0413caae2512d7575fe757d0487：父为main与输入1；merge2 be0b78182ff049ad8b33c57b27ed9d5155a31b91：父为merge1与输入2。无冲突、无历史改写。
- 两来源相对基线45、108文件，交集0；merge2相对基线153文件恰为并集，逐blob不匹配0（含继承文档/证据，不冒称全是产品）。
- SOURCE相对merge2只改8件版本文件，所有blob与旧r68版本提交f38efec3逐字节相同；root/Go/helper一致0.2.3.50，页面无新增版本字面量。

八件版本文件：VERSION、internal/version/version.go、internal/version/helper_0233_test.go、internal/version/version_test.go、tools/sessionhelper/sessionhelper/__init__.py、tools/sessionhelper/tests/test_sessionhelper.py、tools/sessionhelper/tests/test_setup.py、tests/pilot-project-context/local_context_roundtrip.py。仅按原r68批准做法同步版本/历史钉值，未修改发布工具或锁依赖。

## 与旧集成 daf8a6d1 的差异

逐Git blob比较，除docs/openspec外只有internal/m8/console_auth.go和view-service/console-hide-dissolved-regression.js不同，且恰与返工tip对应blob相同。运行件差异只有Console中解散优先的UI可用状态；回归差异是保留HD1～HD6、增加HD7和优先级撤修刀。编组通信、服务端可见性、全部版本位及其它产品字节均与旧集成相同。

文档差异包含：本件新增返工/OpenSpec与证据；新集成报告替代旧r68集成分支独有报告（原旧报告仍可从daf8a6d1读取，不代表删改历史）。完整逐文件差异与合并并集证明见evidence/STRUCTURE.json和r68v2-structure.py。不把文档目录的差异藏成“全树只差两文件”。

运行改动相对main仍在Hub的identity编组策略/Console过滤/Console页面，以及VERSION、Go/helper版本；identitytest仅测试合同。View service、renderer运行源码与所有SQL迁移相对main无变化；构建四件随来源提交重建，制品hash变化本身不表示新增功能。运行件清单见evidence/RUNTIME-FILES.md。

## 规范环境与门读数

普通UID1001，官方Go1.22.2，锁定Python3.12.3，Node22；Chromium驱动Playwright1.56.1，WebKit驱动Playwright1.63.0通过已有Node适配器调用26.6；白名单环境剥离继承SH/DINGWEI，隔离HOME、短TMPDIR、WP路径/回环地址。Go采用PG strict=1、skip_ok=0及专用本地缓存，未读生产。WebKit26.6采用原有用户态libxslt/GIO包装器，未安装系统包。源与命令/UTC/dirty位详见各RUN.json；跑门前df留档。

| 门 | 实际读数 | 原始证据 |
| --- | --- | --- |
| 官方SOURCE_COMMIT ./build.sh（内含完整run-build-tests） | rc0；双profile各1368＋Python27/shell2；四制品已生成 | build/raw.log.gz、RUN.json |
| identity/extseat/m8/cmd/workpulse/version整包 PG strict | rc0；2594 PASS / 37 SKIP / 0 FAIL | go-clean/raw.log.gz、RUN.json、START.json、PARSED.json |
| 同环境main基线同口径整包 | rc0；2585 PASS / 37 SKIP / 0 FAIL | base-go-full/raw.log.gz、RUN.json、PARSED.json |
| SKIP双向差集 | 与main、旧r68均0；双方各37个跳过用例 | SKIP-DIFF.json，逐名/原跳过条件留在PARSED.json |
| 全量浏览器runner无选格 | rc0 / aggregate_rc0，76/76套绿 | browser-clean/raw.log.gz、RUN.json、START.json、browser-clean.receipt |
| OpenSpec1.16.0 strict | rc0，72 passed / 0 failed（最终新增集成变更）；SOURCE时71/0 | strict-final/raw.log.gz、RUN.json |
| check_coords | rc0，checked377 / missing0 | coords/raw.log.gz、RUN.json |
| helper包构建/verify | rc0，73成员，0.2.3.50，准确SOURCE/tree；lock未改；未上传 | package/raw.log.gz、PACKAGE-VERIFIED.json |

helper包SHA256 9b9dd9fc35f0d4c9904b65e517aad07e78800633f210d71ef4f2c02c862eec01，312464 bytes。包从不可变Git对象白名单导出，verify检查禁止私有状态规则；归档本体不进Git，不上传对象存储/消息，不部署。四件官方二进制hash在evidence/ARTIFACTS.json。

本件SOURCE的完整build门在干净树上执行，之后仅新增本件OpenSpec/文档/证据，不改产品或测试输入；最终strict另覆盖文档增量。所有原始尝试保留，不能拿单跑或旧r68绿代替新SOURCE整门。Go计数同时区分顶层与含子项；空identitytest包的skip不算一个被跳过测试。浏览器逐套rc和真实空闲墙钟以本次receipt/原日志为准。

## 交件与限制

SHA256SUMS、原日志压缩前hash和Git对象由VERIFY.py核验；最终tip/tree/ls-remote原行随交件消息核报。作者交件不等于独立复核PASS或发布GO。没有生产操作、helper升级或将源码/二进制上传文件服务；自动收信3e93eaf4、K2 ed4e516b、入站第二段30167150保持冻结，INGRESS-P3按裁定不实施。

环境口径补充：前件所记Playwright1.56.1是Chromium/适配器package版本，不代表WebKit驱动版本。实际WebKit驱动1.63.0、浏览器26.6；已有适配器只包装launch选项并记录实际engine，未替换成Chromium、未改DOM/renderer/断言。文件路径/版本/SHA见PLAYWRIGHT-FILES.json，便于在独立环境复现；本单未修改适配器。

首轮PG整跑同样2594 PASS/37 SKIP/0 FAIL，但启动metadata为dirty=true、tracked diff hash为空，且未保存当时路径清单；原因未证实，不抹成clean或凭猜测定因。首轮完整原日志在go-full保留。后在固定SOURCE的独立干净工作树再次完整PG strict整跑，增加起止status记录，以go-clean作为干净读数；两轮不混写、不以定向单跑替代。

首轮全量浏览器实际75/76绿、aggregate_rc2，唯一renderer_in_console_iframe的iframe-②未找到/view对应frame；同套①③绿。首轮metadata dirty=true与空tracked diff也原样保留。main和候选的同套独立诊断均3/3绿、起止status空，但不能用单跑替代整门或据此确定根因。随后在独立干净同SOURCE工作树不选格重跑全部76套，作为最终读数；未改变产品、测试断言或计时参数。首轮原始browser-full/raw.log.gz与receipt、两份诊断、FIRST-BROWSER-FAILURE.json均留证。

为进一步核实首轮iframe异常，未改源码/断言补main同套10轮（每轮3格）：10/10 rc0，仍未复现该帧查找失败。完整原日志、START/起止status与IFRAME-REPEATS.json均保留；这不能证明首轮根因，也不拿诊断重复充当整门通过。

复核准备：先独立fetch本件分支与旧qwen38mvb4/r68-integration-20261127（daf8a6d1，其祖先含f38efec3），再在本件最终tip运行python3 docs/reviews/r68-integration-v2-20261128/VERIFY.py。校验器需要两边Git对象；不会从文件服务取源码。r68v2-structure.py的原始读数在固定SOURCE生成，最终tip的范围/版本/并集由VERIFY重新计算。

本次四条空闲腿实际墙钟毫秒：180085, 180080, 180083, 180077；半开恢复与其他场景均在无选格全量中执行。
