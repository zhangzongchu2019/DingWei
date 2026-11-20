## 任务

- [x] T-01 数字版本排序与服务端拒绝，独立产品提交。
- [x] T-02 Go与真实Chromium回归，独立测试提交。
- [x] T-03 删除排序与禁用保护业务红，canonical／m8／cmd PGstrict／浏览器／strict门及证据。

## 交接记录

2026-11-20 coder56solzzc：已读派单及基线，完成范围核对；无阻塞；下一步实现并定向验证，N-6冻结锚到达优先暂停。提交坐标由后续追加记录引用。

2026-11-20 coder56solzzc：完成T-01～T-03。产品坐标60bd764e8，测试冻结12c3a1b20ceaeb5ff6c82d7accd75b8ba26951b5（可 git cat-file 读取 internal/m8/helper_release_order_test.go 与 view-service/console-helper-update-regression.js）；全门与5刀证据 c70e6a708cb9738b59d283372065674364cb9634:docs/reviews/helper-release-order-20261120/evidence/round2/GATES.json，原始日志与SHA同提交。完成：canonical、cmd PGstrict、m8、浏览器56套、strict52/0；首轮夹具失败及定因独立归档。阻塞：无已知本片阻断，未自验收；下一步：组长另派独立复核，N-6新冻结锚优先；不推main、不部署、不出发布件。

## 原因文案追加任务

- [x] T-04 补齐闭词表中文步骤与检查建议，保留未知回退。
- [x] T-05 AST 闭词表覆盖测试及浏览器 download_failed 显示格。
- [ ] T-06 删除 download_failed 必红刀、完整指定门、Git证据及交件。

2026-11-20 coder56solzzc：按组长新派单追加T-04～T-06；完成源码与测试，未自验收；阻塞无；下一步必红刀与全部指定门，N-6新锚优先。父提交5313b8c708907f3ed8b36b6eca02ac14ab9a9a5b。
