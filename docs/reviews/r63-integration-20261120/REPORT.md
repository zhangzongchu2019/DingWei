# S-R63-INTEGRATION 交件，待组长独立复核

固定受测源码 `a95117f1e5831efc87f0412741497acf7ebc2b95`，tree `817f4de1908811298b81fe180df6dca3a8b58568`。七片已按指定次序各一个 merge；没有 squash/rebase。随后迁移钉值、LT 探针、C5/N6 交叠格分提交；冲突逐件见 CONFLICTS.md，精确父链见 MERGES.json。最终 tip 是受测源码之上的纯 docs 归档，源码及测试零增量；VERIFY --git 检查此边界。

本席为集成作者，仅提交以下实跑读数，产品验收交组长独立复核。

## 完整门

| 门 | rc | PASS 顶层／含子项 | SKIP 顶层／含子项 |
|---|---:|---:|---:|
| cmd-full | 0 | 183／291 | 7／7 |
| store-full | 0 | 478／819 | 5／5 |
| extseat-full | 0 | 78／117 | 0／0 |
| extshared-full | 0 | 11／11 | 0／0 |
| tempgroup-full | 0 | 10／23 | 0／0 |
| oauth-wire-full | 0 | 164／524 | 2／6 |
| m8-full-r1 | 0 | 1022／1714 | 11／29 |
| m8-full-r2 | 0 | 1022／1714 | 11／29 |
| m8-full-r3 | 0 | 1022／1714 | 11／29 |
| m8-full-r4 | 0 | 1022／1714 | 11／29 |
| m8-full-r5 | 0 | 1022／1714 | 11／29 |
| ViewMentionRoute-count20 | 0 | 20／240 | 0／0 |
| N6-driver-locked-runtime | 0 | 1／11 | 0／0 |
| browser-all-final | 0 | —／— | 0／0 |
| strict-all | 0 | —／— | 0／0 |
| official-build-1 | 0 | —／— | 0／0 |
| official-build-2 | 0 | —／— | 0／0 |

PG 门均 HUB_TEST_PG_STRICT=1、-p 1，不用 -skip。cmd/workpulse、store/...、extseat、extshared、tempgroup 均整包；另补 OAuth/selection/extwire 整包。条件 SKIP 逐名逐条原输出在 SKIPS.md 与 COMMANDS.json，未将 SKIP 算作覆盖。N6 失败通知 driver 已设置锁定 helper Python 单独实跑，不再沿用其五轮中的条件 SKIP。

m8 五轮新进程严格串行，每轮完整包，不补轮择优；各轮 interrupted(9)、panic、timeout 均 0。五轮后完整 TestViewMentionRoute 父格 count20，再补锁定 runtime 的 N6 driver。时窗与命令由 VERIFY 核验。Z-3 当前例外按授权在独立 docs 提交撤销，历史冻结报告不改。

浏览器最终完整 runner 59／59、aggregate_rc=0；OpenSpec strict --all 56／0。两次官方 build.sh 各自执行 run-build-tests，claude/codex profile 每次各 1299／1299，另 Python 27、shell 2 均通过。工具链 Go1.22.2 提前记入 TOOLCHAIN.txt。两次均 SOURCE_COMMIT 固定以上锚，workpulse/fcs/file-service/nodeagent 四个文件真实 cmp 全 0，SHA/大小见 evidence/BUILD-CMP.json。制品仅本机留存，不上传、不部署。

## 浏览器首轮红与原样复跑

首次完整 runner rc2，59 套中仅 renderer_flood_stress rc1，原 receipt/log/测量原样保留。flood 推入100000 条时 push_rate=4949，随后5秒读页超时，last_seq=72348；text_len=-1 表示未能读取，不能据此宣称文本实际丢失。late-order 同轮文本一致。首轮负载 7.25→9.44，记录仅作相关性证据。

核 baseline03 与集成锚的 stress runner 和 selfhost 公共驱动 blob 完全相同；顺序独立对照均 rc0，flood 文本 SHA 同为186e15ae…、last_seq=100002、calm_complete=true，push_rate 分别5571／5995。未改判据、超时、产品或驱动，随后对同一源码完整重跑59套，全绿。此证据说明首轮未稳定复现；没有把负载当成已证明的唯一根因，也没有用定向绿替换完整门红。保留首轮风险与读数，供独立复核。

## 交叠、钉值与负向判别力

DD 真实复用/淘汰/写入在前，同一 PG 事务的最后名单 GuardTx 在后，任一错误整体回滚；恢复始终传空 target。LT 旧 CreateTempGroup 探针在真实复用路先独立复现业务红，再改为事务内代际与令牌行观察，并验证拒绝后旧凭证仍有效、无新令牌/席位泄漏。早于复用运行 guard 的窄刀和禁用最后 guard 的窄刀均业务红，还原 count3 绿。

C5 对 admission_unknown/injected/delivered 三态真实 Apply 后得到 archived_pre_upgrade，再直接进入 N6 enqueue；outbox/view 均无新行，同夹具 session_unavailable 正控制可通知。仅禁用 enqueue 的原因保护必红，精确还原 count3 绿。迁移库存刀仅去0082必红，精确还原 count3 绿。四把刀均先编译成功，业务 rc1，未把编译错误或超时记成有效刀；明细 evidence/INTERSECTION-KNIVES.json。

PG 最终账本22（Hub21＋fanout1），含0115/0116/0117并集；SQLite 应用迁移81件，0078～0082齐全；新旧升级表数/账本增量、各 Applied 显式名称和 migrate_refuse 旧16/18钉值按合后实际清单修正。固定清单、并发迁移、旧库前滚均在完整包覆盖；不改0115/16/17冻结 SQL。

N4 D1：UPSTREAM-SOURCE.md旧句称 AUTHORS/CONTRIBUTORS 未复制；S1后两文件实际齐全。本次仅在此披露，冻结 provenance 文件原字节不动。vendor tree 与N4锚一致。

## 预检与中止尝试披露

原 LT 探针在真实复用路红、旧升级钉值三轮红均先留证，再各单独修正。首个候选c834的 early-order负向探针在事务回调 Fatal 后未正常rollback导致清理等待；改为返回同标记/相同预期值的错误，仍业务断言红且可正常rollback。该修订仅测试，没有产品改动。c834的运行中门仅终止本席进程并原样存档于 superseded-c834-attempt1，不计入最终5轮，不拼接为绿。

数据盘空间紧张，正式门前已把临时目录、HOME、编译缓存与二进制产物移至根盘可写临时目录；不改全局配置、不动其他席进程。日志记源/UTC/命令/退出码/原SHA/dirty状态，日志 gzip 可还原原字节。记录器 source 字段实际读取各工作树 HEAD，官方构建另显式设 SOURCE_COMMIT；所附记录器旧的未引用 SOURCE 常量不参与运行或元数据判定。

## 边界与复核入口

VERSION与基线相同（0.2.3.42）；PM05A实施、D2、版本/发版均未纳入。无 main 推送、无部署、无作者分支改写。

复核：python3 docs/reviews/r63-integration-20261120/VERIFY.py --git。SHA256SUMS覆盖报告、逐名SKIP、命令元数据、receipt、原日志压缩件和恢复/变异记录；不含env或二进制。七合并树与受测锚/最终docs差异可独立从Git核验。
