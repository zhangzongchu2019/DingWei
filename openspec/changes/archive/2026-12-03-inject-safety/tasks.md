# Tasks
- [x] T-01 回执、读取裁定/设计/证据与基线规格，写实现边界。 【结项证据：docs/reviews/inject-safety-20261201/LATE-ACTIVITY-REWORK.md @ ff1025c11c42182afa702f848e74eb05403d1e62 ; docs/reviews/inject-safety-r3-review-20261201/REPORT.md @ 46e66d5c293162532ccc98331dff884d8bac3691 ; docs/reviews/r70-integration-20261201/REPORT.md @ 4211fe2b1b88a32469a9c77ff14160d794ac2af4 】
- [x] T-02 当前屏幕模态守卫、tmux草稿检测和等待/状态计数。 【结项证据：docs/reviews/inject-safety-20261201/LATE-ACTIVITY-REWORK.md @ ff1025c11c42182afa702f848e74eb05403d1e62 ; docs/reviews/inject-safety-r3-review-20261201/REPORT.md @ 46e66d5c293162532ccc98331dff884d8bac3691 ; docs/reviews/r70-integration-20261201/REPORT.md @ 4211fe2b1b88a32469a9c77ff14160d794ac2af4 】
- [x] T-03 helper/Hub/View准备确认及草稿恢复，保留写权和代际。 【结项证据：docs/reviews/inject-safety-20261201/LATE-ACTIVITY-REWORK.md @ ff1025c11c42182afa702f848e74eb05403d1e62 ; docs/reviews/inject-safety-r3-review-20261201/REPORT.md @ 46e66d5c293162532ccc98331dff884d8bac3691 ; docs/reviews/r70-integration-20261201/REPORT.md @ 4211fe2b1b88a32469a9c77ff14160d794ac2af4 】
- [x] T-04 真CLI隔离tmux/PTY、浏览器双引擎、业务撤修。 【结项证据：docs/reviews/inject-safety-20261201/LATE-ACTIVITY-REWORK.md @ ff1025c11c42182afa702f848e74eb05403d1e62 ; docs/reviews/inject-safety-r3-review-20261201/REPORT.md @ 46e66d5c293162532ccc98331dff884d8bac3691 ; docs/reviews/r70-integration-20261201/REPORT.md @ 4211fe2b1b88a32469a9c77ff14160d794ac2af4 】
- [x] T-05 固定SOURCE完整run-build-tests双profile、专用双引擎、strict及已结束原始证据。 【结项证据：docs/reviews/inject-safety-20261201/LATE-ACTIVITY-REWORK.md @ ff1025c11c42182afa702f848e74eb05403d1e62 ; docs/reviews/inject-safety-r3-review-20261201/REPORT.md @ 46e66d5c293162532ccc98331dff884d8bac3691 ; docs/reviews/r70-integration-20261201/REPORT.md @ 4211fe2b1b88a32469a9c77ff14160d794ac2af4 】
- [x] T-05a 原主体0b9c17cd的m8整包和全量浏览器已结束rc0，完整证据追加在startup-evidence；与新renderer锚明确区分。 【结项证据：docs/reviews/inject-safety-20261201/LATE-ACTIVITY-REWORK.md @ ff1025c11c42182afa702f848e74eb05403d1e62 ; docs/reviews/inject-safety-r3-review-20261201/REPORT.md @ 46e66d5c293162532ccc98331dff884d8bac3691 ; docs/reviews/r70-integration-20261201/REPORT.md @ 4211fe2b1b88a32469a9c77ff14160d794ac2af4 】
- [x] T-06 源码0b9c17cd2普通推送、核ls-remote；报告/证据追加交件，独立复核另派；之后开始P2。 【结项证据：docs/reviews/inject-safety-20261201/LATE-ACTIVITY-REWORK.md @ ff1025c11c42182afa702f848e74eb05403d1e62 ; docs/reviews/inject-safety-r3-review-20261201/REPORT.md @ 46e66d5c293162532ccc98331dff884d8bac3691 ; docs/reviews/r70-integration-20261201/REPORT.md @ 4211fe2b1b88a32469a9c77ff14160d794ac2af4 】

## 交接记录
2026-12-01 coder56solzzc，基edb83a83：收到补231/232，先P1后P2。已核renderer草稿本地、原生终端是另一输入面；不把tmux重打当保真恢复，不传草稿至Hub。下一步实现与真CLI验证，不部署。

## 自查启动边界补修（独立followup，不改已交原分支）
- [x] T-07 首屏初始未注册先红，补启动/租约/bfcache就绪保护，双引擎专用回归绿；不绕过已有授权。 【结项证据：docs/reviews/inject-safety-20261201/LATE-ACTIVITY-REWORK.md @ ff1025c11c42182afa702f848e74eb05403d1e62 ; docs/reviews/inject-safety-r3-review-20261201/REPORT.md @ 46e66d5c293162532ccc98331dff884d8bac3691 ; docs/reviews/r70-integration-20261201/REPORT.md @ 4211fe2b1b88a32469a9c77ff14160d794ac2af4 】
- [x] T-08 固定最终补修SOURCE ac761a4b，完整run-build-tests rc0、9刀业务红、专用双引擎与strict绿；全部原始失败和新坐标交独立followup。 【结项证据：docs/reviews/inject-safety-20261201/LATE-ACTIVITY-REWORK.md @ ff1025c11c42182afa702f848e74eb05403d1e62 ; docs/reviews/inject-safety-r3-review-20261201/REPORT.md @ 46e66d5c293162532ccc98331dff884d8bac3691 ; docs/reviews/r70-integration-20261201/REPORT.md @ 4211fe2b1b88a32469a9c77ff14160d794ac2af4 】

## 复核5ea75e96返工
- [x] T-09 无View/空View活动提示与本地快路径，当前连接CAS及草稿慢路径不变。 【结项证据：docs/reviews/inject-safety-20261201/LATE-ACTIVITY-REWORK.md @ ff1025c11c42182afa702f848e74eb05403d1e62 ; docs/reviews/inject-safety-r3-review-20261201/REPORT.md @ 46e66d5c293162532ccc98331dff884d8bac3691 ; docs/reviews/r70-integration-20261201/REPORT.md @ 4211fe2b1b88a32469a9c77ff14160d794ac2af4 】
- [x] T-10 tmux180ms总预算、超时未知；三态延迟与Hub多页/提示版本回归。 【结项证据：docs/reviews/inject-safety-20261201/LATE-ACTIVITY-REWORK.md @ ff1025c11c42182afa702f848e74eb05403d1e62 ; docs/reviews/inject-safety-r3-review-20261201/REPORT.md @ 46e66d5c293162532ccc98331dff884d8bac3691 ; docs/reviews/r70-integration-20261201/REPORT.md @ 4211fe2b1b88a32469a9c77ff14160d794ac2af4 】
- [x] T-11 固定源码完整门、双引擎全量浏览器receipt、基线p50/p95、业务红撤修，原分支追加交件。 【结项证据：docs/reviews/inject-safety-20261201/LATE-ACTIVITY-REWORK.md @ ff1025c11c42182afa702f848e74eb05403d1e62 ; docs/reviews/inject-safety-r3-review-20261201/REPORT.md @ 46e66d5c293162532ccc98331dff884d8bac3691 ; docs/reviews/r70-integration-20261201/REPORT.md @ 4211fe2b1b88a32469a9c77ff14160d794ac2af4 】
2026-12-01 coder56solzzc：原分支先快进纳入已交startup followup d636d38a（原f070仍祖先），无改写；正在按最新裁定完成延迟返工。PM候选已交且冻结，无授权阻塞；下一步固定SOURCE完整门。

2026-12-01 coder56solzzc，SOURCE2a3c1650：无草稿延迟返工、过期活动清理、三态/超时/代际回归、12刀业务红、完整双profile门与双引擎全量80/80 receipt完成；旧guide超时及额外真CLI预期界面未出现均保留，不把不确定项算通过。无部署；下一步原分支只追加报告证据交独立复核，PM候选保持冻结。

## 复核9b834bae返工
- [x] T-12 用原延迟通知探针重现业务红，增加活动撤销与CLI首字节claim。 【结项证据：docs/reviews/inject-safety-20261201/LATE-ACTIVITY-REWORK.md @ ff1025c11c42182afa702f848e74eb05403d1e62 ; docs/reviews/inject-safety-r3-review-20261201/REPORT.md @ 46e66d5c293162532ccc98331dff884d8bac3691 ; docs/reviews/r70-integration-20261201/REPORT.md @ 4211fe2b1b88a32469a9c77ff14160d794ac2af4 】
- [x] T-13 增加晚到活动、探针内并发、不可复活、旧epoch/version与浏览器不预等注册的回归。 【结项证据：docs/reviews/inject-safety-20261201/LATE-ACTIVITY-REWORK.md @ ff1025c11c42182afa702f848e74eb05403d1e62 ; docs/reviews/inject-safety-r3-review-20261201/REPORT.md @ 46e66d5c293162532ccc98331dff884d8bac3691 ; docs/reviews/r70-integration-20261201/REPORT.md @ 4211fe2b1b88a32469a9c77ff14160d794ac2af4 】
- [x] T-14 固定SOURCE跑双profile完整门、专用双引擎与全量浏览器receipt、迟到活动/最终claim撤修，原分支追加交件。 【结项证据：docs/reviews/inject-safety-20261201/LATE-ACTIVITY-REWORK.md @ ff1025c11c42182afa702f848e74eb05403d1e62 ; docs/reviews/inject-safety-r3-review-20261201/REPORT.md @ 46e66d5c293162532ccc98331dff884d8bac3691 ; docs/reviews/r70-integration-20261201/REPORT.md @ 4211fe2b1b88a32469a9c77ff14160d794ac2af4 】
2026-12-01 coder56solzzc，基e044cc81：预发复核已交后接本单。只改迟到活动撤销和物理写入前最后CAS；不改tmux180ms、View原生编辑/恢复、read-only、Hub授权、完整prepare与不确定I/O语义。下一步固定源码整门与撤修；无部署。

## r70/r70.1 结项清账交接（2026-12-03）

coder56solzzc；合并提交 5fd5f9b69f914e56af52dd35ce07390080c1b0dc。完成：逐任务与不可变证据对照，既有历史记录不删。 作者最后全量浏览器两次 79/80 的 flood 速率红保留；独立复核按组长同宿主 >=5000/s 口径重判 PASS，QA 主机两个 PWA WebKit 依赖 SKIP 保留。后续 r70 全量双引擎 92/92 提供完整集成门，不称作者旧轮全绿。 阻塞：本变更任务清单无未完成项。下一步：按方案甲归档；本清账不授权部署或数据清理。
