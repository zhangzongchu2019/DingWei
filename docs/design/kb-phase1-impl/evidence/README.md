# B0 门证据（2026-12-03，qwen38mvb4.zzc）

工作树 /home/is3/dw-kb-phase1，分支 qwen38mvb4/kb-phase1-20261203，基 merge 94652d322（main 1d5941bc＋DEF-GUIDE 27efefd5）。

## openspec strict（1.16.0 钉版）

命令：env -i PATH=/usr/local/bin:/usr/bin:/bin HOME=/tmp/qwen-kbp1-os TMPDIR=/tmp/qwen-kbp1-os TZ=UTC LANG=C.UTF-8 OPENSPEC_TELEMETRY=0 node /home/is3/.npm/_npx/2e6f94dbd680ce26/node_modules/.bin/openspec validate --all --strict --no-interactive

- baseline.log：加本 change 前 88 passed, 1 failed（唯一红为本 change 空目录，预期）。
- with-change.log：五件写齐后 **89 passed, 0 failed（89 items）**，RC=0。

## guide_staging 双 profile 抽跑

命令（每 profile）：env -i PATH=/tmp/qwen-defguide-venv/bin:/usr/local/bin:/usr/bin:/bin HOME=<私有> TMPDIR=<私有> TZ=UTC LANG=C.UTF-8 SH_DRIVER=<profile> PYTHONPYCACHEPREFIX=/tmp/qwen-kbp1-guide/pycache PYTHONPATH=<树>/tools/sessionhelper /tmp/qwen-defguide-venv/bin/python -m unittest discover -s tests -p test_guide_staging.py

- claude.log：Ran 25 tests，OK，RC=0。
- codex.log：Ran 25 tests，FAILED (failures=1)，RC=1；红格 test_claude_stream_json_user_frame_boundary_counts_zero_one_two，line 665 wait_for 2 秒超时；日志含「[delivery][ALERT] CLI recovery required; FIFO dispatch quarantined: AttributeError: 'FakeProc' object has no attribute 'kill'」。
- guide-codex-single-1..5.log：单格连跑 RC=1,0,0,0,1（3 绿 2 红）；loadavg 10.01→10.41。

## O-B0-1 机制验证（scratch，未入产品/未提交测试改动）

scratch 副本仅给 FakeProc 补 kill/terminate/wait（/tmp/qwen-kbp1-guide/scratch/test_guide_staging_killfix.py，不入 Git）：

- guide-codex-scratch-killfix-1..5.log：RC=1,1,0,0,0（仍 2 红）；红格日志变为「[delivery][RECOVERED] CLI transport replaced」＋「deliver id=dw-business-2 -> failed (result failed: success)」⇒ 恢复线程重建的替换驱动不带夹具钩子（_build_driver mock 仅构造期生效），补 kill 不充分。
- 结论：负载敏感夹具隔离缺口，非 FakeProc 单点；最小修复方向见 PLAN.md B0。

## 预存性证明（非并入回归）

- git diff 27efefd5 HEAD -- tools/sessionhelper/tests/test_guide_staging.py → 空（RC=0）。
- git diff c73fcac7 HEAD -- tools/sessionhelper/sessionhelper/ → 空（RC=0）。

## 环境

宿主 loadavg≈10（/proc/loadavg 10.01 9.99 10.22 → 10.41 10.07 10.24）；venv /tmp/qwen-defguide-venv Python 3.12.3；隔离 HOME/TMPDIR、env -i 剥继承变量、PYTHONPYCACHEPREFIX 防 __pycache__ 入树（git status 仅本交付目录）。
