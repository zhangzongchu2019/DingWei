# Hub 发布执行单模板（需另行授权）

本模板不授予构建制品上传、切换、停服、重启或回滚执行权限。

## 放行前置

- 业主授权记录、责任人和明确切换窗口：待填。
- 源仓库、分支、完整 commit/tree、干净工作树及已审门检报告：待填。
- 实取 `go version` 全文，与上次现网件构建记录一致，且工具链为 go1.22.2；记录两侧全文及证据坐标。缺失、不一致或版本不符则停止放行。
- 逐字节复打还必须核 `command -v go` 与 `readlink -f` 的实际路径来自官方 `golang.org/toolchain@v0.0.1-go1.22.2.<平台>/bin/go`，同时记录 Go 二进制 SHA256、GOOS/GOARCH、CGO、构建命令和全部产物 SHA。不能只比 `go version` 字符串：Debian/Ubuntu 补丁版即使同报 go1.22.2，也不能作为官方复打工具链。r65 qwen O-1 与官方复打证据见 `docs/reviews/r65-integration-20261125/evidence/TOOLCHAIN.txt`；prodops 官方复打记录见工蜂 `aae24654a64825cb051daa2f0a1510971d93fe38:docs/reviews/prodops-r65-staging-prep-20261125/TOOLCHAIN.txt`。路径/来源/哈希缺失则停止放行，不替换预期哈希迁就补丁版。
- 仅从上述干净锚经 `SOURCE_COMMIT=<完整commit> ./build.sh <仓外输出目录>` 构建；脚本拒绝非 go1.22.2，不跳过其测试门。
- 制品 SHA、二进制自报版本/commit、备份和精确回退锚及命令：待填。
- 执行前回「已读本封＋实取UTC」；撤回时先停止并回「已停」。

## 切换与验收记录

授权内动作、实际 UTC、执行结果、五分钟门读数及业主验收结论逐项填入正式执行单。异常时按该单获批边界处理。旧件保留至组长另令清理。

## 回退前的systemd状态

正式执行单须包含 [Hub回退systemd检查](HUB-ROLLBACK-SYSTEMD.md)。r65预发已暴露启动限频使旧件恢复被拒的问题；在授权回退范围内先保留失败现场、核旧件/配置/业务隔离，再对精确Hub unit执行 `systemctl reset-failed <已批准的Hub unit>` 并读回，最后按获批回退单启动旧件。不执行全局reset，不改限频策略，不把清状态当恢复成功。

工具链O-1独立依据：docs/reviews/r65-review-20261125/REVIEW.md @ 5d3e3ffb49c7a28dea6d59ecd61b91cfe60d15a3；官方linux/amd64 go1.22.2二进制SHA256＝`0c400948a291e457233182eb257d63ce42d2adc1f66f2c871a4c4f4032d744f4`。跨平台须另取获批官方发布及对应哈希，不把此平台哈希硬套其它架构。


## 预发开场：先只读核拟用 Console 入口（R66-O1）

在停服务、切件、重置一次性密码或浏览器登录之前，先只读核**获批浏览器实际将使用的通道**：域名/Host/SNI、端口、TLS校验结果、`/console/login` HTTP状态及登录页标识；开场按当前旧release核静态client状态/源SHA，候选文件则离线核新源SHA；切后再核新资源，不能在旧件仍运行时要求HTTP正文已等于新件。记录UTC、通道和响应认证类型，不记密码、OTP、Cookie或Authorization值。`/console`及受保护API未登录返回401是正常授权边界，不得一律改为200。

若计划要求免登录入口200，却被nginx Basic层挡成401，开场门即STOP；不得以直连Hub200冒充拟用nginx浏览器通道已通，也不得自动改BasicAuth/来源白名单、重置密码、扩大GO或静默跳过浏览器格。另获批准的访问方案或具名waiver必须进入执行单。r66 U1即使临时变更/reload返回0，回环HTTPS `/console/login` 仍401；证据不区分继承配置与reload时序，R66-O1根因仍未定。U2直连资源200和WAIVED-TO-PROD不等于原访问故障已修复。只读先核可避免切完才发现该前置不满足。

证据：工蜂 `0806dc83218609301faf48f8a91a5c1d1ed3b891:docs/reviews/prodops-r66-staging-a-20261126/u1/RESULT-U1.md`，同提交 `u2/RESULT-U2.md`；本段不授予访问策略、密码或现网变更权限。

## S1恢复旧 Hub 后：重取全部进程钉值并交完整运行件diff

- 在获批S1停旧件/一致备份/重启**旧release**后，重新只读取该unit实际MainPID、NRestarts、exe/version/current以及UTC；重新核仍应不变的View PID和依赖进程。不得沿用停前PID，也不得把旧Hub重启后的PID误填为尚未启动的新release PID。
- 逐项核控制器 `OPENING_HUB_PID` 等所有进程钉值、manifest.old_hub_pid与相关读取基准；只在获准范围内同步常量，配对preflight的CONTROLLER_SHA一并更新。保持旧件身份、门限、锁和回执保护，不删除进程守卫或清除旧STOP现场来迁就失配。若需新base或重新GO按获批规则走。
- **交运行件时附相对冻结候选的完整逐行diff**（不能只给上轮运行件到本轮的增量），两侧完整SHA、实际运行件SHA、配对预检SHA和命令/rc；逐项解释LOCK_REQUEST_ID/GO绑定、进程常量和其余变化。门控仍由独立复核放行，不能仅凭“只填常量”自判。
- 核运行件、预检与manifest三者同一版本，再采/刷新fresh snapshot和manifest；时效按实际captured_utc计算，不能用文件名或旧预检日志顶替。本步骤与正式二键opening输入、完整manifest严格区分，不混传。

r66实证：旧r65 PID422876 经S1变为738946，候选若仍钉422876即不自洽；获准运行件只改LOCK_REQUEST_ID及OPENING_HUB_PID两行，preflight只同步CONTROLLER_SHA，切后新r66 PID才是747123。完整diff在同一冻结提交 `docs/reviews/prodops-r66-prod-20261126/raw/controller-full.diff`、`raw/preflight-full.diff`，详见 `HOLD-DIFF.md`。本段只补发布单检查，不执行重启或修改运行件。

## 切后heartbeat门：等terminal就绪再判（R67-O1）

切新Hub后的具名heartbeat探针门须等探测席terminal就绪后再判：新Hub刚起时探测席可能尚无terminal，View journal出现409 event_stream_unavailable属启动窗口现象，不是产品缺陷。门应做有界等待/复测（逐轮记UTC与读数），terminal就绪后仍无heartbeat才判红；不得仅凭启动窗口409触发SafetyHold/回退，也不得放宽门到忽略真实心跳缺失。r67实证：00:39:59Z named_heartbeat_45s_gate_red（新View journal三行409，新Hub刚起、探测席暂无terminal），00:45:33Z复测PASS；裁定与开放项见㊿-补195 @ 14f803377ac4fa9f91f53997a2bf0a39356868b4，只读对账见docs/reviews/prodops-r67-prod-20261126/RULING3-READONLY.md。本段只补发布单检查，不授予现网权限。

## 控制器级逻辑改动：独立逐行复核＋真实收据路径模拟（R67 B-1教训）

运行控制器相对冻结候选除常量（锁owner/request、进程PID、SHA钉值）外有任何逻辑改动时，必须独立逐行复核，且模拟必须调用真实判定/收据函数（如check_view_unchanged、pass_result）而非桩；配合ast属性审计（READ_BUT_NEVER_ASSIGNED）与覆盖成功/失败/超时/回退路径的场景矩阵，成功路径须唯一SWITCH_PASS且rc0。「只填常量」自判不能替代独立复核。r67 B-1实证：候选在收据路径读未赋值属性，成功必回退（REWORK a9b791c1），返工e8e8ebd7把模拟改为执行真实check_view_unchanged后7/7、S0/S1唯一SWITCH_PASS rc0才暴露并闭合；见docs/reviews/qwen38mvb4-r67-controller-rereview-20261126 @ d4eab763695908ce61d99661ec86b57e8020194d。本段只补发布单检查，不执行重启或修改运行件。
