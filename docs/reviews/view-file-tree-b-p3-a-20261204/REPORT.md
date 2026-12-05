# 文件树 B P3-a 检查点（待独立复核）

## 范围

P3-01 甲已首先落在文档提交 `81301718ca696990f268d133d81ed2d4edf76bb9`：R5 13.1／14.1 的实施口径与 RTR-S010 改为父页可信 DOM snippet 入口，iframe 继续零脚本。产品提交 `92c6ca1b5690e75ee5e95d8e6c8a3570e2d728c7`；检查点 SOURCE `57d739bd90c16a10503fc43dc3c3b2fed70467b7` 仅再把竞态夹具改为真实 click 的 mousedown 监听内同步注入 TWO。

本次无迁移、无版本位、无后端产品改动，无外部 lite 适配。未合 main、未部署、未使用真实凭据或镜像。

## 实现

- `renderer-canary-sse.html` 新增父页 snippet 选择器和确认区，只从当前 `pc.snippets` 服务端闭集取原文；iframe 没有任何 repotree message 监听器。
- 确认显示前冻结 `(request_id,snippetId,hash,instance)` 与精确 text，快照 `Object.freeze`；确认按钮只读该快照，写前以 Web Crypto 重算 SHA-256。
- 待确认期间后续合法／非法请求均忽略，不排队不替换；真实 click 的 mousedown 窗注入 TWO，最终复制 ONE。
- 权限拒绝显示失败和父页只读 textarea 手动选文；成功、取消、关闭预览分别清事务。关闭同时沿用 P2 的 iframe remove／Abort／图片释放。
- 新增 copy 双引擎套件并登记 runner；既有 sandbox 没有 allow-scripts／allow-same-origin，未改 CSP。

## 实测

| 项 | Chromium | WebKit |
| --- | --- | --- |
| copy 正常格 | rc=0 | rc=0 |
| 既有 preview | rc=0 | rc=0 |
| 既有 panel | rc=0 | rc=0 |
| 7 把 copy 刀 | 7/7 业务红 | 7/7 业务红 |

Chrome 151.0.7922.108；WebKit 17.4（build 2035）；Playwright 1.45.3。`renderer-cli-view` Chromium G1～G13 rc=0，含 G9 冻结像素／结构门。OpenSpec strict 88/0。

| 刀 | 两引擎共同业务红 |
| --- | --- |
| closed-set | `P3_IFRAME_OR_OUTSIDE_MUST_NOT_OPEN_CONFIRM` |
| confirm-required | `P3_UNCONFIRMED_WRITE_COUNT` |
| pending-overwrite | `P3_PENDING_TWO_MUST_NOT_REPLACE` |
| hash-check | `P3_HASH_MISMATCH_MUST_NOT_WRITE` |
| permission-success | `P3_PERMISSION_FAILURE_NOT_SUCCESS` |
| close-clear | `P3_CLOSE_MUST_INVALIDATE_CONFIRM` |
| iframe-listener | `P3_IFRAME_OR_OUTSIDE_MUST_NOT_OPEN_CONFIRM` |

完整 rc、原始日志、浏览器环境和 start/end 在 `raw/`。刀由套件参数在加载前改源码字符串，不改被审工作树；每个正常格均绿，刀均不是启动错误或超时。

## 尚未作为本检查点宣称的门

P3-c 才交完整 build／六包 PG strict／全量浏览器 runner／flood 三对配对读数；本检查点没有把这些未跑项写成 PASS。计划阶段两轮 helper 红的记录不作产品放行，最终产品件仍须 build rc0。外部 lite 按 C-03 **BLOCKED／NOT_RUN**。
