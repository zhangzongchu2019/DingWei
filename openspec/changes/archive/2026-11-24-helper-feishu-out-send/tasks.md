## 实施与验收

- [x] T-01 从指定main和诊断坐标核定旧路径与仅send范围；静态形状清单明确。
- [x] T-02 实现显式外部分流、私有持久no-replay fence、当前WS/真实owner保护；产品分提交。
- [x] T-03 既有测试文件新增15项及形状子格，真3.10/3.12绿；修前红、撤修及移除幂等/代际/owner保护均业务红后恢复绿。
- [x] T-04 完整run-build-tests rc0（claude/codex各1314/1314、Python27/shell2、inventory97）；OpenSpec strict57/0，读数见交付报告。
- [x] T-05 按恢复.39的现有授权明确保留原meta／既有Hub AMR权限；实现解释与先前可选问询记proposal，不改标记伪装字面发送。
- [x] T-06 独立复核由qwen执行；不自验收、不部署、不向业主真实飞书发信；reply交r64b。

## 交接记录

2026-11-23 coder56solzzc，产品ccb2e409e/d9ff32904、测试64774a480/a02b649e0：完成T-01～03；T-04正在跑，T-05按恢复旧行为明确实现选择并已报组长、T-06待交审。下一步登记完整门、确认AMR边界并交固定坐标。

2026-11-23 coder56solzzc，测试锚a02b649e08b9172564f5ca74282eb896a88f1315：完成T-04、完整门540.249秒rc0，T-01～05完成；无产品阻塞，T-06待qwen独立复核。下一步推固定坐标并由组长排现网验收；真实飞书SKIP，不自行发布。

2026-11-23 coder56solzzc，前件8f8c1d467ffbbc7d9710c837b7f25e0450d0637d：完成组长AMR范围裁定写回，T-05可选问询闭合；明确外部正文提及由旧Hub另行投递、helper不新增fanout/不拒正文、unknown不重发。只改文档，产品/测试不变，T-06仍待独立复核。

## r64a清账交接（2026-11-24）

- 执行者coder56solzzc.zzc；发布Hub源81b52f2f、热修源57c3e86700ec3faba706b4e658c12ab235a9c80f；本次清账commit以本分支Git为准，不自引用。
- 完成：逐条核本文件任务；原已勾项保持其实现/设计/自测层次。已完成项 T-01, T-02, T-03, T-04, T-05, T-06 的证据：docs/reviews/helper-feishu-out-fix-20261123/REPORT.md @ 57c3e86700ec3faba706b4e658c12ab235a9c80f; docs/reviews/helper-feishu-out-fix-review-20261123/REVIEW.md @ 7f33add5aa4d75bb8af26a6098c0f7af3038dc4f。历史项沿用r63逐条核收坐标，不据本次上线冒称补齐真实提供方验收。
- 本次补勾：T-06，qwen独立PASS；真实飞书未执行仍SKIP，reply另单。
- 阻塞／未完成：本change定义的任务已全勾；不代表未纳入范围的现场动作已经完成。
- 下一步：全部任务已勾，按runbook归档；仅做第1～3步，不推main。
