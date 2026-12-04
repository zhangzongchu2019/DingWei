# guide-staging 上下文

本主规格由已完成的 `def-guide-staging` 变更归档形成，只约束真实 Claude／Codex 驱动边界夹具的协议绑定及原两秒业务期限。归档原文、任务与交接位于 `openspec/changes/archive/2026-12-04-def-guide-staging/`。

## 实现与证据

- 夹具位置：`tools/sessionhelper/tests/test_guide_staging.py`；通过显式协议选择使被替换的真实驱动与适配器一致，FakeProtocolDriver 的外层 profile 继承保持不变。
- 原始诊断、修前红、连续二十轮、撤修刀和三轮完整构建：docs/reviews/def-guide-staging-20261203/REPORT.md @ a6bf267964a9d4480fe8125b08dbad8ccba7ce8a。
- r71 集成报告：docs/reviews/r71-integration-20261203/REPORT.md @ 29657998e3a69abebd4da691dea9455948b5aa39。
- 独立集成复核 PASS：docs/reviews/r71-integration-review-20261204/REPORT.md @ 61385d9c2140b4a26f99aaeaef938c544fb6ccc6。
- 生产切换事实：docs/ops/prodops-r71-prod-20261204/STEP4-5-SWITCH-PASS.md @ f5a843fe295b0712b5ae33a55b5c0dfd7190bef8。

## 边界

该能力只覆盖测试夹具，不授权修改 helper 产品、真实 CLI、网络或在线实例，不把集成上线解释为其他 guide 缺陷已经关闭。后续 DEF-GUIDE-STAGING-002 等修复按其自身变更与验收记录处理。
