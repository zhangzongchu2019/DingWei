# 默认规则分发设计（D1～D7已批，实现中）

2026-11-30更新：㊿-补215已按建议批准D1～D7；S-DEFAULT-RULES-DIST-IMPL授权实现，原文中的“未来/建议”用于溯源，策略按已批选择执行。尚未发布正文或推行。

## 1. 选择与可复用部分

选一套规则发布解析器供 helper 与 MCP 使用。输入是经批准的 Git 精确commit，输出是不可变双文档快照；不实时读修订分支，不把规则塞进业务消息。不另建规则CDN或任意URL下载器。所有接口/状态/错误归属 DRD-001～009，表末给出对应关系。

已有 guide 的原子写、claim/admission分离、受信系统源与去重设计可复用；旧“guide consumed”含义保留。Hub现有动态指南继续介绍接入/路径等运行信息，默认规则正文从指南的首业务拼接中退出，由版本快照加载；未升级旧helper不混用两套“已安装”证据。不能只把guide_version改成规则版本，因为两种对象内容、生命周期和生效点不同。

MCP复用现有逐请求认证、工具定义、codec装配与serverInfo元数据，发行版本保持原语义。helper v1心跳严格拒未知字段，故不直接附加规则字段；在同一认证WS上协商独立的规则报告控制子类型，每60秒伴随连接心跳周期发出，无模型回合。现有online_list心跳只写本地mtime，不能当远端规则报告。

## 2. 发布物、权限、存储（DRD-001/007/009）

只接受审批指定私有仓库、完整commit与固定路径 `docs/rules/TEAM_COLLABORATION.md`、`docs/rules/DINGWEI-COLLABORATION-RULES.md`。发布时从Git对象读原始UTF-8字节，保留换行；不执行文内代码、不取附加URL、不上传源码或私有指令。共同修订分支的推送仅表示草稿变化。发布角色只能发布获授权作用域，项目发布者不能修改平台默认或别的项目。

未来通过现有PG repo的事务保存三个逻辑对象：不可变 `rules_release`（manifest及原文）、只追加 `rules_activation`（作用域、激活序号、来源批准记录）、当前激活指针。不是复用OAuth一次性Store；无个人凭据进入规则库。发布身份来自管理面认证/受控部署执行身份，不来自请求中的claimed publisher。首版建议只做部署登记入口，后续Console按钮复用同一服务，不直接编辑正文。

manifest固定字段：`schema=default-rules/v1`、`version`（如rules-20261129.1，只是格式示例）、`source_commit`（40位hex）、`files`（两个固定文件名，各`bytes`与`sha256`）、`manifest_sha256`。摘要算法固定为SHA256；manifest hash对去掉自身hash字段后的紧凑JSON计算：键按ASCII字典序排序、UTF-8、无额外空白/尾换行、仅ASCII字符串与非负整数/数组/对象、无浮点数；files按文件名排序。正文hash独立按原字节计算。算法版本包含在schema，附跨Go/Python测试向量后才实现。

`version`不可复用为不同内容。`activation_seq`是每发布作用域单调增加的64位非负整数（线上JSON用规范十进制字符串编码，禁止前导零；避免Console的Number精度损失），与内容version分开；激活事务要求调用者提供预期旧seq（CAS），冲突返回`publish_conflict`，不能覆盖别人刚发布的指针。回退也是新seq指向以前获批、未撤销release，需新的批准记录；不回退seq，不冒充“内容版本必须一直升”。撤销记录不可删除，读解析器拒绝已撤销release。

登记前校验两文档来自同一commit、审批记录明确覆盖其摘要、schema/大小/编码通过。完整文档和摘要的内容一致性由正文评审负责，hash只能证明原样；不生成另一份自动摘要。e1cfed88仅作样本，未获正式发布批准，不能在本设计交件后自动激活。

## 3. 鉴权后拉取与统一解析（DRD-002/005/007/009）

helper首选已有认证WS，避免复制key/secret或另造登录。Hub在认证握手响应增加 `X-DW-Default-Rules: default-rules/v1` 能力位。helper只有见到该能力位才发送以下控制帧；缺位视为`adapter_unsupported`，按推行开关保持旧模式或阻止已启用的新规则模式启动，不向旧Hub发送未知控制帧。

| 接口 | 方向与字段 | 行为 |
|---|---|---|
| `rules_get_v1` | helper→Hub；随机nonce、可选已知seq/manifest_hash、可选当前工作项目引用 | 身份/tenant/席位/编组来自认证连接；项目引用须再次授权。请求不能自选owner、任意文件或URL |
| `rules_get_result_v1` | Hub→helper；同nonce、ok、code；成功含manifest、activation_seq、cache_scope、有效期、两文档base64字节，或not_modified | 同一次解析固定一个版本；not_modified仍返回当前descriptor，只有本地全量快照校验通过才可接受。无完整缓存时重取全量。source/nonce/本连接代际均要核 |
| `get_default_rules` | MCP只读工具；可选精确version和manifest_hash、可选项目引用 | 未指定取当前正式版本；指定取本调用者仍有权访问且未撤销的不可变版本，防止介绍A、全文B。结果含同一manifest与两份UTF-8正文 |

同一解析器按认证作用域选择平台发布、可选获批组/项目overlay；返回内容版本在相同scope/activation_seq下与接入通道无关。`cache_scope`是服务端按origin、tenant、认证principal、当前授权组/项目集合及policy revision计算的稳定不透明摘要，不是新凭据、不授予权限。缓存目录按此隔离；换账号/平台/项目或权限变化不能借旧缓存启动。overlay为空时不得生成另一个默认版本；非空时另列overlay版本与摘要，平台version仍相同。

控制帧在Hub/helper接收路由前识别并消耗，包括拒绝/格式错误情形；不进入AMR、历史、收件业务队列或成本管道。body中的From、目标席位或nonce本身不构成权限。规则拉取不确认业务processed；收到缓存控制帧不影响原投递ledger。WS之外的HTTPS下载接口不是首版必需，若后加仍必须使用同一解析器与现有认证策略，不变成公开静态目录。

## 4. helper启动状态机与原子缓存（DRD-003/004/008/009）

启动协调器先建立控制面与认证读取能力，再放行任何CLI spawn或业务注入。覆盖 app 的terminal/mirror启动、driver、PTY、tmux新建、CLI自动respawn与子运行时构造入口；重连原存活CLI不当作新启动。旧tmux/旧thread外部已在运行时只能记录其已知版本或unknown，不能追认本次下载已生效。

状态集合：`fetching`→`verified`→`configured`→`loader_confirmed`；纯不可达且缓存合格可由fetching转`degraded_cache`再configured；失败转`blocked`；运行中发现新发布只置`update_pending`，loaded pin不变。`configured`只证明适配器将快照交给CLI，`loader_confirmed`要求已验证的加载回执/上下文证据，不证明模型服从。任何ACK、下载或进程存活均不能跳过中间语义。

网络预算建议总10秒，最多两次幂等读取且总预算不延长；超时进入确定分支。预算也是待D1确认的技术默认，不对OS调度/挂起承诺墙钟SLO。控制面失败时CLI可保持未启动、helper继续小流量退避重试与报告blocked；已有业务只落原durable inbox并报告received，不能伪造admitted/processed。降级启动不授予离线Hub权限，重连仍正常鉴权。

缓存位于helper自有state根下 `rules/<cache_scope>/<manifest_hash>/`，目录0700、文件0600，原文快照只读使用。root/父目录不可为越界链接；固定文件名、O_EXCL临时文件、同目录锁、真实路径校验防止覆盖私有文件。先下载到临时目录→解base64/严格UTF-8/核长度和两个hash→核manifest hash与版本→文件fsync→目录提交/平台支持的原子rename→父目录fsync→原子替换last-good描述符。Windows须实现并验证等价替换/锁，不支持则拒绝启用而非降级非原子写。

两文件不可分别激活。崩溃恢复只认完整committed快照；失败清理仅本次临时目录，旧last-good保持。每次使用缓存重新计算hash，不凭指针存在或mtime通过；缓存有效期按最近平台确认时刻与单调时钟记录检查，回拨/时钟不可判拒降级。并发启动使用锁与不同临时目录，各CLI固定不可变目录；不得让一个cli看到半新半旧版本。

| 失败 | 建议处理 | 对应需求 |
|---|---|---|
| `unavailable`：网络/平台服务不可达 | 同scope、未撤销、未过期、本地凭据未已知过期、距最后平台校验≤24h的完整缓存可degraded_cache；否则blocked | DRD-003 |
| `integrity_failed`：SHA/字节数/编码不符 | blocked；不拿旧缓存掩盖本次完整性失败，不写last-good | DRD-003/009 |
| `no_cache` | blocked，无空规则或“下载失败仍启动”的成功分支 | DRD-003 |
| `auth_failed` / `scope_changed` | blocked，重认证/重取正确scope；绝不以缓存绕过认证拒绝 | DRD-002/003/007 |
| `revoked` / `version_unknown` | 拒使用该版本，重新取获批当前版本；取不到则blocked | DRD-001/003/005 |
| `local_write_failed` | blocked，旧快照保留；不能标已加载新版本 | DRD-003 |
| `adapter_unsupported` | blocked或推行未启用，明确unknown，不伪造loaded | DRD-004/008 |

24h降级确实有离线期间新撤销不可知的风险；不缓存/恢复认证权限，仅保留规则文字。D1已按24h建议批准，不扩大其他失败的缓存回退。

## 5. 每种CLI的加载方式（DRD-004/007）

快照保存两份原文；另外在同目录生成带version/hash/来源说明与三层冲突说明的 `effective-defaults.md`，按摘要、完整版引用/正文稳定拼接并单独hash。派生文不是新的正文权威。必须在配置context预算内装入完整规则或可靠导入，不得静默截尾；模型窗口不足返回adapter_unsupported并等适配决定。摘要不是“全文已加载”的证据。

| CLI / 模式 | 推荐加载入口 | 必须保留与验证 |
|---|---|---|
| Claude Code driver/交互CLI | 对已验证版本，用argv数组传 `--append-system-prompt-file <不可变effective-defaults.md>`，不替换内置system prompt。已有append值与新文件需组合成同一派生输入，或使用该版本支持的双append；不靠shell展开读取 | 私有CLAUDE.md、rules、项目文件与原argv不变。某些版本resume会沿用旧prompt snapshot；须验证可用的snapshot刷新选项，或新上下文经操作者选择后加载，未解决前blocked/unknown，不能自动新建丢现场。旧版本可经验证转用已有append文本入口，超argv体积则停 |
| Codex driver / app-server | 读本地快照，在既有context_provider组合器内同时保留原有效developer指令、子Agent/席位上下文后，把默认规则与层级说明加入thread/start的developerInstructions；针对原绑定thread，验证支持的resume上下文入口及实际接线 | 绝不直接覆盖已有provider；thread/read成功不代表规则加载。不存在验证过的resume更新路径时保持旧pin、阻止新业务接入并报告update_pending/adapter_unsupported，不自动替换绑定thread |
| Codex交互CLI | 若精确版本支持，启动配置override `developer_instructions` 的值为“原有效developer指令＋本快照的默认规则”，用argv/TOML序列化器；不修改全局config | 必须先从可信配置解析层取得含profile/命令行的原有效值并保留；无法无损组合就停。不得用model_instructions_file替换内置指令；不得新建AGENTS.override.md遮住私有AGENTS.md。AGENTS原生自动发现继续工作 |
| Gemini CLI | 建议在席位独占配置根的自有 `extensions/dingwei-default-rules/` 安装纯context扩展（manifest的contextFileName指向该次固定规则文件/导入），按官方本地扩展加载入口启动；只含manifest和规则文件 | 不改私有GEMINI.md、CLAUDE.md、AGENTS.md、不设置GEMINI_SYSTEM_MD。不附MCP服务器/命令/脚本/工具权限。必须测实际版本启用与memory上下文、已有extension选择是否保留；同名非自有目录拒覆盖。共享HOME、他席CLI或存活会话会被全局改动影响时不启用，先隔离席位配置/验证逐启动入口 |
| 其他兼容Claude wrapper / OpenCode等 | 只能复用该精确CLI验证过的增量context入口；否则adapter_unsupported | 不因二进制名相似推断能力；不通过业务消息或自动模型回合回退注入 |

官方事实与链接在context。这里只指定设计路径，没在当前机器修改任何CLI配置或实跑LLM。Claude和Codex的append/developer层可能高于其私有文件原生层级，所以注入内容必须说明“这是可被授权项目/私有偏好细化的默认”；不能靠改变role冒充平台规则无条件最高。对于自由文本矛盾，不保证模型能机械解冲突；按第8节停止争议动作并报出来源。实现验收要检验私有指令仍在上下文，而非只比文件hash。

resume、自动respawn、tmux attach、同HOME多席位单列验收；不能只测新thread。所有未来子CLI也应继承同一pin或经过新启动屏障，此处不授权创建子Agent。卸载只移除带所有权记录的生成快照/接线，不删私有文件；仍被运行CLI引用的快照保留到退出。

## 6. MCP认证后的规则介绍（DRD-005/006/008）

2025-06-18：每请求认证通过后，initialize.instructions给出启动摘要正文、version/hash/seq及取完整版的 `get_default_rules` 工具说明；不只是返回一个需猜权限的外链。2026-07-28：保持server/discover现有形状，在其命名空间 `_meta["dingwei/defaultRules"]` 中给descriptor与摘要；tools/list中规则工具的description同样给摘要及取全文顺序，覆盖客户端忽略discover扩展meta的情形。不发不存在的2026 initialize，不改变 `_meta.io.modelcontextprotocol/serverInfo`。

沿用mcp-cacheable-result：2026 tools/list仍须为private及正整数ttlMs；旧descriptor可在TTL内存在，精确get校验与版本拒绝负责处理过期/撤销，不设非法ttlMs=0，不给2025增加这些字段。

两个codec提供同名同schema的 `get_default_rules`（只读）与 `report_rules_loaded`（幂等自报，非只读）；旧协议不突然引入2026 serverInfo元数据。get显式version/hash时取得同一不可变版本，期间有新发布仍不能把A摘要拼上B全文。返回file hash和manifest供客户端校验；每次调用都重新鉴权，不能靠上次初始化缓存权限。工具的只读/副作用注解要区分。

`report_rules_loaded` 参数为descriptor、client_instance（有界随机标识，不是鉴权身份）、阶段与加载证据等级；身份由当前认证seat获得。重复同版本同阶段不制造历史/业务回合；未知版本或已撤销返回version_unknown/revoked，不记录已加载。HTTP网关不凭此创建新授权session，Console把它作为该认证席位/客户端实例的自报观测，认证撤销后清除有效态。

外部客户端可能不把instructions/meta/tool description交给模型，平台无法证明“遵守”。服务端分别记录offered与client_reported；不调用get/report则显示unknown，不能因initialize成功就显示loaded。D4建议不把规则回执变成现有收发/ACK工具的强制闸；若业主要加写工具闸另出规格。平台暂无有效release时intro明确规则unavailable，get返回unavailable，不凭空返回内置过期正文；是否连业务工具也拒绝依D4，不能在实现时隐式扩大。

helper托管CLI同时使用MCP时，helper pin作为本客户端取规则请求的显式version/hash；发布更新后MCP提供当前available另字段，实际loaded仍是原pin。外部MCP客户端无helper则从介绍descriptor开始固定版本。跨客户端、跨scope无共享loaded推断。

## 7. 观测与心跳（DRD-006/009）

helper能力位协商后每60秒发送 `rules_report_v1`（启动状态变化可立即发，同一连接最多每秒1次），Hub回 `rules_report_result_v1`。body固定≤4096字节：nonce、helper_boot随机标识、cli_generation、version/manifest_hash/activation_seq、overlay摘要、状态、confidence、pending_seq、using_cache与cache_age_sec、固定reason。状态只用第4节闭集，confidence只用none/adapter_configured/loader_confirmed/client_reported；verified在UI显示为已校验下载，using_cache保留降级事实，不因进入configured而消失。cache_age_sec非负且按D1上限校验；seq均为规范十进制字符串。peer身份不取自body/From；不含规则正文、本地路径、私有文件内容/摘要、URL、headers、令牌或业务消息标识。最长字符串/范围严格验证。

Hub在认证连接/代际下保存最新样本，断开即失效；MCP自报也带服务端接收时间，超过180秒未续报标stale（不提供周期能力的客户端标last_report而非假定在线）。Console在现有可见席位权限内显示“平台可用版本、已下载、已配置、加载器确认/客户端自报、待下次启动、降级、blocked、unknown/stale”、来源与最后接收时刻。普通用户不能借状态接口跨组看别席私有信息。周期报告复用相同规则解析检查，不能改发布物或业务状态。

日志仅固定reason/阶段、已公开的规则版本摘要、计数与UTC；发布审计另有受控授权角色/批准记录引用，不把操作者个人标识写入普通日志。状态写入失败不影响业务投递，只返回观测未确认，不能确认已记录；发布事务或启动快照写失败则不能生效。原有业务心跳v1字段/返回结构不动。

## 8. 三层冲突、更新、回退和推行（DRD-007/008）

可覆盖的偏好按平台默认＜编组/项目＜席位私有；更具体的项目规则须属于当前授权工作项目，同层编组与项目由任务绑定的项目优先，不在多组之间任意选择。私有层由CLI正常发现，只在本地参与；不上传其正文/文件hash，不用平台下载覆盖。强制的项目验收、授权范围、用户当次有效指令和CLI系统/开发者约束不因私有偏好被解除；三层都不能给生产、文件、网络或工具增加权限。

平台manifest标注来源/作用域与默认语义；项目层标注哪些约束不可由偏好放宽。对不可解析或同层矛盾，列来源与适用范围、保留现场，先停争议动作向最终责任方报，不覆盖文件也不让模型自行扩权。没有冲突的工作可继续。平台规则正文自身尚在修订，不能借分发把旧Git身份/旧平台口径提升为高于当前有效席位指令。

运行期间只在控制面告知新的available seq，合并重复提醒，同一seq至多一次可见提示；不热换有效快照、不触发新模型回合、不中断当前回合、不自动重发POST/业务或重启CLI。下次明确新启动重新拉取；旧resume如果仍是旧上下文，必须如实报告，不把“进程重启”当“上下文刷新”。更新/撤销通知均经已认证控制源和能力位；未升级helper不收到新子类型。

推行建议：批准规则正文和D项→实现/独立复核→Hub先支持发布解析、MCP与能力位→登记获批release但暂不强制旧helper→按CLI/系统/绑定方式矩阵逐席启用→Console核实loaded证据等级。回退分为代码回退和规则指针回退；代码回退停发新控制帧，旧pin继续标明版本或unknown；规则回退用新seq和批准记录，不能改同一release原文或抹审计。实现版本/上线单另定，不使用本设计直接发布。

## 9. 限额、故障与验收矩阵（DRD-009及各关联需求）

建议每文件≤64KiB、两个原文总量≤128KiB，base64响应整体≤256KiB；CLI派生输入另按具体接口限制核预算（交互argv建议≤64KiB，app-server按已测限额），不截断。manifest只接受固定键与ASCII版本/40位commit/64位hex摘要、固定文件名，拒绝未知schema、重复字段、负长度、路径穿越及外部引用。不会把Markdown当脚本或额外插件执行。

| 验收编号 | 正常/异常与所需对照 | 契约 |
|---|---|---|
| V-01 | 获批commit两文档核原字节；未授权/草稿/跨scope发布拒绝；CAS双发布仅一胜；同version不同hash拒绝；回退新seq | DRD-001 |
| V-02 | 认证前取不到；更换principal/项目不复用旧cache；伪From/旧nonce/旧连接不生效；旧Hub无能力不发未知帧 | DRD-002/007 |
| V-03 | 断网＋有效缓存降级；坏hash＋有效旧缓存仍停；无缓存/过期/时钟回拨/401/403/撤销均停；不发processed | DRD-003 |
| V-04 | 两文档间杀进程、rename/fsync失败、磁盘满、并发/链接/路径攻击：旧快照完好，绝无半新启动；撤校验/屏障/原子写三刀须红 | DRD-003/009 |
| V-05 | 每个CLI的精确版本×fresh/resume/respawn/tmux attach；私有文件字节和原指令仍在；原argv/provider/扩展选择保留；未知版本/共享HOME不谎报；删私有保护或先spawn刀须红 | DRD-004/007 |
| V-06 | 两codec介绍/全文版本同一；介绍A后发布B仍按A精确取；再鉴权拒撤销token；serverInfo发行版本不变；不应出现2026 initialize；删pin/认证刀须红 | DRD-005 |
| V-07 | 只下载、只ACK、无报告、伪版本不得显示loaded；已配置与loader确认分开；报告过期/断线变stale；权限外Console不可见；删证据等级刀须红 | DRD-006/009 |
| V-08 | 相反偏好/强制验收/用户有效授权/多项目冲突矩阵；私有规则不上传且不改变授权；正文不是新授权；删冲突边界刀须红 | DRD-007 |
| V-09 | 更新中长回合不重载、无模型独立回合、无业务重发，下一次受控新上下文生效；回退新seq、混合版本逐席unknown可见 | DRD-008 |

以上均为未来实现/复核的必测设计，不报绿。当前仅OpenSpec文档与仓库canonical门可实跑。所有新接口状态/错误对应：发布事务与publish_conflict→001；get/result及auth_failed/scope_changed→002；启动状态和写盘/缓存错误→003；adapter_unsupported/CLI接线→004；MCP双工具与version_unknown/revoked→005；report/result、Console/confidence/TTL→006；层级/overlay/scope→007；update_pending/能力位/rollback→008；格式限额/不记正文→009。

## 2026-11-30 实现补充（DRD-001～009；候选仍在验证）

- 发布侧实现 `internal/defaultrules`，PG0120 的六张表与不可变触发器；角色/精确scope授权、激活CAS和撤销在同一事务。仅平台管理员可委托发布和绑定现有项目编组；委托不递归、不生成成员身份。受既有Console会话和Origin守卫保护的 `POST /api/console/default-rules` 从服务端配置的Git对象仓读取两个固定原文，客户端不能指定仓路径、URL、actor或任意正文。新平台启动开关 `DW_DEFAULT_RULES=1`，另须配置 `DW_DEFAULT_RULES_GIT_DIR`、既有公开origin和租户；不开关保持原有工具集。不自动发布共享分支。
- helper/Hub 通过 `X-DW-Default-Rules: default-rules/v1` 双向协商；受信来源由认证握手的 `X-DW-Default-Rules-Source` 固定。规则子类型在通用业务分派之前消费，包括未知/拒绝类型。读取总预算10秒、最多两次，控制发送间隔至少1.05秒；重复键/字段大小写/未知字段均拒绝，不将原文写入普通日志。
- 双文档及可选overlay构成不可变bundle。overlay的精确固定使用 `overlay_version/overlay_hash`；项目映射只绑定已有授权编组，按当前PG身份/成员/临时编组期限解析。多个有效编组overlay且未明确绑定项目时拒绝选择；不会任选一组。报告校验已运行旧pin，不因后来新增overlay或发布新版本就把旧CLI改标为新版。
- 缓存只写席位自有目录，700/600、O_NOFOLLOW与fd相对操作；完整文件集和derived context同步后才切last-good。derived格式 `effective-defaults/v1` 进入bundle摘要以隔离生成器版本。每次启动重新核原文及派生上下文；并发启动返回各自pin而非全局最新指针。离线只接受24小时内同身份缓存，并核墙钟、单调钟和同一次OS启动；`no_cache/cache_expired/clock_uncertain`均阻止启动。规则缓存仅对POSIX Python>=3.11的安全fd操作启用；Linux boot标识已接，其他系统未验证降级时拒绝使用旧缓存。
- 精确原生适配初始矩阵：Claude Code 2.1.215使用追加文本，保留原append值及原argv；限制64KiB，不截断。Codex 0.172.0的新driver thread使用当前app-server `config/read`的有效developer_instructions加原context_provider，与新规则组合后传thread/start，保留provider/动态工具；只在真实创建返回之后报告configured。没有模型回合/服从证明，不报告loader_confirmed。首次进程、PTY重启、driver重建和新thread均有屏障；私有端点遗留binding、未知resume、tmux、交互Codex、Gemini及子运行时在未验证矩阵中拒绝启动，保留旧现场。不得把schema/--help通过当真实模型加载证明。
- 状态报告与业务心跳v1分离，60秒周期/180秒TTL，cache_age_sec固定为启动降级采用时的年龄。MCP双codec的介绍/全文/自报同源；2026保留private和正ttl，2025不增其元数据。MCP自报降为client_reported，Console读取时通过现有extseat.Recheck再核当前授权；报告不生成任何新业务授权。Console仅列本用户当前active席位，无跨组任意查询；新独立页 `/console/default-rules` 区分下载、配置、自报、过期、待下次启动与缓存事实，刷新失败清旧状态。

正式规则正文commit尚待组长定稿；当前所有发布及CLI协议测试仅用合成文档。没有部署、没有启动现网席位helper或调用真实模型；本地门中的helper客户端只接隔离夹具，没有修改私有指令文件。各项门和撤修验证尚在进行，以最终交件固定源码和原始日志为准。


## 实现补充：启动与拒绝持久化（DRD-003、004、006、008、009）

首个认证连接结果由既有重连循环分类；单个长驻启动监督器在首结果前不拉CLI。认证成功走完整Get，纯不可达才尝试24小时/同boot/同scope校验缓存。成功或blocked后监督器保持存活，不能正常返回取消WS；terminal/mirror不再重复启动，拒绝后不在0.2秒循环重试，下次认证连接或操作者重启才重试。

已知拒绝另写700目录/600文件denied.json，仅固定schema/reason/随机token，不破坏旧不可变快照。每次完整在线校验前捕获token；缓存锁内只允许同token激活并清拒绝。验证与落盘之间收到新的拒绝，token变化或连接代际变化使旧安装失败；不能重启后断网绕过已知撤销。坏拒绝记录安全失败。新CLI所用pin/阶段/confidence以短RLock提交/读取，不持该锁await网络；启动锁只由工作线程持有。blocked报告不带失效pin，旧字节仅本地留存，不冒称已加载。

已运行上下文仍固定pin，不因available变化热换；明确失效会阻止下一次输入，检查位于native实际提交记录/写入前以及PTY各输入入口，不自动重发、伪造ACK或停止既有回合。Codex新transport遇已有thread按已批D7拒绝；同进程已知上下文只在当前pin一致时继续，未知或旧pin续接拒绝。已知thread表上限64，淘汰后保守拒续接，不猜已加载版本。

Service仅在验证前检查4096容量不够，验证后第二次持锁写入前重核；已有身份可刷新，断开释放同transport限速键与报告。观测TTL/来源仍不是实际服从证明。

## 精确CLI证据与推行边界（DRD-004、006）

Linux/POSIX矩阵实际验证Claude Code2.1.215文本append、Codex0.172.0 app-server config/read加新thread/start。隔离HOME及原生私有文件，用本机HTTP模拟provider执行两次明确合成装配请求；只存标记存在布尔值/长度/hash，不存请求正文、headers或URL。Claude保留私有全局/项目CLAUDE.md与原append，Codex保留全局/项目AGENTS.md、原有效developer配置及原context provider；内置系统块hash与不加平台默认的原生基线逐字相同。模拟服务明确拒绝推理，没有真实模型调用；这证明该精确入口装配，不证明模型服从，也不将所有运行自动标loader_confirmed。实际运行仅上报adapter_configured。

Gemini未安装，未知CLI、tmux、未证明的旧thread、共享HOME和子运行时仍不启用；跨OS不冒认同矩阵。缓存离线时钟目前仅验证Linux同boot单调时钟，不能证明的系统/重启按clock_uncertain拒降级。当前共享ref83478d206只有体积读取，不是指定首版发布commit；平台开关缺省关闭，不自发布。

## 2026-11-30 复核返工：429与0120（DRD-003/006/008）
来源：组长16:45Z返工单，复核2b117371。HTTP429是明确限流响应，映射固定临时transport原因rate_limited，不属于unavailable；RulesClient断连保存本次transport原因，启动获取无WS时原样拒绝，cache.load不执行。状态可报告blocked/rate_limited（Go固定词表增加一项），保留原2倍、有上限的重连退避；认证成功后的控制请求完整校验成功才启动。限流不是规则撤销，不写持久denial、不破坏last-good，也不热换已有CLI pin。无规则特性时旧连接退避不变。401/403及其他原分类不变。

0120由通用迁移账在规则开关之前执行：技术上接受加性schema随新二进制启动，但“默认关闭”只表示功能关闭，不表示数据库零写。新增六表、append-only函数/触发器和迁移账；只引用已有np_group外键，未改既有业务表/行。迁移事务可能获取DDL锁，故仍须纳入发布备份/维护与迁移门。回退应用/配置时保留0120 schema及账，不DROP、不删账、不虚构down；未独立实测完整旧二进制读写兼容，不能以加性分析代替该证据。此说明不授权部署或现网DDL。
