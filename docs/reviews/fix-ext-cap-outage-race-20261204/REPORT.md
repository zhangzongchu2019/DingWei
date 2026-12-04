# S-FIX-EXT-CAP-OUTAGE-RACE 检查点

仅测试夹具，自测完成后交独立复核；不自验收、不并main、不部署。仓库 wego-ai/dingwei；分支 coder56solzzc/fix-ext-cap-outage-race-20261204。SOURCE 8c6133067d7070e64cae02eaf555a2fcba1d664b，tree 0c363f17012e93fdd373be687f22651f18c48e1e，唯一父main c3423c47eb96ea5a8cce83d4105c3cddf7793b6c。SOURCE只改 internal/m8/external_send_test.go，后续只有文档/证据。

## 原因与修复

原夹具在subWire建立真实WS之后直接替换Identity.Store，并在defer中先恢复原Store；Hub退出诊断ownerKeyForKey读取同字段，两侧无同步。原main写点external_send_test.go:210、读点hub.go:5852，原始race堆栈完整保留。它是测试注入/收尾次序的竞争，不将其改判产品权限故障。

采用组长允许的“起WS前装故障代理”：externalHubFixture新增可选beforeWS配置，正常调用不变；本用例在WS读者启动前一次性安装代理。初始协商仍通过真实底层Store；之后只atomic.Bool打开原GetAgent故障，不再替换/恢复Store指针。代理与底层只属于本用例的独立Hub，生命周期结束后一起清理，无共享Store泄漏。配置前检查该测试WS尚未连接；顺序反例命中EXT_CAP_OUTAGE_PROXY_MUST_PRECEDE_WS。此标记仅测试断言，不是新产品错误码。

首条原WS消息直到用例结束的业务段与main逐字节相同（business-assertion-parity.json）：协商支持、故障拒绝、durable=false及无业务结果落库条件均未放宽。故障关闭刀在原outage failed open断言处三轮红，证明真实故障与业务断言仍有效。未修改任何生产Go、SQL、版本、helper、授权/协议或前端。

## 三轮race与撤修

每行命令为Go原生-race -json -count=3；目标用例完整名为TestExternalCapabilitySurvivesDirectoryOutageWithoutLegacyFallback，无跳过。每次实际run=3，原始native rc不改写。

| 读数 | native rc | 实际结果 |
| --- | --- | --- |
| 本轮main修前 | 1 | DATA RACE；{'run': 3, 'fail': 1, 'pass': 2} |
| SOURCE修后 | 0 | 3 PASS、无DATA RACE |
| 恢复main原整个夹具文件 | 1 | DATA RACE；{'run': 3, 'fail': 1, 'pass': 2} |
| 将setup移到subWire之后 | 1 | 3 FAIL，EXT_CAP_OUTAGE_PROXY_MUST_PRECEDE_WS；无编译或环境失败 |
| 将故障开关true改false | 1 | 3 FAIL，原outage failed open；不以编译/环境失败计红 |
| 恢复SOURCE、相关外发用例组 | 0 | -run ^TestExternal(Hub\|Capability\|PG)，8个顶层用例各三轮、含子项57 PASS、零跳过；目标也run3/pass3 |

三份非Git刀副本从固定SOURCE经Git归档导出；每份3862个Git blob逐项核验，只有external_send_test.go不同，非测试产品字节全部相同。源/变异文件SHA及命令、UTC、native原文见mutation-copies、mutation-product-parity及各RUN。恢复旧文件刀直接取main Git对象；安装顺序刀只移动三行setup循环；故障刀仅true→false。

## 其它完整门

- bash scripts/run-build-tests.sh：rc0，claude 1497项/109文件 rc0；codex 1497项/109文件 rc0，并含后续27 Python与2 shell原门。
- PG strict完整internal/m8：go test -json -count=1 -p=1 -timeout=30m ./internal/m8，rc0；顶层1126 PASS，含子项1947 PASS，24 skip。跳过项逐名及原始条件在SKIPS.md，不计PASS。
- OpenSpec1.16.0 all/strict/no-interactive：rc0，89 passed/0 failed，完整原文strict.log.gz。
- 全m8的-race-count3、L03八包race重跑、全量浏览器、build.sh、真实飞书/凭据/部署：本小单NOT_RUN。三轮race限定为目标及相关外发组，不能冒称全包race通过；完整无筛选m8是上列非race门。无系统/运行时依赖安装。

## O-EXT-CAP-OUTAGE-FIXTURE-RACE 与L03原文

按组长裁定登记此既有夹具观察；L03内不修、不删除原红。原双边证据均来自lite分支固定tip8afe20e29bc84d5b4909410e9b1005900a770a9a：docs/reviews/lite-helper-l03-20261204/evidence/race-existing-fixture-candidate.log.gz与race-existing-fixture-main.log.gz，各有同名RUN.json及race-existing-fixture-comparison.json。candidate SOURCE6a28dbda97cf34c3a2333f0e03be37775c4452d9/main SOURCEc3423c47，同机同环境原-race-count3两边native1/DATA RACE。

本报告evidence/L03-前缀文件为Git对象逐字节副本；原commit/ref/path/blob与存储/解压原文SHA在L03-fixed-coordinates.json。独立复核可额外fetch coder56solzzc/lite-helper-impl-20261204取得8afe原对象核验，不能将复制日志冒称本轮新跑。

L03原完整race aggregate1还包含原OBSERVATIONS.md逐项列出的其它失败及O-LITE-L03-SELFUPDATE-HEALTH-10S归属未定；本小单只修outage夹具，不删除/放宽那些项，不凭此自判“除这一项外全绿”。已以3ea0047e2eb9向组长补原文坐标并核对余项口径（发送仅local_queued，不冒称已核收）；没有将旧红改写成新绿。后续如有明确裁定，另追加说明，保留本次原文。

## 环境、证据与收口

普通uid1001，沿用既有Go1.22.2/锁定Python/临时PG，不继承SH/DINGWEI运行实例配置。HOME/GOCACHE仅本件/data scratch，TMPDIR为真实短/tmp/c56exr，数据库/WS只在隔离测试和回环地址；env.json私有不入Git。各大门前df -B1原文随件，均高于100GB。VERIFY.py核全部无损日志双SHA、Git父关系/唯一测试文件、原业务段、三轮次数、具名撤修与原双边Git对象；所有原红保留。

推送并ls-remote核对后，仅清本件S/T并追加删除清单、前后占用与df；工作树/在办/冻结/证据/共享缓存/工具链及他席件保留。不自动合并本修复到lite或main，不开启L04。

## 推送后收口

检查点c0b35d986b052e10110e77211130eb466c033d2f已push并ls-remote一致后，仅删除本件S/T合计3017323909字节。无进程cwd/argv占用、无遗留Git检出；本片W+S+T表观占用4202393959→1185070050字节，非全席总量。所有证据/在办与冻结件/共享缓存/工具链/他席件保留。

```text
Filesystem         1B-blocks          Used    Available Use% Mounted on
overlay        1373754650624 1032375746560 279493910528  79% /
overlay        1373754650624 1032375746560 279493910528  79% /
/dev/vda3       474918653952  225033453568 230463762432  50% /data/ai-dev-data
```
