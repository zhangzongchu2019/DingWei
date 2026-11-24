# S-FEISHU-ACCOUNT-IMPL-B 实施自测交件

状态：实现与本地自测完成，交 qwen 独立复核；既有版本钉值红项分列，真实飞书三格仍SKIP。本文不作独立验收或现网GO。

## 坐标与范围

工蜂 wego-ai/dingwei；分支 coder56solzzc/feishu-account-impl-b-20261124；基 A dad976f71216e4bb88eac2a31de1149369fb395d；设计6b233430e2c00de1e8309b27f38008dd01e9f312 §7／10、qwen设计PASS fe617660。产品提交1bf890237；之后测试提交单列，最终 source／tree见 SOURCE.json，交付tip/tree在回信。

只做成功认证被动观察与现有N3本人脱敏查看。不做新登录／绑定／解绑／提醒／退订／跨app换算或群聊；纯MCP ex-owner没有N3会话时仅采集，不按姓名／union／席名冒用内部owner。默认观察关闭，开启配置与告知、保留／回退见 runbook。

占号已实核main 2c16b482与冻结r64a 9a172c88：identity最高0117；A0118／SQLite0083；B仅PG0119，SQLite不新增。Hub账本23条，全域含独立fanout共24条，不能把编号0119当条目数。占号原行及分域记录在 evidence/OCCUPANCY.json。

## FR 对照

| 判据 | 实现／测试 | 撤修证据 |
|---|---|---|
| FR1-009 成功认证后观察 | Onboarding注册／登录成功钩子；extwire完整签发后Observer；TestFBOnlySuccessfulFeishuAuthenticationObserved、TestFBProductionAuthenticationWiring、TestFBObserveOnlyCompleteOAuthIssuance | M09_register／login／wiring／oauth_hook |
| FR1-009 可信域／owner | 原生SDK、验签webhook独立transient proof，消息摘要绑定；PG当前身份／外部principal精确owner引用；TestFBTrustedAuthenticationProof、TestFBConfigurationDomainProof、TestFBObservationPG | M09_verified_proof／bot_domain／pg_authority |
| FR1-009 补union／冲突／隐私 | 相同权威键补空值，冲突不覆盖；不接受token参数，不持久profile／token／正文；瞬态证明不进普通消息；schema／日志canary断言 | M09_union_conflict／log_privacy／transient／token_schema |
| FR1-009 保留／后台 | 30天观察、7天最小审计；Hub owned维护独立于捕获，每批两表共享200，2秒；TestFBMaintenanceIndependentOfCapture、TestFBMaintenanceOwnedLifecycle、TestFBObservationPG | M09_expiry／cleanup_budget／cleanup_off |
| FR1-010 当前本人 | N3非渲染kernel，API无legacy旁路、不信查询owner／Agent bearer；每次PG权威重核；TestFBAccountN3OnlyMaskedRead及PG直接owner隔离 | M10_sql_owner／api_owner／revoked |
| FR1-010 服务端脱敏／只读 | 短标识全掩码、缺union明示、GET不续期、POST／DELETE405、no-store、无CORS、固定脚本hashCSP；相同正式用例与两引擎393／1280页面测试 | M10_mask／method／no_store／cors |

不做可选展示聚合，保守保留原来源分行；只有同域同owner才具备聚合资格，不因同union猜并。机器人域证明不等于提醒许可或外部实际可达。N3已停用会话因原内核吊销而401，无新平台403，必须改密403；不为改状态码扩展新认证查询。已认证POST405，未认证先N3拒绝，与全Console路由扫描一致。

## 删除面与固定迁移测试

保留全部既有测试函数／安全断言。cmd/migrate_refuse及m8/claim-client固定迁移清单追加0119，未从待测runner动态构造expected。A原FR1-009/010的“B表不存在”是Phase A排除范围；本B分支明确改成B表必须存在，原A冻结分支未改。A原SCOPE_VERIFY仍只代表A源锚，不在B当前树上伪装其通过。

扩跑相关 store/migrate 整包发现既有固定清单未随A0118更新：本轮补A＋B两条到硬编码名单；并发runner全域22→24、Hub21→23、缺0108夹具20→22、双轨表47→54（A5＋B2）、升级新增表34→41及新增账19→21。逐条一次、重跑幂等、旧表／digest／applied_at不变、域隔离断言全部保留；明确允许的七张新增表逐名列出，不用前缀宽泛豁免。

首轮helper仓储闸因新增测试两处SystemCtx计数17→19而红，已将测试改成显式测试租户AccessCtx，未调高门限或新增豁免。所有开发失败／修正轮与最终运行分列，不拼局部通过为整包通过。最终测试删改原文对照见 TEST_CHANGE_AUDIT.json。

## 真实飞书 SKIP

- FB-LIVE-01：真实机器人注册／登录被动补union；未获真实认证／账号操作窗口。
- FB-LIVE-02：真实MCP OAuth完整签发后观察并核ex-owner；未获真实OAuth授权窗口。
- FB-LIVE-03：业主实际N3本人账号列表与跨app来源核对；未获现网访问窗口。

本地SDK／HTTP／WS／隔离PG、fake OAuth和两引擎页面不冒充真实飞书现场。不部署、不推main、不出构建件，不改r64a或A受审分支；独立复核待qwen。

## 最终门读数

产品／测试源6ff8ce6767839b533af68562b2b7ee2e52857d57，tree94c5425e943d4796fc18392e9b38327443149831；最终Go与helper均在此源、UID1001、隔离HOME、剥继承SH_／DW_／DINGWEI_／DATAD_环境执行。Go TMPDIR=/tmp/b4g（8字符），HUB_TEST_PG_STRICT=1。Go1.22.2来自Ubuntu包，仅测试，无发版制品。

| Go整包 | rc | pass／skip |
|---|---:|---:|
| workpulse | 0 | 302／8 |
| m8 | 0 | 1732／45 |
| store | 0 | 706／5 |
| version | 1 | 4／0 |
| feishuaccount | 0 | 9／0 |
| identity | 0 | 216／0 |
| feishu | 0 | 27／1 |
| bus | 0 | 15／0 |
| extwire | 0 | 16／0 |
| feishulogin | 0 | 125／0 |
| mcpgw | 0 | 384／6 |
| migrate | 0 | 46／0 |
| httpapi | 0 | 69／0 |

Go合并命令rc1，唯一失败TestR60ReleasePins（旧钉0.2.3.40，当前基线0.2.3.43）；源文件与A／原main逐字节一致，沿用组长允许的既有基线项，不改、不隐去、不混报全绿。基线原日志及声明在evidence。表内pass／skip为含子测试的Go事件；每个SKIP名称与条件在SKIPS.json，B自身的隔离PG正反测试均实跑。

完整scripts/run-build-tests.sh rc0；claude／codex各1299/1299、inventory97，Python27／shell2及真实HTTP/IPC/PG尾门完成。浏览器runner全量60/60 rc0，未选格；新增本人页在Chromium141.0.7390.37及WebKit（Playwright1.56.1 API reported26.0，使用既有2359用户目录wrapper）跑393px DPR3／1280px，DPR在带meta页面后核验。没有把仿真浏览器当作真实iPhone／飞书验收。

浏览器运行锚e11fc07a8；后续到6ff仅修改account/migrate的Go测试文件，浏览器／runner／应用生产代码逐字节相同，见BROWSER_SOURCE_EQUIVALENCE.json；未用产品改动后的旧UI日志冒充新UI门。默认WebKit缺系统库的探针rc3单列browser-env-missing.log.gz；实际全量门使用已存在的用户目录运行环境，没有sudo安装或降级为单引擎。

OpenSpec validate --all --strict 60 passed／0 failed。21把撤修刀均业务红，恢复rc0；每刀命令、UTC、首红句、日志SHA与源锚在MUTATIONS.json。M09_token_schema是向隔离迁移注入token列的持久化边界负态，不能说曾在真实上游token上操作；其它刀撤除生产保护／挂点。编译、panic和环境错误均不计有效刀。

完整门UTC窗口：Go 2026-11-24T00:09:38.817301+00:00～2026-11-24T00:25:47.456921+00:00；helper 2026-11-24T00:05:01.489271+00:00～2026-11-24T00:14:19.518212+00:00。原始Go JSON事件、helper／浏览器及严格规格日志均gzip入Git。开发轮与修正后的最终轮分开：仓储闸SystemCtx计数、固定迁移清单、过长TMPDIR两socket环境红均不记通过；最终短TMPDIR两socket原用例转绿、cmd整包0，未为此改socket产品或放宽断言。

复跑校验：python3 docs/reviews/feishu-account-impl-b-20261124/VERIFY.py（源／证据与完整终态校验，不替代独立执行）；MUTATE.py --revision 6ff8ce6767839b533af68562b2b7ee2e52857d57 --out /tmp/fb-review-mutants 可隔离复跑21刀及恢复。A原验证器仅在其源锚有效；本B验证器核当前B源。等待qwen独立复核与组长真实飞书窗口，不自行发布或归档。
