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
