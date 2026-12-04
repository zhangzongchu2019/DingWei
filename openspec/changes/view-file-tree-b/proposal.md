# View 右侧文件树读取 Hub 侧 Git 镜像

## Why

当前 View 只能观察会话与附件，不能按分支浏览 Hub 侧 Git 镜像中的已提交文件。业主已裁定先做只读路线 B，并在㊿-补248第③条批准按冻结设计实施；内部与外部全部仓默认零授权，不能把编组通讯权、终端查看权或旧 GitHub binding 当作仓内容授权。需要新增独立读取服务、原子发布镜像、显式授权、受限预览及可复核的浏览器安全门，同时保持旧 specread 与终端协议不变。

来源：[冻结设计 dacf78cd](https://git.code.tencent.com/wego-ai/dingwei/blob/dacf78cd61b2697db0eb99a2120ce2732c4ada97/docs/design/view-file-tree-b/DESIGN.md)、[设计复核 PASS 17098729](https://git.code.tencent.com/wego-ai/dingwei/blob/170987293af688c769887b845cd6c3b44d421bdd/docs/reviews/lite-r1-tree-b-review-20261202/TREE-B-R5-REREVIEW.md)、派单 S-VIEW-FILE-TREE-B-IMPL、rulings ㊿-补248与㊿-补250（tip 13ae82ca）。

## What Changes

- 新增独立 `repotree` 与 `repo_grants`，全部仓默认零授权；principal/AG grant 现核，AG 绑定 generation，慢读结束后再核。
- 本地 bare 镜像以分代 staging＋原子 manifest 发布；目录按 commit 懒加载，HMAC cursor 绑上下文，pin 与读取/deadline/流量均有界。
- View 父页复用现有 md-render-core 生成 srcdoc；sandbox 不含 allow-scripts/allow-same-origin。图片、下载、复制确认与弹窗按冻结预算和闭集实施。
- 外部 lite 在 L-R1-01 合入前保持 403/NOT_RUN；真实镜像、凭据、部署、main 合入与版本位不在本单。

## Impact / 非目标

涉及 `internal/repotree`、Hub PG、m8、Console 路由和 view-service；不改旧 specread 产品政策、终端写输入、路线 A、Git push、执行/宿主/升级面。v1 不做全树搜索、动画页内播放、写 API 或共享工作区。

## 待确认假设

无新增未确认产品假设。真实仓 30k 文件性能、运维 GC、多写者、断电目录持久化和外部身份集成仍为未验证边界，交件不得把本机临时仓结果写成现场证明。

## 待 PM 决策

P3-01：冻结R5要求iframe内复制桥发postMessage，但C-01甲已禁止allow-scripts，当前无脚本srcdoc无法产生合法复制请求。甲（建议）保持零脚本，把snippet选择入口移到父页可信DOM，闭集与冻结确认不变并同步修订RTR-S010；乙恢复allow-scripts并另审nonce CSP。裁定前不实现复制入口，不自行放宽sandbox。

其余已裁定：C-01取父页可信上下文甲案；C-02以`subject_generation`补全设计9.4；C-03外部另单补验；C-04真实镜像/凭据/同步另单经prodops并报业主。
