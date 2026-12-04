# 技术决策

完整协议与数据面见../../../docs/reviews/feishu-addr-b-checkpoint-20261125/DESIGN.md；迁移见SCHEMA-DRAFT.md；测量见SLO-FAULT-PLAN.md。

所有新接口/状态/错误对应FRB-001～010：cap、DW_EXTERNAL_SEND_RECEIPT_V1_ENABLED及协商001；认证K/HMAC/可信domain配置及epoch、idempotency_conflict与permission_denied 002；preparing/queued与external_admission_unavailable 003；sending/unknown、external_result_unknown 004；external_sent、external_api_accepted 005；代际与external_confirmation_invalid 006；查询控制帧、external_result_unavailable/expired及CLI形状007；旁表与external_result_capacity 008；unsupported transport/回退隔离009；unknown比例与窗口010。所有reason仅固定枚举，不拼异常正文。准入前可证明未接管的仓储失败retryable=true；已有fence或可能提交的所有unknown retryable=false；权限/冲突/静态不支持拒绝retryable=false。caller重试不得换source掩盖原unknown。

2026-11-25组长已核定D-B01～03。现已实施SQLite 0085（应用账本83→84，history2/PG23不变）及helper旁表，原五列表不ALTER；历史C审计固定5c64fdb5，新B路径与lock另有负测，不允许环境跳过。实现不抬号；冻结时由组长占号并恢复root/Go/helper同号，当前不打helper包。临时库新建/升级/重复及真实冻结C引擎回退证据见本件实施报告。


## 实施入口

仓储 internal/store/external_send.go、协议 internal/m8/external_send.go、物理出口 cmd/workpulse/external_send.go、helper sessionhelper/external_send.py 与 outbound_recovery.py。队列前preparing与队列内queued分开；B结果FULL同步提交后才允许API成功回执；CAS提交不明仅把本token转unknown，不能触发Send。查询可按同job/intent/actor/credential/scope及双HMAC修复精确PG既有事实，不执行任何业务Route/Enqueue/Send。运维口径见docs/runbooks/FEISHU-EXTERNAL-RESULT-B.md；独立复核与真实外发/三席升级尚待另令。

普通send未协商回退时保留全部业务meta，只加external_send_receipt_v1:false传输标记，防迟到能力帧下的无栅栏降级；新Hub关B/旧C均已实跑接受该旧路径且不新确认。自动回程/镜像/producer/控制帧不被B截获。地址守卫使用legacy实际parser范围，不能因trim或Unicode别名落回旧队列。

2026-12-04 S-FIX-EXT-CAP-OUTAGE-RACE测试决策：起WS前装故障代理、后续只atomic.Bool切GetAgent故障，测试Hub寿命内不换Store指针；原业务段逐字保留。配置顺序断言只属测试，不新增协议错误/状态/权限。SOURCE与三轮race/撤修/全门见fix-ext-cap-outage-race报告；L03既有观察单列，不把余项race改绿。
