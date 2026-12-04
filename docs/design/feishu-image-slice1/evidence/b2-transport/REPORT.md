# B2 传输与缓存批（transport + private cache）

状态：候选，待独立复核。基线 main 1d5941bc；本批接在 B1 接线批 a10883ca2 之上。不并 main、不部署、不改 VERSION、不新开通凭据/scope。功能开关默认关不变。

## 交付物

Hub（Go）：
- internal/m8/hub.go：sessionClient.feishuImageInputV1；handleSessionCapability 解析 feishu_image_input_v1；入站链在 handleSpecGrantRequest 后挂 handleFeishuMediaChunkRequest；routeToSession 可靠分支调 attachFeishuMediaDescriptor；Hub.feishuMediaTransfers map（New() 初始化，过 TestNewInitializesEveryHubMap）。
- internal/m8/feishu_media_transport.go：ctx 描述符 feishuMediaDescriptor 经同步派发链把精确 manifest 字节挂到持久投递信封 meta.feishu_media（sessionClientEnvelope 保留该 key）；协商席得描述符，旧 helper 改占位「该席位尚不支持图片，请升级或发送文字说明」＋feishuImageDispatch 告知发送者。分片响应逐片重核：绑定 state=dispatched＋delivery/manifest/asset 匹配＋未过期＋活投递目标 KeyID/SessionName 等于本连接＋席位 active；每连接单图 transfer（keyID/session/connSeq），末片释放。16KiB 片、base64、no_mirror/system 控制帧。
- internal/identity/feishu_inbound_media.go：MediaBindingByDelivery 只读查绑定（fail-closed）。
- internal/model/model.go：hub-meta-types 闭集增 feishu_media_chunk_request/response；重生成 tools/sessionhelper/sessionhelper/hub_meta.py（漂移闸 HubMetaSameSourceTest 6/6 绿）。

helper（Python）：
- tools/sessionhelper/sessionhelper/feishu_media.py：FeishuMediaCache（cfg.state_dir/feishu-media-private，dir 0700/file 0600，原子写、终态24h/绝对7天清理、启动＋周期清理、墓碑覆盖去重窗）；FeishuMediaClient（16KiB 片、asyncio.Semaphore(4) ≤4 在途、每次1图；manifest_sha 对精确字节复算、逐片 delivery/manifest/asset/offset 绑定核、 assembled SHA/size 核、PNG/JPEG magic＋尺寸＋≥10px/≤16Mi 像素复核；墓碑拒重取）。
- app.py：session_capabilities 声明 feishu_image_input_v1（driver 模式）；recv_loop 在 no_mirror 过滤前消费分片响应；accept_delivery 对 meta.feishu_media 起异步取流（不阻塞投递 ack）；_run_once 启动清理＋feishu_media_cleanup_loop 周期清理。
- package_release.py：FORBIDDEN 增 feishu-media-private 段（升级包禁入）。

## 门（官方 Go 1.22.2，PG strict，剥继承变量、隔离 HOME、短 TMPDIR、-p 1）

| 门 | 结果 |
|---|---|
| go build ./internal/... | rc0 |
| Hub 传输 PG strict（TestFeishuMediaChunk HappyPath/ForeignBindingRefused/RevokedTargetRefused/CapabilityRequired） | 4/4 ok rc0（hub-transport-pgstrict.log，64.462s） |
| helper 定向（test_feishu_media 15＋test_hub_notice_no_inject 13，venv pexpect/websockets） | 28/28 OK（helper-targeted.log） |
| meta 闭集漂移闸 HubMetaSameSourceTest | 6/6 OK |

环境说明：系统 python3 缺 pexpect，helper 全套件须用带依赖 venv（/tmp/qwen-defguide-venv）；本批定向门用该 venv 跑绿。run-build-tests 整门仍被 tenant-isolation-gate 阻断（B1 切片级待裁 finding，需组长/乙域裁定），非本批功能问题；本批不触产品租户 enforcement。

## 撤修刀（红在业务断言，还原绿）

| 刀 | 撤掉的守卫 | 必红业务断言 | 还原 |
|---|---|---|---|
| K4 | 分片请求 manifest_sha 与绑定核（binding.ManifestSHA != manifestSHA） | MEDIA_CHUNK_FOREIGN_MANIFEST_NOT_REFUSED（跨消息拼接放行） | ok rc0 |
| K5 | 逐片活投递目标重核（GetSessionDelivery KeyID/SessionName 块） | MEDIA_CHUNK_REVOKED_TARGET_NOT_REFUSED（撤权/换目标仍投） | ok rc0 |

原始日志 knives-K4-K5.log：K4_red=True K5_red=True restore_green=True。helper 侧另有 chunk_binding_mismatch / asset_integrity_mismatch / manifest_sha_mismatch / tombstoned_delivery_refused 负测（test_feishu_media）。

## 设计取舍（供复核）

- 会话代际绑定由 Hub 侧每连接 transfer key（含 connSeq）＋逐片活目标重核保证，不要求 helper 回传 connSeq（重连/补发自然隔离）；描述符随持久投递信封走，补发自动携带。
- 终态计时：B2 取流成功即 mark_terminal 起 24h 钟；B3 读租约覆盖真实模型读取、临期不开始新提交（本批不含驱动消费）。
- 旧 helper/未协商：占位改「尚不支持」＋告知发送者，绝不送二进制或谎称已提供。

## 非目标/待外部

B3 驱动 typed 输入（Codex localImage 已 B0 验证；Claude 待测试席）、B4 全链路＋浏览器双引擎＋完整门。租户隔离闸裁定、飞书 scope 取证、版本位、真飞书端到端仍待组长/外部。
