# S-DELIVERY-BACKLOG-P2D — P2d-b 持久撤回检查点

- 实施 request_id：`k31t2075-delivery-backlog-p2d-b-checkpoint-20261205-01`
- 分支：`k31t2075/delivery-backlog-p2d-20261204`
- 产品／OpenSpec SOURCE：`5c68b1491f75c73da0bb5714e8875de6e89c4b56`
- 前片 SOURCE：`ad42ac66d29dfe4e6cda1b218bbac47be2615026`
- 本检查点只交 P2d-b。Console 统一呈现、旧／新入口差异表、L04／P2f 合同草案和全量浏览器总门归 P2d-c；未实现 `dw-ext_`，未并 main、未部署、未升版本位。

## 实现范围

1. Hub 本地 queued／capability_pending 撤回与 Claim 同事务竞争；sent／delivered 先落持久 `withdrawing`，不向发送 worker 重新排队。目标 helper 必须以版本化能力、原 nonce、不可变目标和当前连接代际证明本地持久取消，Hub 才落 `withdrawn`。
2. helper 在同一 SQLite 锁／事务内检查 state、dispatch intent、submission／admission 证据并取消。旧 View cancel 仍只接受原 received 合同；新 withdraw 可在 processing 但尚未 dispatch 时竞争，二者不共用成功证明。
3. ACK 丢失或断线后以原 nonce 续办；迟到的旧连接、错误 nonce、未协商能力和普通生命周期 ACK 均不能结算。目标明确不可撤时落 `admission_unknown`，不伪称成功、不复活投递。
4. 旧 helper 初次 sent／delivered 撤回返回 `upgrade_required` 且原状态不变；目标离线返回 unknown。send.py `--withdraw` 只收内部 delivery_id，不写 caller 发送 journal、不生成新 request_id／正文、不自动重发。
5. 自审追加两条 fencing：旧式 permanent-dead 更新不得覆盖 withdrawing；持有被替换连接的延迟续办须转交当前可用 helper，避免撤回意图滞留。

## SQLite 0086 登记与兼容

登记号：SQLite `0086_delivery_withdraw.sql`；PG 未新增，下一可用号不变。DDL 原文：

```sql
ALTER TABLE session_delivery ADD COLUMN withdraw_nonce TEXT;
ALTER TABLE session_delivery ADD COLUMN withdraw_from_state TEXT;
ALTER TABLE session_delivery ADD COLUMN withdraw_requested_at TEXT;
ALTER TABLE session_delivery ADD COLUMN withdraw_target_agent_id TEXT;
ALTER TABLE session_delivery ADD COLUMN withdraw_connection_seq INTEGER;

CREATE INDEX idx_session_delivery_withdrawing
 ON session_delivery(key_id,session_name,state,withdraw_connection_seq)
 WHERE state='withdrawing';
```

- 只加五个 nullable 列与一个部分索引，不改旧列语义、不删对象；旧行五列均为 NULL，不借 `last_error` 保存撤回意图。
- 既有 processed／dead／cancelled／admission_unknown／failed／legacy_received 不回填、不复活；迁移账本与集成清单断言已更新为 0086。
- 测试用 0086 前的 24 列显式 projection 扫描全部新旧行，证明旧 Hub 的读投影无需新增列。此处只声明旧 Hub **读新库**兼容，不声明新旧 Hub 同时写同一库。
- helper 旧库仅加 nullable `withdraw_nonce`；旧 cancelled 行保持 NULL，不能被新协议冒充为新撤回成功。

## 专项测试与撤修刀

- store：状态矩阵、Claim 竞争、nonce／目标／连接 fence、续办与 abort、普通 ACK 与旧式 dead 不得覆盖、迁移账本和旧显式列读取。
- Hub：queued 本地胜利、sent 须 helper 证明、旧 helper 拒撤、重连续办、迟到 ACK、真实认证 WS 往返；重连用旧 client 发起续办并断言持久连接代际推进到当前 client。
- helper：接收与 processing-pre-dispatch 原子取消、dispatch／submission／admission／终态拒绝、真实线程竞争、持久 nonce、旧库升级、旧 cancel 合同不变。
- CLI／IPC：结果闭集、rc0／1／2、upgrade 提示、伪造或不一致结果转 unknown、断线不确定且不 replay。

九把撤修刀均在独立 detached worktree 执行，要求非零退出且原文含指定业务断言；`evidence/mutations/results.json` 汇总：

| 刀 | 业务断言 |
| --- | --- |
| K1 Claim 纳入 withdrawn／withdrawing | `WITHDRAWN_CLAIMED` |
| K2 helper 仅允许 received 撤回 | `P2D_PROCESSING_PREDISPATCH` |
| K3 Confirm 忽略连接代际 | `STALE_CONNECTION_CONFIRMED` |
| K4 Confirm 忽略 nonce | `WRONG_NONCE_CONFIRMED` |
| K5 绕过旧 helper 能力检查 | `P2D_OLD_HELPER_CAPABILITY` |
| K6 Resume 允许连接代际回退 | `RESUME_REGRESS_FENCE` |
| K7 生命周期 ACK 绕过 withdrawing 转换拒绝 | `WITHDRAWING_LATE_ACK` |
| K8 旧式 dead 覆盖 withdrawing | `WITHDRAWING_LEGACY_DEAD` |
| K9 旧连接续办不转交当前 helper | `P2D_STALE_RESUME_DID_NOT_HANDOFF` |

## 门读数

| 门 | 结果 | 证据 |
| --- | --- | --- |
| helper `test_delivery_withdraw.py`＋main-guard 静态格 | 15 tests，OK，rc0 | `evidence/gates/p2db-helper-withdraw-final.*` |
| Hub 撤回定向（含真实认证 WS） | rc0 | `evidence/gates/p2db-m8-targeted.*` |
| store／m8 撤回与旧 View cancel 定向 `-race -count=3` | 两包 rc0；store 408.446s、m8 233.319s | `evidence/gates/p2db-targeted-race-count3.*` |
| store 整包 PG strict，清洁 env、真实短 TMPDIR、`-p 1` | rc0；顶层 485 PASS／0 FAIL／5 SKIP；含子测试 790 PASS／0 FAIL／5 SKIP | `evidence/gates/p2db-pg-strict-store-final.*` |
| m8 整包 PG strict，清洁 env、真实短 TMPDIR、`-p 1` | rc0；顶层 1123 PASS／0 FAIL／27 SKIP；含子测试 1916 PASS／0 FAIL／47 SKIP | `evidence/gates/p2db-pg-strict-m8-final.*` |
| 九把撤修刀 | 9／9 有效，均 rc1 且红在具名业务断言 | `evidence/gates/p2db-mutations-driver.*`、`evidence/mutations/` |
| OpenSpec `--all --strict` | 93 passed／0 failed，rc0 | `evidence/gates/p2db-openspec-all-strict-final.*` |
| `scripts/run-build-tests.sh` | rc0；`BUILD_TESTS_OK helper_profiles=2 python=27 shell=2`；两个 helper profile 各 1518／1518 | `evidence/gates/p2db-run-build-tests-final2.*` |

完整 SKIP 名单由 `evidence/gates/summarize_go_test_json.py` 从原始 JSON 生成，不用省略子测试的计数冒充整包。

## 边界与后续

- T-06／T-07／T-08 已按本检查点证据勾选；T-09～T-11 不在本片完成。
- P2d-c 仍需统一 Console 呈现并列旧 View cancel 与新 withdraw 差异表；L04／P2f 只交合同草案。
- 跑门前后 df 原文见各门日志；当前 `/`、`/tmp`、`/data` 可用空间均高于 100GB。

### build 门环境读数

首轮 `p2db-run-build-tests.*` 使用系统 `/usr/bin/python3`，因该解释器没有既有 `websockets` 依赖，六个既有集成测试模块未被收集，helper discovery rc1；没有进入业务用例。最终门改用前片同一 `/opt/dingwei/sessionhelper-venv/bin` PATH，原文与最终读数分别保存，不把环境失败算产品红或 PASS。

### SOURCE 与门对应

PG strict 与 Go race 原始日志在 `f0e55a233` 启动；随后第一笔增量是把 `test_delivery_withdraw.py` 的 main guard 移到文件末尾。`p2db-go-zero-diff-after-main-guard.log` 证明该增量只有这一个 Python 测试文件、`internal` 与 Go 模块零差，因此 Go 门仍对应同一产品对象。helper 定向与九把刀在 `b2e93aa6c` 重跑；随后唯一增量是部署入口测试的 109→110 清单钉值，最终 build 在新 SOURCE `5c68b1491` 重跑。

首轮完整 venv build 另有一次 claude `test_denial_during_validated_install_blocks_activation` 的 2 秒夹具等待超时。相同环境下候选定向 3/3 绿，P2d-a 基线 3 次中 2 次同样红，原文见 `p2db-default-rules-attribution.log`；不归本件产品回归，最终 build 读数仍单独按 rc 记录。

第二轮完整 build（`p2db-run-build-tests-final.*`）两个 helper profile 均 rc0、各 1518/1518，但部署入口合同仍钉 109 文件而 rc1。已将合同更新为本件 110 文件；`p2db-inventory-contract-final.*` 的清单合同与 main-guard 共 3 项 rc0，最终完整门见 `p2db-run-build-tests-final2.*`。
