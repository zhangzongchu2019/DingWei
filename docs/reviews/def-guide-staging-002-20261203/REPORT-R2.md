# DEF-GUIDE-STAGING-002 R2 返工报告（回应 coder56 复审 FAIL，F-GS2-01）

- 承办：qwen38mvb4.zzc；返工令 dw-dlv_69c7f4c7b14bb97d3f4e81f9d278f551（期限 2026-12-04T06:00Z）；
  复审依据 review/coder56solzzc/def-guide-staging-002-20261203 tip 6718dbce0a372a2571a8105ff9101c717dc0f5ba。
- 分支 qwen38mvb4/def-guide-staging-002-20261203：冻结 0b67f7d18 之上只追加。
  R2 test 提交 **97aa96d34**（仅 tools/sessionhelper/tests/test_guide_staging.py 单方法）；报告＋证据提交为交件 tip。
- 产品代码零改动：driver_adapter.py 的 100ms settle join（_finish_settled_command）与夹具 2 秒界均未动；
  未补 FakeProc 假成功恢复、未禁用恢复、未靠重复抽绿。

## 一 F-GS2-01 回应：条件 settle 屏障（夹具层）

复审指出的窗口：admitted 事件只释放 flush，不保证原生 writer 已在产品 100ms join 宽限内返回。
R2 按复审建议的次序「受理已发生→释放 writer→writer 实际结束→允许上层 settle 继续」在夹具内实现：

1. **flush 两等待换序**：admitted.wait(2) 块在前、terminal_seen.wait(2) 块在后。
   writer 先停在受理事件上，受理后才进入测试的 terminal 信号等待。
2. **writer_waited 信号**：包装 admitted.wait（实例级，Event 无 __slots__），进入即 set writer_waited。
   该信号恰由刀 A 移除的调用点产生——刀 A 下永不 set。
3. **settle 屏障**：包装 adapter._finish_settled_command（实例级）：
   worker 存在 ∧ admitted 已 set ∧ writer_waited 已 set ⇒ 先 worker.wait(2) 再走原方法（原 100ms join 不变）。
   即「受理已释放 writer」后，settle 必须等 writer 真正结束才继续；产品宽限不再被竞态。
4. **受理延迟到 flush 入口**：包装 _admit_from_receipt，flush_entered（flush 入口 set）未 set 前返回 False。
   封死「writer 尚未进入 flush 即被受理→settle→finish」的 starvation 窗口：
   admitted.set ⇒ flush 已进入 ⇒ writer_waited 在 µs 级直線代码内 set。
   flush_entered 由 flush 入口产生，刀 A 不移除 ⇒ 刀 A 的受理时序与竞态链保持原样（见 §三）。

### terminal_seen 窗口分析（换序的必要性）

原序（terminal_seen 在前）下，settle 可在测试线程 set terminal_seen 之前到达 finish：
此时 writer 停在 terminal_seen.wait、writer_waited 未 set ⇒ 屏障跳过 ⇒ 仍赌测试线程 100ms 内被调度。
换序后 writer_waited 在受理之前即 set，屏障同时覆盖 terminal_seen 等待与返回路径两段。
残余理论窗口仅剩 flush_entered.set 与 writer_waited.set 之间的 µs 级直线代码被 OS 抢占且持续饥饿 >100ms；
以 20 连绿实证覆盖（§三），不宣称数学穷尽。

### 刀目标字节串兼容

- 刀 A 目标 `if not admitted.wait(2):`＋24 空格 raise 行：原样保留、全文件恰 1 处（换序只移动块，不改字节）。
- 刀 B 目标 20 空格 `admitted.set()`：原样保留、恰 1 处（新增代码无同缩进同名行）。
- 新刀 C（撤 settle 屏障）：删除 `if worker is not None and admitted.is_set() and writer_waited.is_set():`＋
  `worker.wait(2)` 两行（恰 1 处），包装退化为直通。脚本 probes/guide002-case-c.py。

## 二 无负载 sanity

- 单方法（case-v4 fixedplain，无负载）：OK。
- 全文件 tests.test_guide_staging：claude 25/25 OK、codex 25/25 OK（env -i、私有 HOME、SH_DRIVER 分别绑定）。

## 三 负载验收矩阵（自跑，coder56 controlled-final 同负载模式）

环境：venv 3.12.3（/tmp/qwen-defguide-venv）；本机允许 CPU 集合取 cpu=95（测试＋24 周期负载 5ms 计算/1ms 休眠）、
cpu2=94（40 自旋）；只 pin 自建子进程，不触他人 PID。每轮剥继承（env -i）、私有 HOME/TMPDIR、
WP_DB_PATH/WP_ADDR=127.0.0.1:0/WP_INTERNAL_ADDR、共享 PYTHONPYCACHEPREFIX、SH_DRIVER=codex（夹具内仍 profile=claude）。
20 秒启动超时不计业务红（本次 0 次超时）。business_red 判据与复审逐字相同：
AssertionError ∧（timed out waiting for adapter boundary ∨ GUIDE_CONSUMED_AFTER_NATIVE_ADMISSION）。
运行器 probes/run-matrix.py（不复用复审运行器对前序 LOAD-MATRIX 文件的等待）；原行 controlled/LOAD-MATRIX.json。

| 组 | 轮数 | 绿 | 业务红 | 红轮隔离链（FakeProc 缺 kill→quarantined） |
|---|---:|---:|---|---|
| baseplain（基 94652d322 原字节） | 19 | 18 | 第 19 轮红，首红即停 | 是 |
| **fixedplain（R2 修后原字节）** | **20** | **20** | **0（20 连绿）** | — |
| Aplain（还原 80ms） | 3 | 2 | 第 3 轮红 | 是 |
| Bplain（删受理信号） | 1 | 0 | 第 1 轮红 | 是 |
| Cplain（撤 settle 屏障，新刀） | 8 | 7 | 第 8 轮红 | 是 |

- 全部红均红在**原第二帧断言** timed out waiting for adapter boundary，且日志含
  AttributeError: FakeProc 缺 kill → FIFO dispatch quarantined——与复审 baseplain/fixedplain 红链逐字同型。
- 刀 A 的红仍是原 settle-join 竞态链（受理延迟门对 A 的受理时序无实质影响：flush_entered 在 write 后 µs 级 set，
  受理轮询 ≥20ms），不是夹具死锁伪红。
- 负载清理：all_own_load_children_stopped=true（finally 逐 PID terminate/kill，仅自建 64 个）。
- admission-before-return 覆盖：带钩子 fixed 模式同负载 5/5 rc0、before_deliver_return=true
  （order-hooked/ORDER-MATRIX.json；plain 组不装钩子，与复审口径一致）。

## 四 整门（干净提交树）

- scripts/run-build-tests.sh，SOURCE＝R2 test 提交 97aa96d34e74332357894e3113523f3b8f99f4ad
  （gate-status 仅未跟踪的本证据目录，无未提交产品改动）；2026-12-03T13:55:50Z→14:11:42Z。
- 环境：env -i 剥继承、官方 Go 1.22.2（/tmp/r65-official-toolchain）、全新私有 HOME、短 TMPDIR、
  GOTOOLCHAIN=local、GOPROXY=off、GOMODCACHE/GOCACHE 显式、PGTEST_BIN＝离线共享缓存包装器
  （-cache-root /home/is3/.embedded-postgres-go，18.3.0）、HUB_TEST_PG_STRICT=1、HUB_TEST_PG_SKIP_OK=0。
- 读数：**claude 1485（1473＋12）rc0、codex 1485（1473＋12）rc0**（inventory 109，双 profile 绑定自报一致）；
  27 个 Python 文件＋2 个 shell 文件全绿；尾行 BUILD_TESTS_OK helper_profiles=2 python=27 shell=2；**rc0，SKIP 0**。
- guide 边界格（B1 canonical 的具名红）在本修后整门双 profile 均绿；无既有观察项红
  （AdmissionDeadlineRace／default_rules 预算本格本轮未触发）。
- 原行：evidence/r2/gate-run-build-tests.log（含 rc=0 尾行）、gate-source.txt、gate-status.txt、
  gate-start.txt／gate-end.txt、gate-df-before.txt；运行脚本 probes/gate.sh。

## 五 边界与观察项

- 不部署、不触现网/预发、不动在线 helper；产品代码零改动；冻结前文（R1 REPORT.md 与证据）字节不改，
  SHA256SUMS 重算覆盖 R1＋R2 全部文件。
- O-DRC-BUDGET（default_rules 80ms 预算）不在本单范围，组长已登记；本整门若出现该格或 AdmissionDeadlineRace
  时序 flake，按既有观察项具名记录并单跑复核，不混入本件结论。
- 基工作树 /tmp/qwen-dg002-base＝94652d322（main 1d5941bc＋27efefd5 merge）；修后工作树 /home/is3/dw-defguide002。
