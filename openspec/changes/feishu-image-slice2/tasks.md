# Tasks

设计 D-1～D-13 已批；批次独立提交、可复核；B1～B4 有依赖。不并 main、不部署、不自验收。k31 设计复核意见到后按意见调整。

- [ ] T-01 B1 post 解析核心 internal/inboundpost（形状/locale/content_v2 优先/标签白名单/限额/有界防护）＋单测＋刀。
- [ ] T-02 B2 绑定扩展（kind/text_content/parts_json）＋PG 0127＋manifest v2＋Accept/Complete 校验扩展＋PG strict。
- [ ] T-03 B2 分块逐片授权（kind=post part 成员核）＋跨 part/租户/代际负测＋刀。
- [ ] T-04 B3 Hub post 编排（钩子分流/异步 parts/一次派发/恢复/合并通知/重放矩阵）＋刀。
- [ ] T-05 B3 选择器全角归一（parseSelector 单点）＋纯文字/post 回归＋刀；控制命令探针（D-13）＋刀。
- [ ] T-06 B3 纯文字 post（D-6）＋重放去重＋刀；开关 DW_FEISHU_INBOUND_POST_ENABLED＋零暴露探针。
- [ ] T-07 B4 helper v2（descriptor/resolver/占位泛化/合并上报）＋驱动多图实测＋帧预算前缀拟合。
- [ ] T-08 B5 全门（run-build-tests 双 profile、PG strict、openspec strict、迁移顺序升级、浏览器双引擎、零暴露）＋16 刀＋证据＋SHA256SUMS 交件。
