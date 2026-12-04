# P2BC-PROGRESS-CLOSE-R2 门结果（未通过完整浏览器门）

> **三格归属最终更正（精确父24b／r71冻结296）**：Safari双引擎父rc1/1、r71 rc0/0；PWA父rc2、r71 rc0，三格均“基线既有、r71已修”，不算R2新回归。原红、日志、聚合计数及下文历史处理记录保留，原main1d绿不能代替本件父对照。补证见[Safari与PWA精确归属](../helper-progress-close-r2-safari-attribution-20261204/REPORT.md)。当前cb36已纳入的修复状态明确保留，本轮无新增产品变化。

指定 F-P2BC-01 环境登记阻断已消除：全量 runner 越过预检，实际执行全部96套。完整浏览器 rc=2，93/96 套 rc0；不能报全量通过。仅按派单追加登记修复，未擅自并入其它产品修复；待组长及k31增量复核。

## 范围与坐标

- 仓库 ssh://git@git.code.tencent.com/wego-ai/dingwei.git，分支 coder56solzzc/delivery-backlog-p2bc-20261203。
- 固定 SOURCE `5c1c9cc6b69fc14fa307ec290664842548d93898`，tree `67cf6eb3d6d26b622dd0556de8ca1ec3b228553f`，父 `24b058e1974416d98e5b90ea5c3b44ef091d1e73`。
- 原修复 `14f0b1035eb9ba254b9cc69dc6ee141a3854bcb7`，相同 patch-id `bc6cd6913579c29cc9d48b49f9bd59101b559d3e`。唯一非文档变化为 tools/run-browser-regressions.py 的一行 OVERRIDE_ENV_NAMES 登记。与旧产品 SOURCE 51ef4c52 比，Go/SQL/helper/View 产品及测试字节不变。
- 派单 request_id 49745281；00:36Z旧失败证据原样保留。盘位解除通知后，本线程01a23f5b独立R2锁执行。此后的证据尾提交不宣称整门跑在文档tip，而以固定SOURCE及产品字节一致性核对。

## 完整门及原失败

| 门 | rc / 结果 |
| --- | --- |
| 环境登记自检 | 0 |
| 原00:19–00:36Z完整build／browser | 1／3，原browser实际0套；不作本轮PASS依据 |
| 恢复盘位后首轮完整build | 1；2026-12-04T06:11:08.744978+00:00 → 2026-12-04T06:23:45.683600+00:00 |
| 单独完整build复核 | 0；2026-12-04T07:10:22.007467+00:00 → 2026-12-04T07:20:16.067254+00:00 |
| 全量浏览器（无筛选） | 2；2026-12-04T06:23:45.769437+00:00 → 2026-12-04T07:08:07.657509+00:00，注册／实际启动／receipt均96 |

最终build profile原读数：`[{"actual": 1504, "actual_SH_DRIVER": "claude", "expected": 1504, "files": 109, "groups": [1492, 12], "profile": "claude", "rc": 0}, {"actual": 1504, "actual_SH_DRIVER": "codex", "expected": 1504, "files": 109, "groups": [1492, 12], "profile": "codex", "rc": 0}]`。27 Python＋2 shell是否完整完成，以原日志的 BUILD_TESTS_OK 为准（本轮实际出现：true），不把helper局部门代替整门。

原 admission-deadline 格在恢复盘位后首轮两profile整门通过；后续完整复核以原文为准。首轮新增SQLite FD worker180秒超时（两profile）、guide adapter边界2秒等待超时（codex profile）；原错误保留。对deadline、SQLite、guide各按claude/codex三次顺序单跑，共18次，非零0次。Python unittest采用三次独立调用实现count=3，命令／每次rc／时间均在 diagnostic-count3.json，日志逐次保存。

上述原红属于超时路径；SQLite原轮未完成后置FD断言，guide原轮未在期限内观察到consumed。单跑的TMPDIR位于/data，与canonical强制使用/tmp不同，故其转绿不能替代整门，亦不能证明原超时仅由盘满或负载造成。若全部单跑绿才另外完整复核build；两轮整门原文都保留，不将首轮rc1改写为0。

### 浏览器非零项

| 套件 | 实际rc |
| --- | ---: |
| `console_safari_ux_chromium` | 1 |
| `console_safari_ux_webkit` | 1 |
| `console_pwa_layout` | 2 |

- Safari UX双引擎各15 PASS／1 FAIL：SU1在393px时关闭按钮中心x=402.375／400.375越界，日志与测试第62行断言保留。尚未独立定因，不因下述PWA锚已知就自动豁免。
- console_pwa_layout 第65行：1280px pwa-only控件应static，实际fixed。r71已有单列 S-R71-PWA-ANCHOR-FIX `3b8bd09f`，其报告 docs/reviews/r71-integration-20261203/REPORT.md 已记录相同布局断言与锚点问题；本P2bc分支不含该提交，console_pwa.go仍与24b父完全相同。本次只授权登记14f，未额外并入产品修复，不将此业务红算为已解决。
- 两个相关新增双引擎套件 console_receiver_backlog 与 inbox_lag 均按receipt实际记账；不得用这些局部绿替代96套整门。

### 既有观察保持具名

- O-FLOOD-X0-RATE：本轮 renderer_flood_stress rc=0，保留速率及负载，不改5000/s门槛，不据一次读数关闭历史观察；也不将该观察豁免扩大到Safari/PWA红。
- OBS-P2A-BASELINE-CLI-WINDOW：旧无ACK短租约物理重投窗口不在本次修复范围，继续保留。
- T-166：renderer_c2原日志仍打印4条KNOWN-DEFECT，按套件实际退出码记录；不能把套件退出成功解释为缺陷已修复。

## PG与环境边界

本次不重跑PG：相对51ef4c52只有runner环境登记及docs/OpenSpec变动，Go、迁移、SQL、helper和View产品字节不变。沿用旧SOURCE作者三包PG证据及独立复核 `a1a746d7` 的同名报告，不声称PG在新SOURCE重新执行。独立复核报告路径 docs/reviews/helper-progress-close-independent-k31t2075-20261203/REPORT.md。

普通dev用户，Python3.12.3／Go1.22.2／Node22.23.1；Chromium Playwright1.56.1、浏览器141.0.7390.37；WebKit既有适配器Playwright1.63.0、浏览器26.6。适配器/版本哈希见tool-versions与webkit-adapter。未装包、未改wrapper。只用明确allowlist环境、隔离HOME/WP/本地回环与本件GOCACHE；未带继承凭据。源码不变，未部署、升级或推main。

## 磁盘与清理

跑前df、两门各自df、占用测量及候选核验见evidence。统计口径为本席容器可见/tmp、/data/ai-dev-data、/home/dev的一次du遍历，非原子配额、非独占物理空间；共享层/硬链接及其它活动可能影响，不能把df变化全部归因本席。初始记录（字节）如下，合计约448.10GB：

```text
278749487104	/tmp
162872705024	/data/ai-dev-data
6475833344	/home/dev
```

两个可重建历史副本已逐项核 status空、ignored=0、实时远端..HEAD空：/tmp/wt-coder-r691-baseline-20261201（约1.158GB，远端closeout-r70-r701）；/tmp/wt-coder-r691b-candidate-b4d3661f（约1.159GB，远端ops/prodops-feishu-contact-scope）。精确HEAD/远端坐标在cleanup-candidates.json。本次不删副本；删除前仍须复核无在办/冻结/保留要求，不动共享Git对象。另两份r63/r64c候选未取得充分远端证明或有ignored文件，未列为可删。

本件scratch仅 /data/ai-dev-data/c56bc2。按通知须先将本结论推送并核ls-remote，然后立即只删该scratch，再追加清理与占用后读数证据。共享Go缓存、他席文件、旧证据、在办及冻结工作树均保留。

## 可复核性与后续

MANIFEST.json记录每件保存字节哈希及压缩前日志哈希；original-0036保留原证据哈希映射。VERIFY.py核所有件、96套清单、SOURCE及一行差异。OpenSpec 1.16.0 all strict rc0，90 passed／0 failed，原日志另附。本报告是执行结果，不作自验收；当前完整浏览器门仍红，不能宣称整件PASS或获得上线授权。

## 已完成的清理与占用后读数

2026-12-04T07:21:58Z，在首份结论2a52e1425c575f0d6438dcf7285ae1b1bd33cb43推送且ls-remote精确一致后，已删除本件scratch /data/ai-dev-data/c56bc2，删除前allocated 712388608字节（约0.712GB），路径现不存在。共享缓存和其它工作树未动；前后df原文在scratch-cleanup.json。

同口径本席容器可见目录占用：448.098GB → 448.124GB；非独占配额、非原子快照，不能将期间所有变化归因清理。scratch为期间新建，释放量单独计算。分目录后读数如下：

```text
278804037632	/tmp
162839867392	/data/ai-dev-data
6479638528	/home/dev
```

后续证据提交仅补此清理记录与读数，产品仍固定SOURCE 5c1c9cc6。
