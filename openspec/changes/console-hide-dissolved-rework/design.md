# 技术决策

CDR-001：在applyAgentSnapshot先算dissolved，再把用于UI可用性的online收窄为原始在线且未解散。原始agentSnapshot保持不变，避免掩盖旧在线数据；状态文案、banner、aria-disabled、offline样式、iframe pointer-events沿现有路径统一生效。页面仍允许切换/关闭页签以查看已解散提示，不销毁iframe或改src。

CDR-002：HD7只改临时组响应并调用refreshTempGroups，明确断言Agent快照仍在线、提示/禁用及iframe身份；新撤修刀仅删掉解散优先条件，必须红在HD7业务断言。
