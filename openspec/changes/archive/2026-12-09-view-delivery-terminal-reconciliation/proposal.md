## Why

S-NOTICE-TOAST 项5（业主 ㊿-补261，组长 2026-12-06T06:5xZ 修法裁定甲）：delivery_update 终态事件只走事件环（不入 SessionHistory），SSE 发布丢弃或环旋转＋重连溢出后，View 等待条只靠实时终态事件收尾，错过即永久显示「可能已送达，但尚未确认目标是否接收」＋转圈。实证例1 dw-dlv_3d872a1b66017b7dffd2043da309568d：Hub 已 processed／completed、ACK 全确认，页面仍转圈。既有 admitted-reconciliation 只读对账面板仅渲染诊断，不收尾等待条。

需求来源：组长 S-NOTICE-TOAST 派单与补261 追加令；修法方向甲经组长核准（Hub 加性三字段＋View 低频对账愈合；裁定信实际收件 2026-12-06T06:13:20Z，dw-dlv_00e57ef18399adc40b7de6a97a6d3d8c）。更正：原记「范围收窄为仅项5（07:0xZ 信）」无收件出处，系本席交接记录错误，经组长 10:53Z 澄清信（dw-dlv_94d832b5cd9043664812b2d51b17c735）作废；S-NOTICE-TOAST 为全单（项1～6），项1～3／4／6 由同分支变更 view-failure-notice-toast 实施。

## What Changes

- Hub：HandleSessionDeliveryReconciliation 的 item JSON 纯加性补序列化 turn_outcome、ack_protocol、processing_mode；新增可选 ids 查询限定（重复或逗号分隔，上限 200），不带 ids 时行为与旧版逐字一致。无 schema／迁移改动；授权边界不变（仍只本席）；旧客户端忽略新字段不报错。
- View：新增持久终态愈合——SSE 重连、replay_gap、以及有等待条时的低频周期（不快于 60 秒一次）经既有受权只读 admitted-reconciliation 取本席等待条涉及 ID 的终态（单次上限 100、轮转分页防饿死）；Hub 已终态者走既有摘除／建卡路径，字段原样透传，缺 v2 证据仍由既有降级门判 legacy unknown，不伪造完成。手动对账面板读取同一 payload 时同样愈合。
- 不改失败判定、投递、ACK、去重、版本门、provenance、迁移；不自动重发。

## Capabilities

### Modified Capabilities

- unconfirmed-delivery-operations：INB-002 对账入口补加性终态三字段与可选 ids 限定，授权与只读语义不变。

### Added Capabilities

- view-unknown-ux：VUX-010 View 持久终态对账愈合（低频、限 ID、走既有收尾路径）。

## Impact

产品仅 internal/store/session_delivery_reconciliation.go、internal/m8/session_delivery_reconciliation.go、view-service/renderer-canary-sse.html；新增 m8 契约测试与双引擎浏览器回归（notice_toast_reconcile_chromium/webkit，全量 runner 108→110 套）。乙（Hub 持久终态补缺）与丙（发布韧性）登记为后续硬化项 S-HUB-TERMINAL-EVENT-DURABILITY，不在本单。

## 待确认假设

无。方向甲与 Hub 加性改动均经组长核准。

## 待 PM 决策

无新增决策。部署随 r73 集成另发 GO。
