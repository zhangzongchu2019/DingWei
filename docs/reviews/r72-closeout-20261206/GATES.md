# r72 结项门读数（方案甲第 3 步）

工作树 /home/is3/dw-r72-closeout，分支 qwen38mvb4/r72-closeout-20261206，基＝发布提交 5fec7fa5335bbe4102f62d6ae7b31f7502422e29。产品树对发布提交零差（只动 openspec 与 docs）。

## 环境

env -i、隔离 HOME（mktemp /tmp/qwr72ch.*，软链 /home/is3/.embedded-postgres-go）、短 TMPDIR（/tmp/qwr72ct.*）、GOPATH=/home/is3/go、GOCACHE=/home/is3/.cache/go-build、GOTOOLCHAIN=local、GOFLAGS=-mod=readonly、GOPROXY=off、GOSUMDB=off、GOMAXPROCS=2、LANG=C.UTF-8、TZ=UTC；PG strict：HUB_TEST_PG_STRICT=1、HUB_TEST_PG_SKIP_OK=0、PGTEST_BIN=/tmp/qwen-b1-canon/wrap/pgtest-cache-wrapper.sh、DW_DESKTOP_INTEGRATION_PYTHON=/opt/dingwei/sessionhelper-venv/bin/python3。Go＝/usr/bin/go 1.22.2（官方钉定）。串行单 PG 链，-count=1 -p=1。

df（开跑前）：overlay 3.7T 2.9T 619G 83% /；loadavg 开跑前 10.71 11.02 11.92。df（首链结束）：616G；loadavg 14.38 14.30 14.37。均高于 100GB 下限（㊿-补256）。

## 归档与测试输入耦合核查

八包 Go 代码与测试不读本次 11 个归档变更目录（grep 零命中）；唯一 openspec 活读 internal/store/task_dispatch_compat_test.go:269（r10 rollback.sql）位于 TestR10OldR48HubUpgradeAndRollbackOnIsolatedCopy，exact-r48 二进制缺省即 t.Skip（既有行为，r10 于 2026-11-08 已归档，不受本次影响）。故首链（归档前开跑）与归档后状态对本门读数等价；m8 复跑在归档后工作树执行。

## openspec

`openspec validate --all --strict --no-interactive`（1.16.0，归档后）：rc0，**103 passed／0 failed**（28 变更＋75 主规格）。原文 evidence/openspec-all-strict.log。

## go build

`go build ./...` rc0（14:45:51Z～14:46:23Z）。原文 evidence/closeout-build.log。

## 八包 PG strict（GOMAXPROCS=2，串行单链）

| 包 | rc | 时长 | 备注 |
|---|---|---|---|
| cmd/workpulse | 0 | 1292.722s | 零 SKIP |
| internal/changeflow | 0 | 0.104s | 零 SKIP |
| internal/coordinatereview | 0 | 9.097s | 零 SKIP |
| internal/specconfirm | 0 | 0.012s | 零 SKIP |
| internal/specread | 0 | 0.199s | 零 SKIP |
| internal/taskdispatch | 0 | 99.816s | 零 SKIP |
| internal/store | 0 | 294.310s | 零 SKIP |
| internal/m8（首跑） | 1 | 1811.916s | 唯一红见下；原文保留 |
| internal/m8（复跑） | **0** | 1764.376s | 零 SKIP、零 FAIL |

### m8 首跑唯一红＝已登记观察 O-M8-SESSIONDIAG-1S-LOAD

- 具名：TestSessionDiagnosticsRevokeAndShutdownReasons/revoked，session_diag_test.go:237「condition not met before timeout (1s): lifecycle reason」。
- 该格为 r72 集成期间已登记的负载敏感 1s waitFor 观察（O-M8-SESSIONDIAG-1S-LOAD，见 docs/reviews/r72-integration-20261205/REPORT.md 与 KB B4 报告；路径对 main 零差量）。首跑开跑时 loadavg 16.74（高于安静阈 16）。
- 处置按 r71/r72 先例：原文保留（evidence/closeout-pg-internal-m8.log），安静负载隔离复跑该用例 count=1×3 全 rc0（evidence/m8-sessiondiag-isolated-1/2/3.log，load 15.89→15.42），再整包复跑 rc0（evidence/closeout-pg-internal-m8-rerun.log，15:50:05Z～16:19:34Z，loadavg 起 14.83 止 14.31，均低于 16）。
- 复跑整包内该用例通过，无其它 FAIL／SKIP。不作新红放行、不改写首跑原文。

## 清账机器核对

check_coords.py：checked=810 missing=0（rc0），evidence/check-coords.log。

## 结论

方案甲第 3 步门全绿：openspec strict 0 失败；八包 PG strict 全 rc0（m8 以安静复跑 rc0 为准，首跑唯一红为已登记观察并附隔离与整包复跑证据）。
