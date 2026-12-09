# Tasks

首片范围按 togpt60 复核 b3194642 收窄建议；冻结设计 a8db63c8。批次独立提交、可复核；B1～B3 有依赖。不并 main、不部署、不自验收。

- [x] T-01 切片计划与看图实测方案（SLICE-PLAN.md / VISION-TEST-PLAN.md）。 【证据：docs/design/feishu-image-slice1/SLICE-PLAN.md @ 2385e3d32】
- [x] T-02 B0 看图实测：Codex 0.173.0 app-server 3/3 真看图 PASS；Claude 本席登录态不可用，报组长指定测试席。 【证据：docs/design/feishu-image-slice1/evidence/vision-probe/VISION-PROBE.md @ 1d47bc821】
- [x] T-03 B1 校验核心 internal/inboundimage（typed 解析、PNG/JPEG ≥10px、清单绑定）＋3 刀。 【@ cb7ae9fd6】
- [x] T-04 B1 私有存储 internal/fileservice/feishu_media.go（服务认证、7天TTL、配额、无公共URL）＋4 刀。 【@ c7fa5add9】
- [x] T-05 B1 有界取图器 internal/feishu/resourcedownload.go（官方host、bot token、禁跳转、流式硬上限）＋4 刀。 【@ 51a3f5c95】
- [x] T-06 B1 绑定表 np_feishu_media_binding（PG 0125，pending→stored→dispatched、幂等、墓碑、恢复）＋4 刀＋PG strict 门。 【@ 658c69b5f / 5a4e1e2e6】
- [x] T-07 B1 入站派发接线（功能开关默认关、先存后绑再派发一次、安全拒绝矩阵＋发送者提示、四 text 硬门不动）＋刀 K1/K7/K8。 【证据：docs/design/feishu-image-slice1/evidence/wiring/REPORT.md】
- [x] T-08 B2 helper 协商 feishu_image_input_v1、16KiB 片传输（≤4 在途/每次1图）、逐片活目标重核、私有缓存 0700/0600、终态24h/绝对7天清理＋墓碑、meta 闭集登记、升级包禁入＋刀 K4/K5。 【证据：docs/design/feishu-image-slice1/evidence/b2-transport/REPORT.md】
- [x] T-09 B3 驱动 typed 输入（claudeDriver content blocks、codexDriver localImage）、版本化逻辑摘要、同 delivery 换图拒绝、读租约＋刀 K6/K7。 【证据：docs/design/feishu-image-slice1/evidence/b3-input/REPORT.md】
- [x] T-10 B4 全链路 fake-API 集成、全量浏览器双引擎、openspec strict、REPORT＋SHA256SUMS＋证据。（完整门 rc0 仍被 tenant-isolation-gate 阻断，待组长裁定；不自行改闸。） 【证据：docs/design/feishu-image-slice1/evidence/b4-integration/REPORT.md】
- [ ] T-11 【外部】独立复核、飞书 scope 只读取证、Claude 测试席、版本位分配、真飞书端到端（另单授权）。

## 交接记录

- 2026-12-03：B0 与 B1 前三批已交（tip 51a3f5c95）；绑定表批已交（tip 5a4e1e2e6，PG 0125）。迁移号 0125 按组长登记口径取下一可用。
- 2026-12-03：B1 入站派发接线批（m8 orchestrator＋fileservice 挂载/清理＋feishu ResourceToken＋workpulse 开关）。0125 同批加性补列 app_id/content_sha/manifest_json（未发布，ledger 计数仍 25）；ManifestSHA 改为对 canonical JSON 精确字节取 SHA（对齐设计 §4.1）；非回复原生消息 EventID 留空不伪造。接线刀 K1/K7/K8 红在业务断言、还原绿。
- 2026-12-04：B2 传输与缓存批。Hub：sessionClient.feishuImageInputV1 协商；routeToSession 经 ctx 描述符把精确 manifest 字节挂到持久投递信封 meta.feishu_media（旧 helper 改占位「该席位尚不支持图片」＋告知发送者）；feishu_media_chunk_request/response 新 meta 入 hub-meta-types 闭集并重生成 hub_meta.py（漂移闸 6/6 绿）；逐片按绑定＋活投递目标＋席位 active 重核，每连接单图 transfer。helper：feishu_media.py 私有缓存（0700/0600、终态24h/绝对7天、启动＋周期清理、墓碑）＋16KiB 片≤4在途取流＋SHA/尺寸/格式复核；recv_loop 在 no_mirror 前消费分片响应；package_release FORBIDDEN 增 feishu-media-private。helper 单测 15/15 绿；Hub 传输 PG strict 4 用例；刀 K4/K5。租户隔离闸仍为切片级待裁（B1 finding），不阻断 B2 定向门。
- 2026-12-04：B3 驱动 typed 输入批。helper：读租约（1800s，cleanup 跳过在租，终态四路释放）＋版本化逻辑摘要（纯文本不变）＋同 delivery 换图拒绝＋临期 300s 不开始新提交＋失败闭集占位；codexDriver localImage（缓存内 realpath＋读时 SHA/尺寸复核）、claudeDriver base64 image blocks（8MiB 帧预算先于 turn 状态）；适配器控制守卫（带图绝不走控制通道）＋media 仅 codex/claude 分支；app 派发前 shielded 等取流≤60s＋feishu_media_failed 告知。Hub：feishu_media_failed 入闭集＋handleFeishuMediaFailed（绑定/活目标/active 重核、notice 去重）。门：go build rc0；m8 TestFeishuMedia PG strict 7/7；helper 31＋15＋13 绿（漂移闸 6/6）；真 CLI codex 产品驱动路径 3/3 命中＋NOIMAGE 负对照（attempt1 一次 0→O 模型误读如实保留）；Claude 帧夹具＋组长 2.1.234 代测 PASS（本席无登录态如实报）。刀 K6a/K6b/K7 红在业务断言、还原绿。租户隔离闸仍待裁，完整门属 B4。
- 2026-12-04：B4 集成与交件批。新增跨阶段全链 helper 用例 3/3（fake Hub WS 分片→取流→私有缓存→适配器→真 codexDriver→fake CLI localImage；重放墓碑拒＋不开第二 turn；篡改片拒读→fetch_failed 如实占位＋告知）。门：go build rc0；m8 TestFeishuMedia PG strict 7/7；helper input 31＋media 15＋notice 13＋fullchain 3 绿；openspec strict rc0。全量浏览器 runner 92 腿：业务全绿；2 WebKit TLS 环境腿（http2_webkit rc3、view_startup_webkit rc1，本机 WebKit 无 TLS，Chromium 对应腿绿）＋2 缓存假红（contacts_panel 收尾 EACCES、mcp_zero_consent 空 GOMODCACHE）以真实缓存重跑证 rc0。完整门 run-build-tests／build.sh 四件仍被 tenant-isolation-gate rc1 阻断（fileservice/identity 乙组四项，待组长裁定，倾向 A，不自行改闸/植假标记）。不并 main、不部署、不改 VERSION。

## r72 结项清账交接（2026-12-06）

qwen38mvb4.zzc；r72 发布提交 5fec7fa5335bbe4102f62d6ae7b31f7502422e29，上一结项 c3423c47eb96ea5a8cce83d4105c3cddf7793b6c。完成：与上一结项逐任务比较，本变更为 r72 新增（上一结项 c3423c47 无此目录），逐任务按现 tasks 与不可变证据核对。阻塞/保留：仍未完成 T-11。B1～B6 已随 r72 发布（3ef678d7，togpt60 增量复核 PASS 95f09525）；T-11 为外部复合项：独立复核、scope 只读取证（prodops 9e98baf1）、Claude 看图（组长代测 PASS）、版本位（0.2.3.57）已具备，真飞书端到端业主验收未执行（现网开关默认关），保持未勾，待组长安排业主私聊测试图验收后回写。下一步：由原任务 owner 与组长按原交接补证后再勾；本次不归档，不以 r72 整体上线替代专项业务验收。

## r73 结项清账交接（2026-12-09）

qwen38mvb4.zzc；r73 发布提交 913cc1bef69e009391f74e288fa167d29e5f74aa，上一结项 80787f2dedbc8cae33e6ece9a673a65a193f09cd（r72）。完成：与上一结项逐任务比较，原 tasks 及证据坐标零漂移（上一结项 r72 80787f2de 以来），既有完成与失败读数不改写。阻塞/保留：仍未完成 T-11。B1～B6 已随 r72 发布（3ef678d7，togpt60 增量复核 PASS 95f09525）；T-11 真飞书端到端业主验收未执行（现网开关默认关），保持未勾，待组长安排业主私聊测试图验收后回写。第二片 fc4c9c28 归 r73.1 单独发。下一步：由原任务 owner 与组长按原交接补证后再勾；本次不归档，不以 r73 整体上线替代专项业务验收。
