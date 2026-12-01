# Context

基main3ee430cfc95f11b1543e060eb227d0e4793241aa。已按AGENTS/config读取console-session-history与view-history-provenance的context/spec；相关基线R15-001/005/008、R15-S002/015，64MB口径不变。诊断e4a38b86证实120次约600KB写入全部成功会出现14条单事件agent_capacity，现网主体为正常容量清理而非新故障；代理截断、写入失败与卡片曝光不能相加。rulings55e2966b/㊿-补219/220及10:16Z派单为本实现来源。

现有代码：internal/store/session_history.go的deleteHistoryRowsProtected逐批INSERT；Page返回范围内旧gap时缺稳定ID、条件仅上界，跨页重复。renderer loadSessionHistory按整页gaps插统一卡，mergeAdjacentHistoryGaps不区分原因。新增实现/测试位置与精确门坐标在交接记录及交件报告补齐。无下级AGENTS；仓库Go普通用户、隔离HOME/DB/地址、无继承在线变量；完整run-build-tests、store整包PGstrict、全量browser与OpenSpec strict。

实现位置：internal/store/session_history_capacity.go，session_history.go中的deleteHistoryRowsProtected/Page；测试session_history_capacity{,_real}_test.go。View renderer-canary-sse.html中historyGapNotice/mergeAdjacentHistoryGaps/loadSessionHistory；history-capacity-gap-regression.js双引擎六格，既有renderer-history-gap-regression.js保留实时/正文屏障并改分页判据为不重复，两个新suite登记tools/run-browser-regressions.py。Go1.22.2/Python3.12.3 locked、OpenSpec1.16.0、Chromium141/WebKit26.6，临时PG18.3、短TMPDIR；均本机合成数据，无系统包安装。
