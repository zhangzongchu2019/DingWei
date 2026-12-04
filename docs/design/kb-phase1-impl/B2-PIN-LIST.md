# B2 四 ref 钉值清单（报批，决策 D-2）

状态：待组长批准。本件是 B2 的首个交付物（钉值清单报批）；镜像与采集器实现在 D-2 批准＋C1/C2/C5 只读前置核＋磁盘预算核定之后开工。本席不自行 fetch 现网、不开通凭据、不改现网。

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

钉值口径：B2 镜像按上表 commit 建代；ref 前进按新 tip 重建该 ref（D-6），不混代（冻结设计 D-07/§4）。批准时若 ref 已前进，以批准时刻组长确认的 tip 为准重建，本清单仅作报批基线。

## 2. 路径白名单（冻结设计 2e8f6561 §4，逐字）

| Ref | 允许路径 | 排除 |
|---|---|---|
| main、preprod | openspec/**、docs/*.md、docs/design*/**、runbooks/**/*.md、docs/reviews/** 中三件降档文件 | 其它路径及 §10 全部排除项 |
| review/opus50tc2k/rulings | 上述正文路径与 docs/rulings/**；裁定主件按裁定编号分块 | 其它 review 分支及所有 raw |
| tasks/v0.1-B | 仅 runbooks/** 内获准文本 Markdown | ref 内其它目录 |

- docs/reviews/** 只接受 basename 为 REPORT.md、README.md、MANIFEST.json 的普通文件；其它后缀、同名目录、symlink、gitlink 不自动等价（D-11）。
- raw/ 在任意深度均排除；*.log、*.stdout、*.stderr、*.jsonl、压缩包、二进制、图片、构建缓存、.env*、凭据/私钥/令牌/登录态路径及明令禁读路径均排除（§10）。
- 路径准入先于正文读取；内容级入站按 §22.5 模式/词表/高熵检查，判不准按更高密级 fail-closed。

### D-3 待组长确认口径（docs/runbooks 别名）

冻结 §4 main/preprod 白名单含根 runbooks/**/*.md，原不含 docs/runbooks/。业主已裁「rulings 与 runbooks 纳入」（㊿-补248②）。承办建议甲：main/preprod/rulings 的 docs/runbooks/**/*.md 一并纳入（与根 runbooks 同等待遇，仍受三件降档/raw/内容准入约束）。请组长确认甲或乙（乙＝仅根 runbooks/＋冻结 §4 原白名单）。批准前镜像白名单按冻结 §4 原文实现，D-3 改判再调。

## 3. 只读前置核请求（经组长转 prodops，不读秘密值、不改现网）

- C1：datad 进程是否在现网宿主运行（只读 ps/服务状态，不取值）。
- C2：DATAD_KB_DIR 指向与目录件数（只读路径与计数，不读正文/秘密）。
- C5：既有检索进程清单（只读进程名/端口占用，不取配置秘密）。
- 镜像磁盘预算：datad 宿主本机 bare 克隆四 ref 的磁盘配额，请 prodops 核定分配（资源请求，非新服务）。本席先实测四 ref 体量（文件/候选/拒绝数、字节/时间/RSS）再报正式限额（冻结 §12）。

## 4. 实现围栏（批准后）

- 独立可信只读镜像：本机 bare 克隆，复用 kbpoc local_git.go LocalGitReader 缝＋generation.go 整代原子换代；对象完整性、路径/类型限制、增量整代替换、资源预算。
- 运行中不凭服务账户偷 fetch；换代探测按 D-6（datad 内定时 ls-remote，初始 60 秒＋三次有界重试，组长按实测调）。
- 门：采集与换代测试、ref 白名单/raw 排除刀、真实规模重建读数；suspect 旧代不冒充当前；失败不覆盖旧代。
- 交付物：镜像与采集器代码、四 ref 钉值清单（本件批准后钉死）、体量实测报告、换代/失败不覆盖旧代测试、证据＋SHA256SUMS。

## 5. 报批项汇总

1. D-2：批准上表四 ref 钉值（或批准时刻确认的 tip）。
2. D-3：确认 docs/runbooks 别名口径（建议甲）。
3. C1/C2/C5＋磁盘预算：请组长转 prodops 只读前置核与配额核定。

以上任一未获批，不以降低授权/安全/审计要求换取进度（冻结 §14）。
