# S-C5-ARCHIVE 回退手册

## 回退到旧二进制（5248e813 及以前）

1. **schema**：0082 只加五个可空列＋一个部分索引。旧二进制显式 21 列扫描（sqlite.go sessionDeliveryColumns）忽略新列，不崩；账本 schema_migrations 多一行 0082，旧迁移器 fs.Glob＋sort 对账本多余行容忍（只补不删）。
2. **归档行行为**：state=dead 在旧二进制全部负向终态排除表内（ExpireSessionDeliveries／SweepSessionDeliveryFailures／UpdateSessionDeliveryBusy／追溯扫描）⇒零覆盖、零通知；ClaimSessionDelivery／ReleaseSessionDeliveryLeases／Cancel 正向表不含 dead⇒零 claim、零续租；last_error='archived_pre_upgrade' 不在追溯通知 allowlist（delivery_ack_unsupported／delivery_capability_unconfirmed_expired／delivery_expired）⇒零通知。ApplySessionDeliveryACK 对 dead 仅 failed 重放且 reason 须匹配，archived_pre_upgrade 非合法 FailureReason⇒拒收。
3. **显示降级（PM02 组长 15:08:40Z 接受，如实披露）**：旧 Hub 无 inbox_lag 扣减、无回放改写⇒状态栏恢复 helper 未扣减自报，归档件可能再现 unknown 显示；**不重投、不通知、不崩**。旧渲染器不认识 archived 投影（若新 Hub 曾发过）——回退后回放来自旧 Hub，无 archived 事件，渲染器按旧 unknown 事件现状显示。
4. **256 截断下界**：helper 上报 map 上限 256，扣减只覆盖 map 内 unknown 件；截断时状态栏计数为下界，可能残余显示（新 Hub 亦同，设计披露）。
5. **数据**：归档行永久保留；回退不删行、不改标记。重新前滚到新二进制后投影恢复。
6. **备份恢复**：从归档前备份恢复会抹去标记与 dead 终态⇒恢复旧停滞态（备份恢复语义，非本片缺陷）。

## 撤销归档（运维，新二进制）

本片不提供反向 CLI（归档是终态化运维动作）。如须撤销：按 archive_batch 定位行，SQL 恢复 archived_from 原态并清五标记列＋last_error，经运维审批留痕；不在本片自动化。
