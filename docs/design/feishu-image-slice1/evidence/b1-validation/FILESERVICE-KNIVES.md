# B1 fileservice 私有媒体 handler 撤修刀（官方 Go 1.22.2）

件：internal/fileservice/feishu_media.go（FeishuMediaHandler）＋ repository.go 加性表 feishu_private_media（CREATE TABLE IF NOT EXISTS，沿 clarification_private_image 既有模式，非编号迁移）。
基线：go test ./internal/fileservice/ -count=1 整包 rc0；go vet rc0。

| 刀 | 改动 | 目标用例 | 结果 |
|---|---|---|---|
| K-expiry | read 去掉到期拒绝（if false）| TestFeishuMediaExpiryRefusedAndReclaimed | rc1（过期资源被服务）|
| K-tenant | read 去掉 AND tenant 绑定 | TestFeishuMediaTenantIsolation | rc1（跨租户可读）|
| K-auth | ServeHTTP 去掉 bearer 校验 | TestFeishuMediaRequiresAuth | rc1（无认证可存）|
| K-validate | store 忽略 Validate 错误 | TestFeishuMediaRejectsSmallAndOversize | rc1（9x9 被接受）|

每刀单独施加、跑对应用例红、还原后整包复绿。
覆盖：无认证拒、存读字节一致、无公共 URL、no-store、跨租户拒、9x9/超 5MiB 拒、坏 tenant 拒、到期拒读＋DeleteExpired 回收、租户配额 507。expires_at 用 INTEGER UnixNano 数值比较（RFC3339Nano 字符串比较因小数位裁剪不可靠，已避）。
