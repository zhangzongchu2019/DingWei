# S-FEISHU-ADDR-B 实施与自测交件

候选实现及本机自测完成，待组长另派独立复核。未部署、未升级任何席位 helper、未推 main、未向真实飞书发信。正常受控样本满足本机1‰门；真实生产SLO没有证明，不能据此下发现网GO。

仓库工蜂 wego-ai/dingwei；分支 `coder56solzzc/feishu-addr-b-20261125`。基 r64c 交件 `5c64fdb5a602bef8fd6b9e1af605bedf5c3c43c7`，产品/测试源 `8ab7a68ecd9483fbe5e079b8336af096dd1f5fc1`，tree `a2dd1ffbd63c4754246248e5e622ac366d55edf4`。最终交件tip含本报告及证据，以回信与ls-remote原行为准；相对本源非docs/openspec零差异。2026-11-25自测，UID1001、UTC、GOMAXPROCS=2、隔离HOME、环境白名单、lock venv、短TMPDIR、PG strict=1/skip_ok=0。`RUNTIME.json`列实际readlink：Go官方golang.org/toolchain go1.22.2，非Ubuntu go；没有构建发布制品。

组长07:3xZ核定924d65f6与D-B01/02/03后实施。保留r64c冻结分支。实现不占版本号：当前root/Go .46、helper .45仍是开发锚；B正式冻结占号时恢复三者同号，完成包装检查后解除R64C-O1。现在仍不打helper包。

## 最终行为与提交

- `d3697afca` 产品：0085与FULL事务、三元K、永久tombstone；`db7e142c3` 对应测试。
- `4fb808650` 产品：可选B协议、Hub准入/worker/回执查询、helper旁表与CLI受限成功形状；`b1f4f45d2` 对应测试。
- `591cbd38e` 产品：sending CAS提交回包不明时仅将本attempt隔离unknown，零API；不误隔离其它writer token。`f4101a8c9`对应测试、随机SIGKILL与真实CLI/MCP。
- `1c63bf150` 产品补普通send回退范围与legacy parser口径，保留自动回程/镜像/producer/控制帧；`b491994e1`及`8ab7a68ec`对应兼容反例与false传输标记断言。
- `82490083a` 修新增测试HOME隔离；`aa2a10d0d` 补离线SQL/独立配额/本地结果失败与取消；`9a8560789` 补ACK时刻必须已有持久API事实的断言。`26803bd99`为OpenSpec与离线runbook。没有改写已推提交。

K=(认证稳定Agent ID,认证owner域,原source_message_id)，内部job_id独立。client digest只是关联标签，Hub另算语义摘要，UseNumber保留数值词法；物理载荷与actor/credential/scope绑定HMAC。先preparing提交，再保留FR1 Prepare，再把queued与message原子提交。Go事务首条写取得SQLite writer锁后才计数准入，无事务跨PG、WS或API。重复K不重跑Route/AMR；同K异意图失败关闭。

worker先持久sending token，复核当前身份/凭据/bot/app/tenant/epoch和载荷，再进入唯一Gateway回调。API成功后先FULL落B结果，再交FR1结算、ACK或WS；仅重试同次结果写，不重调API。启动、Fail/租约/旧队列均不能授权第二次发送。PG已有确切API事实可按同job/intent/身份/凭据/scope与双HMAC修复SQLite结果，查询不调用Route/Enqueue/Send。API接受不代表真人已读，代理custody ID不能当msg_id。

helper每代协商nonce和稳定身份，pending先注册，控制帧不进inbox；五列旧fence不ALTER，新增结果旁表。实际app要求writer flock和generation，撤权后不发新正文；取消传播、旧代回执不写新代。成功先落本地结果再交caller，丢回执后原请求只查结果。旧Hub/旧helper保留one-shot unknown，没有权限/目录失败通用降级。新helper未协商的普通一次性回退只加external_send_receipt_v1:false传输标记；已宣告B的Hub据此拒绝迟到握手下的降级。自动回程/镜像等非B业务保留旧路径，false标记不改变原业务meta。旧C实件30次接受该标记、零API调用。AMR仍按旧语义，飞书出口未知不撤销其它已发生的正文提及投递。路径/行号在`HOOKS.json`。

## FRB-001～010 对照

| 条目 | 正式证据与结果 |
|---|---|
|001 能力/兼容|Hub目录故障仍宣告协议、随后拒业务而不降级；新/旧端、nonce/WS代际、真实原生SDK五格均绿。原生正常HTTP1/API接受1；token-invalid HTTP2/API接受1；dial HTTP2/API接受0；接受后回包丢失HTTP1/接受1且unknown；成功码无msg_id不确认。没有声称SDK永远只有一次HTTP。|
|002 身份/摘要|真实认证WS、自报From重写、同source跨actor独立job、跨owner查拒、同名重建拒、换credential补证拒；伪同client digest改正文冲突；Unicode/嵌套JSON/-0/指数/>2^53与长度前缀向量绿。|
|003 原子准入|12并发双SQLite连接同K只有一个fresh；PG Prepare明确失败与提交不明各30次、零新出站；SQLite约束失败回滚queued；preparing/queued实际SIGKILL各30次，重启不重复准入，前者unknown、后者仅保留首次token资格。|
|004 单次物理|真实outbound loop不走旧Fail重试；4个固定故障边界各100次；启动/租约/同ID仍API累计0或1。CAS提交不明30次零API。随机真实进程SIGKILL单列下节，不混普通分母。|
|005 真事实/顺序|结果落盘失败unknown、不假确认；同次结果写失败2次后成功，API始终1、结果写3；精确PG补证及9项绑定负测绿。ACK现场断言30次；提前ACK刀红在`Ack preceded durable native API result`。|
|006 helper|真CPython3.10.22/3.12.3各83例（含原writer生命周期）；新模块17例。先注册、错nonce/旧WS/弱成功、满pending、单source单query、取消、本地结果commit失败、writer撤权均有断言。|
|007 查询/CLI|真实MCP子进程→IPC→helper→认证WS→Hub→worker→本地独立HTTP账本；故意丢成功receipt后重连只查，恢复external_sent，API1/正文1/查询1；真3.10与3.12均绿。实际send.py rc0=API事实、rc2=unknown、rc1=冲突；不依赖mock CLI输出。|
|008 迁移/容量|新库app84/history2/PG23；冻结C app83→84，只新增0085，历史账目digest/applied_at与PG/history不变，重复迁移不重放；旧C真实Migrate/RecoverProcessing/Claim通过。三个配额独立负测，过期仍有永久tombstone、原五列INSERT不坏，旁表过期不重发。|
|009 运维/隐私|native域与开关失败关闭；日志只固定码，不输出真实敏感正文/ID/凭据。测试均为synthetic canary。离线方法与仓库SQL各30次，旧引擎只Claim旧canary，B未决job全部隔离；runbook明确双库快照回退不能撤销飞书外部动作。|
|010 测量|独立本地HTTP事实账本、10000正常成功K、50并发及自有文件fsync压力，全部样本原始数组保留；故障分母单列、完整95%上界/窗口/百万tombstone统计见下节。|

FRB-009没有把“原message/history也立刻清除”写成保证；新结果域不存正文，详细记录30日，原业务表按旧策略保留。测试没有读取现网库、env或凭据，未把真实Feishu项标绿。真实项/旧门可选项逐名见`SKIPS.md`。

## D-B02：正常样本与故障边界

`evidence/normal-final.data.json`：独立HTTP账本API成功K=10000（50 synthetic Agent、50并发），U_response_lost=0、U_post_return=0、重复API=0。两类及合计的单侧95%二项上界 `1−0.05^(1/10000)=0.00029952836`，即0.29953‰，低于1‰。正常受控样本门达标。Windows以monotonic测量，API回调返回到FULL仓储成功方法返回，包含等待/fsync及连接清理，是提交窗口的保守上界；正文为小型synthetic文本，不冒称真实飞书负载或任意大正文/磁盘故障的保证。二项上界依赖独立样本模型，不证明相关批量故障下的未来概率。

| 窗口（毫秒） | p50 | p95 | p99 | max |
|---|---:|---:|---:|---:|
|50并发、64KiB自有文件每10ms覆盖fsync压力|18.354|197.631|578.200|1792.216|
|强制前两次结果写失败，第三次FULL成功（100次）|32.421|33.132|33.554|33.635|

失败为测试替身注入ErrUnavailable，不是对真实磁盘掉电能力的背书。重试实验只仪表化既有测试替身，不替换worker或store；API1/结果写3，测量原文、overlay生成器在`evidence/retry-timing`与`probes/RETRY-TIMING.py`。两次失败及10/20ms等待均留在恢复窗口，不删除慢样本。SQLite3.46.0、overlayfs、4096B页，Go/runtime与压力条件见RUNTIME及元数据。

固定故障各100次：sending后API前kill，独立API成功0/unknown1；API接受后断包，成功1/unknown1；成功返回B commit前SIGKILL，成功1/unknown1；结果FULL commit后ACK前SIGKILL，成功1/external_sent1。每次重启后又调用worker3次仍零第二次API。前两阶段准入边界各30次另测，不和API成功分母相混。

固定seed随机故障：每千阈值中五种边界各10（预先固定，不为绿调低），409子进程、402次SIGKILL，K=10042；响应丢失类U=207（107 HTTP断包、100 API成功而未返回调用层），返回后落盘前U=91；重复API=0；合计2.9675%。这组高故障注入**不满足1‰**，不冒称普通运行SLO；强制窗口内unknown正是组长已接受的不可消除边界。全部原始试次见`evidence/random-final.data.json`，未把故障样本掺入正常分母稀释。现网若没有独立真实API分母，只能按设计给保守上界，不能按已收msg_id的幸存者自证千分之一；真实SLO观察待另获授权。

## D-B03：保留与容量

永久表严格两列key_hash/state，WITHOUT ROWID；不存sender、owner、msg_id、正文或时间。详细结果30日后、且物理队列已收敛才变tombstone。helper旁表同样30日，原五列fence保留。

真实临时SQLite填1,000,000个SHA256键：逻辑45B/条；dbstat实测表57,106,432B，57.106432B/条，百万条约57.1MB/54.46MiB。只是tombstone表，不含详细结果、旧正文、其它索引、WAL和整库膨胀；不声称VACUUM或法证清除。默认总容量65536（含tombstone），显式可配置至1000000；per-sender4096、pending256、单连接query2/s、waiter32，非法值启动失败且不回显配置值，满额失败关闭不淘汰unknown。三个配额各有独立撤修刀。

## 门与源码对应

| 门 | 最终读数 |
|---|---|
|完整run-build-tests|rc0；claude/codex各1361/1361，inventory100，27 Python文件＋2 shell。逐文件缺项负测保留。|
|Go十三包（八包＋version/feishu/feishureply/bus/externalsend）|有效整包集合rc0，PASS3268/FAIL0/SKIP43（按测试框架父/子格及子进程入口事件计数，故障次数另按专项日志；逐包在GATES.json、逐名原因在SKIPS.md）。|
|浏览器全量、不选格|68/68、aggregate_rc0；Chromium141.0.7390.37、真WebKit26.6、Playwright1.56.1。包含runner两条PWA WebKit腿及套件自带引擎格，不是把所有旧Chromium格强制改成WebKit。|
|真Python3.10/3.12|各83/83；3.10.22为uv安装的Astral python-build-standalone，实际binary SHA与既有复核来源相等，非模拟。真实MCP贯穿链路双解释器补绿。|
|OpenSpec严格|67/0，rc0；新增FRB-001～010；未把独立复核/真实发送升级勾完成。|
|check_coords|377/0缺，rc0；本件额外精确源码/证据坐标由VERIFY.py核。|
|撤修矩阵|23把独立刀、30次业务红（Python刀双解释器）、恢复30次全绿；每目标恰好替换1处。空目标自检必须报错。|

完整Go首轮源b1f4f45d2；cmd/store/version/externalsend随后按修改范围整包补跑。收尾自查发现B已协商连接的带空白/Unicode别名普通帧会落legacy旧队列，而全连接拦截又会影响自动回程/镜像；产品1c63bf150按实际legacy parser及普通工具动作收紧。修前有指定业务红，修后cmd/workpulse、m8、version三包整包rc0；新helper false标记与实际旧C兼容各30次，3.10/3.12各83例，最后完整门1361/profile重跑rc0。最后ACK时刻断言另补30次及对应红刀。上述文件的最终blob及删除行均可机核，未改版本/lock/驱动生命周期或用环境变量跳过断言。Go计数用最终三包覆盖首轮同包，不重复累加；其余store/externalsend的新增测试采用各自完整补跑。窗口测量的worker/store产品字节相对最终源未变；legacy分支补修不在API返回后窗口路径。浏览器UI/renderer/CSP/SW与runner没有产品改动，68套读数有效。每次命令、source head、开始结束UTC、allowlist环境及失败原文均保留，不称“./...全仓全绿”。

首轮完整构建门rc1仅新增模块缺HomeIsolation接线，已补82490083a并完整重跑：先1359/profile绿，补两个本地结果失败/取消正式格后最终1361/profile绿。真实链路早期失败为测试适配（unused import/Queue接口、websockets参数名、假API把正文换行当msg_id）；最后假API返回opaque哈希ID，产品拒非法ID的保护保留，链路双解释器与实际CLI均绿。最初focused helper命令漏PYTHONPATH为环境错误，补白名单后83/83。收尾false标记使原有测试的“整个meta完全相等”断言先红，修为先严格断言false传输字段，再保留原业务meta完全相等及Agent receipt/recovery字段禁入断言；没有删业务保护。最初旧C虚拟新test文件overlay被vet报无文件，后改为保留原fixture的既有文件追加overlay，vet仍开启，30次通过。全部失败原文在evidence/early-attempts或对应attempt日志，没有删红择绿。

## 删除面、兼容与交接

`CHANGED-LINES.json`逐文件给基5c64fdb5到本源的原删除行/新增行，SHA与Git blob在SOURCE-BLOBS。旧Agent恢复、reason/internal_error+error_type、PY310取消后果层、flock撤权/generation、全部逐文件缺项负测、lock哈希、A地址头与AMR、FR1权限/HMAC/PG fail-closed均保留。具体改写：main普通出口前加B专用守卫，旧路径仍在else；Hub Enqueue改为B事务/旧Enqueue分支；app constructor增加require_writer=True；receipt原能力/abort接入独立external broker；recovery旧one-shot作为未协商分支保留；CLI原成功白名单只加受限external_sent元组，不接受泛sent布尔。没有删原日志/错误提示来掩盖失败。

D-B01按批准把TestHubOnlyHelperProductBlobsUnchanged的“当前树必须同434”改为固定r64c不可变锚5c64fdb5的历史审计，新增TestExternalHelperPathsAndLockRemainBounded：仅六个B产品模块与两个测试文件可变，其它helper blob/driver/lifecycle/lock不变；不允许环境绕过。TestR60ReleasePins、root/Go/helper明确钉值及lock SHA断言仍在。SQLite迁移固定清单只增加0085，entrypoints99→100，与manifest一致，逐文件缺项负测未删。原test_outbound_queue仅上述meta断言适配，不删动作/Agent flags禁入/原文业务字段；路径审计显式加入这一个测试文件，不放开其它helper blob。

运维执行稿见`docs/runbooks/FEISHU-EXTERNAL-RESULT-B.md`，离线SQL/方法均已在副本演练；没有把它当自动停机或GO授权。真实飞书FB-B-LIVE-01/02/03、三席helper升级、真实生产SLO均具名SKIP，等待组长窗口。OpenSpec T-04完成，T-05自测完成；T-06独立复核与现场验收保持未勾、不归档。版本分配、恢复三版本同号与正式制品发布另待冻结令。
