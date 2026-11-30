# Live View 历史与实时事件排序热修入主干

## Why

现网 View renderer 已运行热修 ca9b180d（源码提交 47f9ac6a）：历史加载可能晚于实时流建立，旧历史事件缺少时间戳时，按首次观察顺序分配 epoch rank 会把新实时输入/回复排到旧历史之前。后续从 main 发布 View 会覆盖现网修复，因此需先将同一热修、正式回归和规格纳入 main。

## What Changes

- 合入 47f9ac6a 的 renderer epoch 分桶排序修复及原 Chromium 回归。
- 将跨 generation、无 timestamp 的历史与实时事件次序负测登记到全量浏览器 runner，并覆盖 Chromium 与 WebKit。
- 用 OpenSpec 记录已在现网运行的修复及回归要求。

## Scope

仅 View renderer、浏览器回归与 OpenSpec。此分支不部署、不推 main，也不宣称验证生产身份或网络行为。

## Source

现网热修 commit `47f9ac6a0ba1b24eb9b4efbf6990dd1614e8237b`，产品锚 `ca9b180d`。
