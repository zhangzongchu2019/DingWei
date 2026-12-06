# Tasks

- [ ] T-01 定位复核：NULL 行产生路径（migrate_lifecycle／_migrate_state_check／legacy 导入）与两处永不 ACK 机制（enqueue 守卫、_initialize 恢复过滤）在 main 84e918116 上逐行核对。证据待补。
- [ ] T-02 实现 backfill_ack_provenance（inbox_lifecycle.py）＋三挂点（inbox.py _initialize／claim_next、inbox_lifecycle.py claim_recovered）；改动限批甲三文件，inbox_ack.py NULL 守卫不改。证据待补。
- [ ] T-03 契约测试 test_null_ack_backfill.py：S001～S005 各格（含迁移同启动修复、二次重启幂等、非 NULL 不覆盖、cancelled 不参与）。证据待补。
- [ ] T-04 真实 Hub 回环一格：internal/m8 Go 测试＋真实 Python helper 子进程（真实 DeliveryInbox／生产 outbox loop／confirm，真实 loopback WS），NULL processed 行补 ACK 全链＋逐字节重复 processed ACK 无副作用实证。证据待补。
- [ ] T-05 两把撤修刀：①撤回填⇒回环格红在「Hub 到达 processed」业务断言；②放宽 meta 完整性⇒S002 红在具名断言；恢复即绿，原样读数。证据待补。
- [ ] T-06 门：run-build-tests 双 profile（隔离 venv、env -i）、相关 helper 整包、m8 相关 Go 包、openspec strict；跑前 df。证据待补。
