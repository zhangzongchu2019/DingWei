## 实施
- [x] T-01 账本与迁移、SQLite 引用
- [x] T-02 可信原身份与出站单次发送
- [x] T-03 可信入站、M0 与跨库去重
- [x] T-04 连接准入与撤权锁序
- [x] T-05 清理、降级说明、FR1-001～010 正反测试
- [x] T-06 完整门执行、撤修矩阵、提交交件（已知基线红项明列，非全绿验收）

## 待外部验收（不归档）
- [ ] T-07 qwen 独立复核；internal/version 旧钉值基线红项由组长裁定
- [ ] T-08 获组长授权窗口后执行真实飞书 FR1-LIVE-01／02／03

## 交接记录
2026-11-23 coder56solzzc；基 2c16b482；完成：占号核查 PG0118／SQLite0083；阻塞：无；下一步：产品实现。
2026-11-23 coder56solzzc；产品／测试锚 0aedbd05d5caed4c55cf7d19e8316ab5e1b9dfdf；完成：T-01～06，本地撤修27/27业务红、恢复0，helper完整门0，浏览器59/0，strict58/0，Go workpulse／m8／store及飞书两包0；阻塞：internal/version原main钉值同红，真实飞书未授权，独立复核待办；下一步：提交 docs/reviews/feishu-reply-route-impl-a-20261123/REPORT.md 给组长派 qwen，不自行上线或归档。派单后冻结设计未改；实施补充与N-1～N-4写入本变更 design/spec 和 runbook，B 仍不实施。
