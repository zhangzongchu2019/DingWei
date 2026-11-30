# Tasks

- [x] T-01 从新 main 合入现网热修 47f9ac6a，并确认 renderer-canary-sse.html 与现网 ca9b180d 字节一致。
- [x] T-02 将排序回归登记进全量浏览器 runner，增加 WebKit 执行腿。
- [x] T-03 增加跨 generation 且没有 timestamp 的负测，并验证撤掉 epoch 分桶保护时在业务断言失败。
- [x] T-04 运行隔离 venv 的 run-build-tests、全量浏览器 runner 与 OpenSpec strict，记录完整读数（全量 runner 的两条既有 PWA WebKit 套件因宿主缺系统库 rc=3，见复核报告）。
- [ ] T-05 交付分支 tip 与 ls-remote 原行；不推 main。
