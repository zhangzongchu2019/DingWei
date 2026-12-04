# 文件树 B P3-c 总门检查点（BLOCKED：build 未达到 rc0）

本件是总门读数与阻塞交件，**不是最终 PASS、合 main、部署或版本位变更**。最终 SOURCE `d4c2bd630f9ac8e24cab411cd9c494cf949a4cb3`；产品提交 `91a8787094b704d331ee16678a893998458a0651`。SOURCE 相对 P3-b `d7d92eb686b3e79b2a80bf2fbf6ac7d8b260f06c` 只修改全局 Markdown M-I2 撤修锚点，Go 与 renderer 字节零差。

切件及交件前远端 main 均为 `1d5941bc690182d7c54250833e665229f9614cb5`，已是分支祖先；无更新可 merge、无冲突。无新增迁移，0126 未占用；真实镜像／凭据／同步未启用。

## 已完成的 P3 产品面

- P3-a：父页 snippet 闭集、不可变确认事务、写前 SHA-256、待确认忽略不排队、权限失败手动选文与实例清理；iframe 保持零脚本。
- P3-b：HTTP(S)／mailto 链接闭集、`target=_blank`、`noreferrer noopener`，自动弹出 0、真实 HTTPS 点击仅一次、CLI 写 0。
- 管理页：主 principal＋平台管理员双门，既有 API 唯一数据通道，精确对象确认，principal generation=0、group generation 显式填写，输入闭集、安全 DOM 与失败如实。
- 全 runner 暴露的全局 M-I2 阳性对照旧锚点已在 SOURCE 修复；修复后完整 Markdown 注入套件（含阳性对照）rc0。

## 门结果汇总

| 门 | 实测结果 |
| --- | --- |
| 标准 `scripts/run-build-tests.sh` | **BLOCKED**。三轮完整跑均 rc1；最终轮 Claude 1485/1485 rc0，Codex 仅既有 guide-staging 格失败、rc1。未满足“最终产品件须 build rc0”。详见下节。 |
| 六包完整 PG strict | 在 `d7d92eb68` rc0；**1871 顶层 PASS／3189 含子测试 PASS，24 顶层具名 SKIP／42 含子测试，0 FAIL**。最终 SOURCE 仅改独立 JS 测试，`*.go` 零差；未把这次 strict 冒充为在 d4c2 重跑。 |
| OpenSpec 1.16.0 strict | 最终 SOURCE rc0，**88/0**。 |
| 全量浏览器 runner（最终 SOURCE） | **100 套完成，92 rc0、8 非零，aggregate rc3**。正式 flood、CLI、M-I2、Console specs、panel／preview／copy／admin 双引擎、真实 PWA 双引擎均 rc0。非零逐项见 `BROWSER-SUMMARY.txt`，不宣称全绿。 |
| flood 三对 main→candidate | 预定六轮全部完成、未挑轮；**六轮均 rc1**。推送速率差约 +0.0334%～−0.0668%，没有约 9% 推送退化；接收侧没有双方均完整的一对，不能作有效配对比较，O-TREEB-FLOOD-PERF 仍未闭合。 |
| 外部 lite | 按 C-03 **BLOCKED／NOT_RUN**，不以内部 principal 冒充外部 PASS。 |

P3-a／P3-b 原始刀证据继续有效：copy 7 刀×2、preview 14 刀×2、admin 5 刀×2 均红在业务断言。最终全 runner 的正常格不能替代这些刀，故两份检查点证据一并交复核。

## build 三轮与归属（不隐藏失败）

1. `d7d92eb68` 第一轮 rc1：Claude rc0；Codex `test_claude_stream_json_user_frame_boundary_counts_zero_one_two` 超时。
2. `d7d92eb68` 第二轮 rc1：Claude 另有 `test_prior_nonterminal_wait_is_aborted_before_replacement_dispatch`；Codex 有 `test_actual_hung_candidate_deadline_is_independent` 与上述 guide 格。干净 main 对这两个新增模块的单模块复跑均 rc0，因此不把它们写成“main 同格红”。
3. 最终 SOURCE 第三轮 rc1：Claude rc0；Codex 仍只有上述 guide 格，1473 项中 1 FAIL，附加 12 项全绿。

干净 main `1d5941bc` 在同一锁定 venv、同一 Codex guide-staging 模块中同一格 rc1，25 项原文保留。最终 SOURCE 相对 main 的 `tools/sessionhelper`、build/helper runner 均零差。**反复出现的 guide 阻塞属于 main 既有问题；本件未改 helper，也不擅自拿返工中的测试文件替换正式门。**

因此 T-05 不勾完成，P3 最终交件仍被“build 必须 rc0”卡住。需要组长提供 DEF-GUIDE 修复进入 main 后的新坐标，或对该总门阻塞另作明确裁定；在此之前不继续无意义地跑到绿。

## 全 runner 的 8 个非零项

`feishu_contacts`、`console_feishu_contacts_panel`、`renderer_idle_stream_http2_webkit`、`console_safari_ux_chromium`、`console_safari_ux_webkit`、`console_task_board`、`renderer_delivery_status`、`console_view_startup_webkit`。完整 receipt/log 保留；其中本件要求的文件树、真实 PWA、flood、CLI、Markdown 注入格全部 rc0。前一轮 M-I2 锚点失败和 Console specs 偶发失败在最终轮均 rc0。

## flood 配对限制

计划先于读数固定在 `raw/flood/PLAN.md`：同一候选压力脚本、默认工作量、RATE=6000、原阈值与断言，顺序 main-1→candidate-1→…→main-3→candidate-3。六轮逐秒 loadavg、meta、rc、log、readings 全留存。高负载下多轮页面未收齐，六轮 aggregate rc1；本件不删红轮、不改阈值、不追加挑选轮次，也不把推送速率相近扩大解释为接收性能已经恢复。

## 证据

`raw/` 含 build 三轮与 main 对照、PG strict 全日志及 SKIP 原因、OpenSpec、两轮全 runner（前一轮用于发现 M-I2 锚点，最终轮用于交件）、最终 SOURCE 的专项复跑和三对 flood。`SHA256SUMS` 覆盖本目录全部交件字节。
