# Tasks

设计 D-1～D-13 已批；批次独立提交、可复核；B1～B4 有依赖。不并 main、不部署、不自验收。k31 设计复核意见到后按意见调整。

- [x] T-01 B1 post 解析核心 internal/inboundpost（形状/locale/content_v2 优先/标签白名单/限额/有界防护）＋单测＋刀。证据：a79c25ad7；internal/inboundpost/post_test.go；evidence/b2/parser.log；evidence/content-v2-sources.md。
- [x] T-02 B2 绑定扩展（kind/text_content/parts_json）＋PG 0127＋manifest v2＋Accept/Complete 校验扩展＋PG strict。证据：742c87f5e＋cd6b898b5（注释分号修正，DDL 零改动）；evidence/b2/migrate-rerun2.log（rc0）；internal/inboundimage/manifest_v2_test.go；钉值 30/29。
- [x] T-03 B2 分块逐片授权（kind=post part 成员核）＋跨 part/租户/代际负测＋刀。证据：53c98bcf5（transport）；evidence/knives/k07-red.log（RED_OK）；TestFeishuPostChunkCrossBindingAssetRefused。
- [x] T-04 B3 Hub post 编排（钩子分流/异步 parts/一次派发/恢复/合并通知/重放矩阵）＋刀。证据：53c98bcf5；evidence/b3/post-round3.log（rc0，ok 118.410s）；evidence/knives/k01/k04/k05/k06/k13/k15-red.log。
- [x] T-05 B3 选择器全角归一（parseSelector 单点）＋纯文字/post 回归＋刀；控制命令探针（D-13）＋刀。证据：hub.go:7116/7140；evidence/knives/k02/k03-red.log＋k02-green.log；TestFeishuPostControlCommandRefused（feishu_inbound_post_test.go:166）。
- [x] T-06 B3 纯文字 post（D-6）＋重放去重＋刀；开关 DW_FEISHU_INBOUND_POST_ENABLED＋零暴露探针。证据：evidence/knives/k16-red.log（knives-fix.meta RED_OK）/k12-red.log；evidence/probes/probe.meta（PATTERNS_OFF_EQ_MAIN）。
- [x] T-07 B4 helper v2（descriptor/resolver/占位泛化/合并上报）＋驱动多图实测＋帧预算前缀拟合。证据：5e681f4cb；tools/sessionhelper/tests/test_feishu_media_post_v2.py（21 例）；evidence/vision-probe-multi/VISION-MULTI.md（Codex live 2/2；Claude live NOT_RUN 如实）。
- [x] T-08 B5 全门（run-build-tests 双 profile、PG strict、openspec strict、迁移顺序升级、浏览器双引擎、零暴露）＋16 刀＋证据＋SHA256SUMS 交件。证据：evidence/gates/chain.meta＋supplement.meta＋rbt4.meta＋browser3.meta（BUILD_RC=0；m8/store/migrate/fileservice/feishu/worker/inboundimage/inboundpost PG strict rc0；cmd/workpulse 补跑 rc0；identity rc1＝R31 观察双侧 5/9 同率；openspec rc0；RBT4_RC=0 双 profile 1639/1639＋Go 子集 ok；BROWSER3 aggregate_rc=0 108/108；零暴露探针全 True；PG_UPGRADE_RC=0）；evidence/probes/pg-upgrade.meta；SHA256SUMS＋sums-verify.log；REPORT.md。
