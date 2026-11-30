# Design

CSG-001复用dw-view-refresh/v1的ready，只取当前map条目、当前iframe source、相同origin与随机instance。30秒从首次创建或显式重试计时；切换不重置、不导航。复用ready避免改协议，最坏串行2.1+2.1+5+5+5+5=24.2秒，余量5.8秒；这是控制流/时限上界推导，非SLO或实际Mac测量，待组长复核。

CSG-002超时只显示页内遮罩和重新加载，不模拟状态或授权；有效迟到ready撤提示，不自动重载。重试先检查目标表单差异、附件及PWA监测的未确认操作；不安全就保留并提示，其他页完全不动。安全时独立释放目标mux订阅、新iframe替换原位、生成新instance，复制现有离线pointer-events和可见性，不发送input/control。旧实例/source及已关闭条目不能作用新页。

CSG-003关闭/离页清timer，BFCache恢复只重启仍等待的守卫；页签切换只改变通知显示。父页提示不依赖iframe load、网络状态、CSP事件。与r68解散返工不混合。

CSG-004原探针改用iframe contentFrame加真实URL/DOM等待；不改原几何/配色/授权断言，单独提交。CSG-005四档和五邻页真实30秒超时双引擎，保留未修/撤修红在业务断言；严格整门、SKIP差集与失败原件完整留存。

CSG-001补充：Console无renderer的--bg变量，新遮罩显式给明暗背景/前景；不透明覆盖和文字对比度≥4.5由浏览器计算断言，修前目视暗色不可读已留图。延迟场景用MutationObserver记录整个等待过程，不只看最后状态，确保没有闪错。
