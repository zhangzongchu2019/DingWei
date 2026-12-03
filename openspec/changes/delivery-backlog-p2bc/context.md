# 当前上下文

仓库ssh://git@git.code.tencent.com/wego-ai/dingwei.git；分支coder56solzzc/delivery-backlog-p2bc-20261203；基70a8baf4e9fd793c72bbe81eda36065bc3668347。P2a冻结分支不动。读取现有helper-delivery-evidence、r62-n6-failure-notice、unconfirmed-delivery-operations主规格与context，再对照6f9ae7dd。

应用持久化：internal/store/sqlite.go:2293/2337/2391/2430/2516；ACK事务internal/store/session_delivery_ack.go:55；路由internal/m8/hub.go:4993/5182、delivery_ack_v2.go:22；helper inbox.py:356、inbox_lifecycle.py:327/338、app.py:1580。坐标均为基线70a8baf4，后续行号随提交核对。

测试环境沿用剥继承SH_*/DINGWEI_*、独立HOME/WP/短TMPDIR与临时PG，官方Go1.22.2、锁定Python，运行门前df。当前只有基线红格，不以红格或proposal冒充候选交件。

新增实现位置：internal/store/delivery_custody.go（元数据分页和未收件CAS）、internal/m8/delivery_custody.go（原身份/当前授权与独立维护），以及 feishu_sticky.go 的可区分错误守卫。没有 schema／PG 迁移。开发读数不代表冻结SOURCE整门。
