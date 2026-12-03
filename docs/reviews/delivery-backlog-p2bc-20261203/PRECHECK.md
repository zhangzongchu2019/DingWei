# 下一期在办：P2b/P2c 前置核查

状态：范围与基线判据工作件，不是实现完成候选，不作自验收。基线70a8baf4e9fd793c72bbe81eda36065bc3668347；新分支coder56solzzc/delivery-backlog-p2bc-20261203。P2a分支未追加。

按6f9ae7dd第8节推荐，下一期把P2b持久化/P2c终止收敛同一候选研究；不做P2d撤回、P2e fanout或P2f lite，不并main、不部署。联系人B实施令到达即安全点切换。

## 已完成与读数

- 读取主规格/现有ACK、SQLite租约、helper收件持久化；新建OpenSpec change及任务。
- 真实应用SQLite基线红：TestDeliveryPersistenceTransportAgeDoesNotTerminate，48小时前queued行被ExpireSessionDeliveries转dead/delivery_expired；红在DBP_TRANSPORT_TTL_MUST_NOT_TERMINATE。
- 真实基线红：TestDeliveryPersistenceRetryBudgetDoesNotTerminate，第30次retryable失败转dead；红在DBP_RETRY_BUDGET_MUST_NOT_TERMINATE。两格均非编译/缺依赖；命令与原始输出在evidence/preflight/baseline-red。生产代码未改，红是待实现合同的基线证明，不是P2a回归失败。
- OpenSpec all strict89/0，见evidence/preflight/strict。输入记录dirty=true是有意加入未提交新测试与变更的前置探针，不冒充干净SOURCE整门。
- run-build-tests/PG整包/浏览器/撤修：NOT_RUN；本次不是完整候选交件。

## 尚须核实，不能盲改

1. 取消30分钟/12次/30次终止与修改租约不是同一操作。ClaimSessionDelivery的原ID/租约重投保留；P2a OBS观察项不在此顺手修。
2. ACKv2 queue_full发生于helper持久保存前，可做背压候选；session_unavailable则已有本地failed和ACK链，driver重复信封不自动清除failed。单纯把Hub状态改queued会陷入原失败重放，不能冒称续投成功。
3. 主规格HCD/HRI的模型入场unknown不自动重放须保留；现有ACKv2 delivered/injected/admission_unknown不能通用回queued或提升generation。
4. session_delivery实表在应用SQLite，设计所称PG迁移仅为预估。先核是否需要新字段/状态；不可为满足估算硬造PG迁移。
5. sticky、子席世代、review/PM业务合同期限与当前权限必须逐条映射。临时查库错误不等同撤权；业务任务失效不等同transport排队TTL。永久失败通知仍需事务与幂等证明。

下一步：补能力未确认/重启/迟到ACK/存量dead/当前权限矩阵，再按确认的状态转换逐项实现与撤修。所有未完任务保持未勾，详见openspec/changes/delivery-backlog-p2bc/tasks.md。
