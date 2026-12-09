## 1. Hub 加性改动（先报方案经核准）

- [x] 1.1 store 行模型补 AckProtocol/ProcessingMode 扫描赋值（turn_outcome 既有） 【r73结项证据：docs/reviews/notice-toast-impl-20261206/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] 1.2 m8 item JSON 加性三字段（omitempty）＋可选 ids 限定（上限 200，授权不变） 【r73结项证据：docs/reviews/notice-toast-impl-20261206/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] 1.3 契约测试：三字段、ids 限定、跨席取不到、旧客户端对照（TestSessionDeliveryReconciliationNoticeToastTerminalFieldsAndIDsFilter） 【r73结项证据：docs/reviews/notice-toast-impl-20261206/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】

## 2. View 愈合（方向甲）

- [x] 2.1 节流自动对账（60 秒、ids 上限 100 轮转、重连/replay_gap/周期三触发源） 【r73结项证据：docs/reviews/notice-toast-impl-20261206/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] 2.2 终态映射走既有摘除／建卡路径；字段原样透传；手动面板同愈合 【r73结项证据：docs/reviews/notice-toast-impl-20261206/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] 2.3 双引擎回归 notice-toast-reconcile-regression.js 7 格注册（108→110 套） 【r73结项证据：docs/reviews/notice-toast-impl-20261206/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] 2.4 愈合缺口探针修后转绿（notice-toast-healing-gap-probe.js） 【r73结项证据：docs/reviews/notice-toast-impl-20261206/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】

## 3. 撤修刀与门

- [x] 3.1 四刀：撤愈合红、频率超限红、跨席限定撤掉红、ids 限定撤掉红（run-item5-knives.sh，读数入证据） 【r73结项证据：docs/reviews/notice-toast-impl-20261206/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] 3.2 m8 整包 PG strict（GOMAXPROCS=2、串行单链） 【r73结项证据：docs/reviews/notice-toast-impl-20261206/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] 3.3 全量浏览器 runner 双引擎（110 套；三轮全量，负载敏感套按 r72 先例处置，REPORT §4.1／§4.2） 【r73结项证据：docs/reviews/notice-toast-impl-20261206/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] 3.4 run-build-tests（隔离 venv、env -i） 【r73结项证据：docs/reviews/notice-toast-impl-20261206/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] 3.5 OpenSpec validate --all --strict 【r73结项证据：docs/reviews/notice-toast-impl-20261206/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] 3.6 REPORT＋SHA256SUMS＋推送核 ls-remote＋send.py 报组长 【r73结项证据：docs/reviews/notice-toast-impl-20261206/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】

## r73 结项清账（2026-12-09）

qwen38mvb4.zzc；r73 发布提交 913cc1bef69e009391f74e288fa167d29e5f74aa（产品 SOURCE 091a9cc682f9a1da3856c4cde427aae5b55cf795），上一结项 80787f2dedbc8cae33e6ece9a673a65a193f09cd（r72）。现网正式 PASS：ruling ㊿-补273 @ 3133a7fc24893b3294178917d88e37d2865ebc83（双件 READY 2026-12-09T20:42:59Z，0.3.0.0）。完成：逐条核对全部任务已勾，补齐可 git cat-file 读取的证据坐标；S-NOTICE-TOAST 项5 随 r73 发布（件5 bed8e234），k31 独立复核 PASS 14245c28；Hub 加性三字段＋View 低频对账愈合。阻塞：无。下一步：本变更按方案甲归档；main 快进、镜像与 rulings 由组长执行，不在本席授权内。
