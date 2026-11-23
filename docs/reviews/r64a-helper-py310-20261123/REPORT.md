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
- 以下：`timeout = fallback_timeout`，单发回退（async-timeout-4.x 语义）：到期 cancel 当前任务，`__aexit__` 把该取消转成 `asyncio.TimeoutError`（可移植别名，3.10 上即 concurrent.futures.TimeoutError，3.11+ 即 builtin TimeoutError）；不支持 reschedule（全部调用点都是固定延时）；delay=None 不超时。
- 回退类恒定义，任何解释器上可单测；选择只在导入时发生，跨宿主确定性一致，不读未钉版的 site-packages。
- 外部取消与到期竞态的局限与 async-timeout 4.x 在 <3.11 相同（无 uncancel）；取消仍按 CancelledError 传播，recovery 的 durable unknown 语义不变。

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

测试客户端（派单 4 处之外另发现 5 个文件 10 处 asyncio.timeout，一并改齐，否则 3.10 上集成客户端同样全失败）：
- `tests/desktop_hub_roundtrip_client.py:37,82,95`、`tests/claim_hub_integration_client.py:96`、`tests/hosted_body_hub_client.py:30,54,100,126`、`tests/desktop_frozen_hub_client.py:29,65`、`tests/test_desktop_wait.py:42`。

测试与文档：
- `tests/test_asyncio_compat.py`（新增，15 例）＋`scripts/helper-test-files.txt` 清单登记（inventory 98 件核过）。
- `scripts/run-helper-simulated-py310.py`（新增，可复现模拟 3.10 跑测）。
- `tools/sessionhelper/README.md` 增「Python version compatibility」节。

## 五、测试读数（要求 4）

**解释器实况（本席宿主，2026-11-23 实测）**：只有 Python **3.12.3**（/usr/bin/python3.12 与 helper venv 同版）；`python3.10`/`python3.11` 不存在（PATH、/home/is3、/opt、/tmp 搜过；无 uv/pyenv/conda）。按派单允许的替代：**模拟 asyncio 无 timeout 属性**。3.11 语义路径由 3.12 原生覆盖（asyncio.timeout 自 3.11 起存在，3.12 同路径）。

| 跑法 | 命令 | 结果 |
| --- | --- | --- |
| 原生 3.12.3（helper venv，websockets 15.0.1） | `PYTHONPATH=tools/sessionhelper:tools/sessionhelper/tests:view-service /opt/dingwei/sessionhelper-venv/bin/python -m unittest -q tools/sessionhelper/tests/test_outbound_receipt.py tools/sessionhelper/tests/test_outbound_queue.py tools/sessionhelper/tests/test_session_heartbeat.py tools/sessionhelper/tests/test_desktop_wait.py tools/sessionhelper/tests/test_desktop_pilot.py tools/sessionhelper/tests/test_asyncio_compat.py` | **rc0，103 例 OK** |
| 模拟 3.10（删 asyncio.timeout＋helper 模块重绑 fallback） | `/opt/dingwei/sessionhelper-venv/bin/python scripts/run-helper-simulated-py310.py` | **rc0，84 例 OK** |
| 完整 helper 门（claude/codex 双 profile） | `/opt/dingwei/sessionhelper-venv/bin/python scripts/run-helper-build-tests.py` | inventory 98 件 OK；**claude rc0（1314/1314）**；**codex rc1，仅 1 例预存失败**（见下） |

- 系统 python3.12 缺 websockets，test_session_heartbeat 有 2 例 ModuleNotFoundError——**环境缺依赖，非本改所致**；改用 helper venv 解释器（只读使用其 python，未动在线 helper 进程/源码/venv）后全绿。
- 模拟脚本细节：websockets 15.0.1 按 sys.version_info 在**导入时**选自带垫片，故脚本先导入 websockets.asyncio.client/server 再删 asyncio.timeout——与真实 3.10 上 websockets 绑定自带回退的行为同构；被测的 helper 路径全部走 fallback。

**撤修必红（三刀，均恢复后复绿）：**

| 刀 | 撤法 | 跑法 | 红读数 |
| --- | --- | --- | --- |
| M1 | outbound_receipt 两处调用点还原 `asyncio.timeout` | 模拟 3.10 | **rc1，5 failures＋6 errors**（含 test_send_success_without_asyncio_timeout、test_send_timeout_is_diagnosable_not_masked） |
| M2 | send() generic except 还原 `from None`、去 reason/error_type | 原生 test_asyncio_compat | **rc1，3 errors**（timeout/internal_error/incident_shape 三例） |
| M3 | recovery 去 error_type 读取与 finish 传参 | 原生 test_asyncio_compat | **rc1，1 error**（test_internal_error_reason_and_type_reach_status_audit） |

恢复后：原生 rc0（103 例）、模拟 rc0（84 例）。

**完整门追记（2026-11-23T10:1xZ）**：claude profile 1314/1314 rc0；codex profile 1314 例收齐、仅 `test_guide_staging.GuideRealAdapterBoundaryTest.test_claude_stream_json_user_frame_boundary_counts_zero_one_two` 红（"timed out waiting for adapter boundary"）。**基线对照已核**：在 2c16b482 干净 worktree（/tmp/wt-r64a-base）单跑同件，SH_DRIVER=codex 同样红（3/3 复现）、SH_DRIVER=claude 绿——**预存的 profile 相关失败，与本改无关**（本改不触 guide staging/driver）。按纪律不修无关 bug，报组长登记。用例总数 1314＝作者基线自报 1299＋本单新增 15，账合。

## 六、额外发现（本单不改，报组长裁定）

1. **setup.py:88 tomllib（3.11+）无守卫**：3.10 宿主走 MCP 配置（configure_mcp）会 ModuleNotFoundError。属 setup 路径、非出站路径，超出本单「出站全失败」范围；建议另单处理（守卫导入或业主裁定最低版）。已在 README 兼容性节登记为已知缺口。
2. **update_launcher/cwd_import.py:36 的 3.11 门**：dw123 不可变根启动校验的安全约束，与 asyncio 无关；3.10 宿主若走该 launcher 布局会 startup_refused(exit 78)。本单不动安全门；sumcue9b 走 run.sh 布局不受影响。
3. **Mac 构建入口 3.11+**：构建时约束，非运行时承诺，不改。
4. 测试客户端 5 文件 10 处 asyncio.timeout 已随本单改齐（§四）。

## 七、复现与交接

- 工作树：`/home/is3/dw-r64a`（dingwei 仓库 worktree，分支 qwen38mvb4/r64a-helper-py310-20261123）。
- 日志（本席本机 /tmp）：native-outbound2.log（原生 103 例）、sim310b.log/final-sim.log（模拟 84 例）、m1.log/m2b.log/m3.log（三刀红）、helper-gate-r64a.log（完整门）。
- 下一步：组长复核 → 随 r64 发版（发版后 sumcue9b 删垫片重启，E-01）；tomllib 缺口另单。
