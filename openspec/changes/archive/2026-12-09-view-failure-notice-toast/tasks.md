## 1. 项1～3：N-6 气泡化

- [x] 1.1 N-6 段改非阻塞合并气泡（role=status、polite、不抢焦点；source_id 合并；15 秒/60 秒；并发 3 挤最旧；dismiss/已展示持久化） 【r73结项证据：docs/reviews/notice-toast-impl-20261206/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] 1.2 保留 appendDockCard 支（B 类看板记录） 【r73结项证据：docs/reviews/notice-toast-impl-20261206/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] 1.3 renderer-failure-dock-regression.js 按新形状改写（三腿保留） 【r73结项证据：docs/reviews/notice-toast-impl-20261206/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】

## 2. 项4＋项6：未确认投递边栏

- [x] 2.1 workspace-dock 增 unconfirmed 分节＋含义/消失规则文案 【r73结项证据：docs/reviews/notice-toast-impl-20261206/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] 2.2 未知等待条移渲边栏（正常在途留消息流）；标记已阅复用 untrack 30 天/500 【r73结项证据：docs/reviews/notice-toast-impl-20261206/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] 2.3 终态摘除/愈合路径不变；24 小时过期标注不删除 【r73结项证据：docs/reviews/notice-toast-impl-20261206/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】

## 3. 回归与刀

- [x] 3.1 notice-toast-ui-regression.js 双引擎注册（110→112 套） 【r73结项证据：docs/reviews/notice-toast-impl-20261206/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] 3.2 六刀：恢复模态红／不合并红／去自动消失红／去看板记录红／去边栏移渲红／例1 收尾仍转圈红（沿用项5） 【r73结项证据：docs/reviews/notice-toast-impl-20261206/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】

## 4. 门与交件

- [x] 4.1 浏览器双引擎全量（112 套） 【r73结项证据：docs/reviews/notice-toast-impl-20261206/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] 4.2 run-build-tests（隔离 venv、env -i） 【r73结项证据：docs/reviews/notice-toast-impl-20261206/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] 4.3 OpenSpec validate --all --strict 【r73结项证据：docs/reviews/notice-toast-impl-20261206/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] 4.4 REPORT＋SHA256SUMS＋推送核 ls-remote＋send.py 报组长 【r73结项证据：docs/reviews/notice-toast-impl-20261206/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】

## r73 结项清账（2026-12-09）

qwen38mvb4.zzc；r73 发布提交 913cc1bef69e009391f74e288fa167d29e5f74aa（产品 SOURCE 091a9cc682f9a1da3856c4cde427aae5b55cf795），上一结项 80787f2dedbc8cae33e6ece9a673a65a193f09cd（r72）。现网正式 PASS：ruling ㊿-补273 @ 3133a7fc24893b3294178917d88e37d2865ebc83（双件 READY 2026-12-09T20:42:59Z，0.3.0.0）。完成：逐条核对全部任务已勾，补齐可 git cat-file 读取的证据坐标；S-NOTICE-TOAST 项1～3/4/6 随 r73 发布（件5 bed8e234），k31 独立复核 PASS 14245c28；N-6 气泡化＋未确认投递边栏。阻塞：无。下一步：本变更按方案甲归档；main 快进、镜像与 rulings 由组长执行，不在本席授权内。
