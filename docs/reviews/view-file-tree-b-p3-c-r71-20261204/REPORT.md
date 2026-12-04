# 文件树 B P3-c：并入 r71 main 后完整续跑

本件是 **P3 最终实施交件／待独立复核**，不是自我验收 PASS、合 main、部署或版本位变更。固定 SOURCE 为 `9d8c57c66e0fc2320881f75e59dfa50f59ea88e4`，它是前一 P3 检查点 `91c3cc1b7fcc0476b9aa647be318431096609abb` 与新 main `c3423c47eb96ea5a8cce83d4105c3cddf7793b6c` 的无冲突 merge；两个父提交均可用 Git 核对。merge 提交已经推送并核对 `ls-remote`。P3 产品提交仍为 `91a8787094b704d331ee16678a893998458a0651`，本轮证据提交不改产品。

无新增迁移，0126 未占用；外部 lite 继续按 C-03 标 **BLOCKED／NOT_RUN**；真实镜像、凭据、同步和现网动作均未启用。

## 组长阻塞裁定的闭合

| 裁定项 | 本轮实测 |
| --- | --- |
| 新 main 后标准 build 必须 rc0；guide-staging 转绿 | **rc0**。Claude 与 Codex helper profile 均 **1497/1497**，`BUILD_TESTS_OK helper_profiles=2 python=27 shell=2`。guide-staging candidate/main 各三次均 rc0。 |
| stream-json／dispatch／update-release 同环境归属 | 三个指定模块 candidate/main 各三次，共 18 次：candidate **9/9 rc0**。guide-staging 6/6、update-release 6/6 rc0；dispatch candidate 3/3 rc0，main 第一次 rc1、后两次 rc0。main-only 间歇原文完整保留；无 candidate-only 回归。两侧 `tools/sessionhelper` 字节相同。 |
| Go 变化后六包 PG strict | 最终 **rc0**：1887 顶层 PASS／3215 含子测试 PASS，24 顶层具名 SKIP／42 含子测试，0 FAIL。首轮一次 PostgreSQL 40P01 未隐藏，见下节。 |
| runner 非零逐项 main 对照 | 102 套实际完成，95 rc0、7 非零，aggregate rc3；七个残余均在 main 得到**相同 rc**，无 candidate-only 残余。文件树八套双引擎全 rc0。 |
| flood 低负载三对，不挑轮 | 固定六轮全部 **rc0**，三对双方均完整接收。flood 接收时间 candidate/main 分别为 0.9752、0.9922、0.9706；late-order 为 1.0070、0.9993、1.0078，未复现约 9% 候选减速。 |

## 标准 build 与 helper 对照

原始门日志为 `raw/build/run-build-tests.log`，返回码记录为 0。前次 DEF-GUIDE 阻塞已由新 main 正式修复闭合，不再依赖 scratch 对照或豁免。

`raw/targeted/results.tsv` 记录三个模块、每侧三次的开始／结束／rc。`test_dispatch_lifecycle-main-1.log` 保留 main 唯一一次失败；candidate 同模块三次全绿。`helper-diff.txt` 为空，不能把该 main-only 间歇写成本件回归。

## 六包 PG strict：最终绿，首轮失败保留

包为 `internal/repotree`、`internal/store`、`internal/store/migrate`、`internal/specread`、`internal/m8`、`cmd/workpulse`。最终按包读数见 `raw/pg/pg-final-summary.json`，24 个顶层 SKIP 名称逐条见 `raw/pg/PG-FINAL-SKIPS.txt`。

首次六包运行 rc1，m8 的 `TestExternalSeatSenderReplyRoundTripPGAndHub` 遇 PostgreSQL deadlock `40P01`。该轮日志与 rc1 未删除。随后精确测试 candidate/main 各三次全部 rc0；m8 整包以 `-p=1` 重跑 rc0（1256.672 秒）。最终汇总使用五个首轮绿包加 m8 整包绿复跑，明确保留首次失败与归属过程，不宣称“一次运行从头全绿”。

## 全量浏览器 runner

候选完成 **102 套**：95 rc0；`feishu_contacts` rc1、`console_feishu_contacts_panel` rc1、`renderer_idle_stream_http2_webkit` rc3、`console_safari_ux_chromium` rc1、`console_safari_ux_webkit` rc1、`renderer_delivery_status` rc2、`console_view_startup_webkit` rc1；aggregate rc3。因此**不宣称全 runner 全绿**。

上述七项均已在同环境 main `c3423c47e` 直接复跑，rc 逐项相同，命令和日志见 `raw/browser/main-comparison.json` 与 `main-*.log`。此前 `console_task_board` 的非零本轮已转绿。文件树 panel／preview／copy／admin 的 Chromium／WebKit 八套、真实 PWA 双引擎、正式 `renderer_flood_stress`、`renderer_cli_view` 均 rc0。P1～P3 已交撤修刀证据不因正常格绿而省略。

## flood 固定三对

计划在读数前写入 `raw/flood/PLAN.md`；实际驱动、逐秒 loadavg、六个 log/readings 与 renderer/script SHA 均入 Git。顺序固定 main-1→candidate-1→…→main-3→candidate-3，RATE=6000、SOFT_CAP=20000、MARGIN=100，默认工作量与断言不变，不挑轮。

六轮全 rc0；每对双方 flood 都到 `last_seq=100002`、late-order 都到 `30002`，`text_same=true`、`calm_complete=true`。逐对数值见 `FLOOD-SUMMARY.txt` 和 `flood-summary.json`。三对 flood 候选接收均略快，late-order 最慢差为 +0.78%；本轮没有复现 O-TREEB-FLOOD-PERF 的约 9% 候选退化，也不再用“无双方完整接收的一对”作为开放理由。r72 集成采样可作为例行观察保留，最终性能判定仍由复核方作出。

## OpenSpec、范围与交接

OpenSpec 1.16.0 `validate --all --strict`：**90 passed / 0 failed**，原始日志在 `raw/openspec/`。T-05 的实施与规定总门已执行，故勾完成；这不表示独立复核 PASS，也不把七个 main 同残余写成全 runner 绿。外部 lite 仍按裁定排除。

全部证据纳入 Git，附 `SHA256SUMS`；原始读数位于本目录 `raw/`。每个大门前 df 已记录，本轮可用空间约 491GiB，满足不低于 100GB 的规则。
