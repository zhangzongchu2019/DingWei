# S-FEISHU-ADDR-B 第一阶段交件

状态：DESIGN_CHECKPOINT_READY，待组长核定；不是B实现/上线PASS。需求依据㊿-补173；基r64c交件5c64fdb5a602bef8fd6b9e1af605bedf5c3c43c7。review分支 `review/coder56solzzc/feishu-addr-b-checkpoint-20261125`；组长核过前不建产品实现、不改C分支、不升helper、不抬版本/不占迁移号、不推main、不触现网。

## 核对点

- DESIGN.md：可选协议external_send_receipt_v1、稳定sender/owner/source三元键、单次API栅栏、FR1双库组合、重认证查询、CLI状态、兼容矩阵与回退。
- HOOKS.md＋raw/SOURCE-ANCHORS.json：14件精确blob/SHA与行号，现有通用出口重试/重启恢复、旧fence固定五列与CLI成功白名单等必改面。
- SCHEMA-DRAFT.md：应用SQLite候选号0085（未占号）；现有0083/0084、PG0118/0119已重核，B不加PG迁移。helper用旁表保留旧五值INSERT，迁移/回退/容量计划齐。
- SLO-FAULT-PLAN.md：区分正常运行和条件故障分母；API成功后commit前强制kill可100% unknown，如实报告，不冒称任意故障下都≤1‰。B尚未实现，窗口时长和新故障比例均为待测。
- ACCEPTANCE.md与openspec-draft：FRB-001～010、正式正反用例/撤修刀/门/具名SKIP/删除面；实现任务未勾。草案只在docs，另用临时OpenSpec项目strict核，不作为已生效产品规格。

## 实跑门（本次设计阶段）

| 门 | 读数 |
|---|---|
| 完整scripts/run-build-tests.sh | rc0；UID1001，隔离HOME、env allowlist、lock venv、PG strict=1/skip_ok=0；595.416s。claude/codex各1344/1344，inventory99；Python27文件、shell2，BUILD_TESTS_OK。原始完整日志gzip及JSON在raw。 |
| 本树OpenSpec1.16.0 --all --strict | 66/0，rc0；只docs故未增加本树活动变更。 |
| 草案独立临时项目strict | 1/0，rc0（external-send-result-b）。 |
| 本检查点check_coords | 4/0缺；精确裁定＋14件源码额外15/0缺。 |
| 继承canonical check_coords | 377/0缺，rc0。 |
| 范围/packet VERIFY | 产品与helper/版本/真实migrations零差异；10条requirement、SHA全核，命令见VERIFY.py。 |

新B的八包/浏览器双引擎/迁移/故障刀/真实3.10读数尚不存在，均是实施门计划，不能用本次旧源码全门冒称B通过。真实飞书FB-B-LIVE-01/02/03及三席升级具名SKIP=尚无授权窗口；设计阶段不执行。r64c原全门可按固定源读取，未修改其制品或交件。

## 请核定的具体事项

D-B01：B必改helper，而C刚设的TestHubOnlyHelperProductBlobsUnchanged要求434原字节；建议单独调整成不可变C锚审计＋B明确路径/lock/生命周期负测，禁止环境跳过。本件未改门。

D-B02：1‰门用API真实成功K作分母，分别报响应丢失和成功返回后落盘前unknown；条件强制故障单独报，不混稀释。正常至少10000样本＋上置信界，窗口p50/p95/p99/max实测后才可判达标；现网SLO仍需授权观察。

D-B03：30天详细结果保留、永久防重tombstone与容量/限流、原生稳定凭据域才启能力、复用可信bot/app/tenant/epoch配置。均是本检查点的建议，请组长核定。

B实现＋自测/完整门预计4～6人日，独立复核返工另1～1.5；较旧2.5～4人日增加持久物理发送栅栏、FR1双库补证与旧Hub回退隔离。实现期限待核对点批准后重估，不提前承诺未测的unknown比例。
