# repo-tree-reading 上下文

本主规格由已完成的 `view-file-tree-b` 变更归档形成（r72 结项，2026-12-06）。归档原文、任务与交接位于 `openspec/changes/archive/2026-12-06-view-file-tree-b/`。

## 实现与证据

- 实现面：Hub repotree 只读数据面（原子 manifest、pin、LocalGit 只读、HMAC cursor 绑定 commit）、PG repo_grants（含 subject_generation，迁移 0123）、View 树面板与预览。
- 交付报告（P3-c 总门）：docs/reviews/view-file-tree-b-p3-c-r71-20261204/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29。
- r72 集成报告（含 coder56 P3 复核 PASS 49cd1d33）：docs/reviews/r72-integration-20261205/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29。
- 生产切换事实：ruling ㊿-补265 @ e8bb0157d6ba9daa1f52b0553235e3c746c2ae07。

## 边界

零授权默认：新仓无任何 grant 时所有主体读不到；外部席位保持 403；同 code 新世代不继承。文件树 B 九条路由为设计常开、handler 层授权（r72 零暴露门差集标注来源）；C-01 属 P2 不在本片。
