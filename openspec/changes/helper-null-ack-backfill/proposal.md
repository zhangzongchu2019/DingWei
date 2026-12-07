# 收件 NULL 来源回填与补 ACK

## Why

迁移遗留行（migrate_lifecycle／_migrate_state_check／legacy 导入复制旧行时不带 ack 列）ack_protocol 为 NULL。enqueue_lifecycle_ack 对 NULL 行直接返回，_initialize 启动恢复只选 ack_protocol IS NOT NULL，故这类行即使其后经正常 driver lifecycle 到达 processed／completed，也永不向 Hub 回任何 ACK（queued／injected／processed 全无），Hub session_delivery 停在未收尾状态、View 等待条永卡。本席收件库 514 行中实证 2 行（dw-dlv_8627e0d1…、dw-dlv_70bf2ba4…），其 envelope meta 三字段齐全（delivery_ack_protocol=2／processing_mode=driver／ack_generation=1）而行内为 NULL。

需求来源：组长 S-HELPER-NULL-ACK-BACKFILL 批甲（限定）裁定（S-NOTICE-TOAST 项5 定因信，2026-12-06T06:2xZ）；定位证据 docs/design/notice-toast-20261206/LOCALIZATION-AND-PLAN.md §12.8（分支 qwen38mvb4/notice-toast-20261206）。

## What Changes

- 仅当行自身原始 envelope meta 同时带 delivery_ack_protocol、processing_mode、ack_generation 三字段、meta.delivery_id 与行键一致、且取值经 delivery_protocol 校验合法时，才把行内 NULL 三字段回填；回填点在启动恢复（_initialize，先于状态恢复与补 ACK 循环）与两条 dispatch 认领路径（claim_next、claim_recovered）之前。
- 已 processed 的 NULL 行按同条件回填后，经既有幂等补 ACK 循环补发 queued／injected／processed（原始时间戳不变）；Hub 侧重复 ACK 无副作用以真实 Hub 回环一格实证。
- meta 缺任一字段、delivery_id 不一致或取值非法的历史行维持原口径：不获 v2 证据、不补 ACK、照常可被 dispatch（行为不变）。
- 非 NULL 行来源永不被回填覆盖；cancelled 行不参与；不加 schema／迁移；改动限 inbox_lifecycle.py／inbox_ack.py／inbox.py 三文件（inbox_ack.py 的 NULL 守卫本身不改）。

## 待确认假设

无。回填只信行自身持久 envelope，不信新到线路重复投递的 meta（accept 的「首存来源拥有重复件」口径不变）。

## 待 PM 决策

无新增授权取舍；不改协议、版本位、部署与现网配置。组长批甲（限定）已授权本最小加性修改。
