## ADDED Requirements
### Requirement: C5A-008 缺省预览逻辑物理零写
delivery-archive MUST 在缺省 dry-run 使用独立进程的严格只读连接，不调用 Migrate 或写操作；数据库、WAL、SHM 的内容、mtime 和目录项 MUST 不变。显式 apply 保留既有行为。

#### Scenario: C5A-S018 活跃 WAL 预览
- **WHEN** 活跃库存在已提交 WAL 数据且操作员以任一合法截止来源执行缺省预览
- **THEN** 返回正确候选计数，行状态、审计与所有数据库文件及目录元数据不变，即使迁移账本缺行也不修复

#### Scenario: C5A-S019 缺库或不兼容结构
- **WHEN** 数据库不存在、结构过旧或 WAL 元数据不可只读访问
- **THEN** 命令拒绝且不创建数据库、WAL、SHM，不执行迁移或降级为可写连接
