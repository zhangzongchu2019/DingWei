# B2 四 ref 钉值清单（D-2 已批准；D-3 批甲）

状态：已批准。批准信：组长 opus50tc2k delivery dw-dlv_06ce7addd99e6f368db3cd27573ecf47（本席收件 2026-12-04T06:19:36Z；回执 f8b1c00e940942df91eb9fbeff94bc2d 于 12:18:22Z 确认 hub_durable_queued，delivery dw-dlv_f22c0d44eeb5875de7b82af5f43cb3da）。组长已实读 ls-remote，四值与本清单 §1 逐字一致 ⇒ 生效钉值即 §1 四 commit，未前进、未改。镜像与采集器实现：开发机部分按组长顺序开工（图片首片租户隔离补件已交 cb47b0d5d 之后）；现网相关部分在 C1/C2/C5 只读前置核（已转 prodops，期限 2026-12-05T12:00Z）＋磁盘预算核定之前不动。本席不自行 fetch 现网、不开通凭据、不改现网。

## 1. 仓库身份与四 ref 钉值（只读 ls-remote 实读）

仓库：git@git.code.tencent.com:wego-ai/dingwei.git（工蜂 wego-ai/dingwei）。
读取时刻：2026-12-04T04:52:04Z。ls-remote 原行：

```
1d5941bc690182d7c54250833e665229f9614cb5	refs/heads/main
49c1257dc0b5109b9d60452bee3c9336c83f7b93	refs/heads/preprod
a4ffbe04dd1fed049b206296e2759d64a860c1ca	refs/heads/review/opus50tc2k/rulings
36b01864d4282d6ad23b10493a51ee020245072a	refs/heads/tasks/v0.1-B
```

| Ref | 钉值 commit | 用途 |
|---|---|---|
| main | 1d5941bc690182d7c54250833e665229f9614cb5 | 正文基线（＝B0/B1 基线） |
| preprod | 49c1257dc0b5109b9d60452bee3c9336c83f7b93 | 现网预发正文（＝amr 闸判据来源 sha） |
| review/opus50tc2k/rulings | a4ffbe04dd1fed049b206296e2759d64a860c1ca | 裁定主件（按裁定编号分块） |
| tasks/v0.1-B | 36b01864d4282d6ad23b10493a51ee020245072a | 板件 runbooks |

钉值口径：B2 镜像按上表 commit 建代；ref 前进按新 tip 重建该 ref（D-6），不混代（冻结设计 D-07/§4）。批准时若 ref 已前进，以批准时刻组长确认的 tip 为准重建，本清单仅作报批基线。本次批准（2026-12-04T06:19:36Z 信）组长确认四值逐字一致，生效 tip 即上表，首代按此建；此后 ref 前进按 D-6 整代重建。

## 2. 路径白名单（冻结设计 2e8f6561 §4，逐字）

| Ref | 允许路径 | 排除 |
|---|---|---|
| main、preprod | openspec/**、docs/*.md、docs/design*/**、runbooks/**/*.md、docs/reviews/** 中三件降档文件 | 其它路径及 §10 全部排除项 |
| review/opus50tc2k/rulings | 上述正文路径与 docs/rulings/**；裁定主件按裁定编号分块 | 其它 review 分支及所有 raw |
| tasks/v0.1-B | 仅 runbooks/** 内获准文本 Markdown | ref 内其它目录 |

- docs/reviews/** 只接受 basename 为 REPORT.md、README.md、MANIFEST.json 的普通文件；其它后缀、同名目录、symlink、gitlink 不自动等价（D-11）。
- raw/ 在任意深度均排除；*.log、*.stdout、*.stderr、*.jsonl、压缩包、二进制、图片、构建缓存、.env*、凭据/私钥/令牌/登录态路径及明令禁读路径均排除（§10）。
- 路径准入先于正文读取；内容级入站按 §22.5 模式/词表/高熵检查，判不准按更高密级 fail-closed。

### D-3 已批准：甲（docs/runbooks 别名）

组长于 2026-12-04T06:19:36Z 信批准甲：main、preprod、review/opus50tc2k/rulings 三 ref 的 docs/runbooks/**/*.md 一并纳入（与根 runbooks 同等待遇，仍受三件降档、raw 排除、内容准入约束）。业主依据 ㊿-补248②「rulings 与 runbooks 纳入」。

实现注记：B1 冻结策略 internal/kbpoc/policy.go（kb-poc-path-v2）已含 main/preprod 的 docs/runbooks；rulings 的 docs/runbooks 须在 B2 实现按本批准扩展（体量测量以等价合成核过：rulings 该前缀按 main 策略判，见 §6 与 evidence/b2-mirror-sizing/）。镜像白名单以本节批准口径为准。

## 3. 只读前置核请求（经组长转 prodops，不读秘密值、不改现网）

- C1：datad 进程是否在现网宿主运行（只读 ps/服务状态，不取值）。
- C2：DATAD_KB_DIR 指向与目录件数（只读路径与计数，不读正文/秘密）。
- C5：既有检索进程清单（只读进程名/端口占用，不取配置秘密）。
- 镜像磁盘预算：datad 宿主本机 bare 克隆四 ref 的磁盘配额，请 prodops 核定分配（资源请求，非新服务）。本席先实测四 ref 体量（文件/候选/拒绝数、字节/时间/RSS）再报正式限额（冻结 §12）。

进展：C1/C2/C5 与配额已由组长转 prodops（排在 r71 收尾之后，期限 2026-12-05T12:00Z）。开发机四 ref 体量实测已完成，读数见 §6，作为配额依据报组长。

## 4. 实现围栏（批准后）

- 独立可信只读镜像：本机 bare 克隆，复用 kbpoc local_git.go LocalGitReader 缝＋generation.go 整代原子换代；对象完整性、路径/类型限制、增量整代替换、资源预算。
- 运行中不凭服务账户偷 fetch；换代探测按 D-6（datad 内定时 ls-remote，初始 60 秒＋三次有界重试，组长按实测调）。
- 门：采集与换代测试、ref 白名单/raw 排除刀、真实规模重建读数；suspect 旧代不冒充当前；失败不覆盖旧代。
- 交付物：镜像与采集器代码、四 ref 钉值清单（本件批准后钉死）、体量实测报告、换代/失败不覆盖旧代测试、证据＋SHA256SUMS。

## 5. 报批项汇总

1. D-2：已批准（2026-12-04T06:19:36Z 信，四值逐字一致，生效 tip 即 §1）。
2. D-3：已批甲（同信；docs/runbooks 三 ref 纳入）。
3. C1/C2/C5＋磁盘预算：已转 prodops（期限 2026-12-05T12:00Z）；配额依据见 §6。

以上任一未获批，不以降低授权/安全/审计要求换取进度（冻结 §14）。

## 6. 四 ref 体量实测（配额依据，2026-12-04T12:29:30Z）

方法与全部读数：evidence/b2-mirror-sizing/（README.md、mirror-objects.txt、readings.txt、measure-whitelist.go.txt）。要点：

- 镜像：本机 bare 克隆 /tmp/qw-kb-mirror-4ref，仅四 ref（95 枚自动跟随 tags 已修剪＋gc），git 2.43.0。in-pack 98523 对象、size-pack 237.24 MiB、du 239M（修剪前 98601／237.25 MiB，tag 对象几乎全部本就四 ref 可达）。
- 路径准入用 B1 真实策略代码 internal/kbpoc/policy.go CheckPath（kb-poc-path-v2）；rulings 的 docs/runbooks 按 D-3 甲等价合成。内容级准入（§22.5）未执行 ⇒ 候选数为内容门前上限。
- 每 ref tip 读数（条目／候选／候选字节）：main 33694／1039／7190427；preprod 1204／53／1454944；rulings 2368／117／2312946（其中 D-3 新增 docs/runbooks 5 件 86929 字节）；tasks 8437／1200／14027423。
- 四 ref 候选合计 2409；跨 ref 去重 2150 个唯一 blob、20678527 字节（≈19.72 MiB）。
- ls-tree＋过滤合计 309 ms（初步读数；采集峰值 RSS／完整时间在 B2 实现按冻结 §12 实测）。
- 配额建议（供 prodops 核定）：镜像单份 239 MiB、整代重建双缓冲约 478 MiB、候选正文 ~20 MiB，加分块索引／日志／余量，建议初始 2 GiB。
- 四 ref 均无 symlink/gitlink；tasks 有 1 条 KBK_PATH 规范路径拒绝（闭合规则标签，不记路径）。
