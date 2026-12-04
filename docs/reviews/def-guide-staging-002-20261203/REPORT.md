# DEF-GUIDE-STAGING-002 实施报告（test-only 夹具修复）

- 承办：qwen38mvb4.zzc；复核：coder56solzzc（组长另派）。
- 授权与来源：S-KB-PHASE1 实施计划核准信（rulings ㊿-补251，tip 4a6fffc8）内派单；
  计划 O-B0-1 升级为独立单 DEF-GUIDE-STAGING-002。期限 2026-12-04T06:00Z。
  要求：r71 集成前必须合入，不得作为已知红保留。
- 分支：qwen38mvb4/def-guide-staging-002-20261203；
  基 94652d322（＝main 1d5941bc6 ＋ DEF-GUIDE-001 修复 27efefd5 的 merge，两祖先均已核）。
- 改动面：仅 tools/sessionhelper/tests/test_guide_staging.py 单方法
  test_claude_stream_json_user_frame_boundary_counts_zero_one_two（＋16／−4）。
  产品代码、其余测试、VERSION、迁移、openspec 均零改动。

## 一 定因（夹具时序假设与产品宽限期的竞态，非产品缺陷）

链条（坐标为基 94652d322 上的行号）：

1. DEF-GUIDE-001 引入的夹具 FakeStdin.flush 在第一帧 terminal_seen 之后，用
   threading.Event().wait(0.08) 固定把原生 writer 钉住 80ms（旧 test_guide_staging.py:630-637），
   意图是覆盖「admission 先于 deliver() 返回」的加载序。
2. 产品 _finish_settled_command（sessionhelper/driver_adapter.py:873-878）在 deliver()
   返回后只给交付 worker 100ms 宽限：worker.wait(.1)。
3. 高负载下 80ms 固定持留 ＋ 调度抖动可超过 100ms ⇒ worker 未在宽限内返回 ⇒
   产品按设计走 _recover_transport（driver_adapter.py:780-844）。
4. 恢复路径经 _build_driver 重建驱动并 abort 旧传输；夹具的 FakeProc 没有 kill 方法 ⇒
   AttributeError ⇒ ALERT「FIFO dispatch quarantined」（driver_adapter.py:841）。
5. FIFO 被隔离后第二帧永不写入 ⇒ 夹具 wait_for（test_guide_staging.py:369-375，2 秒）
   超时，红在业务断言 timed out waiting for adapter boundary。

结论：产品的 100ms 宽限与恢复语义正确且保持不变；错在夹具用「固定 80ms ＜ 100ms」
这一时序假设去钉触发窗口，负载下假设不成立。与 DEF-GUIDE-001（profile 错配）是不同缺陷：
001 修的是 codex 账本查询错配，002 修的是 001 修复引入的固定持留与宽限期竞态。

## 二 修法（事件驱动钉住触发窗口）

- 方法开头新增 admitted = threading.Event()。
- flush 的固定 80ms 持留改为 if not admitted.wait(2): raise AssertionError(...)：
  writer 钉住到「适配器已受理本回合」这一真实事件为止，超时显式失败。
- make_driver_helper 之后包装 adapter._admit_from_receipt：受理成功（返回 True）即
  admitted.set()。writer 在受理后立即返回，任何负载下都落在产品 100ms 宽限内。
- 原意图「admission 先于 deliver() 返回」的覆盖不丢：由事件精确钉住，强于原 80ms 近似；
  2 秒界与其余断言全部不变。

## 三 验证读数（证据见 evidence/，SHA256SUMS 在报告目录）

统一环境：env -i 剥继承变量（含 SH_／DINGWEI_）、私有 HOME、短 TMPDIR、
隔离 venv（Python 3.12.3，/tmp/qwen-defguide-venv）、PYTHONPYCACHEPREFIX 防树内 __pycache__；
负载由 loadgen.py 自旋进程制造（64 个，loadavg≈52；脚本只杀自生 PID）。
单例运行环境 SH_DRIVER=codex，夹具按 001 修复显式绑定 claude 原生 profile——
即原始错配场景的回归口径。

1. 复现（未修，基字节同一：test_guide_staging.py sha256 6f1562aa…，与 94652d322 blob 一致）：
   30 次 9 红（run-1/3/4/5/8/9/10/13/15），全部红在 timed out waiting for adapter boundary，
   日志含 ALERT FakeProc.kill AttributeError 恢复链。evidence/orig-red-30/、verify-summary.log。
2. 修后同负载：20 次 0 红。evidence/fix-green-20/。
3. 全套件 guide_staging 双 profile（负载下）：codex 25/25 OK、claude 25/25 OK。
   首轮 evidence/full-suite-codex.log、full-suite-claude.log；整门后按记录脚本复跑
   （full-suite-runner.sh，48 自旋进程，起始 loadavg 13.4 爬升中）再证双绿：
   full-suite-rerun-codex.log、full-suite-rerun-claude.log、full-suite-rerun-summary.log。
4. 撤修刀（evidence/mutation/，mutation-summary.log）：
   - 刀 A：把事件钉住还原为固定 80ms 持留（其余保留）⇒ 12 次 6 红；
   - 刀 B：删去 admitted.set() 信号（保留事件等待）⇒ 12 次 12 红；
   两刀均红在业务断言（frames==2 的边界等待超时），证明修复因果成立。
5. 整门 run-build-tests.sh（干净环境同上）：见下节「整门读数」。

## 四 整门读数与无关时序 flake 的处置

整门入口：scripts/run-build-tests.sh（env -i 剥继承变量、私有 HOME、脚本自建短 TMPDIR、
隔离 venv Python 3.12.3）。helper 双 profile 各 1485 例（1473＋12），inventory 109 件。

- 第 1 轮（evidence/flake-context/gate-attempt1.log）：两 profile 各 1 红，均不在 guide_staging：
  - claude：test_dispatch_lifecycle.AdmissionDeadlineRaceTest.test_admission_committed_before_deadline_wins
    失败（phases 得 admission_unknown）——截止竞态时序件；
  - codex：test_default_rules_client.DefaultRulesClientTests.test_monitor_update_only_reports_pending_without_native_or_cache_install
    报 RulesError no_cache——该夹具 acquire 预算仅 0.08 秒，负载下超时走 no_cache。
- 判定为与本改无关的预存时序 flake，依据：
  1. 本分支相对基 94652d322 只改 test_guide_staging.py 单方法，两个失败文件字节未动；
  2. 两失败件单独复跑：admission 双 profile 各 5 次 0 红；default_rules_client
     claude 10 次 1 红、codex 10 次 0 红（红即 no_cache 超时路径），均为负载敏感时序窗，
     与 guide_staging 无调用或状态交集（evidence/flake-context/admission-single-*.log、drc-*.log）。
- 第 2 轮整门（evidence/gate-attempt2-full.log）：全绿。
  - HELPER_GATE_RESULT claude：actual=expected=1485（1473＋12），files=109，rc=0；
  - HELPER_GATE_RESULT codex：actual=expected=1485（1473＋12），files=109，rc=0；
  - 尾行 BUILD_TESTS_OK helper_profiles=2 python=27 shell=2；
  - SKIP：0（无具名跳过）。
  第 1 轮两红按上述依据判为无关时序 flake，第 2 轮同环境全绿佐证；两失败件未做任何改动。

## 五 边界与纪律

- 未动产品代码、未动他人分支、未部署、未触 helper 运行目录。
- 负载进程全部为本次自生并按 PID 清理；运行残留仅 /tmp 下本次目录。
- .log 证据受 .gitignore 影响，按 git add -f 入库。
