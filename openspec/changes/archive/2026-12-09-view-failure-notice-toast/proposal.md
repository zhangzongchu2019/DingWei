## Why

S-NOTICE-TOAST 项1～3＋项4＋项6（业主 ㊿-补260 a95595dd／㊿-补261 e9e3528c；组长方案核收 feb92d53／7dc0d65b 与五项＋三项裁定）。业主原话：「经常弹出 某个消息 ＃。。。。。 失败，这个消息是提醒类的？ 如果是，就不要弹出模态框，冒个气泡15秒就消失。同一个交互轮次里的失败放在同一个气泡里提示即可」；补261：「像这种投递的消息，到底是成功了还是没成功？……多长时间会自动消失？如果不成功，在哪里可以翻出来查看也是可以的，比如：右侧边栏的提示？」

现状：View 的 N-6 失败通知是 role=alertdialog 固定横幅，抢焦点到关闭钮、仅手动关、逐条排队不合并——业主体验上的「模态框」。未知/未确认投递条目留在消息流等待区长期转圈，含义与消失规则不可见。

需求来源：组长 S-NOTICE-TOAST 派单（2026-12-06T04:04Z）、补261 追加（04:07Z）、方案核收＋裁定（04:26Z／04:56Z）、全单口径澄清（10:53Z，dw-dlv_94d832b5cd9043664812b2d51b17c735）。项5（持久终态愈合）已由同分支变更 view-delivery-terminal-reconciliation 交付。

## What Changes

- View（纯前端呈现，view-service/renderer-canary-sse.html）：
  - 项1～3：N-6 横幅改非阻塞气泡——role=status、无 aria-modal、不抢焦点、不挡输入；aria-live polite；同轮合并（轮次键＝既有 data.source_id，缺失时按 notice ID 自成一组）；从最后一条起 15 秒自动消失、总上限 60 秒；并发上限 3 条、超出移除最旧；保留手动关闭、message_id 去重与 dismiss 持久化（自动消失/被挤出同样记「已展示」，回放/刷新不重复弹）；每条 hub_failure_notice 仍进错误看板（appendDockCard 支保留，B 类 15 秒后仍可回看）。
  - 项4：workspace-dock 增「未确认投递」分节（右侧边栏）；isUnknownDelivery 为真的等待条目从消息流移渲到该分节（正常在途条留消息流，裁定⑥）；条目含含义文案、投递号、已等待时长、「标记已阅」钮（复用既有 untrack 持久化：30 天／500 条，裁定⑧）；终态事件摘除逻辑不变；不自动重发。
  - 项6：分节写明消失规则（以代码实际为准）：条目保留至标记已阅或终态到达；超 24 小时标注「已超 24 小时」但不自动删除；标记已阅立即隐藏（本浏览器保存 30 天、上限 500 条）；不自动重发。
- 后端零改动：通知产生链、事件形状、source_id、去重/版本门/provenance、durable 投影、失败判定全部不动；不加后端字段（裁定①）。
- 回归：renderer-failure-dock-regression.js 按新形状改写（保留看板三腿）；新增 notice-toast-ui-regression.js 双引擎注册；撤修刀六把（恢复模态／不合并／去自动消失／去看板记录／去边栏移渲／例1 收尾仍转圈——末把沿用项5 刀）。

## Capabilities

### Modified Capabilities

- r62-n6-failure-notice：N6-004 提示呈现层改为非阻塞合并气泡（15 秒/60 秒、polite、并发 3、看板留痕）；去重/回放/关闭语义不变。
- view-unknown-ux：VUX-004 过期未知条目改为边栏保留＋标注（不再从等待区收起后仅存页脚列表）。

### Added Capabilities

- view-unknown-ux：VUX-011 未知/未确认条目移右侧边栏（未确认投递分节）、标记已阅、消失规则文案。

## Impact

- 代码：view-service/renderer-canary-sse.html（N-6 段、dock 分节、等待条移渲）；view-service/renderer-failure-dock-regression.js；view-service/renderer-delivery-status-regression.js（EXPIRED 格改边栏保留断言＋定点展开）；view-service/notice-toast-ui-regression.js（新）；tools/run-browser-regressions.py（注册）。
- 不改：失败判定、投递、ACK、去重、版本门、provenance、迁移；页面源码不写版本号。
- 基线：r72 产品 SOURCE a73d2715c010f4ae8b0df18314b7e9773056bfa1（裁定⑤）。
