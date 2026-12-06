# lite-external-console 上下文

本主规格由已完成的 `ext-helper-lite-l03` 变更归档形成（r72 结项，2026-12-06）。归档原文、任务与交接位于 `openspec/changes/archive/2026-12-06-ext-helper-lite-l03/`。

## 实现与证据

- 实现面：internal/extconsole 会话服务与守卫、internal/store/migrate/migrations/0126（np_extconsole_session＋2 索引，加性）、cmd/workpulse 外部路由；独立 cookie Secure／HttpOnly／SameSite=Lax。
- 交付报告：docs/reviews/lite-helper-l03-20261204/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29。
- 合并独立复核 PASS：docs/reviews/lite-l01-l02-review-20261204/REVIEW.md @ c2888284cc25794846cbc40085e264091f2524b0；race 原红 a/b/c 分类见 docs/reviews/lite-helper-l03-race-ruling-20261204/。
- 生产切换事实：ruling ㊿-补265 @ e8bb0157d6ba9daa1f52b0553235e3c746c2ae07。

## 边界

外部 Console 默认关；r72 零暴露门对 lite 三路径记「行为零暴露例外」（组长裁定 A，404 兜底逐字节同 main、仅多安全响应头），条件注册随 L05 另做。真实飞书与终端帧 NOT_RUN。
