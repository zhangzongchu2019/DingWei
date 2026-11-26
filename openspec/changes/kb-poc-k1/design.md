# 设计

权威对齐与里程碑详 docs/design/KB-POC-KICKOFF-20261126.md。原八项一期设计不扩，当前开工最小实现只覆盖 KBK-001～004；KBK-005 对应完整K1未来实现，任务未勾，不以骨架门通过冒充K1完成。

## 接口和状态

CheckPath 仅生成读前候选，拒收固定 rule_id/category/policy_version（KBK-001/002），不包含用户路径或正文。Snapshot、TreeEntry、LocalGitReader、ContentGate、GenerationBuilder 是后续隔离实现边界（KBK-003/005），没有当前具体实现；任何缺gate不得发布。

索引完整代以受控enterprise/repository/ref/commit/policy/generation为界，原子发布前不可见，失败保留旧代suspect（KBK-005）。本单未落Meta/anchor/active/suspect状态机；K1实现后才可测。索引有效不表示业务验收，archived路径记录仍是历史来源。

## 待定与默认行为

D-K1-01未裁前拒 docs/runbooks 别名，当前四ref其它路径按冻结设计。不放宽三件降档，不调用外部组件。原query/ingest不能旁路授权；未来K2要受权provider及能传错误的审计adapter，不复用旧audit成功语义。

r67抢占时停止本席测试而非在线服务，记录真实中断rc与PID，保存现场后再做r67（KBK-004）。
