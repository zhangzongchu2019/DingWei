# console-view-startup 上下文

本主规格由r691b结项方案甲归档建立；发布SOURCE acc84f98cf1f871acfc36e48196573d6d8ef9a0f。归档是文档结项，不新增发布或产品授权。

internal/m8/console_auth.go 维护每页签计时、instance/source/origin 校验和显式重新导航。期限采用已独立复核并核定的30秒。VDS-O1现网原始触发原因仍开放，守卫通过不等于定因闭合。

任务逐项证据见 docs/reviews/r691b-openspec-closeout-20261201/TABLE.md；未完成项及独立缺陷见同目录HANDOFF.md。

## 原变更上下文（历史记录）

# Context

最小基线3ee：Console创建iframe先写src再append；原ready由renderer startViewRefresh发出，父页验证origin/source/instance后只回可见性，无未启动期限。renderer启动前更新时间，stream等待2.1秒、history2.1秒、status5秒，恢复身份最多resume5秒+create5秒、capability5秒。首读失败仍完成刷新握手，不授权写入。

已读console-session-history context/spec、view-demo-stuck-survey固定Git调查、mobile2/context与增量规格、view-idle-stream及composer-bottom-fix变更、r67清账交接/修订时间线。相关行为位置internal/m8/console_auth.go、renderer-canary-sse.html、PWAclient；原探针renderer-in-console-iframe-regression.js234～237。

环境：Go1.22.2普通用户、Python3.12.3、Node22；OpenSpec1.16.0，遥测关闭；Chromium141/Playwright1.56.1，WebKit26.6/Playwright1.63.0使用现有用户态依赖与GIO启动封装，无系统安装。测试子进程剥继承SH_/DINGWEI_，HOME/WP_DB_PATH/WP_ADDR/WP_INTERNAL_ADDR显式隔离，PG strict与短TMPDIR。

