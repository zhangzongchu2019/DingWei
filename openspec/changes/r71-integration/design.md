# r71 集成设计

main1d5941bc为唯一基；本地merge-tree与实际no-ff逐步树相同（TRIAL-MERGES/ACTUAL-MERGES）。源不重写，冻结件含001与002两项但在同一tip dbe172e2内。版本提交73cd1465单独五文件；runner环境登记14f0b103单独提交。

联系人A实核非docs四文件，只有Console文案和回归/TTL提示断言，不动helper/send.py；不据来信推测IPC冲突。P2a增补send.py --backlog，经既有delivery_status_v1读路径，不替换mcp_send/mcp_send_status；upload_only/send_body_only仍在分派前拒越权操作。既有查单与投递租约关键路径不等待积压查询，这一保护按P2a复核及整包保留。这里没有联系人B的查询或身份块实现，不把两者混合。

GUIDE-R2只在原方法安排夹具屏障，产品100ms不变，原admission-before-return覆盖与独立恢复证据在da6fc568。r71仍须实跑自己的完整门，不用他件读数代替。

无数据库迁移；有界元数据快照按协商加性提供，旧helper/send.py行为不改。既有具名观察O-ADMISSION-WINDOW/O-DRC-BUDGET/O-USAGE-FALLBACK出红须在1d5941bc相同环境对照，其它红停报；不设绿色豁免。产物仅本地制成，不上传/部署。
