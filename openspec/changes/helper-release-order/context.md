基线main03b248ba；既有helper-offer-idempotence的context/spec已读。位置：internal/m8/console_helper_updates.go排序及错误映射、helper_update.go下发、console_helper_updates.js显示；测试view-service/console-helper-update-regression.js已在浏览器总runner。派单明确要求Go／canonical／PG cmd整包及浏览器，不改变版本位。

2026-11-20增量：S-R63-HELPER-REASON-TEXT，父5313b8c7；实现internal/m8/console_helper_updates.js；集合覆盖internal/m8/helper_update_reason_text_test.go，直接AST读取helper_update.go闭词表；浏览器仍复用已登记console-helper-update-regression.js。不改作者分支或main。N-6冻结锚到即优先。

增量核查发现旧版总runner未实际登记console-helper-update-regression.js（旧context记载有误）；本次补进tools/run-browser-regressions.py的SUITES，使全量门实际包含16格helper升级UI。发现后停止自己刚启动的canonical首轮并保留部分日志，不计PASS；补登记后从新源码重跑全部指定门。
