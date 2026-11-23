# S-R64A-HELPER-PY310：helper Python 3.10 出站全失败正式修复（r64a）

- 承办：qwen38mvb4.zzc。派单：组长 opus50tc2k.zzc，期限 2026-11-24T12:00Z。
- 基线：main `2c16b482f210a4a454032aff9353a113cf5510fc`（已核）；分支 `qwen38mvb4/r64a-helper-py310-20261123`。
- 事实来源：板件 `runbooks/ENV-COMPATIBILITY.md` E-01（提交 `6a461835`，sumcue9b 宿主实测）。
- 边界：**不发版、不动任何在线 helper、不访问生产**。本件只改仓库源码与测试；sumcue9b 的 site-packages 垫片按 E-01 在正式发版后才删除重启，不在本单内。

## 一、最低 Python 版本承诺声明清单（要求 1）

| 位置 | 声明内容 | 性质 |
| --- | --- | --- |
| `tools/sessionhelper/run.sh:78` | `sys.version_info >= (3, 9)` 否则拒起 | **实际 bootstrap 门** |
| `tools/sessionhelper/run.sh:82` | 报错文案 "python3 must be version 3.9 or newer" | 门的文案 |
| `tools/sessionhelper/run.sh:48,55` | 安装提示 "Install Python 3.9+"（mac/linux） | 安装指引 |
| `tools/sessionhelper/requirements-runtime.lock:2` | 注释 "websockets15.0.1 retains the existing Python3.9+ bootstrap contract" | lock 契约注释 |
| `tools/sessionhelper/README.md:39` | "检测 python3 >= 3.9" | 文档 |
| `tools/sessionhelper/README.md:271,273` | runtime pins 说明＋"未声称在本 Linux/Python3.12 席测过 Mac runtime 或 Python3.9" | 文档/免责 |
| `tools/sessionhelper/INSTALL-DW123.txt:16` | 把 hashed runtime lock 装进 helper 自己的 Python | 安装说明（无显式最低版） |
| `tools/sessionhelper/bootstrap.py:200` | 只核 pin 的发行版版本（importlib.metadata），无 Python 版本门；用固定 /opt/dingwei venv | dw123 平台 bootstrap |
| `tools/sessionhelper/update_launcher/cwd_import.py:36` | dw123 不可变根启动校验要求 CPython **>= 3.11**，否则 startup_refused exit 78 | **另一条独立 3.11 假设**（安全校验，非 asyncio；本单不改，见 §六） |
| `tools/sessionhelper/deploy/macos/build-desktop-candidate.sh:28-36` | Mac 桌面构建要求 Python 3.11+ | 构建时（非运行时；本单不改） |
| `scripts/helper-bootstrap-inventory.py:19` | VERSION_PROBE 只探测上报版本 | 无最低版断言 |
| `Dockerfile:4` | apt python3，无版本钉 | 仅构建层 |
| `tools/sessionhelper/sessionhelper/setup.py:88` | `import tomllib`（3.11+ 才有），无守卫 | **隐式 3.11 依赖**（MCP 配置路径；本单不改，见 §六） |

结论：对外承诺是 **3.9+**（run.sh 门＋lock 注释＋README），而 0.2.3.41 代码用了 3.11-only 的 `asyncio.timeout`，违反自身契约。

## 二、方案选择：A（兼容 3.10），零新增依赖（要求 2）

**选 A，理由：**
1. 存量宿主已有 3.10（sumcue9b cdhost venv Python 3.10.12，E-01）；选 B 会把全部 3.10 席位的出站打成拒起，须先升 OS/解释器，影响面不可控。
2. 既有对外契约就是 3.9+（§一）；A 是恢复契约一致性，B 是改契约（需业主对存量席位影响裁定）。
3. A 可做成零新增运行时依赖，不动 hash lock，存量 venv 升级安全（见下）。

**与派单括号建议的偏差（已核实，须组长知悉）：** 派单建议「3.11 以下用 venv 已有的 async_timeout」。实测：
- `requirements-runtime.lock` 只有 websockets 15.0.1 / pexpect 4.9.0 / ptyprocess 0.7.0 / certifi 2026.7.22，**没有 async-timeout**；本席 helper venv（/opt/dingwei/sessionhelper-venv，Python 3.12.3）site-packages 亦无。
- sumcue9b venv「已有 async_timeout」的来源未核（可能手工装入）；websockets 15.0.1 自带的是其**私有**垫片 `websockets/asyncio/async_timeout.py`（按 sys.version_info 分支选用），不是公开可依赖的包。
- 若把 async-timeout 加进 lock：`run.sh:231` 对既有 venv 与 lock 不符**直接 die、不改包**，所有复用 venv 的席位升级即拒起——违反升级安全。

**因此实现为内部兼容模块** `sessionhelper/asyncio_compat.py`：
- `sys.version_info >= (3, 11)`：`timeout = asyncio.timeout`（零行为变化）。
- 以下：`timeout = fallback_timeout`，单发回退：到期 cancel 当前任务，`__aexit__` 把**本管理器产生的**取消转成 `asyncio.TimeoutError`（3.10 上即 `asyncio.exceptions.TimeoutError`，既非 builtin `TimeoutError` 亦非 `concurrent.futures.TimeoutError`；3.11+ 才是 builtin `TimeoutError` 别名）；不支持 reschedule（全部调用点都是固定延时）；delay=None 不超时。
- 回退类恒定义，任何解释器上可单测；选择只在导入时发生，跨宿主确定性一致，不读未钉版的 site-packages。
- **取消所有者判别（REWORK R1/R2 已修，见 §八）**：3.10 无 `Task.uncancel`/`cancelling` 计数，回退改用两个 CPython 稳定判据——`Task._must_cancel`（3.9/3.10 存在，即选用回退的唯一解释器）探测已待投递的外部/外层取消，避免覆写其取消消息；每实例私有 token 作为 cancel 消息，`__aexit__` 仅在收到的 `CancelledError` 消息确为本实例 token 时才转 `TimeoutError`。外部取消仍按 `CancelledError` 传播（R1），被内层超时或业务吸收的外层到期仍会抛出（R2）；recovery 的 durable unknown 语义不变。

## 三、send() 异常路径保留原因（要求 3）

- `outbound_receipt.py:78-82`：generic except 改为 `error.reason='internal_error'`、`error.error_type=type(exc).__name__`（仅异常类型名，无正文/凭据）、`raise error from exc`（保留原因链，原为 `from None` 吞因）。
- `outbound_recovery.py:126`：`error_type=getattr(exc,'error_type','')`，与既有 `reason=getattr(exc,'reason',...)` 一并传入 `queue.finish`。
- `outbound_queue.py:172-176,219`：`finish/record` 增 `error_type=''` 关键字；仅当匹配 `[A-Za-z_][A-Za-z0-9_]{0,63}`（类型名即标识符）才写入审计事件 JSON。审计是 JSON blob（outbound_event.data），**无 schema 变更**；`dw_send_status` 的 recent_attempts 即可读到 reason=internal_error＋error_type。
- Hub 侧原因（receive() 设置的 reason，如 outbound_confirmation_unavailable）不带 error_type，审计形状不变（加性兼容，有回归测试钉住）。

## 四、改动清单

产品（4 处调用点，与派单一致）：
- `sessionhelper/asyncio_compat.py`（新增）。
- `sessionhelper/outbound_receipt.py:72,154`（send/query_status）＋:78-82 原因保留。
- `sessionhelper/session_heartbeat.py:118`（report）。
- `sessionhelper/desktop_pilot.py:66`（post_after_listener）。
- `sessionhelper/outbound_recovery.py:109,126,135`、`sessionhelper/outbound_queue.py:172-176,219,229`（error_type 加性 plumbing）。

测试客户端（派单 4 处之外另发现 5 个文件 **11 处** asyncio.timeout＝3+1+4+2+1，一并改齐，否则 3.10 上集成客户端同样全失败）：
- `tests/desktop_hub_roundtrip_client.py:37,82,95`、`tests/claim_hub_integration_client.py:96`、`tests/hosted_body_hub_client.py:30,54,100,126`、`tests/desktop_frozen_hub_client.py:29,65`、`tests/test_desktop_wait.py:42`。

测试与文档：
- `tests/test_asyncio_compat.py`（新增，24 例＝原 15＋所有权探针 9）＋`scripts/helper-test-files.txt` 清单登记（inventory 98 件核过）。
- `scripts/run-helper-simulated-py310.py`（新增，可复现模拟 3.10 跑测）。
- `tools/sessionhelper/README.md` 增「Python version compatibility」节。

## 五、测试读数（要求 4）

**解释器实况（本席宿主，2026-11-23 实测）**：只有 Python **3.12.3**（/usr/bin/python3.12 与 helper venv 同版）；`python3.10`/`python3.11` 不存在（PATH、/home/is3、/opt、/tmp 搜过；无 uv/pyenv/conda）。按派单允许的替代：**模拟 asyncio 无 timeout 属性**。3.11 语义路径由 3.12 原生覆盖（asyncio.timeout 自 3.11 起存在，3.12 同路径）。

| 跑法 | 命令 | 结果 |
| --- | --- | --- |
| 原生 3.12.3（helper venv，websockets 15.0.1） | `PYTHONPATH=tools/sessionhelper:tools/sessionhelper/tests:view-service /opt/dingwei/sessionhelper-venv/bin/python -m unittest -q tools/sessionhelper/tests/test_outbound_receipt.py tools/sessionhelper/tests/test_outbound_queue.py tools/sessionhelper/tests/test_session_heartbeat.py tools/sessionhelper/tests/test_desktop_wait.py tools/sessionhelper/tests/test_desktop_pilot.py tools/sessionhelper/tests/test_asyncio_compat.py` | **rc0，112 例 OK**（REWORK 后；原 103＋探针 9） |
| 模拟 3.10（删 asyncio.timeout＋helper 模块重绑 fallback） | `/opt/dingwei/sessionhelper-venv/bin/python scripts/run-helper-simulated-py310.py` | **rc0，93 例 OK**（REWORK 后；原 84＋探针 9） |
| 完整 helper 门（claude/codex 双 profile） | `/opt/dingwei/sessionhelper-venv/bin/python scripts/run-helper-build-tests.py` | inventory 98 件 OK；**claude rc0（1314/1314）**；**codex rc1，仅 1 例预存失败**（见下） |

- 系统 python3.12 缺 websockets，test_session_heartbeat 有 2 例 ModuleNotFoundError——**环境缺依赖，非本改所致**；改用 helper venv 解释器（只读使用其 python，未动在线 helper 进程/源码/venv）后全绿。
- 模拟脚本细节：websockets 15.0.1 按 sys.version_info 在**导入时**选自带垫片，故脚本先导入 websockets.asyncio.client/server 再删 asyncio.timeout——与真实 3.10 上 websockets 绑定自带回退的行为同构；被测的 helper 路径全部走 fallback。

**撤修必红（三刀，均恢复后复绿）：**

| 刀 | 撤法 | 跑法 | 红读数 |
| --- | --- | --- | --- |
| M1 | outbound_receipt 两处调用点还原 `asyncio.timeout` | 模拟 3.10 | **rc1，5 failures＋6 errors**（含 test_send_success_without_asyncio_timeout、test_send_timeout_is_diagnosable_not_masked） |
| M2 | send() generic except 还原 `from None`、去 reason/error_type | 原生 test_asyncio_compat | **rc1，3 errors**（timeout/internal_error/incident_shape 三例） |
| M3 | recovery 去 error_type 读取与 finish 传参 | 原生 test_asyncio_compat | **rc1，1 error**（test_internal_error_reason_and_type_reach_status_audit） |

恢复后：原生 rc0（112 例）、模拟 rc0（93 例）（REWORK 后计数；原 103/84）。

**完整门追记（2026-11-23T10:1xZ）**：claude profile 1314/1314 rc0；codex profile 1314 例收齐、仅 `test_guide_staging.GuideRealAdapterBoundaryTest.test_claude_stream_json_user_frame_boundary_counts_zero_one_two` 红（"timed out waiting for adapter boundary"）。**基线对照已核**：在 2c16b482 干净 worktree（/tmp/wt-r64a-base）单跑同件，SH_DRIVER=codex 同样红（3/3 复现）、SH_DRIVER=claude 绿——**预存的 profile 相关失败，与本改无关**（本改不触 guide staging/driver）。按纪律不修无关 bug，报组长登记。用例总数 1314＝作者基线自报 1299＋本单新增 15，账合。

## 六、额外发现（本单不改，报组长裁定）

1. **setup.py:88 tomllib（3.11+）无守卫**：3.10 宿主走 MCP 配置（configure_mcp）会 ModuleNotFoundError。属 setup 路径、非出站路径，超出本单「出站全失败」范围；建议另单处理（守卫导入或业主裁定最低版）。已在 README 兼容性节登记为已知缺口。
2. **update_launcher/cwd_import.py:36 的 3.11 门**：dw123 不可变根启动校验的安全约束，与 asyncio 无关；3.10 宿主若走该 launcher 布局会 startup_refused(exit 78)。本单不动安全门；sumcue9b 走 run.sh 布局不受影响。
3. **Mac 构建入口 3.11+**：构建时约束，非运行时承诺，不改。
4. 测试客户端 5 文件 11 处 asyncio.timeout 已随本单改齐（§四）。

## 七、复现与交接

- 工作树：`/home/is3/dw-r64a`（dingwei 仓库 worktree，分支 qwen38mvb4/r64a-helper-py310-20261123）。
- 日志（本席本机 /tmp）：native-outbound2.log（原生 103 例）、sim310b.log/final-sim.log（模拟 84 例）、m1.log/m2b.log/m3.log（三刀红）、helper-gate-r64a.log（完整门）。
- 下一步：组长复核 → 随 r64 发版（发版后 sumcue9b 删垫片重启，E-01）；tomllib 缺口另单。

## 八、REWORK（2026-11-23，回应 coder56 复核 a4dc556b 三条阻断）

复核件：`review/coder56solzzc/r64a-helper-py310-review-20261123` tip `a4dc556be5d788f645962c62a0ccdfd4f429290f`。三条阻断 R1/R2/R3 全部修复，追加于原分支（不改写已交提交）。

### 8.1 R1/R2：按取消所有者区分（要求 1）

旧回退用一个 `_expired` 布尔＋`__aexit__` 见 CancelledError 即转 TimeoutError，不分取消所有者：
- R1：同轮外部取消与到期，外部 CancelledError 被吞成 TimeoutError。
- R2：内外层同时到期，内层把共享 CancelledError 转 TimeoutError 被业务处理后，外层 deadline 被吞、正常退出。

**新实现**（`sessionhelper/asyncio_compat.py`）改为状态机 INIT/ENTERED/EXPIRING/EXITED＋两个判别据：
1. **`Task._must_cancel` 探测**：`_expire` 触发时若任务已有待投递取消（`_must_cancel` 为真，任务无 fut_waiter），说明外部/外层取消已拥有该 pending 取消，本管理器**不覆写**其取消消息，记 `_originated=False`。
2. **私有 token 取消消息**：每实例以唯一 `object()` 作 `task.cancel(token)` 的消息；最终到达 `__aexit__` 的 CancelledError 携带「胜出取消」的消息，仅当消息确为本实例 token 时才转 TimeoutError。

`__aexit__` 语义：EXPIRING 态下——(a) 收到 CancelledError 且 token 匹配 → 转 TimeoutError；token 不匹配（外部/外层取消）→ 原样传播；(b) 无异常退出且 `_originated` → 抛 TimeoutError（surface 被内层超时或业务吸收的本层到期，R2）；(c) 其余异常原样传播。非 EXPIRING 态一律不转换。

**3.10 判别依据（无 Task.uncancel/cancelling，须写明）**：3.11 用每任务取消计数区分所有者；3.9/3.10 无此计数。`_must_cancel` 是 CPython 3.9/3.10 稳定内部字段（亦即选用回退的唯一解释器区间；3.11+ 走原生 asyncio.timeout），标记「取消已 pending、待投递给无 fut_waiter 的任务」；私有 token 则判别「fut_waiter 竞态下哪个取消的消息最终胜出」（首个 cancel 的消息写入 future，后续 cancel 置 `_must_cancel` 但消息以先者为准）。两者互补，覆盖外部取消在到期前/后、有/无 fut_waiter 各竞态。语义对齐 async-timeout 4.x 状态机与 CPython 3.11 asyncio.timeouts 的「只转换本管理器产生的取消」原则，机制因 3.10 无 uncancel 而不同。

### 8.2 反例探针转正式用例＋真 3.10 修前红/修后绿（要求 1）

coder56 PROBES.py 的 9 个反例逐字转为正式用例 `tests/test_asyncio_compat.py::TimeoutOwnershipProbeTest`（失败标记 PY310_* 保留）。清单仍 98 件（探针并入既有文件，未新增文件）。

**真 CPython 3.10.22**（uv 0.13.9 取 astral-sh/python-build-standalone，无 sudo、不动在线 venv）：可执行文件 SHA256 `473dd9c9…9989` 与复核 RUNTIME-SOURCE.json **逐字一致**；venv 按 `requirements-runtime.lock`（SHA `5ef8d581…`）`--require-hashes --only-binary=:all:` 装，lock 未改。详见 evidence/RUNTIME-SOURCE.json。

| 跑法 | 修前 | 修后 |
| --- | --- | --- |
| 真 3.10.22 探针 9 例 | **rc1，4 红**（R1×3：external_cancel_before_expiry / fallback_external_cancel_race / positive_deadline_external_cancel_race；R2×1：nested_outer_deadline_not_swallowed） | **rc0，9/9 OK** |
| 真 3.10.22 整文件 test_asyncio_compat | — | **rc0，24/24 OK** |
| 3.12.3 native 整文件 | — | **rc0，24/24 OK** |
| 3.12.3 强制回退（timeout=fallback）3 个 timeout() 竞态例 | — | **rc0，3/3 OK** |

证据：evidence/probe-red-py310-before-fix.log.gz、probe-green-py310-after-fix.log.gz、full-asyncio-compat-py310.log.gz、full-asyncio-compat-py312-native.log.gz、forced-fallback-py312.log.gz。

### 8.3 R3：同步测试契约（要求 2）

`deploy/test_build_entrypoints.py:206` 断言 97 → **98**（注释补 r64a asyncio compat）。**保留全部逐文件缺项负测**（missing_file / missing_entry 各 98 子测＋重复条目负测），未删任何断言。单跑 `BuildEntrypointContractTest.test_helper_inventory_rejects_each_missing_file_and_manifest_entry` **rc0**（evidence/r3-inventory-contract-98.log.gz）。

### 8.4 计数与类型更正（要求 3）

- 测试客户端替换实为 **11 处＝3+1+4+2+1**（roundtrip 3、claim 1、hosted 4、frozen 2、desktop_wait 1）；§四/§六原「10 处」已改正。
- 3.10 上 `asyncio.TimeoutError` 即 `asyncio.exceptions.TimeoutError`，**既非 builtin TimeoutError 亦非 concurrent.futures.TimeoutError**（真 3.10 实测 `is` 判别）；§二原「concurrent.futures.TimeoutError」笔误已改正。

### 8.5 附带：enterContext 3.10 兼容（要求 4a，小改已修）

`tests/test_outbound_queue.py::CallerRetentionTest.setUp` 的 2 处 `self.enterContext(...)`（3.11 API）致 11 个用例在真 3.10 报错。改为 3.10 可用的 `patcher.start()＋self.addCleanup(patcher.stop)`（清理序与原 enterContext 逆序一致）。真 3.10.22 跑 CallerRetentionTest **rc0，11/11 OK**（evidence/caller-retention-py310-after-fix.log.gz）。

### 8.6 附带：guide codex 红基线再取证（要求 4b）——实为时序竞态

在基线 `2c16b482` 干净 worktree 再取原始输出，结论更正：**guide codex 红不是确定性 profile 缺陷，而是负载/时序敏感的竞态**，与本改无关（3.12 native 下本改零行为）：
- 单文件 codex profile：guide claude 用例**崩溃** `'_DeliveryStore' object has no attribute 'get_by_envelope'`（evidence/guide-base-singlefile-codex.log.gz）。
- 单文件 claude profile：**rc0**（guide-base-singlefile-claude.log.gz）。
- 单文件 codex profile **空闲连跑 6 次：6/6 rc0**（guide 经 isReplay 通过；evidence/guide-base-singlefile-codex-idle-green.log.gz）——与 coder56 单跑绿一致；红只在负载高时命中竞态窗。
- 完整 run-build-tests 基线 codex profile：guide claude 用例**经 isReplay 路径通过**，但另一时序敏感件 `test_dispatch_lifecycle.AdmissionDeadlineTest.test_blocked_deliver_is_aborted_before_next_dispatch` 红（'admission_unknown' != 'processed'）（evidence/rbt-base-full.log.gz）。
- 归档全量 codex（fix-review 任务）：guide 崩溃（base-full-codex-archived.log.gz）。

**根因**：`driver_adapter.py:480-482` 的 `never_sent` 在 `_which=='codex'` 且驱动有 `submission_started`、lifecycle 行 `state=='processing'` 且 `admitted_at is None` 时探 `store.get_by_envelope(...)`。guide claude 用例在 codex profile 下强塞 ClaudeProtocolDriver（其 store 无此法）；**是否崩溃取决于派发线程读到 lifecycle 行的时刻**——行已推进则 never_sent 为假、走 claude isReplay 正常路径（绿），行恰在 processing/未接纳窗则探缺法崩溃（红）。不同运行命中不同窗，故 qwen 单跑红、coder56 单跑绿、全量门又红在 dispatch——皆为预存时序 flake，非本单引入。按纪律不修无关 bug；是否加固 `never_sent` 的 store 能力守卫请组长裁定（建议另单）。

### 8.7 完整 run-build-tests.sh（要求 2）

本席 tip 完整 `scripts/run-build-tests.sh` **rc0**：`BUILD_TESTS_OK helper_profiles=2 python=27 shell=2`（evidence/rbt-tip-full-rc0.log.gz）。
- 三道前置闸（repo-boundary / dependency-ratchet / tenant-isolation）通过。
- helper 门 inventory **98** 件；**claude rc0（1323/1323）**、**codex rc0（1323/1323）**（1323＝原 1314＋探针 9；guide 在空闲宿主经 isReplay 通过）。
- `deploy/test_build_entrypoints.py`（R3 计数 98，含全部缺项负测）及其余 26 个 python 件、2 个 shell 件全过。

**基线对照**：同命令在基线 `2c16b482` 当次 rc1，止于 helper 门 codex profile 的时序敏感件 `test_dispatch_lifecycle`（'admission_unknown' != 'processed'，非 guide、非本改；evidence/rbt-base-full.log.gz）——该 flake 与 guide 竞态同源（负载敏感），空闲复跑即绿。本改在 3.12 native 零行为，不引入也不修复这些预存 flake；完整门 rc0 已在空闲宿主取得。

## 九、REWORK-2（2026-11-23，回应组长裁定：保留 3.10 ＋ 后果层兜底，解除待命）

组长裁定：保留方案 A（3.10 支持），但**不接受「仅日志差异」**。coder56 调用点补核（review/coder56solzzc/r64a-helper-py310-review-20261123 tip `5621ab9bd`，真 CPython 3.10.22）证明 R1-late 顺序经真实 `broker.send → OutboundRecovery.run → supervise_connection_loops` 链路造成**实际后果**：外部停止取消被转成 TimeoutError 后，writer 继续长循环、父 supervisor 的 gather 不结束、writer flock 仍占（3.12 原生正常退出释放）；async-timeout 4.0.2／4.0.3 在真 3.10 同三例同红 ⇒ 这是 3.10 缺 `Task.uncancel` 的普遍限制，回退实现无法单独根治。须在后果层兜底。本席追加原分支 `qwen38mvb4/r64a-helper-py310-20261123`（基 `16cfe9100`，不改写）。

### 9.1 有界重复取消（要求 1）

`supervise_connection_loops` 的 finally 由「单次 cancel ＋ 无限 gather」改为**有界重复取消**：每轮 cancel 后最多等 **2.0 秒**，未收掉再 cancel，最多 **3 轮**（N=3、wait=2.0s，源码写明）；3 轮后仍有存活循环则 `print` 明确日志并放行 supervisor（不再无限等待）。
- **3.11+ 行为不变**：原生取消首轮即收掉全部循环，首轮 `asyncio.wait` 立即返回，与原先一致；有界重试只在「取消被吞」时激活（即 3.10 回退场景）。
- **为什么第二轮 cancel 在 3.10 有效**：首轮 send 的 fallback 管理器已 EXITED，第二轮 cancel 是真实 CancelledError（不再被转换）→ `step` 的 `except asyncio.CancelledError: raise` → `run` 的 `while True` 只捕获 `(sqlite3.Error, OSError)`、不捕获 BaseException → `run` 退出 → finally 释放 flock。
- **flock 退出路径保证（不依赖任务自然结束）**：`OutboundRecovery` 新增幂等 `release_writer_lock()`（check-and-null，单线程、check 与 null 之间无 await，避免重复 close 复用 fd）；`run()` 的 finally 调它，`run_forever` 的 finally 也调它 ⇒ 即使某循环在 3 轮后仍存活，flock 也在退出路径主动释放。
- 既有 `test_supervise_connection_loops.py` 9 例（含「外部取消 supervise 本身仍向外抛 CancelledError」「等待异步兄弟清理」「裸 gather 阳性对照仍泄漏」）在 3.10／3.12 全绿，语义未变。

### 9.2 捕获 Exception 的长循环（要求 2）

- `sub_agent_feature_off_returns`：在 broad `except Exception` 前显式 `except asyncio.CancelledError: raise`（真实取消本就不被 `Exception` 捕获，此条为防御性明确化，杜绝后续编辑吞取消）。3.10 回退把外部取消转成 `OutboundReceiptError`（Exception 子类）的情形**无法可靠判别**（`_must_cancel` 在 `__step` 重置、外部意图丢失），按裁定靠 9.1 有界重复取消兜底。
- 调用表其它长循环已逐处核：`outbound_recovery.step` 已有 `except CancelledError: raise`；`app.py:1800` desktop reply 的 `except BaseException` 显式重抛 `CancelledError/KeyboardInterrupt/SystemExit`。受审产品无 `except BaseException` 吞真实取消处。`sub_agent_runtime.flush_returns` 在工作线程（取消外层 `to_thread` 不等于取消独立 send task），按 coder56 补核口径不报为已实测卡住。

### 9.3 真实链路正式用例（要求 3）

新增 `tests/test_outbound_writer_lifecycle.py`：真实 `broker.send → OutboundRecovery.run → supervise_connection_loops` 链路，上层取消后断言 **supervisor 结束、writer 退出、flock 释放**，且原正文／原 source_id 保留、lease 清除、state=unknown、离线写 ≥1 次。
- **确定性处理（与 coder56 墙钟探针的差异，明示）**：coder56 的 `WRITER_IMPACT.py`（9.98s 占用 60ms／9.99s 父 cancel／10s deadline）在本 96 核宿主**调度敏感**——同一脚本本机有时干净取消、有时卡住（本席实测两种结果都出现）。正式用例改为：记录真实 `broker.send` 创建的**真实 fallback 管理器**，按同一 R1-late 顺序受控触发其**真实 `_expire`**（先上层 `supervisor.cancel` 使其 wakeup 先入队，再 `_expire` 取消 writer 所等 Future，writer 尚未恢复）。**产品 deadline／send 路径／recovery／supervisor 代码均未替换**，仅控制触发时刻；3.11+ 用原生 timeout，仅上层取消。
- **真 3.10.22 修前红**（基线 `16cfe9100` 单 cancel supervise）：主断言「supervisor must finish via bounded re-cancel」False，rc1，**3 次复现一致**；审计含 `TimeoutError` 证明 R1-late 转换确发生（非 trivial cancel）。**修后绿** rc0（约 2.4s），3 次稳定。**3.12 native 绿**（约 0.17s）零回归。
- inventory **98→99**；`deploy/test_build_entrypoints.py` 计数 **98→99**，保留全部逐文件缺项负测（17 件 OK）。helper 门每 profile 用例数 1323→**1324**（1315＋9 supervise）。

### 9.4 文档（要求 4）

- `README.md`「Python version compatibility」重写：**最低 Python 3.10**（3.9 因模块级 PEP 604 union 如 `dict | None` 导入即 `TypeError`，从未真正运行 helper）；`run.sh` 闸 3.9→3.10 ＋ 明确报错；3.10 同刻到期＋外部取消归类限制及有界重复取消兜底、flock 退出路径释放；3.11+ 不变。bootstrap 检测行 `python3 >= 3.9`→3.10；runtime pins 行注明 websockets wheel 支持 3.9+ 但 helper 最低 3.10。
- `INSTALL-DW123.txt`：补最低 3.10、3.9 导入即失败、3.10 限制与兜底说明。
- `requirements-runtime.lock`：🔴 **本席未改其字节，报组长裁定**。lock 是哈希钉死的发布件——`deploy/ops/hosted-image/prepare_context.py:24 LOCK_SHA` 与 `deploy/ops/hosted-claude-image/context-map.json` h3（钉 commit `031c4284`／tree／lock）均钉 `5ef8d581…`；`test_source_kit_clean_checkout_without_bytecode_environment` 用当前 lock 建源码包并校 `lock_sha256==LOCK_SHA`。本席曾改注释「3.9+」→lock sha 变 `5d75f8bc…`⇒ 该 deploy 测试红（attempt2 实测）。改注释必然 cascades 到发布审批哈希常量，属「碰生产／出发版单」边界，须组长授权协同刷新 LOCK_SHA／context-map，非本修复单擅自所为。故**回退 lock 至批准哈希 `5ef8d581…`**，最低版本更正落在 README／INSTALL／run.sh／asyncio_compat docstring（均已改）；lock 注释这一子项请组长裁定是否另开授权单刷新发布哈希。
- `run.sh`：版本闸 `(3,9)`→`(3,10)`、报错文案、两处 `install_hint` 3.9+→3.10+。
- `sessionhelper/asyncio_compat.py` docstring：「declared Python 3.9+ runtime」→3.10+，注明 3.10 是唯一实际选择回退的解释器。
- 板 `runbooks/ENV-COMPATIBILITY.md` 由组长另补（本单不碰）。

### 9.5 完整 run-build-tests.sh（要求：rc0）

本席 tip 完整 `scripts/run-build-tests.sh` **rc0**：`BUILD_TESTS_OK helper_profiles=2 python=27 shell=2`（evidence/rbt-rework2-tip-full-rc0.log.gz）。
- 三道前置闸（repo-boundary / dependency-ratchet / tenant-isolation）通过。
- helper 门 inventory **99** 件；**claude rc0（1324/1324）**、**codex rc0（1324/1324）**（1324＝1315＋9 supervise；较 REWORK-1 的 1323 增 1＝本单新增 writer lifecycle 用例）。
- `deploy/test_build_entrypoints.py`（计数 **99**，含全部逐文件缺项负测，17 件 OK）及其余 26 个 python 件、2 个 shell 件全过。
- **预存时序 flake（r64b 候选，本单不修）**：完整门在 claude／codex 双 profile 并行负载下偶发 `test_guide_staging`（2s `wait_for` adapter boundary 超时）／`test_dispatch_lifecycle.AdmissionDeadline*` 超时。本席前几次完整门分别止于这些预存件（evidence/rbt-rework2-preexisting-dispatch-flake.log.gz、rbt-rework2-preexisting-guide-flake.log.gz）；二者经 grep 确认**零引用**本改的 `supervise_connection_loops`／`release_writer_lock`／`outbound_recovery`，且单独跑即绿，属负载敏感预存 flake。空闲复跑（attempt3）取得完整 rc0。
- **lock 哈希回归已修**：本席曾改 lock 注释致 `test_source_kit_clean_checkout_without_bytecode_environment` 红（发布哈希钉死，见 9.4）；回退 lock 至批准哈希后该件绿。

### 9.6 改动清单与边界

- **产品**：`sessionhelper/app.py`（supervise 有界重复取消 ＋ `run_forever` finally `release_writer_lock`）、`sessionhelper/outbound_recovery.py`（`_writer_fd` ＋ 幂等 `release_writer_lock` ＋ `run` finally）、`sessionhelper/sub_agent_connection.py`（`feature_off_returns` 显式 CancelledError raise）。
- **测试**：`tests/test_outbound_writer_lifecycle.py`（新）；`scripts/helper-test-files.txt`（99）；`deploy/test_build_entrypoints.py`（99）。
- **文档**：`README.md`、`INSTALL-DW123.txt`、`run.sh`、`asyncio_compat.py` docstring。`requirements-runtime.lock` 保持批准哈希不变（见 9.4，报组长）。
- **不发版、不动任何在线 helper**。预存 guide／dispatch 时序 flake（r64b 候选）本单不修；`test_dispatch_lifecycle.py` 经 grep 确认零引用 supervise／release_writer／outbound_recovery，与本改无关。

## 十、REWORK-3（2026-11-23，回应 coder56 复核-3 预告 RR3-1／RR3-2）

复核锚：`review/coder56solzzc/r64a-helper-py310-review-20261123` tip `6ef21001d`（rereview3-20261123/REPORT.md ＋ ACTIVE_UNLOCK_PROBE.py／EXHAUSTION_PROBES.py／LOCK_EXIT_PROBE.py）。组长令：两项可并行先改；**已接受部分不动**（受控 `_expire` 等价、R2／R3、lock 注释按裁定保留、三轮有界放行保留）。

### 10.1 RR3-1 撤权栅栏（generation，先撤权后释放）

**设计**（`sessionhelper/outbound_recovery.py`）：
- `_writer_generation` 单调递增整数。每次 `run()` 起始 `＋1` 并捕获本代 generation；`release_writer_lock()` **先 `＋1`（撤权）、后 close fd（释放 flock）**——顺序即组长令「先撤权、后释放」。旧代一旦被撤永不恢复（不可逆）；同实例新 `run()` 取新代，不受旧撤权影响。
- **每个出站动作前核栅栏**：run 循环头／step 返回后；step 入口捕获 generation（run 循环头检查覆盖入口前窗口，两者之间无 await，单线程不可能插入 release）；`expire` 之后；refresh 元数据 `ws.send` 之前；`update_peer` 之前；`claim` 之前；`claim` 之后、`broker.send` 之前。任一检查点发现已撤 ⇒ 立即 return，**不再开始任何新的 claim／正文发送／元数据写**。
- **在途边界（如实说明）**：撤权时刻至多一个已在途的 await 操作会完成（expire／update_peer／claim／finish，或已发出的 refresh／broker.send）；栅栏保证撤权后不再**开始**新出站动作。已在途的 `broker.send` 完成后其回执仍由 `finally finish` 如实记录——逐行 lease 保护该行，replacement 在 finish 或 lease 到期前不能 claim 它。这正是探针场景：旧 writer 收到原回执 ⇒ 记录 ⇒ 退出，**零续发**。
- claim 后、send 前被撤：try 内 return ⇒ finally finish 记 `unknown`（lease 清除、同 request_id 可恢复），零正文写。
- `run()` finally 加 fd 守卫 `if self._writer_fd == fd`：旧 run 不会关闭新代的 fd、也不会重复撤权新代（同实例重启稳健性；生产路径 run_forever 每次新建实例，每实例 run 一次）。
- **其它同代 worker 放行后的资源与注入边界**（复核要求说明）：reconnect 循环不持 writer flock，其投递注入／ack 走自己的 ws 世代，不经 writer 队列；ipc_lifetime 的 handler submit／status 是本地 caller-outbox 库操作（跨进程设计、逐行 lease ＋ BEGIN IMMEDIATE），只入队不发送，由持锁新 writer 承接；run_forever finally 后进程经主路径退出。栅栏完整覆盖 flock 保护的出站资源。

**正式用例**：`tests/test_outbound_writer_lifecycle.py::test_forced_release_fences_old_writer_before_next_send`——真实 broker／queue／SQLite，两条正文；等首条进入真实 `broker.send` 待回执 ⇒ 调用**与 run_forever finally 完全相同**的 `release_writer_lock()` 两次（证幂等）⇒ 另一 fd 立即取得独占锁 ⇒ 合成回执解析 ⇒ 断言：续发＝0（红句 `OLD_WRITER_SENDS_WITHOUT_FLOCK_AFTER_FORCED_RELEASE`）、旧 writer 自行退出、首行 `hub_durable_queued`＋delivery_id 已记录、第二行仍 `local_queued`＋lease 空。

**红绿读数**（修前＝REWORK-2 tip `4b0a309dd` 产品，测试代码与最终交付一致）：
- 修前真 3.10.22 rc1：`AssertionError: 1 != 0 : OLD_WRITER_SENDS_WITHOUT_FLOCK_AFTER_FORCED_RELEASE`（evidence/red310-fence-and-retrieval.log.gz）。
- 修前真 3.12.3 rc1：同句（evidence/red312-fence-and-retrieval.log.gz）。
- 修后真 3.10.22／3.12.3 均 rc0（evidence/fence-formal310.log.gz／fence-formal312.log.gz；focused310-85／focused312-85 亦含）。

**coder56 原探针独立复跑**（REVIEW_SOURCE_ROOT＝本工作树）：
- `ACTIVE_UNLOCK_PROBE.py`：真 3.10 rc0、真 3.12 rc0；`old_writer_body_writes_after_release=0, old_writer_alive=false, replacement_acquired_lock=true, release_idempotent=true`（evidence/probe-active-unlock310.log.gz／probe-active-unlock312.log.gz）。**验收红句转绿。**
- `LOCK_EXIT_PROBE.py`：真 3.10／3.12 均 rc0——幂等释放、正常取消释放、异常释放、抢锁失败不碰他人锁全保留（evidence/probe-lock-exit310.log.gz／probe-lock-exit312.log.gz）。
- `EXHAUSTION_PROBES.py::test_exhausted_budget_does_not_leave_resource_owner`：两版本仍红（`SURVIVING_CONNECTION_TASK_KEEPS_RESOURCE_AFTER_SUPERVISOR_RELEASE`）。**此为已裁定的接受边界，非本轮缺陷**：该探针用故障注入的**合成不合作协程持私有 flock**（非生产 writer）；组长裁定明确保留三轮有界放行，supervisor 不能强夺任意协程的私有锁（那等价于被否决的无限等待）。生产 writer 的 flock 由退出路径释放（LOCK_EXIT／lifecycle／ACTIVE_UNLOCK 三证），栅栏保证撤权后零出站。如实记录，不伪称该探针转绿。

### 10.2 RR3-2 清理异常取回（恢复旧 gather 的终态消费保证）

**设计**（`sessionhelper/app.py` supervise finally，嵌套 `_consume_terminal_state`，满足既有 exec 抽取约束）：cancelled 跳过；`task.exception()` 取回；非空则**只记类型名**（`connection loop cleanup failed (TypeName)`，不含消息正文——与 outbound internal_error 同一消毒口径）。三条覆盖：
1. 进入清理时**已完成**的任务（含因前一异常先抛而未及 `result()` 的其余 done 任务）；
2. 每轮 `asyncio.wait` 返回的 **done 集**（原代码丢弃 ⇒ 漏取根因）；
3. 三轮放行后仍 pending 的任务 `add_done_callback`——**稍后完成**同样取回。
旧 `gather(return_exceptions=True)` 的终态消费保证恢复；按复核所指，此回归不限 3.10，3.11+ 同受益。原异常向外传播语义不变（finally 不吞）。

**正式用例**（`test_supervise_connection_loops.py` ＋2，既有 9 例不动）：
- `test_cleanup_exceptions_are_retrieved_and_sanitized`：子任务 cancel 清理 finally 抛 SanitizedFixtureError ⇒ loop exception_handler 观察**零事件**＋日志含类型名、不含 marker 正文。
- `test_late_child_failure_after_bounded_release_is_retrieved`：不合作子任务顶过三轮 ⇒ 放行 ⇒ 稍后异常终态 ⇒ 钩子取回；用 `asyncio.wait`（不取异常）＋释放引用＋GC 证明取回责任在 supervisor，漏取即现事件。

**红绿读数**：
- 修前真 3.10.22 rc1、真 3.12.3 rc1：两例均 `['Task exception was never retrieved'] != [] : SUPERVISOR_STOP_DROPS_CHILD_EXCEPTION_RETRIEVAL`（red310／red312 证据同上）。
- 修后两版本 rc0；日志含 `SanitizedFixtureError` 类型名、无 `offline-cleanup-marker`／`offline-late-marker` 正文。
- coder56 原探针 `EXHAUSTION_PROBES.py::test_cleanup_exception_is_retrieved`：修后真 3.10／3.12 均 **ok**，日志 `connection loop cleanup failed (SanitizedFixtureError)`（probe-exhaustion310／312 证据）。
- 既有 9 例 supervise 全绿（原异常传播、取消传全部、裸 gather 阳性对照等）。

### 10.3 聚焦与完整门读数

- 聚焦（asyncio_compat／outbound_queue／outbound_receipt／supervise／lifecycle）：真 3.10.22 **85 例 rc0**（20.7s→21.6s）、真 3.12.3 **85 例 rc0**（evidence/focused310-85.log.gz／focused312-85.log.gz）。85＝复核聚焦 81（asyncio_compat／outbound_queue／outbound_receipt／supervise 四模块）＋本轮 supervise 新增 2＋lifecycle 2（既有 1＋新增 1）。
- 完整 `scripts/run-build-tests.sh` **rc0**（attempt2，UTC 2026-11-23T15:19:45Z→15:36Z，evidence/rbt-rework3-tip-full-rc0.log.gz）：
  - `BUILD_TESTS_OK helper_profiles=2 python=27 shell=2`；三道前置闸通过；框架 SKIP=0。
  - helper 门 inventory **99**；**claude rc0（1327/1327）**、**codex rc0（1327/1327）**（groups 1316＋11 supervise；1327＝REWORK-2 的 1324＋本轮 3 新例）。
  - `deploy/test_build_entrypoints.py` 计数 **99**，17 件 OK（含全部逐文件缺项负测）；其余 26 python＋2 shell 全过；Go 全包（含 m8 56.4s）PASS。
  - **预存时序 flake（r64b 候选，本单不修）**：attempt1 codex profile 止于 `test_guide_staging.GuideRealAdapterBoundaryTest.test_claude_stream_json_user_frame_boundary_counts_zero_one_two`（2s `wait_for` adapter boundary 超时；claude profile 该轮 1327 全绿）。该件零引用本改代码（REWORK-2 已 grep 确认），单独跑即绿，属负载敏感预存 flake；空闲 attempt2 完整 rc0。证据 rbt-rework3-attempt1-guide-flake.log.gz。
- inventory **99 不变**、entrypoints **99 不变**（本轮不新增测试文件，只扩展既有两件；全部逐文件缺项负测保留）。
- 运行时：真 CPython 3.10.22（python-build-standalone，SHA256 `473dd9c9a03e0b41ba35f986afd9bb13162d7ac7aa5d44d4dfdf75a2e19c9989`，同上轮 RUNTIMES）＋宿主 3.12.3。

### 10.4 改动清单与边界

- **产品**：`sessionhelper/outbound_recovery.py`（generation 栅栏＋先撤权后释放＋run finally fd 守卫）、`sessionhelper/app.py`（supervise 终态消费三覆盖）。
- **测试**：`tests/test_outbound_writer_lifecycle.py`（＋1 栅栏负测）、`test_supervise_connection_loops.py`（＋2 异常取回）。
- **文档**：README「Known 3.10 limit and backstop」段与 INSTALL-DW123 补撤权栅栏、异常取回说明。
- **不动**：`asyncio_compat.py`（受控等价已接受）、`sub_agent_connection.py`（已接受）、`requirements-runtime.lock`（裁定保留批准哈希）、`run.sh`、inventory／entrypoints 计数。
- **不发版、不动任何在线 helper**；预存 guide／dispatch 时序 flake（r64b 候选）本单不修。

## 十一、REWORK-4（2026-11-23，回应 coder56 复核-4 中间事实 RR4-1／RR4-2）

依据 coder56 复核-4（`review/coder56solzzc/r64a-helper-py310-review-20261123` tip `02d785ae`，rereview4-20261123 探针 FD_REUSE_PROBE.py／DOUBLE_CANCEL_RETRIEVAL.py）。两项各转正式用例，真 3.10.22／3.12.3 修前红、修后绿；其余已接受部分不动。产品＋测试提交 `fabd42c0b11efd9ad5729056a35008deac3e1507`。

### 11.1 RR4-1 fd 复用误关（generation 守卫）

- **根因**：同一 writer 实例 release 后再 run，旧／新 fd 整数自然复用（实测均 6）。旧在途回执完成后 run 的 finally 旧守卫 `if self._writer_fd == fd` 只比 fd 整数，6==6 误判仍持有 ⇒ 调 release_writer_lock 清掉新代 _writer_fd、释放 flock，而新代仍活。
- **修法**：finally 守卫改比「本次 run 取得的 generation」——`if self._writer_generation == generation and self._writer_fd == fd`。generation 单调递增、不可复用（release 与 run 均自增），旧代 finally 见 generation 不等即跳过 release；release 只作用于调用方所属代。fd 整数比对保留为冗余防御。
- **正式用例**：`tests/test_outbound_writer_lifecycle.py::OutboundWriterLifecycleTest::test_old_finally_does_not_close_reused_new_generation_fd`。修前红 `OLD_FINALLY_CLOSED_REUSED_NEW_GENERATION_FD`（None != 6）、修后绿；真 3.10.22／3.12.3 均验。探针读数：natural_fd_reuse=true（old_fd=new_fd=6）、old_generation=1／new_generation=3、generation_after_old_finally=3、writer_fd_after=6、replacement_lock_still_held=true、new_alive=true、writes=2。证据 rework4-FD_REUSE_PROBE.py／rework4-fd-{before,after}{310,312}.log.gz／rework4-formal-{before,after}{310,312}.log.gz。

### 11.2 RR4-2 二次取消漏取（清理入口先登记终态回调）

- **根因**：supervise 清理旧实现仅在三轮有界取消之后的 `if pending` 分支给放行任务注册 add_done_callback。父在清理等待中再次被 cancel 打断 `asyncio.wait`（可被取消的 await），该登记分支被跳过，尚未完成的子任务后续异常 never retrieved。
- **修法**：进入清理时**先给全部子任务**注册 `_consume_terminal_state` 终态取回回调（在任何可被取消的 await 之前），再作有界等待；二次取消不跳过登记。加 `consumed` 集使同步取回与回调幂等、不重复记录；保留三轮有界取消与「still running after 3 bounded cancels」日志、类型名消毒口径不变。
- **正式用例**：`test_supervise_connection_loops.py::SuperviseConnectionLoops::test_second_parent_cancel_during_cleanup_still_retrieves_child`。修前红 `SECOND_PARENT_CANCEL_DROPS_CHILD_TERMINAL_RETRIEVAL`、修后绿；真 3.10.22／3.12.3 均验。探针读数：unretrieved_events=[]、captured 仅 `FixtureCleanupError` 类型名（无 DO-NOT-LOG-BODY 正文）。证据 rework4-DOUBLE_CANCEL_RETRIEVAL.py／rework4-dc-{before,after}{310,312}.log.gz／rework4-formal-{before,after}{310,312}.log.gz。

### 11.3 聚焦与完整门读数

- 受影响已接受用例族回归（supervise／writer_lifecycle／outbound_queue／outbound_receipt 四模块）：真 3.12.3 rc0、真 3.10.22 rc0（rework4-regress312.log.gz／regress310.log.gz），含 RR3-1／RR3-2 既有取回与栅栏用例，无回归。
- 完整 `scripts/run-build-tests.sh` **rc0**（attempt2，UTC 2026-11-23T17:43:09Z→17:56:39Z，source `fabd42c0`，evidence/rbt-rework4-tip-full-rc0.log.gz／RBT-REWORK4-CANONICAL.json）：
  - `BUILD_TESTS_OK helper_profiles=2 python=27 shell=2`；三道前置闸通过；框架 SKIP=0。
  - helper 门 inventory **99**；**claude rc0（1329/1329）**、**codex rc0（1329/1329）**（groups 1317＋12 supervise）。
  - `deploy/test_build_entrypoints.py` 计数 **99**，17 件 OK（含全部逐文件缺项负测）；其余 26 python＋2 shell 全过；Go 全包 PASS。
  - **预存时序 flake（r64b 候选，本单不修）**：attempt1 codex profile 止于 `test_guide_staging.GuideRealAdapterBoundaryTest.test_claude_stream_json_user_frame_boundary_counts_zero_one_two`（claude profile 该轮 1329 全绿）；该件零引用本改代码，空闲 attempt2 完整 rc0。与 REWORK-3 §10.3 同一预存 flake。证据 rbt-rework4-attempt1-guide-flake.log.gz／RBT-REWORK4-ATTEMPT1.json。
- inventory **99 不变**、entrypoints **99 不变**（本轮不新增测试文件，只扩展既有两件各＋1 法；全部逐文件缺项负测保留）。helper 门每组 1329＝REWORK-3 的 1327＋本轮 2 新例（groups 1317＋12 supervise）。
- 运行时：真 CPython 3.10.22（SHA256 `473dd9c9…9989`，同上轮）＋本席隔离 locked venv 3.12.3（websockets 15.0.1）。

### 11.4 改动清单与边界

- **产品**：`sessionhelper/outbound_recovery.py`（run finally generation 守卫）、`sessionhelper/app.py`（supervise 清理入口先登记全部子任务终态回调＋consumed 幂等）。
- **测试**：`tests/test_outbound_writer_lifecycle.py`（＋1 fd 复用负测）、`test_supervise_connection_loops.py`（＋1 二次取消取回）。
- **不动**：asyncio_compat.py／sub_agent_connection.py／requirements-runtime.lock／run.sh／inventory／entrypoints 计数；RR3-1／RR3-2 已接受实现与用例；README／INSTALL 文档（本轮无新增对外行为，3.10 限制与兜底说明仍适用）。
- **不发版、不动任何在线 helper**；预存 guide／dispatch 时序 flake（r64b 候选）本单不修。
