# S-FIX-R14-FAKECLOCK-RACE 检查点

仓库wego-ai/dingwei；分支coder56solzzc/fix-r14-fakeclock-race-20261204。SOURCE `a63c3b9e040391d60fccc52b57d185c7662c1c51`，tree `238691e35cdd5325baed0ae09e27172b8e63f713`，唯一父main `c3423c47eb96ea5a8cce83d4105c3cddf7793b6c`。只改4个_test.go，产品/迁移/授权/版本零差异；本片等待独立复核，不作上线或全m8 race通过声明。

## 问题与修复

原R14共享夹具直接读写time.Time，测试推进时间与WebSocket退出诊断读取Hub.now并发。修前完整^TestR14 -race-count3确实复现PendingMaintenanceJoinsLifetime与S008ActualAgentLateReplyDoesNotRenew两项DATA RACE。r14Env改用atomic.Value保存完整time.Time，通过now()/setNow()统一读取与推进；普通墙钟、回拨、纳秒精度、时区与完整快照均保留。4个测试文件的原177条r14Assert/Fatal/Error断言规范化getter写法后逐行保留，全部原等待阈值/业务逻辑不变。

新增TestR14FixtureClockConcurrentSnapshots通过真实Hub.now读取，先检推进/回拨可见，再用1写2读并发验证两个完整时间快照。其余三文件仅将旧fixture时间字段读取改为getter。详见SOURCE.json与Git差异；不改运行时代码来掩盖夹具问题。

## 原文门与撤修

| 运行 | native rc／读数 |
| --- | --- |
| main修前完整^TestR14，race/count3 | rc1；40顶层、65含子项具名各3次：193 PASS／2 FAIL／0 skip |
| 修后完整^TestR14，race/count3 | rc0；41顶层、66含子项具名各3次：198 PASS／0 FAIL／0 skip |
| canonical run-build-tests | rc0；claude/codex各1497项、109文件；27 Python／2 shell完成 |
| OpenSpec all/strict | rc0；89 passed／0 failed |
| unsafe-clock撤修 | rc1；新增探针3次：1 FAIL／2 PASS，DATA RACE落在去同步存储 |
| frozen-clock撤修 | rc1；新增探针3 FAIL，具名R14_FAKE_CLOCK_ADVANCE_AND_ROLLBACK_VISIBLE |

不把撤修3次总rc1写成每次必红；整组修后阳性门在两刀字节还原后执行，工作树clean。两刀只有本件夹具文件差，patch原文压缩保留，均非编译/启动错误。原unsafe race与frozen业务断言原文不改。

基线顶层40项全部留在修后，唯一新增是并发快照探针。Go JSON逐项run/终态exact_three核验，未筛掉旧例、未改skip或测试退出码。初步dev-clock-race是commit前dirty开发读数，不拿它冒称main拥有新增测试或正式SOURCE已通过。正式SOURCE门以fixed-r14-race/canonical为准。

测试进程整体上限baseline20m、fixed25m；实际Go包耗时849.119s与842.257s，均在原20m内结束。此为整进程看守预算，业务等待/TTL/回拨边界均未放宽。固定源码后完整R14与canonical独立并跑；基线独立运行。配置、命令、UTC、df、全部原文/压缩双SHA随件。

## 范围与未运行

PG严格变量HUB_TEST_PG_STRICT=1／HUB_TEST_PG_SKIP_OK=0，^TestR14包含原PGNameCheck测试并各3次，无skip；不冒称整个m8包或PG六包已跑。普通uid1001，Go1.22.2/Python3.12.3既有环境，隔离HOME/GOCACHE与真实短TMPDIR，显式本件数据库/loopback，未继承SH/DINGWEI在线值。未安装任何依赖。

全m8非race整包、全m8 race、其它PG包、浏览器runner、真实飞书、build.sh发布、生产/部署均NOT_RUN；仅测试夹具改动，完整R14族与canonical是本片验证范围。S-FIX-EXT-CAP-OUTAGE-RACE仍独立1a57e593，本片基main且未混入该修复。未并main/lite。

L03原SOURCE6a28dbda完整race aggregate1不变；专属61×3=183 PASS及23红项a/b/c最新裁定补记已在lite分支2995607f。b/c仍由qwen核diff路径决定，不因本片自测绿改写L03原红，也不声称其它ACK/HIO/selfupdate观察已修。

## 复验与清理

python3 docs/reviews/fix-r14-fakeclock-race-20261204/VERIFY.py；sha256sum -c SHA256SUMS。VERIFY校验全部原文与HEAD blob、SOURCE父/四测试范围、177原断言、实际run计数与两刀、canonical profile，不能以摘要代替原文。首次证据推送并ls-remote核后，仅清本件S/T；清理实证与最终远端tip随后追加。私有env.json不入库，证据/工具链/共享缓存/他席保留。

## 推送后收口

证据检查点2ed972d40f5634b2c4c0c1f3a86d32eaf33ca20c已push/ls-remote一致后，仅删本件scratch与短tmp合计1924429536表观字节，无进程cwd占用；W+S+T表观3109227344→1184797808字节，非全席总量。工作树与全部证据/冻结件、共享缓存、venv、工具链、他席件保留。清理后再次独立VERIFY与文档strict，产品门未重复。

```text
Filesystem         1B-blocks          Used    Available Use% Mounted on
overlay        1373754650624 1032395935744 279473721344  79% /
overlay        1373754650624 1032395935744 279473721344  79% /
/dev/vda3       474918653952  227614547968 227882668032  50% /data/ai-dev-data
```
