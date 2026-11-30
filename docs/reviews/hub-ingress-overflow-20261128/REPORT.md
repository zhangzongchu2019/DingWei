# Hub 入站事件过载：第一段复现与方案

本段只交问题复现、测量、候选方案和诊断设计，供组长核方案；没有修复实现、独立验收或生产动作。canonical rc0与strict71/0已收齐；未来业务保护判据仍按派单要求真实红，不能据此称问题已修复。

## 坐标和范围

仓库 `ssh://git@git.code.tencent.com/wego-ai/dingwei.git`；分支 `coder56solzzc/hub-ingress-overflow-20261128`；基 main `3ee430cfc95f11b1543e060eb227d0e4793241aa`。固定测试源 `894053a7deaed4d29c3a49927cefc6193334927c`，后续交件仅追加文档/证据。测试文件 SHA256 `d56ec0ad40aee10099f2e66f073417cefa556867aea4f3be8dddb37c2b70b9c9`。

相对基线仅新增带标签 Go 测试、隔离测试入口、OpenSpec change 与本目录报告/证据。没有改运行时源码、go.mod/sum、版本、现行主规格或发布配置；自动收信/K2分支继续冻结。任务期限2026-11-29T12:00Z。现网32次/6席/qwen25次等数字来自组长只读prodops摘要，作者没有连接生产独立核验。

## 复现结果：真实业务断言红

真实 Hub 在普通uid1001的 Go 测试进程内启动，使用 newAgentEnv/newTestHub 的临时SQLite与合成内存身份，两个实际回环WS连接走 `/ws/agent`。不是mock队列、不是现网进程，也不是完整workpulse二进制启动测试。先发送正常业务并验证同组收件方收到，排除身份/地址/路由未通的假红；然后尝试4096条事件（256字符文本，整帧约429字节），在1000条后夹带另一条业务信封。发送端后台持续读控制/回执，排除假helper不读导致的写背压。

固定源正式 `red` 回合（06:19:46Z～06:19:47Z）：

- 实际成功写2072个事件、总原始应用数据887921字节，44.410ms后连接结束。并未成功写完4096条；其余写入被断线打断。
- 业务帧确已写入WS，但未到收件方；这不是持久受理成功，也没有把未知结果误称为已提交后丢失。
- `session_ingress_overflow`：limit=connection_items、queue_items=2048、peak=2048、last_worker_type=session_event。
- `session_end`：queue_items=2047、limit相同、reason=business_queue_overflow。两次快照之间 active释放一项，所以与派单观察的2047一致；2047并不是实际阈值。
- `TestIngressEventBurstPreservesBusiness` rc1，唯一失败是 `HIO-S001: ... delivered=false overflow=true ended=true`，不是编译错误、超时或fixture失败。
- 独立 `measure` 回合重现2071条/46.085ms、同样2048→2047和业务未达，基线观察测试通过。它只证明现状复现成功，不代表保护判据通过。

测试用 `//go:build ingress_overflow_probe` 显式标签，已知红不塞入默认canonical。第二段必须显式运行并使保护判据转绿，不得删测试或反转断言。

## 为什么 worker 跟不上

`session_ingress.go` Reader 不等SQL，持续入队；`hub.go` 的同连接worker按FIFO解码分派，`terminal.go:601～618` 对每个事件同步等待SessionHistory.Append。历史writer收第一个请求后等最多2ms凑32条；同一个worker必须等当前结果才能提交下一条，因此单连接自身凑不了批。这是即使数据库健康也能触发的吞吐限制，不等于磁盘故障。

正式 source-final/measure，各段256次，真实本地SQLite，合成小事件；与canonical并行期间的局部读数，不是生产容量承诺。“完整handler”具体指handleSessionEventEnvelopeContext，不含WS信封解码/worker前置鉴权；事件没有真实delivery/turn身份，不覆盖真实AMR回合发信耗时：

| 路径 | mean | p50 | p95 | 顺序吞吐 |
|---|---:|---:|---:|---:|
|完整handler，历史关闭|8.796µs|7.030µs|13.999µs|113690/s|
|完整handler，历史开启|2703.662µs|2511.304µs|3360.512µs|369.9/s|
|单独历史Append|2607.567µs|2480.778µs|3083.009µs|383.5/s|
|publish，无订阅者|0.286µs|0.200µs|0.240µs|不作生产吞吐推断|
|publish，订阅缓冲已满且不读|0.241µs|0.190µs|0.300µs|不作生产吞吐推断|

消毒解析mean4.411µs。分段是独立采样，不能拼成同一请求精确时间占比；但历史开关差与独立Append都指向同步历史等待，而满订阅通道在这组负载下未造成阻塞。无订阅测量没有覆盖大量mux读者或ring淘汰压力。

受控故障对照：

- 本地独立Python SQLite客户端持`BEGIN IMMEDIATE`写锁，Append约2.449ms失败，释放后新Append成功。不能把busy_timeout当必然等待2秒；读事务升级可快速BUSY。这一格测得的是失败面，不是慢盘时延。
- 本测试持Hub.mu120ms，publish耗120.243ms。证明共享锁可以直接阻塞发布；没有测得生产持锁栈，不能断言生产32次均由此锁造成。

在约4.5万条/s的短突发面对约370条/s串行消费时，2048项窗口约几十毫秒耗尽，即使实际数据不足1MiB仍先到条数界。生产具体输入速率、磁盘/锁分布、AMR带身份回合开销仍需第二段诊断，当前读数只支持这个可复现机制。

## 方案与推荐

完整设计见 `openspec/changes/hub-ingress-overflow/design.md`。

|方案|做法|View影响|主要限制|
|---|---|---|---|
|A（建议先做）|唯一Reader；业务与canonical事件分lane；真正受限批提交后按序发布/AMR；公平调度、身份代际和ACK提交屏障|容量内不丢，实时可能延迟一批窗口；存储失败仍显gap|需验证4096突发保护能转绿；持续过载无法接管可靠事件时仍可能明确断线，不承诺任意洪泛不断|
|B（更强隔离、需另核语义）|先可靠保全AMR/终态/mention/unknown语义，再把显示副本送独立lane；仅可替代快照合并，其他显示丢最旧并记gap|已持久可补回；持久前丢失明确“因过载未保存，可能不完整”，不伪造游标|跨AMR/历史/View重构、旧View兼容与现行不丢canonical契约需另核准|

**不建议直接对所有 session_event 丢最旧**：它除了View，还在`convergeAdmissionUnknownAfterTurn`、`amr.ingestWithFR1Source`、`mentionMirror.observe`承担实际发信与回合收口；丢文本/终态会影响业务。也不建议只调大2048：消费速度不变，只加内存和等待。A先针对已测瓶颈并保持现行可靠语义；若必须保证纯显示过载永不断业务连接，应明确批准B或独立可靠事件通道，而不是对A作超出能力的承诺。

## S-HUB-OVERFLOW-DIAG

设计给出固定类型桶、认证来源、accepted/completed/dropped/rejected及queued/active/reading分口径，首次overflow快照与最终session_end分开；固定top4＋other、全Hub64来源槽、uint64饱和标记、细项截断标志、原4096字节/200行每秒/一次性/非阻塞drop界。无正文、URL、headers、凭据、原始异常或消息ID。

**来源方向不能混淆**：本题是helper→Hub的入站队列，一个认证连接通常只有该helper来源。其他席发给qwen的派单是Hub→helper出站；不能从此入站队列的客户端From猜“哪些席位发爆了qwen”。如要观察业务发起方，应另加服务器路由账本的可信出站计数，明确方向，不混成入站来源。

## 门、失败与限制

复跑入口（普通用户，路径由复核环境提供；完整逐项命令/UTC/退出码见GATES.json）：

```sh
python3 tools/hub-ingress-overflow/run-probes.py measure --output /tmp/hio-review --go-bin /path/to/go1.22.2/bin --python-bin /path/to/locked-venv/bin
python3 tools/hub-ingress-overflow/run-probes.py red --output /tmp/hio-review --go-bin /path/to/go1.22.2/bin --python-bin /path/to/locked-venv/bin
```

`red`在本段基线应真实退出1并命中HIO-S001；`measure`只核现状复现/测量应退出0。其余mode为controls、canonical、strict（strict另给`--openspec`钉版可执行路径）。最终Git证据离线核对：`python3 docs/reviews/hub-ingress-overflow-20261128/VERIFY.py`。

正式门：canonical于干净固定测试源894053a7deaed4d29c3a49927cefc6193334927c启动（06:19:19.394710Z～06:28:59.686999Z），rc0；helper两个profile各1368/1368、100文件，Python27＋shell2及三个静态门全部完成。source-final/measure为2 PASS、controls为2 PASS、0 SKIP；red为唯一HIO-S001失败、rc1。最终OpenSpec strict71/0（06:28:47Z，本段文档收口工作树，metadata明确dirty=true）。measure运行时的dirty=true为并行静态闸短暂的.esc.err；测试SHA与固定源一致，red/controls于干净源运行。

原始运行记录按模式保存在 evidence/，SHA256SUMS与VERIFY.py核文件及Git对象。固定测试源门读数以GATES.json为准；后续仅追加OpenSpec任务进度与报告/证据，不改测试或runner，也不冒称对“带自身日志的最终提交”再次完整跑门。没有复用以前任务的canonical结果。

探索过程不计作有效红：初版把组码字符串当对象，编译失败；初版SQLite写锁测试错误假定Append一定等待，实际快速BUSY；初版业务目标使用未核实占位地址，已在正式回合改为可信同组地址并增加空闲送达正检。第一轮canonical因测试在m8包直接开SQL句柄使仓储棘轮5→6而失败，后改为独立外部锁客户端，未改允许清单/门规则。

当前没有修复保护，故没有“撤修再红”的实现变异计数；交的是本来就红的HIO-S001。诊断与A/B均未实现，未来的顺序/ACK/AMR/预算/缺口/计数/脱敏/race/压力与删保护测试留在第二段任务中，不用本次基线观察绿冒充这些判据已通过。没有真实生产速率、helper端stdout或磁盘剖析，不做生产唯一根因结论。
