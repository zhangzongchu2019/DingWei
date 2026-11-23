# r63 OpenSpec 方案甲第1～3步

本件仅清账、归档及验证，交组长复核；不推main、不执行runbook第4～7步、不访问生产。r64两份设计已在独立分支交件87e3e9e5b，本件不合入它们。

## 坐标与依据

- 仓库wego-ai/dingwei，分支coder56solzzc/r63-closeout-20261123；提交以本报告承载Git为准，不写自引用SHA。
- 发布源 `eb1d47a6b79e6ab2f8775e26a18855d411e68fc3`，0.2.3.43。
- 读取main `03b248ba2a940ab4137da3ecb035b221c92bf7a0` 的 `docs/runbooks/RELEASE-CLOSEOUT-OPENSPEC.md`；`git merge-base --is-ancestor 03b248ba eb1d47a6` rc0。
- 组长结项依据：rulings补154，`review/opus50tc2k/rulings@95d2a40adc1b8cc053b0e0582da8a143b5651420`；G2只读件 `ops/prodops-r63-g2-ro-20261123@68d8a53ce74a523153325975426d082cdb785a3d`。这是已授权结项事实，不构成清账席生产操作授权。
- 普通用户dev，Go1.22.2，Node22.23.1，OpenSpec1.16.0、OPENSPEC_TELEMETRY=0。目录内无生产凭据、数据库导出或二进制。

## 第1步：逐任务清账

共15个在途变更、184个勾选项（含子任务及无T编号的历史项）。补勾10项，最终已勾158、未勾26。逐项源行、原文、原状态、新状态及证据对象见 [MANIFEST.json](MANIFEST.json)；总表追加在 `docs/reviews/openspec-tasks-reconcile/TABLE.md` 的r63段，旧清账表不改写。

原已勾项保持当时的完成层次（设计、局部实现、自测或相应独立复核），不因本次归档冒称真实提供方、全部产品或生产场景均已验收。原未勾项只有取得对应完成证据才补勾：

| 变更 | 本次补勾 | 可取依据 |
|---|---|---|
| c5-delivery-archive | T-04/T-04a/T-05/T-06/T-07/T-08/T-09/T-10 | 作者5092f66f报告/逐刀/VERIFY；独立a0e7591f报告；765a18bc集成报告含真实C5×N6交点与迁移钉值闭合 |
| extseat-dedup-a | T-12 | 425c85b5作者终件、d0e91d88 F4独立最终PASS承接F1/F2/F3，765a18bc真实集成组合；不把早期bd83 REWORK当PASS |
| r62-n6-failure-notice | T-08 | 132e723f的第三轮设计独立PASS，明确是设计复核，不把设计任务当全量产品验收 |

逐条 `git cat-file` 可取坐标通过既有未修改的 `docs/reviews/openspec-tasks-reconcile/check_coords.py` 检查：**377 checked、0 missing，rc0**。表中不仅列本轮补勾，也保留全部184项的来源与完成边界；同一证据引用多次计多次，不声称377份独立报告。第一次本轮检查曾因中文分隔符与工具ASCII分词规则不符，103个坐标被判格式错；只修表格分隔符后377/0，不改checker或降低规则。

## 第2步：实际归档

以下四项全部任务已勾，均实跑 `openspec archive <change> -y`，各rc0；每项都有ADDED规格，故没有应加--skip-specs的无规格项。未使用--no-validate。

| change | archive目录 | 新主spec |
|---|---|---|
| c5-delivery-archive | 2026-11-23-c5-delivery-archive | c5-delivery-archive |
| extseat-dedup-a | 2026-11-23-extseat-dedup-a | extseat-dedup |
| helper-release-order | 2026-11-23-helper-release-order | helper-release-order |
| r62-n6-failure-notice | 2026-11-23-r62-n6-failure-notice | r62-n6-failure-notice |

命令原输出在 `evidence/archive-*.log`。四个主spec的Purpose均替换为实际用途并补context.md，原需求编号、正文与场景逐字保留（N6工具规范化空行已还原为冻结原文）。主context标明最小历史基线、当前代码位置与已知后续边界。归档目录只在tasks追加交接及补勾，proposal/design/spec的冻结原文未改。当前主规范不把未实现能力伪装为部署事实。

两个已知问题不被归档抹除：C5原设计明确CLI开库后Migrate，实现完成不代表后发现的dry-run零写缺陷不存在，修复已入r64；N6原设计独立复核已完成，但当前reply_to_origin身份传播缺口应在r64补修。C5生产归档0仅说明未执行CLI，不冒称本次完成生产apply验收。G14/K9按PM05裁甲不适用，未伪报执行。

## 未归档：11项、26个勾选项

| change | 未勾任务 | 原因与下一步 |
|---|---|---|
| agent-http-mcp-gateway | T-04/T-10/T-13 | 真实标准客户端收取/自主循环闭环及subscriptions/listen取舍未齐；集成/QA/PM续接 |
| feishu-agent-sticky-default | T-08/T-09 | 真实飞书桌面/移动端、重启/迟到并发与原F-01最终闭环证据未齐；另获授权由QA/prodops续接 |
| hub-graceful-shutdown | T-11 | 已上线，剩S011独立QA专门验收与证据回写，不能用上线事实代替该项 |
| r1-identify-high-risk-changes | T-03/T-05/T-08 | 真实Git提供方ACL/接口、双端接线与隔离MR独立验收未齐 |
| r11-freeze-legacy-console-spec | T-05/T-07/T-08 | 业主只读旧列表及依赖矩阵、授权预发证据未齐 |
| r5-render-openspec-readonly | T-07/T-08 | 真实获权/失权主体CSR矩阵、授权预发网络/审计/凭据路径未齐 |
| r6-coordinate-review | T-07/T-08 | 真实受控仓/独立权限主体QA及授权预发实际出站/提醒证据未齐 |
| r62-live-consent-targets | Integration follow-up | qwen单源PASS在26a6b9c；真实甲源0116+0117组合/GuardTx末端/回滚与刀在765a18bc。原任务另写必须独立qwen复核，qwen该报告仍把甲源组合留给r63集成，未见组合后的指定独立报告；暂不勾。组长安排qwen补核或明确变更验收责任后再归档 |
| r7-confirm-immutable-version | T-03/T-04/T-05/T-06/T-07/T-08 | 真实提供方/ACL、bridge接线与核心有效性/历史/提醒、独立验收与授权预发未齐 |
| r8-evidence-driven-change-lifecycle | T-03/T-08 | 真实有效审批/PM/委员会/主体事实及全场景独立验收未齐 |
| r9-pm-decision-request | T-10 | 默认关闭功能的独立验收后切换就绪/GO专属证据未齐；版本发布不自动代替功能激活验收 |

各change/tasks.md已逐项保留未勾原文并追加本次交接、责任边界与下一步。未追加虚构产品任务来洗绿原清单，未删除未完成任务。

## 附评估：reply_to_origin身份缺口属于N-6范围内缺陷

**结论：是，应登记r64缺陷。** 不重开已通过的r63结项，不在清账中改产品。

规范依据是发布源中N6-001“为可验证的发信方建立失败通知”、N6-003离线恢复仍绑定同一Agent，以及原设计design.md:64“sender解析来自已验证ingress/outbound route或持久sidecar”，:126要求逐一核实所有发送入口。它们没有排除正常Agent自动回程。原设计:68发信方表包含内部Agent；B-4/B-5/B-6的冻结身份要求就是为防同名替换而补。无源身份必须fail closed是安全兜底，并非许可把本可取得的已认证Agent身份丢失作为设计边界。

精确代码路径（均为eb1d47a6，归档不改这些行）：

1. `internal/m8/amr.go:358/425/448/505` 从认证事件首帧冻结sourceAgentID、拒绝跨身份续帧，并把它放进amrRouteJob；:947～949把job.sourceAgentID写进AMR路由context。
2. 无@目标的正常输出在 `amr.go:994` 调 `replyToOrigin(job)`。`internal/m8/reply_to_origin.go:56` 另建 `context.Background()`，没有把job已冻结身份重新装入该context；:153～174用当前输出席位self构造From与kind=reply/route_source=reply_to_origin，:202～222只补子席返回目标后路由。
3. `internal/m8/hub.go:4483～4507` 只从有效子席route、认证sessionClient context、AMR冻结context三源捕获。普通自动回程的新context不带这三者，于是source_agent_id为空。该判断是源码因果分析，与G2 16件全部为此路由形态相符；不声称已通过生产故障注入验证。
4. `internal/store/hub_failure_notice.go:134～207` 按已受理内部来源和精确terminal reason建隔离notice并携带d.SourceAgentID；新平台 `internal/m8/n6_failure_notice_history.go:127～178` 对缺稳定身份的root notice拒绝按当前同名endpoint回查。因此缺口会让后续满足N6确定终态资格的这类回程无法正常绑定发送者View历史；16件本身没有证明已经出现失败或丢通知，更不等于16件未送达。

修复方向（仅评估）：把**当前输出/回程发送席B**的job.sourceAgentID及key/session稳定绑定带进replyToOrigin的新context，并沿现有routeToSession校验；不能复制触发B输出的原入站delivery.SourceAgentID（那通常是请求席A），不能按Envelope.From或事后endpoint猜B。复用B6首帧冻结与跨身份拒绝，保持no_reply/no_mirror/一跳回程语义和专用通知不进LLM。未来常驻格应覆盖普通回程持久ID、明确failed/session_unavailable后通知归B、同名替换不转新B、重复ACK去重及普通正向；删回程身份传递必红，恢复绿。本次没有写修复或测试，也没有为16件补造身份。

其他97空值中的Console76／外部5不是已认证内部席自动回程，不能据此要求全部276件都填内部Agent ID。`docs/reviews/r63-n6-b5/BACKGROUND-ROUTE-IDENTITY.md` 原清单概括“无其它worker缺口”漏掉replyToOrigin内的二次Background；保持原文作历史证据，本报告明确更正其完整性判断。

## 第3步门与复核入口

完整门结果在 `evidence/GATES.json` 与各原始输出文件，下面结尾在所有门结束后生成；运行环境仅白名单、独立HOME/TMP、不继承SH/DINGWEI/WP/外部数据库DSN，PGstrict=1、SKIP_OK=0，使用嵌入临时PG。本次不使用生产数据库连接。

复核：先按证据分支独立fetch（见EVIDENCE-REFS.md），运行既有check_coords，再 `python3 docs/reviews/r63-closeout-20261123/VERIFY.py --gates`。该脚本逐一核184项覆盖、10补勾/26保留、四归档全勾、四主规格正文未变、Purpose/context、所有引用对象和产品/测试零差异。不是功能实现探针，不冒称跑过r64变异或真机。

### 最终门读数

所有门均在本次清账工作树独立执行，未改产品／测试文件、未加skip或抽格；包间串行，原始输出完整gzip留Git，原始与压缩SHA均在GATES.json。

| 门 | rc | PASS 顶层/含子项 | SKIP 顶层/含子项 | 秒 |
|---|---:|---:|---:|---:|
| canonical | 0 | claude1299/1299；codex1299/1299；Python27/shell2 | 按完整canonical原输出 | 576.956 |
| cmd-workpulse | 0 | 183/291 | 7/7 | 233.164 |
| internal-changeflow | 0 | 6/56 | 0/0 | 0.369 |
| internal-coordinatereview | 0 | 11/24 | 0/0 | 4.586 |
| internal-specconfirm | 0 | 8/51 | 0/0 | 0.247 |
| internal-specread | 0 | 18/105 | 0/0 | 0.584 |
| internal-taskdispatch | 0 | 15/54 | 0/0 | 37.803 |
| internal-store | 0 | 432/705 | 5/5 | 107.2 |
| internal-m8 | 0 | 1006/1683 | 27/45 | 293.701 |

OpenSpec1.16.0 `validate --all --strict --no-interactive` rc0，**56 passed/0 failed**；既有check_coords rc0，**377 checked/0 missing**；VERIFY --gates rc0，**15变更/184项/10补勾/26未勾/4归档/11保留/4份主规格正文相等**。所有Go包FAIL=0，条件SKIP逐项见[SKIPS.md](SKIPS.md)，不把它们算成已执行。无Go首次失败需用定向绿覆盖；源码与测试未变。

交接：第1～3步已完成，交组长复核；第4～7步main快进、镜像与下一版集成由组长执行。本席没有推main、运行镜像同步或变更任何环境。
