# 当前上下文

基main 2c16b482f210a4a454032aff9353a113cf5510fc。主规格：openspec/specs/helper-outbound-recovery/context.md 与 spec.md；该能力原以稳定目标Agent为恢复合同，本次新增显式外部one-shot兼容分支，不改变Agent恢复保证。

产品位置：outbound_queue.py（独立fence、类型校验、共享ID冲突、状态），outbound_recovery.py（分流与当前WS单次写），outbound_receipt.py（从已验证capability记录/清理真实owner key）。测试追加既有test_outbound_queue.py，无新增test file，inventory保持97；集成r64a时应与helper PY310各自已有测试合并计数，不覆盖其新增生命周期用例。

产品提交ccb2e409e、d9ff32904；测试64774a480、a02b649e0。依赖不变；普通UID1001、本地临时SQLite、FakeWS，无外部飞书访问。完整门由docs/reviews/helper-feishu-out-fix-20261123/RUN_GATE.py记录隔离HOME与实际rc。

集成注意：本分支不包含helper PY310/三轮取消返工，也不修改它们的冻结分支；合并outbound_recovery.py、outbound_receipt.py时逐段保留各自变更。启动版本和发布制品由组长统一处理。
