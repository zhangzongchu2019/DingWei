# B2 四 ref 镜像体量实测（磁盘配额依据）

时刻：2026-12-04T12:29:30Z（mirror-objects.txt 首行）。环境：开发机（非现网），只读测量；git 2.43.0；官方 Go 1.22.2（/tmp/r65-official-toolchain，GOTOOLCHAIN=local GOPROXY=off）。依据：冻结设计 2e8f6561 §12「Git 可执行文件、四 ref 当前体量与资源上限」行；组长批准信 delivery dw-dlv_06ce7addd99e6f368db3cd27573ecf47（D-2 四钉值＋D-3 甲）第三节「先在开发机实测四 ref bare 克隆体量作为配额依据」。

## 1. 镜像来源与命令

- `git init --bare /tmp/qw-kb-mirror-4ref`，自本机 /home/is3/dingwei（origin 的本地克隆）按 commit 显式 fetch 四个 ref：main=1d5941bc690182d7c54250833e665229f9614cb5、preprod=49c1257dc0b5109b9d60452bee3c9336c83f7b93、rulings=a4ffbe04dd1fed049b206296e2759d64a860c1ca、tasks=36b01864d4282d6ad23b10493a51ee020245072a。四值与 origin ls-remote 原行（B2-PIN-LIST.md §1，2026-12-04T04:52:04Z 实读）及组长批准信复核值逐字一致。
- fetch 自动跟随 95 枚 tags；为取纯四 ref 体量：逐枚 `git update-ref -d`、删 FETCH_HEAD、`git reflog expire --expire=now --all`、`git gc --prune=now`。修剪后 for-each-ref 仅余四 heads（mirror-objects.txt）。
- 读数：修剪前 in-pack 98601、size-pack 237.25 MiB；修剪后 in-pack 98523、size-pack 237.24 MiB、du 239M（差 78 对象，tag 对象几乎全部本就四 ref 可达）。

## 2. 白名单过滤口径

- 使用 B1 已冻结的真实策略代码 `internal/kbpoc/policy.go` 的 `CheckPath`（policy_version=kb-poc-path-v2，本分支 tip b05593144 处），不是另写一套自证口径。
- D-3 甲（已批准）：rulings 的 docs/runbooks/**/*.md 纳入。B1 策略已含 main/preprod 的 docs/runbooks；rulings 侧在测量 harness 里等价合成：仅当 rulings 拒绝且路径前缀 docs/runbooks/ 时，改按 main 策略判（main 策略对该前缀要求 .md 且施加全部 §10 排除），与「三 ref 同等待遇」逐条等价。
- 每 ref `git ls-tree -r -l -z <commit>` 全量解析（mode/type/oid/size/path），路径级准入；内容级入站（§22.5 模式/词表/高熵）未执行，属 B2 采集器实现范围 ⇒ 候选数是内容门前的上限，不是最终入站数。
- 拒绝只记闭合规则标签计数（KBK_*），不记录被拒路径/正文，与策略拒绝反馈口径一致。
- harness 源码存为本目录 measure-whitelist.go.txt（避免 B1-R2 F-KB-B1-01 的 evidence .go 混包问题）；执行时复制为仓内临时 main 包 tmp-b2-sizing/main.go，`go run` 后该临时目录已删除，工作树无产品代码改动。

## 3. 读数（readings.txt 原文为准）

| Ref | tip 条目 | 候选 | 候选字节 | 唯一 OID | docs/runbooks 候选 | 冻结 §4 原文对照（候选/字节） |
|---|---|---|---|---|---|---|
| main | 33694 | 1039 | 7190427 | 1038 | 23（171824 B） | 1016 / 7018603 |
| preprod | 1204 | 53 | 1454944 | 53 | 0 | 53 / 1454944 |
| review/opus50tc2k/rulings | 2368 | 117 | 2312946 | 117 | 5（86929 B，D-3 新增） | 112 / 2226017 |
| tasks/v0.1-B | 8437 | 1200 | 14027423 | 1134 | 0 | 1200 / 14027423 |

- 四 ref 候选合计 2409；跨 ref 去重后 2150 个唯一 blob、20678527 字节（≈19.72 MiB）。
- 四 ref 均无 symlink/gitlink（symlinks=0 gitlinks=0）；tasks 有 1 条 KBK_PATH 规范路径拒绝（闭合标签）。
- 计时：ls-tree＋过滤合计 309 ms（main 194 / preprod 20 / rulings 29 / tasks 65）。此为初步读数；采集峰值 RSS 与完整采集时间按冻结 §12 在 B2 实现时实测。

## 4. 配额建议（供 prodops 核定，非自批）

镜像单份 239 MiB；D-6 整代重建若双缓冲共存约 478 MiB；候选正文去重 ~20 MiB；加分块索引、审计/日志与余量，建议 datad 宿主初始配额 2 GiB，正式限额由 prodops 按 C1/C2/C5 前置核结果核定。

## 5. 本目录文件

- mirror-objects.txt：镜像 refs/count-objects/du 原行与时刻。
- readings.txt：harness stdout 全文（rc0）；readings.stderr：空（无错误输出）。
- measure-whitelist.go.txt：harness 源码，与最终执行件逐字节相同（首跑 total_elapsed 行笔误 rc1，修正后重跑 rc0；本件为修正后版本，readings.txt 即该次输出）。
