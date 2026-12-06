# 来源、基线与依赖

## 已读取的固定输入

- 产品基线 main 84e9181168d7db92a21eca2fdf4b994210ba312d（r72 结项后，含首片）。
- 设计件 qwen38mvb4/feishu-image-slice2-design-20261206 tip 1a5cff770（组长核收＋D-1～D-13 裁定全按推荐）。
- 首片冻结设计 a8db63c8 §7（post 规则、失败语义、D2 限额、D4 一次不可变派发）；首片实现 3ef678d7。
- rulings ㊿-补266（业主实测）、㊿-补267（做第二片，派单引 b3829be5）。
- prodops 诊断 ops/prodops-diag-feishu-image-route-20261206 tip 568a4d3b（四断点）。

## 代码位置（main 84e918116）

- internal/m8/feishu_inbound_image.go（钩子/受理/异步/派发/恢复）；feishu_media_transport.go（分块/授权/descriptor）。
- internal/m8/hub.go:1844 钩子、:4316 dispatchSelector、:4384 dispatchDefaultPersonalSession、:4724 attachFeishuMediaDescriptor、:7127 parseSelector。
- internal/identity/feishu_inbound_media.go＋0125（绑定表）；internal/inboundimage/image.go（校验/manifest v1）。
- internal/worker/schedule_worker.go:491 extractText；internal/feishu/feishu.go:702 normalizeContent。
- tools/sessionhelper/sessionhelper/feishu_media.py、unified_queue.py:84、driver_adapter.py:616、app.py:807、claudeDriver.py:384、codexDriver.py:1177。

## 依赖

- 首片开关 DW_FEISHU_INBOUND_IMAGE_ENABLED（现网已开）；本片开关默认关。
- 迁移 0127 已登记；fileservice/SQLite 零改动。
