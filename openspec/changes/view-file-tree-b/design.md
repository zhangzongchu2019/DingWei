# 实施设计索引与裁定落实

本 change 的权威设计为 `docs/design/view-file-tree-b/DESIGN.md@dacf78cd61b2697db0eb99a2120ce2732c4ada97`，最终设计复核为17098729 PASS。实施只取R5最新口径；R1～R4被后续替代的文字不重新拼接进合同。计划见`docs/implementation/view-file-tree-b/IMPLEMENTATION-PLAN.md`。

## ㊿-补250实施裁定

1. P2采用父页可信上下文执行同一md-render-core生成srcdoc，这是对原12.1“服务端生成预览”的批准偏差。iframe不使用allow-scripts或allow-same-origin；服务端仍确定授权原文、snippet/image不可变闭集和响应，父页只引用闭集。危险scheme、闭集外图片、脚本执行三刀各红在业务断言，由原设计复核方coder56复核。
2. `repo_grants`增加`subject_generation`：principal固定0，group记录授予时AG generation。授权同时核code、generation、有效期、未解散和席位未吊销。迁移号以实施时最大号为准，当前候选0123。
3. 外部lite路径在依赖未闭合时403/不可用，P3外部格BLOCKED/NOT_RUN；以后另单补验。
4. P1/P2只用本机临时仓和测试key。真实镜像、凭据、同步启用不属本单。


## P3-01 裁定：零脚本父页复制入口（2026-12-04）

组长对计划 request_id `k31t2075-view-file-tree-b-p3-plan-20261204-01` 裁定甲案。这是授权内的设计收紧，业主默认零授权不变；原 R5 13.1 的 iframe 复制桥与 14.1 的“iframe 新请求”字样由本节取代，乙案不采纳。

1. srcdoc iframe 继续禁止 `allow-scripts` 与 `allow-same-origin`，C-01 甲和 P2-R2 的零脚本边界不改，不另开 nonce CSP。父页可信 DOM 展示当前实例服务端 snippet 闭集，用户只在父页选择 snippet 并发起复制；父页从同一可信原文映射取精确 text，iframe DOM/text 永不进入协议。
2. 确认条仍冻结不可变 `(request_id,snippetId,hash,instance)` 与原文快照；按钮只提交该快照，写前重算 SHA-256。待确认期间来自任一父页 snippet 入口的新请求一律忽略、不排队、不替换；完成或关闭后才接受下一请求。账号切换、预览实例变更或关闭立即使确认失效。
3. 取代 R5 13.1 的“预览复制按钮发 postMessage”及 14.1 的“来自 iframe 的新请求”：iframe 来的任何 `postMessage`、text 或 snippetId 一律忽略，不创建或改变确认、剪贴板、图片、CLI 等状态。若已无合法 iframe 发信方可删除监听器，负例改为子页发信前后父页状态完全不变。
4. 负例至少分列：错误 source、同源伪造 text/snippetId、旧实例、合法父页 snippet 未经确认、mousedown→mouseup 期间另一合法父页请求、权限拒绝。成功格先显式授予剪贴板权限，拒绝格显示失败和父页手动选文；复制与弹窗绝不写 CLI。
5. 撤修刀红在业务断言：snippet 闭集外不得出确认；未确认写计数必须为 0；允许待确认覆盖时红在“复制内容＝ONE 冻结快照/hash”；iframe 发信前后父页状态无变化。原 sandbox、CSP、危险 scheme、闭集外图片和脚本执行门继续保留。

## 装配边界

- `internal/repotree`不依赖或泛化specread.Provider/ValidPath/Binding；旧OpenSpec读取保持原行为，新增N1～N4不回归。
- m8启动时装配独立服务，缺注册表、bare镜像、PG grant接口或cursor key均为不可用。内容路由直接挂Hub并要求Console principal；管理路由再加平台管理员门。
- View浏览器直接同源调用Hub REST，不经终端解锁票、view-service内部接口或AG通讯权换仓读权。
- Git对象库只读；pin/retained/manifest等控制文件与Git读接口分离，控制目录由测试临时根或另单运维预建。

## 分片

P1完成授权、迁移、原子manifest、pin、LocalGit分支/目录/blob基础读取、cursor、缓存和管理API；P2完成预览/图片/下载及批准偏差；P3完成复制确认、弹窗、管理页与总门。每片交件前merge当时main，冲突即停报。
