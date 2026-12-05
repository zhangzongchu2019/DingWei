# B1 旧 KB 面调用者全量盘点（关闭/改造对照）

- 盘点基线：889cb350d（PoC 并入后、B1 改动前）；方法：rg 全仓
  FSGrepProvider／DATAD_KB_DIR／kb/query／kb/ingest／handleKBQuery／handleKBIngest／
  KBProvider／KBDoc／KBHit（排除 docs 与 openspec 历史叙述，另列），并 go build ./... 全仓编译兜底。
- 结论：旧面代码调用者仅 datad 包自身、dingwei-datad 接线与其测试；helper、view-service、
  deploy、scripts、客户端（internal/datad/client.go）均无 /v1/kb 调用（rg 零命中）。

| 坐标（基线行号） | 性质 | B1 处置 |
|---|---|---|
| cmd/dingwei-datad/main.go:65-68 | DATAD_KB_DIR→FSGrepProvider 唯一生产接线 | 改 legacyKBEnv：任何取值一律返回 nil＋Warn（忽略旧 env）；新增 main_test.go 负测 |
| internal/datad/kb.go:38-116（FSGrepProvider／kbSourceRe／Ingest／Query） | 无授权全目录枚举＋子串计分旁路本体 | 整体移除；旁路在结构上不可再被接线（go build ./... 绿佐证无残留引用） |
| internal/datad/kb.go:120-139 handleKBQuery | 旧 query 端点（全员可查） | nil provider→501（文案注明 §14 关闭与 B2/B3 接线）；受权 provider 路径保留为可测接口边界 |
| internal/datad/kb.go:141-161 handleKBIngest | 旧写口（coordinator 单写） | MUST 关闭：任何角色、任何 provider 配置一律 501；withAuth 401 边界保留 |
| internal/datad/server.go:35,42,81-82 | Config.KB／路由注册 | 保留（接口冻结 §6）；注释语义不变（nil=501） |
| internal/datad/server.go:120-130 s.audit（void audit，fail-open） | 旧 KB 写口成功审计路径 | 盘点归 B5/T-07：KB 写口关闭后旧 kb.ingest 审计路径不再可达；正式 fail-closed KB 审计 adapter 按冻结设计 §11 随 B5 交付，B1 不动其余 datad 操作的审计（范围判定见 REPORT §二） |
| internal/datad/kb_test.go:11-66（testServerKB／TestKBIngestQueryRBAC／TestKBTopKOrdering） | 旧行为测试（fsgrep 接线） | 重写为关闭负测＋接口边界测试；TestP8TokenRotation 不动 |
| internal/kbpoc/provider.go:145 var _ datad.KBProvider | 受权适配器（K2 沙箱，Ingest 恒 ErrHidden） | 不动；B2/B3 正式接线对象 |
| tools/kb-poc/test-k2-mutations.py:14（KBK2-007） | kbpoc Ingest 拒绝刀 | 不动（目标为 kbpoc/provider.go，非旧面） |
| tools/kb-poc/README-K2.md:9,15 | K2 时点叙述（「原FSGrep源码仍保留历史行为」） | 不改已复核 PoC 文档；该叙述自 B1 起被本清单与关闭提交取代（历史文档描述 K2 时点状态） |
| specs/sp3/spec.md:105,133,169 | SP3 冻结规格对 KBDoc.Meta 的引用 | KBDoc/KBHit/KBProvider 类型保留，规格无需改 |

## 关闭负测与撤修刀（红在业务断言）

- TestKBIngestClosedMUST：member/coordinator 一律 501、无 token 401、配置受权 provider 后仍 501。
  刀 C1（overlay 还原旧 coordinator 写口）→ RED（403/201 复现）。
- TestKBLegacyQueryBypassClosed：未配置受权 provider 时 query 一律 501、无 token 401。
  刀 C3（overlay 撤 nil→501 改回落 200）→ RED。
- TestLegacyKBEnvNeverWiresProvider：DATAD_KB_DIR 任何取值不得接线 provider。
  刀 C2（overlay 让 legacyKBEnv 返回 rewire provider）→ RED。
- TestKBProviderInterfaceBoundary：受权 stub 经 Config.KB 接线后 query 200、topK 原样传递（接口可测边界保留）。
- 证据：evidence/knives-closure.log（三刀 RED＋无刀基线 GREEN）。
