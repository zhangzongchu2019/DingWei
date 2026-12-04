# 文件树 B P3 计划件门读数

## 范围

基线 `36fc4b5bfad2710f9dd0a3074115944b0e811243`，计划 SOURCE `1f6c8cf9694417fdcfee147b30b8994d6489c827`。相对基线只有 `docs/` 与 `openspec/` 文档变化，没有产品、常驻测试、迁移或版本位变化。本件是实施计划与 P3-01 裁定请求，不是 P3 产品完成或整门放行。

## 读数

- OpenSpec 1.16.0 `validate --all --strict --no-interactive`：rc=0，88 passed / 0 failed。
- build attempt1：rc=1；调用时未使用锁定 venv，helper discovery 只发现部分用例，是环境调用错误，不计业务红。
- build attempt2：锁定 `/opt/dingwei/sessionhelper-venv/bin/python3` 后双 profile 均收集并实际跑完 1485（1473+12），但均 rc=1。失败名为 `test_guide_staging...boundary_counts_zero_one_two`、`test_dispatch_lifecycle...real_blocked_stdin...`、`test_helper_control_commands.test_native_failure_reports_observed_reason`／`test_cost_native_result`。
- build attempt3：双 profile 均实际跑完 1485，但均 rc=1。失败名为同一 guide 格、`test_dispatch_lifecycle...real_blocked_stdin...` 与 `test_admission_committed_before_deadline_wins`；两轮失败集合不完全相同。

这些失败都位于本计划未修改的 helper，单轮 1473 用例约 776–783 秒，不是成批 0 秒失败；当时根盘有数百 GiB 空闲，不是 ENOSPC。本文不归因、不把它们写成 P3 产品业务红，也不宣称标准 build 门通过。P3 产品交件前仍必须在合并后的固定 SOURCE 重跑并取得 rc=0；计划先行提交用于取得 P3-01 裁定，避免在错误复制协议上实施。

原始日志、rc、起止时刻和 SHA256SUMS 同目录。没有现网、部署、真实凭据或生产授权操作。
