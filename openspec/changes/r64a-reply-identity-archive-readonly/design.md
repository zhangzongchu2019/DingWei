## 决策
回程仍使用 durable 原请求找目标，但发送者取 job.sourceAgentID。创建后台 context 时传 withAMRRootSourceIdentity，禁止从原请求发送者或当前同名端点补身份；对应 N6-006。入口冻结与既有身份消费逻辑不改。

归档仅 apply 可 OpenSQLite/Migrate；缺省用 OpenSQLiteZeroWrite，以 URL 转义字面路径、mode=ro、query_only 和 pinned modernc SQLite Unix VFS 的 readonly_shm=1 打开；对应 C5A-008。独立 CLI 子进程与活跃 writer 共享 WAL，通过 SQLite 原有锁读已提交数据，不用 immutable。普通 OpenSQLiteReadOnly 保持现状，避免关闭后 WAL 库无 SHM 时的兼容性回归。严格模式无法只读打开则报错，不创建辅助文件、不自动降级。

## 验证边界
真实认证 WS A→B 与 AMR B→A，读取 durable source_agent_id。CLI 通过独立测试进程执行，覆盖两种截止来源、缺库、旧 schema 和有未合并提交的 WAL；比较目录、DB、WAL、SHM 的 mtime/size/mode/SHA256，并检查行状态、审计不变。独立进程是生产 CLI 边界；同进程 writer 已缓存可写 SHM 映射不属于该严格接口使用方式。

初次物理测试捕获 mode=ro 仍更新 SHM；初次全局 readonly_shm 捕获既有关闭库用例失败，因此增加专用打开方式。均保留原判据，未放宽测试。

## 回退
普通代码回退恢复原缺陷，不执行任何数据回滚。apply 路径、归档权限与版本资格均不改。
