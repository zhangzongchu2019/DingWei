# lite-identity-profile 上下文

本主规格由已完成的 `ext-helper-lite-l02` 变更归档形成（r72 结项，2026-12-06）。归档原文、任务与交接位于 `openspec/changes/archive/2026-12-06-ext-helper-lite-l02/`。

## 实现与证据

- 实现面：sessionhelper/lite_identity.py、lite_oauth.py、lite_ipc.py、lite_config.py；单实例锁；shim／IPC 双白名单只放行四通讯工具与安全本地状态查询。
- 交付报告：docs/reviews/lite-helper-l02-20261204/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29。
- 合并独立复核 PASS：docs/reviews/lite-l01-l02-review-20261204/REVIEW.md @ c2888284cc25794846cbc40085e264091f2524b0；F-L02-EVID-01 补件在 2995607f 增量核闭合（83／83 VERIFY、86／86 sha256）。
- 生产切换事实：ruling ㊿-补265 @ e8bb0157d6ba9daa1f52b0553235e3c746c2ae07。

## 边界

OAuth 只用本地假提供者验证，真实飞书为 NOT_RUN 归后续切片；v1 不做本地 loopback 降级页（业主口径）。
