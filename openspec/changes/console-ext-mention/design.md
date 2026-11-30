# 设计

## 行选择与更新
edb的row.onclick调用selectTempGroup，后者同步renderTempGroupWorkspace并body.replaceChildren，松手click删除文本节点。保留原点击详情，但有非折叠选区或按钮事件时不触发。表格按AG码复用row，同序不移动节点，同文不改textContent，删除/新增真实变化行；刷新不撤销已有姓名选区。

## 操作
CEM-002复制用navigator.clipboard.writeText(full_name)，成功后才报已复制全名，拒绝/无API给可见失败，不复制display label。按钮stopPropagation，不触发行详情。CEM-003提及采用独立按钮，不把整行点击改成提及；最近激活的真实会话iframe为输入目标，管理/Specs不覆盖目标。无目标提示先打开会话；有目标用该页签原viewRefreshInstance、随机request_id和精确targetOrigin请求。

## renderer桥与边界
CEM-004的dw-console-mention/v1仅同源页面间消息，不是Hub/helper协议。renderer核parent/source/origin/instance、请求ID、有效完整名、当前可写状态、未关闭。以setRangeText替换选区并追加空格，必要时前置空格保留提及词界；登记mentionPicked并派发input复用现有草稿/AMR流程，无业务POST。结果回传由Console核同一窗口/实例/请求与仍存在的页签，3秒无回报提示未就绪，不自动重发。只读拒绝；不改授权或发送逻辑，不前端补全。

## 证据
CEM-001～004均用真实生产Console与renderer、本地API夹具，两引擎。Clipboard API写入使用受控记录器以验证参数/成功失败提示；拖选用真实鼠标并在松手后native copy事件取选区，不冒称系统剪贴板集成已跨平台验收。真实服务端授权不在本UI夹具证明范围。
