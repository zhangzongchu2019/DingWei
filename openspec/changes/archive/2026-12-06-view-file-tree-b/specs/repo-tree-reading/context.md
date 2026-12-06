# repo-tree-reading 基线上下文

这是新能力。基线只有面向GitHub binding的`internal/specread`，其Provider.Tree/Read、ValidPath与授权不适用于本地任意仓目录；本变更不复用或放宽它们。Hub Console认人、平台管理员门和PG迁移可复用既有纪律。

本地bare镜像与repo_grants均为新面。内部principal来自Console会话；外部lite尚无L-R1-01，不能假定外部会话或repo_read已存在。代码、测试和配置均不得将通讯AG、终端票或GitHub binding自动换成仓读授权。
