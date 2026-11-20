首轮门（2026-11-20T05:55:29Z 启动，C5 race 段人工停止）失败归档。
三处新测试夹具确定性缺陷（三遍同形，非抖动）＋一处迁移器潜伏缺陷：
1 store：legacy 行 ack_protocol=0 违反 0065 CHECK（历史行应 NULL 三列）；
2 m8：G7 liveID 建于 cutoff 前致双归档；CreateGroup 已含组长、重复 JoinGroup；
3 cmd：边界行时刻≠有效 cutoff（审计 ts，RFC3339 秒精度）；
4 store 全包：TestMigrationLedger_LegacyAckBackfillsWithoutReplay 红于 0082 duplicate column
  —— runMigrations 0066/0068-0077 分支无条件清 legacy 的潜伏缺陷，0082 首次暴露（根因修复见 REPORT 披露）。
focused-race.log 为被停止段的部分日志，不计读数。修复后全部聚焦格单跑绿，门序全新重启（attempt2）。
