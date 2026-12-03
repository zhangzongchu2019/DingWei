# S-FEISHU-IMAGE-SLICE1 切片计划（首片：业主私聊单图入站）

状态：计划件（第一步交付），未改产品。基线 main `1d5941bc690182d7c54250833e665229f9614cb5`（本文行号均指该提交）。
依据：派单 dw-dlv_f41bdf65c0c7ff493f1776df58230200；冻结设计 coder56solzzc/feishu-inbound-image-design-20261202 `a8db63c8`（docs/design/feishu-inbound-image/DESIGN.md）；togpt60 复核 PASS `b3194642`（含首片收窄建议）；rulings ㊿-补245（业主 P1、三工作日目标）、㊿-补255 `a4ffbe04`（D2～D4 按建议 A：PNG/JPEG、单张 5MiB、每条 4 位置/总 10MiB；平台 7 天/缓存终态 24h；部分失败照常派发并明确缺图）。
边界：不并 main、不部署、不读现网数据、不新开通凭据/scope（需要则先列请示）；迁移开写前向组长报号（已知下一可用 0125）。

## 1. 首片范围（按复核建议收窄）

只做一条路径：**业主飞书私聊（ChatPersonal、IngressFeishuWSAuthenticated）发来的单张 image 消息**（msg_type=image、content 仅一个合法 image_key），投递给**已验证可看图的席位**（Claude/Codex 驱动，看图实测见 VISION-TEST-PLAN.md；未验证席位类型安全拒绝）。

保留全部原约束：发送者→owner 绑定、成员 active、编组可达、显式目标/粘滞规则、目标身份冻结、ContentSHA（对归一化原始 content 的摘要不变）、各通道原有鉴权。新增 MediaManifestSHA 绑定 bot/app/tenant/sender、message/event ID、原摘要、有序 part 与校验后字节摘要。

限额（㊿-补255 A）：PNG/JPEG；单张 ≤5MiB；10≤宽高≤8192、总像素 ≤16Mi；先查头再完整解码；9×9/9×10/10×9 拒绝、10×10 合法。首片单图，4 位置/10MiB 总额作为清单校验上限一并实现（多图本身安全拒绝）。

保留期：平台私有资源 7 天；helper 缓存终态后 24h、绝对截止 7 天；墓碑覆盖原 delivery 去重窗口。

### 1.1 安全拒绝矩阵（首片一律明确提示，不静默丢失）

| 输入 | 首片行为 |
|---|---|
| 群聊图片、post（含单图 post）、多图、视频/sticker/合并转发 | 拒绝＋提示「请私聊发送单张 PNG/JPEG 图片」；不下载 |
| 非 PNG/JPEG（伪 MIME、SVG、WebP、HEIC、动画） | 拒绝＋格式提示；不信扩展名 |
| <10px、>5MiB、>16Mi 像素、截断/压缩炸弹 | 拒绝＋具体原因；绝不补大绕过 |
| 联系人/R9/FR1/规格澄清/回发地址通道 | **原 text 硬门原样不动**（r9_pm_reply.go:63、feishu_return_address.go:37、feishu_reply_route.go:102、spec_clarification_inbound.go:38），图片按原路径拒绝 |
| 未协商 feishu_image_input_v1 的旧 helper、PTY/tmux、未知 CLI、非视觉模型 | 占位「该席位尚不支持图片，请升级或发送文字说明」＋告知发送者；不送二进制 |
| 出站（send.py --image、回合出图） | 不在首片；现有出站行为零改动 |
| 功能开关未开 | 全路径维持基线行为（image 消息按现状处理），不提交新资源 |

功能开关默认关；仅经批准的测试席位名单可启用（配置项，首片不部署、不开现网）。

## 2. 基线锚点（main 1d5941bc 实核）

入站主链（业主私聊）：
- internal/feishu/feishu.go:348 OnP2MessageReceiveV1 → :445 messageFromEvent → :678 normalizeContent。image 消息 content 为 {"image_key":...}，现无类型化解析。
- internal/worker/schedule_worker.go:78 extractText(msg.Content) → :491 定义：对 image content 回退为原始 JSON 字符串（语义缺口，非 MessageType 硬门）。
- internal/m8/hub.go:1770 Dispatch（contact→copy→R9→clarification→L1 顺序）；feishu_sticky.go:162 dispatchFeishuSticky；hub.go:4492 routeToSession。
- 四个 text 硬门在其余通道（见 1.1），首片不动。

私有存储模式：internal/fileservice/clarification_image.go:15-95（服务认证窄 handler、私有 DB 字节、无 /f/、Hub 代理重核 ACL）；internal/clarificationimage/image.go:18-35（解码校验，旧下限 1px，不改旧契约，新策略独立包装）。

helper：contract.py:92 deliver(body)；unified_queue.py:20-32 QueuedCommand.text/envelope；driver_adapter.py:705-711 串行派发；claudeDriver.py:396-465（user 帧 content 仅 text block，:51-53 -p stream-json 双格式）；codexDriver.py:1286-1300（turn/start input 仅 text，clientUserMessageId）；app.py:650-756 有界文件 IPC（file_capability 冻结，不复用其下载语义）。

SDK：larksuite/oapi-sdk-go/v3@v3.9.7 service/im/v1/resource.go:1730-1745 MessageResource.Get 在返回 File 前已缓冲 RawBody ⇒ 必须专用有界 Transport/Body 或同 token 管理下的受限 HTTP 读取，在 SDK ReadAll 前截断；不改全局文字客户端。

## 3. 批次拆分与交付物

| 批 | 内容 | 交付物/门 |
|---|---|---|
| B0 看图实测 | 按 VISION-TEST-PLAN.md 用真 CLI 隔离实测 Claude/Codex 各一；不改产品 | VISION-PROBE 证据（版本/模型/图 SHA/尺寸/标记命中）；未过则报组长，不进入 B3 对应驱动 |
| B1 Hub 入站 | typed image 解析（仅 image_key 合法结构）；身份/ContentSHA 保留＋MediaManifest；有界下载（官方 GET resources、原 bot tenant token、禁跳转、流式硬上限）；校验管线（magic/MIME/完整解码/尺寸）；fileservice 新 purpose feishu_private_media（独立表/TTL 7 天/配额 256MiB tenant、1GiB 总）；Hub 绑定表（PG 迁移**报号后**开写，拟 0125，加性）；先存后绑再派发一次；安全拒绝矩阵＋发送者提示；孤儿资源 TTL 清理 | PG strict（m8/store/fileservice/identity＋cmd/workpulse）；刀 K1/K2/K3/K8；openspec 变更记录 |
| B2 传输与缓存 | helper hello 协商 feishu_image_input_v1；16KiB 片、≤4 在途、每次 1 图；片绑定 delivery/manifest/asset/偏移/会话代际，Hub 逐片重核授权；media 控制帧在 no_mirror 过滤前消费＋跨语言 meta 闭集登记；helper 私有缓存 0700/0600（cfg.state_dir 下）、终态 24h/绝对 7 天清理、启动清理、墓碑；升级包禁入 | helper 双 profile 定向门；刀 K4/K5；旧 helper 占位用例 |
| B3 驱动 typed 输入 | claudeDriver content 数组 text＋image(base64)；codexDriver input text＋localImage（path 仅 helper 私有缓存）；逻辑摘要版本化（文字＋图序/字节 SHA＋manifest），纯文本摘要不变；同 delivery 换图拒绝；同 turn 提交、busy/注入安全屏障保留；读租约覆盖模型读取、临期不开始新提交；占位文本按设计 §5.2 | 真 CLI 标记夹具（延迟读/临期）；刀 K6/K7；run-build-tests 整门 |
| B4 集成与交件 | 全链路 fake-API 集成（事件重放只一次、unknown 不重投、过期占位、撤权拒读拒投）；全量浏览器 runner 双引擎（首片无 Console 改动，跑既有套件证不回归）；openspec strict；REPORT＋SHA256SUMS＋证据 | 完整门 rc0（官方 Go 1.22.2 build.sh）；SOURCE/四件按组长届时指示 |

每批独立提交、可复核；B1～B3 有依赖（B2 依赖 B1 清单，B3 依赖 B2 缓存），B0 与 B1 可并行。

## 4. 撤修刀（红在业务断言）

K1 去 message/key 绑定（跨消息拼接 image_key）→ 未授权零取图红。
K2 去尺寸下限（9×9 放行）→ 写模型前校验红。
K3 去流式硬上限（超限 body 全缓冲）→ 限额红。
K4 去片级 delivery/manifest 绑定（邻席资源可读）→ 越权红。
K5 去提交点当前授权重查（撤权后仍投）→ 鉴权红。
K6 驱动帧删 image 输入但占位声称已提供 → 真 CLI 标记夹具红。
K7 unknown 自动新 ID 重投 → 幂等红。
K8 返回公共 URL 或日志记图片字节 → 私有性/日志红。

## 5. 工作量与风险

首片（B1～B4，单通道单图双驱动）估 **5～8 有效人日**；三工作日目标偏紧，主要风险：SDK 有界读取改造、跨库（Hub PG↔fileservice）非原子一致性、helper 控制帧闭集登记、真 CLI 验收环境。B0 若发现某驱动真 CLI 不支持原生图输入，该驱动降为占位＋报组长，不强行宣称看图。不含独立复核排队与审批等待。

## 6. 请示项（开写前/实施中需组长或 prodops）

1. **迁移报号**：Hub PG 绑定表拟用 0125（下一可用）；fileservice 元数据库新表按其自有迁移机制单独登记。开写前正式报号。
2. **飞书 scope**：下载需 im:message:readonly（设计 §2 官方 CLI 依据）。现网 UnifiedRobot/devplatform 实际 scope UNKNOWN，需 prodops 按设计 §2.2 只读取证；若需新申请 scope，由组长/业主批准，本席不自行开通。首片代码与 fake-API 测试不依赖现网 scope。
3. **看图实测凭据**：拟用本席宿主 is3 自有登录态（codex 0.173.0 app-server 与 claude 2.1.215）隔离实测，不读他席凭据；若 claude 登录态不可用，请组长指定一个 Claude 测试席协助。
4. **版本位**：本分支不改 VERSION；发布版本位由组长分配（设计 §11）。
5. **真飞书端到端**：不在首片交件内（需批准测试租户/应用与操作者，设计 §10）；首片以 fake-API＋真 CLI 夹具验收。

## 7. 交件口径

分支 qwen38mvb4/feishu-image-slice1-20261203（基 main 1d5941bc）；每批报 tip＋ls-remote 原行；最终交件含 SOURCE、门日志（run-build-tests、相关 PG strict、浏览器双引擎）、撤修刀证据、REPORT.md＋SHA256SUMS。复核另派。openspec 变更记录随 B1 建立（引用冻结设计 a8db63c8，范围收窄为首片）。
