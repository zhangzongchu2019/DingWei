# 知识库 PoC 开工对齐与 K1～K4

本单 **S-KB-POC-KICKOFF-20261126** 只交对齐文档、里程碑、接口草案和可测路径骨架。不是 K1 全量实现、不是完整一期验收；不部署、不接现网，不修改既有包。r67 集成令到即暂停此单，保存当前提交、测试 PID 与证据，由 r67 优先。

## 1. 不可变输入与权威顺序

- 当前源码：`bce1e1ee2eba1dfd9a003d5886ebab37a78f1956`（r66 结项），tree `c8b4f2a0fe58518409bf6fa5a328daf046e09509`；根 VERSION 为 0.2.3.48。本单不抬号、不出构建件。
- 一期冻结设计：`2e8f6561bd3c2950f9b60b98a488de970a4fc421:openspec/changes/kb-phase1/design.md` 及同 change 的 proposal/spec/tasks。其旧源码基线为 `03b248ba2a940ab4137da3ecb035b221c92bf7a0`，本单不改写冻结设计分支。
- 业主范围：rulings `785b38ba2eeefbfe804af967324017e52bb86ba8:docs/rulings/S-TEAM-MIGRATE-HOSTED-20261017.md:1200–1202` ㊿-补147 A2：D-07 四 ref、D-11 三件证据、D-12 Console 主读面且后期公开子集；D-09 无许可证否决线、D-10 独立。晚于设计的 helper 少升级原则按本次派单与既有㊿-补163落实。
- 预研输入：`c37a01d9a9a8ac1203925b26d9b404873d64b284:docs/prestudy-20261126/KB-COMPONENTS.md`、`KB-POC-PLAN.md`。引用其中的一期零组件与 6～12 人日 PoC 范围；不重新背书外部组件版本、许可证、硬件测量或中文召回读数，不进行二期选型。
- 当前四 ref 均在工蜂 `wego-ai/dingwei` 存在；本机按只读 ls-remote/fetch 钉坐标，见 evidence/source-audit.json。分支前进不是修改本单源锚的授权；未来采集按各自新 tip 重建，不混代。

## 2. 旧设计→新主线的逐项对齐

| 冻结设计条目 | bce1e1ee 源码事实 | 影响与需改条目 |
|---|---|---|
| §1/§3 KBProvider 复用 | `internal/datad` 与旧基线 **逐文件零差异**；`kb.go:31–34` 仍 Query/Ingest，Meta 仍 RawMessage | 保留冻结接口，不把“主线升级”误作 KB 已落地。本单只新增 `internal/kbpoc`，不在 datad 同包添运行代码。 |
| §5 强类型 Meta | `kb.go:42–67` Ingest 只写 Content，Query 返回 Source/Chunk/Score，没有 Meta/锚持久化 | K1 新代清单必须保存独立强类型 Meta 与固定锚；不能给旧 KBDoc.Meta 填 JSON 就宣称已存。K2 adapter 以清单关联命中，不默认 public/owner/active。是否替换旧结构由后续实施单决定，本单不改。 |
| §7 先授权后检索 | `kb.go:70–116` 枚举整个目录后计分/topK，`handleKBQuery:120–139` 不做文档级授权 | 不能先 Query 全库再滤结果。K2 的受权候选集须在 engine 枚举/计分前形成；选择新的受权 provider 实现冻结 KBProvider 面，或将旧 FSGrepProvider 限定到仅含授权候选的请求私有视图。不得将全索引目录挂给旧 HTTP 面。 |
| §11 审计失败关闭 | `internal/datad/server.go:132–142` 的 audit 只记错、不把 AppendAudit 错误交回调用者 | K2 要能返回错误的审计 adapter，成功读取在可靠审计后才可返回正文；直接复用 void audit 不满足要求。错误响应不带无权内容/全局数量。 |
| §7/§9 R5 权限 | `internal/specread` 与旧基线零差异；现有 `AuthorizeRead` 独立核 binding/repository，不拿服务账户代用户；`console_openspec_read.go:83–108` 用 platformPrincipal/no-store | 复用“稳定主体＋受控仓库＋逐次核权”原则，不把本机 Git 读权当用户读权。沙箱只用明确合成主体/可信元数据映射；新平台 NP 身份和 Feishu account observation 不自动授 KB 权。真实绑定留后续。 |
| §8 helper 两工具 | r64a～r66 已合 Python 3.10 生命周期/外部发送等；晚近原则要求 helper 尽量不升级 | PoC **不改 helper、不新增工具**；一期两个只读逻辑能力保留，入口交付由组长另派评估 Hub/Console 侧兼容或一次受控 helper 版本，不能因旧设计直接加工具。外部 mcpgw 仍无 KB 工具。 |
| §9 Console 与只读渲染 | PWA 已有、r66 安装/更新提示及 renderer Safari 修复已在基线；知识库门页仍标“未实现” | K3 只做隔离演示页，不接生产 Console。后续正式页面用现有登录/CSP/Markdown 同步规则，API/详情/个人结果 no-store、不进 SW/CacheStorage；不得覆盖 PWA bootstrap 或退回旧 renderer。 |
| §4/§6 路径与 closeout | main 已多次结项，规格迁到 `openspec/changes/archive/**`；根 runbooks 128 项、docs/runbooks 23 项（本轮 Git tree 元数据计数，不是获准正文体量） | 原 `openspec/**/*.md` 范围保留历史归档；引用带完整 path/commit，active 仅指代际有效，不等于业务已验收/旧规格仍现行。**docs/runbooks 不自动成为 runbooks 别名**，D-K1-01 待定。 |
| §10 D-10/安全 | 独立文件服务收口不由 KB 代做；本机禁止读的 SESSION_RECOVERY_CURRENT.md 仍属禁读项 | KB 不经对象存储/文件服务，路径先拒，再有界读正文并内容审查。三件降档也不能绕内容 gate。D-10 的实际启用/验收仍需正式阶段外部事实，不因主线前进默认完成。 |
| §12/§15 体量/触发/部署 | 本单未查生产 datad/KB目录/PG扩展/真实用户，未跑四 ref 全量正文样本 | 预研 115MB/N1 等仅历史参考。K1 在本机克隆实测文件/候选/拒绝数、字节/时间/RSS，再定正式限额；60秒探测/3次重试、审计保留、生产启用仍待原 PM-KB 项裁定，不擅自落全局配置。 |

新代码不改原 KBProvider 的无授权行为；**不接线旧入口**才是本单边界，不是已经修复旧入口。本单也不启动现有 datad 做捷径演示。完整一期接线前必须关闭或改造旧 ingest/query 旁路，另过独立复核。

## 3. 索引候选策略 v1（当前已可测）

常量及唯一纯函数在 `internal/kbpoc/policy.go`；没有可变的白名单全局 slice/map，没有环境放宽开关。

| 逻辑 ref（精确匹配） | 可进入后续内容审查的路径 |
|---|---|
| main / preprod | `openspec/**/*.md`、`docs/*.md`、`docs/design*/**/*.md`（含该目录直接文件）、根 `runbooks/**/*.md`，以及 `docs/reviews/**` 的三件降档 |
| review/opus50tc2k/rulings | 上述路径，加 `docs/rulings/**/*.md` |
| tasks/v0.1-B | 仅根 `runbooks/**/*.md`，没有 docs/reviews 例外 |

三件降档精确为 **REPORT.md / README.md / MANIFEST.json**；其它大小写、后缀（REVIEW.md、DESIGN.md、REPORT.txt、压缩 MANIFEST）、同名目录不等价。MANIFEST 以后只抽获准结构摘要，不追读 raw 引用、不抓外链正文。

- 在任何 blob 正文读取前检查完整 ref、规范相对 Git path 与普通文件 mode（100644/100755）；120000 symlink、160000 gitlink、目录均拒，拒绝路径穿越、反斜线、控制字节和非规范路径，不能 clean 后再按放宽后的路径准入。
- raw 在任意深度拒（v1 对大小写也保守拒）。所有隐藏路径段（含 `.env*`、`.git`、`.ssh`、`.dingwei`、`.aws`、`.kube`、`.config`、`.claude`、`.codex`）、secrets/credentials/tokens/cookies/login-state/session-context、禁读恢复文件、缓存/构建目录、明确凭据文件名拒；其它日志、图片、压缩、二进制等因获准格式白名单拒绝。这是纯排除的保守初值，不声称各初值已另获业主逐条确认；任何放宽先报组长。
- JSON/YAML/其它文本文档不因“不是二进制”自动放行；只有降档 MANIFEST.json 是当前非 Markdown 例外。内容/元数据/链接/密级审查还没实现，因此 `CheckPath=true` **只代表候选可有界读**，绝不代表可入索引或可返回用户。
- 路径拒收只携 `rule_id/category/policy_version` 三个闭集字段；不回显正文、原路径、命中串 hash、偏移或长度。今后的机判不能确定也拒收，不把本函数当“无秘密”的证明。
- `FullRefRebuildPolicy=full-ref-on-tip-change` 是接口契约草案，**当前没有 watcher/rebuilder**。后续任一 tip 或策略版本变化都完整重建一个 ref，旧代保留 suspect，新代完整校验后原子发布；失败不空覆盖，不混 commit。

## 4. K1 接口草案与目录

```text
internal/kbpoc/
  doc.go             当前范围与无接线声明
  policy.go          v1 四ref/格式/排除常量、纯 CheckPath
  interfaces.go      Snapshot/TreeEntry、LocalGitReader/ContentGate/GenerationBuilder 草案
  policy_test.go     当前路径/模式/拒收负测
  （后续另交）local_git.go / generation.go / metadata.go / content_gate.go
 tools/kb-poc/
  README.md
  test-policy-mutations.py    当前七把 Go overlay 刀
  （后续另交）隔离命令、合成仓夹具及采集/RSS/时间测量
```

- `Snapshot` 固定可信本机 registry 的 RepositoryID、逻辑 Ref、40位 Commit、PolicyVersion；不是用户任意 repo URL。最终索引 namespace 还必须包含固定 enterprise＋generation；沙箱构造器绑定企业，不以 Snapshot 代替授权身份。
- `LocalGitReader` 只提供 ResolveLocal/ListTree/ReadBlob（带正数上限）。它只读**已准备好的隔离本机 bare 克隆**，没有 fetch/checkout/URL/写 ref 接口；每次读必须核 Snapshot/Entry 同仓同 commit、mode/blobID/声明体积与实际流量，路径先 gate，超限/未知编码/取消失败关闭。
- `ContentGate.Check(ctx,snapshot,entry,body)` 是未来内容＋可信 Meta/锚检查的接缝；nil、错误、拒绝都阻止发布。Meta owner/visibility 不从文件名、服务账户或同名席位猜；使用明确样本映射，未知拒绝。三类锚仅 code/artifact/external，external 只记链接不请求，deploy 拒。
- `GenerationBuilder.RebuildLocal` 表示完整新代，暂不提供实现；必须采用有界 stage→校验→原子publish，局部 stage 不可见，失败留下旧代与脱敏错误。旧 body/临时区不可被现有 datad query 或文件服务读到。
- K2 才接适配器：新的受权检索实现满足既有 `datad.KBProvider`，强类型 manifest 另持久；旧 Query 返回不含锚，wrapper 逐命中校同代 Source ID/Meta 再返回服务端锚。Ingest 只能是已验证的内部构建通路；不能从 UI/工具暴露。旧 FSGrep 必须被限制在授权候选视图，绝不查全库后过滤。

### 沙箱约束（后续 K1 实跑必须满足）

临时根由程序 mktemp 建 0700；HOME/XDG/索引/stage/日志/本机 clone 都在该根，不读用户凭据/真实 HOME。准备克隆只从明确许可的本机源副本复制，`--no-hardlinks`、不使用 shared alternates；运行期拒 symlink root/object alternates。Git 命令固定 argv，不拼 shell，禁用户/system Git 配置、replace refs、hooks、filter/textconv、submodule、lazy fetch/网络；使用完整 commit 与 NUL tree 输出，blob 采用有界流读取。可信源完整性（含不伪装 repository ID）单独校验，不信克隆目录名。

基线源仓如须从工蜂补 objects，只由独立准备步骤用既有授权 Git 通道完成；采集进程不持有凭据、不在运行中 fetch。路径准入在 blob 读前；内容准入和限额在发布前。不得以 chmod 只读作为足够隔离证明（目录/pack 可被其它进程改）；固定 source tree ID、对象摘要并检测采集中对象变化，读失败不回退另一个 ref。

不启动 Hub/在线 helper/IPC，不用19998等在线端口。当前骨架不监听任何端口；后续演示页只 loopback:0，启动前核占用，结束按 PID 核无残留，保留证据。不得把源码或克隆上传对象存储。

## 5. 分段里程碑与可判定验收

以下是**隔离 PoC 实施估算**，不是本次骨架已经完成。人日＝一人工作日；不含审批等待/真实用户或部署，r67 可随时抢占。每段独立交件、复核后再进入下一段；不因本开工单自动接生产。

| 段 / 人日 | 交付物 | 可判定验收（含刀） | 依赖 |
|---|---|---|---|
| **K1 3～5** | 本地四 ref reader、v1准入/内容安全/强Meta/锚、受限分块、按ref完整代际、资源读数、20题候选目录（不提供搜索） | 四ref完整commit/来源可复算，秘密形状/缺owner/deploy拒且仅闭集反馈；tree未知mode拒且零blob读；ref前进或policy变化整代更换，同代commit唯一，故障不暴露stage/不空覆盖，旧代suspect；同机独立clone对象/真实HOME/凭据无触碰，限额超限终止。当前7刀继续必红；新增去内容gate/Meta必填/deploy拒/原子发布刀各红于对应断言，恢复绿。 | 冻结设计＋本对齐；可信本地源/样本元数据；D-K1-01未定时按当前窄范围继续；K1未绿不得接K2查询。 |
| **K2 1.5～3** | 基于 KBProvider 的先授权候选/子串Query、受权fetch、锚、最小fail-closed审计、测试身份与绑定cursor | spy证无权body未读/未评分；高分私有条目不影响他人topK/计数；hidden与notfound同错误形状；撤权/换主体/策略/代际旧引用拒；审计故障不返正文。删先过滤、统一拒收、审计失败关闭、cursor绑定各必红。旧HTTP面无全库/旧ingest旁路。 | K1独立核收；明确合成授权策略/审计实现；不依赖生产SP3/NP实际绑定。 |
| **K3 1～2** | 隔离只读演示页，测试身份切换，20条已知答案集＋Top5命中率/失败样本 | 跨ref命中带不可变ref@commit:path+chunk；切身份私有canary不可见，no-store且缓存无个人正文；raw查询无命中但REPORT结论有命中；20题按固定commit、问题/期望坐标先冻结再测，报命中/漏召回/误报，不虚报语义检索。删XSS转义/no-store/只读方法守卫必红；浏览器双引擎专项过。 | K2核收；小页面不接现网Console，不改PWA；WebKit依赖按批准的执行位准备，缺环境具名报。 |
| **K4 1～2** | 演示整包、6类原预研核心刀与上述增补刀矩阵、清理/失败回退/独立复核证据、待正式一期清单 | 新空sandbox与已有sandbox重跑一致；20题/身份矩阵可复算；ref/raw/Meta/deploy/先过滤/统一拒绝6类原刀均业务红；无空转锚，恢复绿；完整canonical/相关Go/OpenSpec，PID收尾与源未改证明。独立席给PASS/REWORK，不自验收。 | K1～K3；别席复核排期不计入本席实现估算，真实用户/生产另授权。 |

**合计 6.5～12 人日**，与预研6～12的大区间基本一致，未将“开工骨架已交”扣作K1完成，也不把整个一期34～83人日承诺缩成PoC。K1在3～5人日内须可交完整沙箱采集与代际闭环；若安全/资源实测显示会越上限，先报组长重估，不放宽保护赶工。

### K1 资源门初值与未调研

为便于落可复现负测，K1拟初值：单文件2MiB、单块16KiB、每ref10,000候选/总正文128MiB、总四ref512MiB、单ref60s/整轮180s；超限拒绝/不中断保留旧代，不静默截断。**这些是沙箱预算建议，不是生产配置或已测容量**，待K1采样再定；已有R5限额不能自动照搬KB容量。碎片过多或预算不够记录限额原因与安全坐标，不在消息/索引回显原始秘密。

未完成：四ref候选字节、blob大小分布/RSS/耗时、文本编码异常与裁定分块样本、20题实际中文召回、真实SP3词表/NP授权映射、生产datad/KB配置。K1测前四项；K2/K3测授权fixture和召回；真实部署事实由prodops另单。预研外部组件版本与许可证变化对当前零新依赖无施工影响，二期另调研，不引入组件或私自安装系统依赖。

## 6. 待定项与默认安全行为

- **D-K1-01**：是否把 main/preprod 的 `docs/runbooks/**/*.md` 加为与根 runbooks 并列的获准路径？本轮 tree 发现23项，含发布结项相关文档；建议组长明确后加，不改 tasks ref 的“仅根runbooks”边界。**当前常量与用例默认拒此别名**，未定不阻止按窄范围推进K1；此单不自行扩索引。
- 原 PM-KB-01～05 仍在冻结设计：探测周期/告警、helper交付、区域隔离、审计保留角色、预发生产启用。PoC不用真实账户/后台探测/部署，不为这些先写全局配置。
- D-11 保持三件，即使当前评审常用REVIEW.md/DESIGN.md也不补入；可只作文件名元数据统计供后续提请，不能借“提高召回”静默扩大。
- 停工：r67令到→停止本单新增工作，给本席测试PID终止/收尾（如在运行）、保存dirty/commit与原始门日志、回写私有handoff，转r67；不操作他席或在线服务。恢复本单继续原分支只追加，不重做已过门、不将被中断门标绿。

## 7. 本次交付与后续边界

本次已交的是§2对齐、§5里程碑与§4现有6文件（代码3、测试2、README1）的骨架；现有guard测试/七刀只证明路径准入，不证明内容gate、授权、审计、代际或Git沙箱已实现。验收读数与证据入口见 `docs/reviews/kb-poc-kickoff-20261126/REPORT.md`，未实现任务在新OpenSpec change保持未勾。零依赖、旧包零差异、无版本改动；不对现网知识库能力作成功声明。


## 8. K1 续做状态（2026-11-26，覆盖此前开工时态）

组长已核收 fc567f50 并授权 T-06～08；D-K1-01 已明确批准 main/preprod 的 docs/runbooks Markdown，tasks 仅根 runbooks，rulings 不扩。上文“未实现/待定”仅描述开工历史，不再作为当前实现状态。

本次实现本地固定源 reader、强 Meta/锚/内容门、UTF-8 分块、完整代际及原子发布；详细实现契约和复跑入口见 tools/kb-poc/README.md，证据见 docs/reviews/kb-poc-k1-complete-20261126/REPORT.md。K1 用合成可信映射演示完整链路；真实四ref只读清单没有真实 owner 授权，不据此生成索引。K2 查询/授权/审计、K3 UI/召回、K4 整包及生产接线均未做。独立复核单列未勾，不能以自测代替。

预算落实为文件/正文/块/树/存储/命令截止限额；512MiB 为索引存储上限，非进程 RSS 硬限制。正常路径测时/RSS单列，不宣称覆盖极限负载。失败保留suspect针对发布前失败；CURRENT rename 后fsync错误可能已有完整新代可见，需读指针对账，未证明真实断电持久性。
