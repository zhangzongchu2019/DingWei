# 知识库 PoC K1 本机沙箱

基线 `bce1e1ee2eba1dfd9a003d5886ebab37a78f1956`，开工锚 `fc567f50e7b7c88298b0fe2338cf1ff9083720cd`。本次续做 reader、内容/Meta/锚、完整代际；不是用户搜索、授权服务或生产接线。K2～K4 另单，r67 返工立即优先。

只新增的 `internal/kbpoc` 及本目录工具不注册 datad、Hub、Console、helper、HTTP 或后台任务，无新依赖、无版本变更。只能在 Linux `/tmp` 内 0700 私有沙箱、独立无 alternates/硬链接/配置 include 的本机 bare 克隆运行。准备者显式选四 ref 的完整 commit，reader 不 fetch、checkout、执行 hooks/filter 或访问网络。Git 的 tree/commit 校验与对象清单不等于读取 blob 正文；禁止路径在 `cat-file blob` 之前被拒。

D-K1-01 已裁定：main/preprod 增加 `docs/runbooks/**/*.md`，tasks 仍只根 `runbooks/**/*.md`；rulings 不沿用此别名。任意深度 raw、登录态/凭据/缓存、非普通项、其它 review 分支不进入内容读取。评审只接三件精确文件名。MANIFEST 仅投影 title/summary/status/commit 字符串，不跟随 raw/URL 引用。

可信准备者必须逐文档给 Meta：企业内稳定 owner、owner-domain、受控 type、visibility、active、源 commit/time、至少一锚。不得从 front matter 或路径推断身份，也不得默认 public；缺项整代拒绝。`code/artifact` 锚精确绑定同 ref/commit/tree 的 blob，external 锚需非敏感 URL 和观察时间且不抓取，deploy 未获授权即拒。语法/熵筛查只识别已列秘密形状，不保证识别所有自然语言秘密；真实资料仍需可信内容审定。

```sh
go test -count=1 ./internal/kbpoc
python3 tools/kb-poc/test-policy-mutations.py
python3 tools/kb-poc/test-k1-mutations.py --out /tmp/kb-knives
python3 tools/kb-poc/run-sandbox.py --out /tmp/kb-synthetic
# pins.json 精确列四个逻辑 ref -> 完整 commit；只统计 tree 元数据，零正文/零索引。
python3 tools/kb-poc/inventory-local.py --source-git /path/to/local/repo.git --pins /tmp/pins.json --out /tmp/kb-inventory
# 使用已缓存的本机 pgtest 与 PG binaries；不清理他人的实例。
python3 tools/kb-poc/run-datad-pg.py --pgtool /path/to/pgtest --pg-cache /path/to/cache --out /tmp/kb-datad
```

这些工具应在剥继承 env、lock venv、隔离 HOME、短 TMPDIR、TZ=UTC、PG strict 下执行。Go 从 PATH 选择审定的工具链。工具构建的临时探针不作发布制品；所有 fixture、索引、临时二进制与专用 PG 在结束后清理，凭据只在 0600 私有文件/子进程环境，绝不收集到证据。

`run-sandbox.py` 使用明确合成的 owner 和 20 条已知答案，输出**候选锚复算**而非搜索命中率。真实仓库没有获批 Meta 映射时只能 inventory，不伪造 owner 来做正向索引。`LoadCurrent` 是可信本机检查 API，不能暴露给查询用户。

每 ref 完整重建；先把旧代置 suspect，写完新代/fsync/rename 后才原子更新 CURRENT。失败/限额保留完整旧代，SIGKILL 后可重建；各 ref 指针不混用。rename 后目录 fsync 报错时可能已有完整新代可见，须重新读 CURRENT 对账，不能假称一定没提交；未模拟机器掉电。默认限额：10,000 候选/ref、文件 2MiB、正文 128MiB/ref、20,000 块、16KiB/块、60s/ref，索引最多 16 个代/512MiB；满额失败关闭，不后台删旧代。512MiB 是磁盘索引限额，不是 OS 强制 RSS；完整极限负载和生产限额另验证。超长标题拒绝，分块中和序列化过程中均限额，不以截断应付。

详细实测、无网络/服务边界和未完成独立复核见 `docs/reviews/kb-poc-k1-complete-20261126/REPORT.md`。原开工件保留为历史，不再以其中“reader 未实现/D-K1-01 待定”描述当前状态。
