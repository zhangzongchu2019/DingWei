# R68 生产切换准备与巡检经验

本页记录 r68 R1/R2 执行后可复用的操作要求；仅说明准备和核验方式，不授权任何生产操作。

## GO 与只读执行锁门

GO 必须明确列出控制器中执行前要现场填写的 `LOCK_OWNER`、`LOCK_REQUEST_ID`，以及配套 preflight 中必须同步的 `CONTROLLER_SHA`。复核方应在可判核阶段只读运行执行锁门，核对当前锁持有人、请求 ID、控制器 SHA 和 preflight 固定值一致；不能把占位值留到已授权的切换窗口里才发现，也不能用执行切换本身来验证锁门。

## manifest endpoint 集与自核

manifest 的 `session_conn_seq` 必须覆盖完整 endpoint 键集，包括当时不活跃的 endpoint。生成方应独立列举 endpoint 键并自核 manifest 的键数与唯一性，再对照全量 endpoint 清单；只从活跃会话集合生成会漏掉静默 endpoint，可能使控制器错误地接受不完整快照。

## 巡检判据只更新四个运行锚时

若新版巡检判据相对已审判据的唯一差异严格限定为 `go_id`、`hub_pid`、`hub_version`、`hub_exe_sha256` 四个运行锚，执行方可按已批准流程自行安装并核对 SHA，无需等待组长再次确认。任何其他键、阈值、查询、命令或语义的变化都不属于此简化条件，须停止并重新交审；安装后仍须执行一次性检查并保留输出。
