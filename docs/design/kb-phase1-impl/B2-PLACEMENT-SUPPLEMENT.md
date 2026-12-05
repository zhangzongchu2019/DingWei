# B2 设计增补：dw123 落点（datad 缺位）——候组长核批

承办：qwen38mvb4.zzc。docs-only，追加同分支 qwen38mvb4/kb-phase1-20261203。依据：prodops 前置核 ops/prodops-kb-b2-preflight-20261204 tip 6b80509b（组长 ls-remote 核）＋组长派单信。本件不改产品代码、不碰现网、不开凭据、不连旧地址；落点与 guard 泛化均候组长核批后才进实现。

## 1. 事实与张力

prodops 采样 dw123（VM-4-13，07:34～07:44Z）：
- C1：无 datad（dingwei-datad／datad 单元 not-found、无进程、无容器）。
- C2：DATAD_KB_DIR 无来源，N/A。
- C5：无既有检索进程／服务。
- 磁盘：/data 可用约 919GB（root:root 0755）；候选 /data/dingwei-kb-bare 未建。
- 设计所引 datad 部署位 106.52.174.122 ＝旧平台 t18 地址，本组无登记主机密钥，未采样、不去采样。
- 组长补充：2026-10-20 起 dw123 无 datad，project_context 已改走 Hub 只读接口方向。

代码事实（本仓 main 实读）：
- cmd/dingwei-datad 存在，是「T18 VS 统一 API 服务」，唯一 PG 入口，env 配置（DATAD_TOKENS_FILE 必填、DATAD_PG_DSN 或 dev mem、DATAD_ADDR 默认 127.0.0.1:8796）。B1 已改其 kb.go：legacyKBEnv 恒 nil，DATAD_KB_DIR 不再接线任何 provider，受权 provider 接线随 B2/B3。
- 冻结设计 §3：「不另起知识库进程。采集与换代作为 datad 内有界工作器，检索仍经既有 KBProvider 面」；§15 PM-KB-01：「datad 内定时探测…不新起服务」。
- 冻结 §10：「索引读取不能经文件服务中转」⇒ fileservice 不得作 KB 读取面。
- Hub 单体：本仓 cmd/ 无 Hub 入口（cmd 仅 dingwei-datad／file-service／fcs／mcsd／nodeagent／feishu-fanout／workpulse 等）；fcs 注释称「hub 单体」但 Hub 服务装配不在本仓可见 cmd，无法确认其能内挂 Go kbpoc provider＋审计缝。

张力：冻结设计假定 datad 为宿主且「不新起服务」，但 dw123 无 datad、平台走 Hub 方向、datad 二进制属 t18 期统一 API。落点须组长在「设计忠实／平台方向／不复活旧 datad」三者间定夺。

## 2. 落点提案（答问1）

### 甲（承办推荐）：dw123 独立 dingwei-datad systemd 单元，KB-scoped

- 进程形态：独立 systemd 单元（如 dingwei-datad-kb.service），运行**现行 main** cmd/dingwei-datad 二进制，KB-scoped（仅启用受权 KBProvider 面＋采集工作器；assignment 等非 KB 面不启用/不暴露）。这是冻结 §3 假定的既有宿主，只是 dw123 从未部署——**不是另起知识库进程**（datad 是既有统一 API 守护，KB 是其内一个 provider），亦非 t18 实例复活。
- 不复活旧 datad／不连旧地址：全新 dw123 部署，dw123 本地 PG／tokens／loopback 地址；不连 106.52.174.122，不复用 t18 配置/凭据。
- 服务身份：专用非 root 用户/组（建议 dwdatad:dwdatad，具体由 prodops 按 dw123 既有服务身份约定核定）；单元 NoNewPrivileges=true、ProtectSystem=strict、ReadWritePaths 仅 KB 目录与 PG socket。
- bare 镜像目录：/data/dingwei-kb-bare，属主＝datad 服务用户，模式 0700（私有）；sandbox 根＝该目录（见 §4 guard 泛化）。索引/审计目录同属主 0700，纳入既有清理。
- 读者面：datad loopback HTTP（127.0.0.1:8796 或 unix socket）受权 KBProvider；helper／Console 经同一受权读取面（loopback／既有反代，路由由 prodops 核），不各自绕过滤镜读索引目录（§3）。
- 依赖（B6/prodops， gated，本席不开通）：dw123 本地 PG 池＋DATAD_TOKENS_FILE（600）；凭据/DSN 由 prodops 按批准运行手册 provisioning。
- 代价：datad 是统一 API 二进制，KB-scoped 部署需确认非 KB 面可安全禁用；PG/tokens provisioning 是 B6 工作量。

### 乙（备选，需先确认）：挂现有 Hub 单体

- 最贴合「不新起服务」与 dw123 Hub 方向；但本仓 cmd 无 Hub 入口，无法确认 Hub 能内挂 Go kbpoc provider＋audit_datad 缝。若组长选乙，须先由 prodops/Hub owner 确认 Hub 进程形态、Go 装配点、服务身份与 HTTP 面，再定 KBProvider 面迁移（可能需补 Requirement，ctx 第 52 行）。本席不冒称 Hub 可挂。

### 丙（排除）：挂 fileservice

- 冻结 §10 明禁索引读取经文件服务中转 ⇒ fileservice 不得作 KB 读取面。排除。

承办推荐甲：唯一代码落地、设计忠实（§3 工作器在 datad 内、KBProvider 面不变）、可立即按现行 main 部署；「不复活旧 datad」以「全新 dw123 本地部署、不连 t18」满足。若组长判 datad 在 dw123 整体弃用，则转乙并先确认 Hub 宿主能力。

## 3. 冻结设计 datad／DATAD_KB_DIR 依赖逐条改写（答问2，按甲）

| 原坐标 | 原文要点 | 改写为新落点（甲） |
|---|---|---|
| 冻结 §3 | 采集/换代作 datad 内有界工作器；检索经既有 KBProvider 面 | dw123 dingwei-datad-kb 单元内有界工作器；检索经该单元受权 KBProvider 面（代码不变，部署位＝dw123） |
| 冻结 §3 | 不另起知识库进程 | 维持：datad 是既有宿主，KB 是其内 provider；dw123 首次部署该宿主，非新起 KB 进程 |
| 冻结 §15 PM-KB-01 | datad 内定时 ls-remote 探测，不新起服务 | dw123 datad 单元内定时探测（D-6 甲）；不新起 KB 服务 |
| 冻结 §12 C1 | 生产/预发是否运行 datad | 已核：dw123 无 datad（6b80509b）；落点＝新建 dw123 datad 单元（B6 部署，候批） |
| 冻结 §12 C2 | 是否设 DATAD_KB_DIR、目录件数 | 已核 N/A；DATAD_KB_DIR 维持 legacyKBEnv 恒 nil（B1）；镜像根改用新配置 KB_MIRROR_ROOT（指向 /data/dingwei-kb-bare），不复用 DATAD_KB_DIR |
| 冻结 §12 资源行 | datad 接手席／prodops 实测 | KB 承办席（qwen38mvb4）＋prodops；开发机实测已交（B2-PIN-LIST §6） |
| 冻结 §14 | 采集临时区/索引/审计容量有界纳入既有清理 | dw123 datad 单元 KB 目录（/data/dingwei-kb-bare 下 mirror/index/audit）有界，纳入既有清理＋㊿-补256 |
| impl design 35/42 | audit_datad.go 缝替换 datad void audit（server.go:120-130） | 缝不变，宿主＝dw123 datad 单元；B5 接返回错误审计 adapter |
| PLAN 54/106/111 | C1/C2/C5→prodops；镜像磁盘预算 datad 宿主 | 前置核已交（6b80509b）；预算落 dw123 /data（§5） |
| 设计所引 106.52.174.122 | datad 部署位 | 删除；dw123 loopback（127.0.0.1:8796 或 unix socket），不连旧地址 |

乙若中选：上表「datad 单元」逐条改「Hub 单体 KB 面」，KBProvider/audit 缝迁移另补 Requirement；本件不预写乙改写，候组长定。

## 4. sandbox guard 根泛化（/tmp→/data，候批，B2 产品改动）

PoC GitReader.privateWithin（internal/kbpoc/local_git.go）硬编 sandbox 必须在 /tmp 下（filepath.Rel("/tmp", sandbox)）。甲落点镜像在 /data/dingwei-kb-bare，非 /tmp ⇒ 须泛化可信根：
- 提案：ReaderConfig/MirrorConfig 增 TrustedRoot（由可信制备者/prodops 配置，非查询调用方），privateWithin 以 TrustedRoot 代 /tmp；**保留全部其余 guard**（0700、无 symlink、无 alternates/grafts/replace、config 白名单形状、EvalSymlinks 一致、路径有界）。默认 TrustedRoot=/tmp 保 PoC 兼容；生产置 /data/dingwei-kb-bare 的父可信根。
- 这是安全 guard 的**根泛化**（非放松），属产品改动＋可能需补 Requirement（ctx 52）。候组长核批后才改；裁定前 B2 机制件维持 /tmp sandbox（开发机测试已在 /tmp 下绿）。
- 备选（不改 guard）：镜像 sandbox 仍置 /tmp 下私有 0700 目录，/data/dingwei-kb-bare 仅作持久备份/非 sandbox。但 /tmp 受㊿-补256 100GB 下限约束且可能 tmpfs 易失，不推荐作生产镜像根。

## 5. 磁盘配额与告警阈（答问3，与 ㊿-补256 相容）

开发机实测（B2-PIN-LIST §6）：四 ref bare 镜像 98523 对象／237.24 MiB／du 239M；候选去重 2150 blob／≈19.72 MiB；制备峰值 RSS ~78 MB；ls-tree＋过滤 309 ms。

建议 KB 目录（/data/dingwei-kb-bare）配额：
- bare 镜像：实测 237 MiB；上限 1 GiB（含 ref 增长＋D-6 整代重建双缓冲 ~478 MiB 余量）。
- 索引/generation store：DefaultBudget MaxStoreBytes 512 MiB 为硬上限（沿用）；建议配额 512 MiB。
- 审计/日志：有界，建议 256 MiB（保留期按 D-4）。
- KB 目录总上限：2 GiB。告警阈：1.5 GiB 预警（飞书告警业主＋群发）、2 GiB fail-closed 停采集（不覆盖旧代、给坐标）。
- 与 ㊿-补256 相容：dw123 /data 可用 ~919 GB ≫ 100 GB 下限；KB 2 GiB 上限远低于下限触发量；KB 临时区用完即删、纳入既有清理。若 /data 可用 <100 GB，按 ㊿-补256 平台规则触发（KB 目录属可清候选，但冻结件/证据/在办不动）。
- 正式限额由 prodops 按本实测核定（资源请求，非自批）。

## 6. rulings ref 前进处理（答问4）

rulings 已从 a4ffbe04 前进到 f35619ce（㊿-补256）。处理：
- 首代仍按 D-2 已批 a4ffbe04 建（生效钉值不变，B2-PIN-LIST §1）。
- 首代建成后，D-6 整代换到**当时 tip**（探测时若为 f35619ce 则换 f35619ce，若再前进则换再前进值）；不混代。
- 机制已实现：collector.Sync 探测 tip 变化→mirror.Refresh 受信源刷新→RebuildRef 整代重建→原子发布；重建期旧代标 suspect，失败不覆盖旧代（fd93c4520，6 测试＋3 刀绿）。
- pin-list 首代钉值 a4ffbe04 不改写；D-6 前进以 collector seen-tip 账本记录，换代后命中携带新 commit（§3）。

## 7. 待组长核批项汇总

1. 落点甲／乙／丙裁定（承办推荐甲：dw123 独立 dingwei-datad-kb 单元，KB-scoped，现行 main、本地配置、不连 t18）。
2. 服务身份（用户/组）与读者面路由由 prodops 按 dw123 约定核定。
3. §4 sandbox guard 根泛化（/tmp→TrustedRoot）是否批准（产品改动＋可能补 Requirement）；或选 /tmp sandbox 备选。
4. §5 配额上限 2 GiB／预警 1.5 GiB 是否认可（prodops 核定正式限额）。
5. 若选乙，先确认 Hub 宿主能力再定 KBProvider 面迁移。

核批前：B2 机制件冻结 fd93c4520（/tmp sandbox），不改 guard/落点产品代码；本件仅设计增补。组长批后再派 prodops 按新落点复核。
