# Tasks

- [x] T-01 从新 main 合入现网热修 47f9ac6a，并确认 renderer-canary-sse.html 与现网 ca9b180d 字节一致。 【r691b完成证据：docs/reviews/view-hotfix-merge-20261130/REPORT.md @ edb83a8345e4599caf938b65c36b38e453fdd9fd 】
- [x] T-02 将排序回归登记进全量浏览器 runner，增加 WebKit 执行腿。 【r691b完成证据：docs/reviews/view-hotfix-merge-20261130/REPORT.md @ edb83a8345e4599caf938b65c36b38e453fdd9fd 】
- [x] T-03 增加跨 generation 且没有 timestamp 的负测，并验证撤掉 epoch 分桶保护时在业务断言失败。 【r691b完成证据：docs/reviews/view-hotfix-merge-20261130/REPORT.md @ edb83a8345e4599caf938b65c36b38e453fdd9fd 】
- [x] T-04 运行隔离 venv 的 run-build-tests、全量浏览器 runner 与 OpenSpec strict，记录完整读数（全量 runner 的两条既有 PWA WebKit 套件因宿主缺系统库 rc=3，见复核报告）。 【r691b完成证据：docs/reviews/view-hotfix-merge-20261130/REPORT.md @ edb83a8345e4599caf938b65c36b38e453fdd9fd 】
- [x] T-05 交付分支 tip 与 ls-remote 原行；不推 main。 【r691b完成证据：docs/reviews/view-hotfix-merge-20261130/REPORT.md @ edb83a8345e4599caf938b65c36b38e453fdd9fd 】


## r691b 结项交接（2026-12-01）

coder56solzzc；发布基 acc84f98cf1f871acfc36e48196573d6d8ef9a0f。完成：逐项复核，已勾项所附Git坐标可cat-file读取。阻塞/保留：全部任务有证据，进入文档归档；不是新一次发布或现场验收。下一步：运行文档归档门，主干快进与镜像由组长执行。
