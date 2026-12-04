# Tasks

首片范围按 togpt60 复核 b3194642 收窄建议；冻结设计 a8db63c8。批次独立提交、可复核；B1～B3 有依赖。不并 main、不部署、不自验收。

- [x] T-01 切片计划与看图实测方案（SLICE-PLAN.md / VISION-TEST-PLAN.md）。 【证据：docs/design/feishu-image-slice1/SLICE-PLAN.md @ 2385e3d32】
- [x] T-02 B0 看图实测：Codex 0.173.0 app-server 3/3 真看图 PASS；Claude 本席登录态不可用，报组长指定测试席。 【证据：docs/design/feishu-image-slice1/evidence/vision-probe/VISION-PROBE.md @ 1d47bc821】
- [x] T-03 B1 校验核心 internal/inboundimage（typed 解析、PNG/JPEG ≥10px、清单绑定）＋3 刀。 【@ cb7ae9fd6】
- [x] T-04 B1 私有存储 internal/fileservice/feishu_media.go（服务认证、7天TTL、配额、无公共URL）＋4 刀。 【@ c7fa5add9】
- [x] T-05 B1 有界取图器 internal/feishu/resourcedownload.go（官方host、bot token、禁跳转、流式硬上限）＋4 刀。 【@ 51a3f5c95】
- [x] T-06 B1 绑定表 np_feishu_media_binding（PG 0125，pending→stored→dispatched、幂等、墓碑、恢复）＋4 刀＋PG strict 门。 【@ 658c69b5f / 5a4e1e2e6】
- [x] T-07 B1 入站派发接线（功能开关默认关、先存后绑再派发一次、安全拒绝矩阵＋发送者提示、四 text 硬门不动）＋刀 K1/K7/K8。 【证据：docs/design/feishu-image-slice1/evidence/wiring/REPORT.md】
- [ ] T-08 B2 helper 协商 feishu_image_input_v1、16KiB 片传输、私有缓存 0700/0600、终态24h/绝对7天清理、meta 闭集登记＋刀 K4/K5。
- [ ] T-09 B3 驱动 typed 输入（claudeDriver content blocks、codexDriver localImage）、版本化逻辑摘要、同 delivery 换图拒绝、读租约＋刀 K6/K7。
- [ ] T-10 B4 全链路 fake-API 集成、全量浏览器双引擎、openspec strict、REPORT＋SHA256SUMS＋证据；完整门 rc0。
- [ ] T-11 【外部】独立复核、飞书 scope 只读取证、Claude 测试席、版本位分配、真飞书端到端（另单授权）。

## 交接记录

- 2026-12-03：B0 与 B1 前三批已交（tip 51a3f5c95）；绑定表批已交（tip 5a4e1e2e6，PG 0125）。迁移号 0125 按组长登记口径取下一可用。
- 2026-12-03：B1 入站派发接线批（m8 orchestrator＋fileservice 挂载/清理＋feishu ResourceToken＋workpulse 开关）。0125 同批加性补列 app_id/content_sha/manifest_json（未发布，ledger 计数仍 25）；ManifestSHA 改为对 canonical JSON 精确字节取 SHA（对齐设计 §4.1）；非回复原生消息 EventID 留空不伪造。接线刀 K1/K7/K8 红在业务断言、还原绿。
