# 知识库 PoC K1 开工骨架

源码基线 `bce1e1ee2eba1dfd9a003d5886ebab37a78f1956`。设计对齐与 K1～K4 判据见 `docs/design/KB-POC-KICKOFF-20261126.md`。

当前只有 `internal/kbpoc` 的纯路径候选过滤器、协议草案和测试，不包含 Git 子进程、采集器、索引、授权读取、Console、datad 接线或后台服务。**本骨架通过不等于 K1 或知识库一期完成。** `CheckPath=true` 只准许将来有界读取候选 blob，不能当内容安全、Meta/锚校验、用户授权或准许发布的结论。

- 只接四个精确逻辑 ref，其他 review 分支拒绝。常量是冻结设计的 Markdown 范围，评审仅三种精确 basename；任意深度 raw、隐藏路径段（含云凭据与 CLI 状态）、凭据/登录态/缓存路径以及非普通 Git 项拒绝。
- `docs/runbooks/**` 目前**不**隐式等同于冻结设计的根 `runbooks/**`；开工文档列为 D-K1-01 待组长确认，不能在适配器中自行放宽。`README`/`REPORT`/`MANIFEST` 的其它后缀和大小写不自动等价。
- 后续 Git reader 只能显式读隔离沙箱本机 bare 克隆。禁止 fetch/checkout/hooks/submodule、共享 alternates、外部 filter/textconv、真实 HOME、在线 helper IPC、Hub、对象存储或生产凭据。正文不在本次骨架中读取。
- 本目录无服务启动入口；只允许运行本地测试：`go test -count=1 ./internal/kbpoc ./internal/datad`，`python3 tools/kb-poc/test-policy-mutations.py`。普通用户、隔离 HOME、干净环境运行；七刀均须在各自业务断言红，恢复后绿。完整交件门另须 `scripts/run-build-tests.sh`。
- K1 的 Git reader、内容安全/Meta/锚、完整新代重建、资源测量尚未实现；K2 授权/审计和旧 KBProvider 适配未实现。不启动旧 datad query/ingest 作为演示捷径，不把 coordinator 当作全部文档读取权。
- r67 集成令到达即停止本任务；只停止本席测试子进程并保存 PID/状态，不停止在线服务。源码与证据只经 Git，未授权部署或上传。
