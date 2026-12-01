# S-INJECT-SAFETY-20261201 候选交件

收件：opus50tc2k.zzc；承办：coder56solzzc.zzc。依据裁定补231，基 main `edb83a8345e4599caf938b65c36b38e453fdd9fd`；输入 qwen38mvb4/ext-helper-lite-design-20261201@09699d6a 第4.1～4.3节。目标 r70；未部署、未推 main，未改 VERSION。结论为承办候选，待独立复核。

## 坐标

- 仓库 `ssh://git@git.code.tencent.com/wego-ai/dingwei.git`。
- 分支 `coder56solzzc/inject-safety-20261201`。
- 产品及正式回归源码锚 SOURCE：`0b9c17cd243a11a673462430e9d14059ea57b833`；tree `963807db678cf8cca8f9b03093abf21cce3c051b`。
- 链：211ca0ae0（实现、回归、OpenSpec）→85d2b180f（四个明确授权的 helper 审计路径）→dea7b9506（控制心跳不延长独立 View 解锁期限、真实界面等待探针）→0b9c17cd2（可选适配器兼容、状态栏继承恢复、测试统一HOME隔离、完整tmux撤修）。没有改写历史。
- 交件 tip 与 ls-remote 原行见交件信；其后的验证工具修正及报告追加须分别列明，不冒称源码门跑在证据尾提交。

## 行为和验收对应

| 项 | 实现 | 验证 |
|---|---|---|
| View 草稿主路径 | 页内保存完整字符串、selectionStart/End/Direction、scrollTop；准备后清空可见框，所有已登记写页确认才给 helper grant；成功后显示「已插入来自 X 的消息」1秒，再恢复 | 双引擎 Unicode/换行/空格、反向选择区、原生替换编辑、1秒提示及无自动业务POST |
| 恢复期键入 | 焦点进入独立原生 textarea，在旧草稿副本上排队编辑；恢复旧值/光标后应用队列；IME正在组合时不确认准备，已进入队列的组合不被销毁 | 双引擎原生Unicode编辑、独立textarea结果对照、composition边界、abort恢复、邻页不变 |
| 模态守卫 | tmux与PTY注入前和锁内重核当前可见画面；模态优先于提示符；PTY有界VT屏幕跟随清屏/局部重绘，旧引用不当成活菜单 | Codex0.172.0及Claude2.1.215 × tmux/PTY四格；运行期权限菜单回归；0次物理按键尝试 |
| tmux人工草稿 | capture-pane含SGR＋真实光标行；非空、多行或不明即保留投递；Codex灰色占位符与真正输入的同文区分 | 真Codex空框/人工草稿；真tmux cooked CLI的人工行与投递是两条独立提交 |
| 等待和提醒 | 原投递ID与FIFO留在持久inbox；状态栏仅数量/类别；阈值60秒、刷新间隔5秒后提醒、继续等，不强制、不丢弃，清空后恢复原状态栏 | 持久worker发生idle翻转仍busy，恢复后d1/d2有序；真实tmux61秒等待及状态恢复 |
| 授权/代际 | 原/input的legacy writer/token或VS V2页授权/服务签名、nonce/request；事务绑定当前sessionClient、随机epoch/transaction及写页；只读、旧页/旧事务不能放行 | 真Hub HTTP＋WS多写页屏障、错误epoch/旧事务/只读拒绝；proxy能力引导头防伪；VS V2控制不续用户写入期限 |
| 未知结果 | grant前不可写；物理发送可能已开始的错误不透明重注；commit通知队列满则隔离后续注入，待连接重同步 | 无grant/断线/reconnect/队列满回归；业务撤修矩阵 |

草稿**正文只留页面内存**；helper协调事务，不回传、落库或记录正文。新控制是短期内存事件，绕过业务历史、AMR和模型投递；原始收发信、写权与投递确认边界保留。Hub出页前剥除调用者伪造的能力引导头，只从已认证helper能力生成；老helper不激活页面握手。

## 必需门及补充验证（截至2026-12-01T06:37Z）

| 检查 | 实际锚/读数 |
|---|---|
| 完整 run-build-tests | 最终SOURCE 0b9c17cd2，2026-12-01T06:23:48.165886+00:00～2026-12-01T06:35:17.881774+00:00，rc0；helper claude/codex各1381例（1369+12）、inventory101；BUILD_TESTS_OK helper_profiles=2 python=27 shell=2 |
| OpenSpec全量strict | 最终SOURCE 0b9c17cd2，74 passed / 0 failed |
| 新浏览器双引擎 | 注入安全套件 Chromium141.0.7390.37 / WebKit26.6均rc0：草稿、选择区、编辑队列、1秒提示、abort、composition边界、旧epoch、只读及邻页 |
| 真CLI | 0b9c17cd2独立诊断run real-cli-permissions-diagnosis rc0：Codex0.172.0、Claude2.1.215 × tmux/PTY四模态腿各0次注入按键尝试，另Codex真实空框/人工草稿腿绿（共5格）。本次没有触发可选/permissions预置，仍是启动模态；不宣称测过受权命令执行 |
| 真实等待 | 0b9c17cd2，real-status-bounded rc0；60秒阈值＋5秒状态刷新，实测61.522秒显示超时提醒，pending=2、不注入、原继承状态恢复 |
| 正式撤修矩阵 | 最终SOURCE 0b9c17cd2，7/7业务红：模态、完整tmux草稿检查、连接代际、排队编辑、清空、1秒提示、Hub确认epoch。matrix总rc0表示每刀非零且命中相应断言，不是产品测试全绿 |
| 补充PG整包 | 早期85d2b180f锚m8 PG strict rc0：顶层1070 PASS/11 SKIP；含子场景1852 PASS/29 SKIP，0 FAIL；最终0b9c17cd2整包复跑**RUNNING**，本次不冒称最终锚已经跑完 |
| 额外全量浏览器 | 三轮均未选格；最终0b9c17cd2这一轮**RUNNING**，不能计作全绿。新套件已登记SUITES；必需的双引擎专用验收已完成。结束后的完整原始日志和读数另补证据坐标，不动实现锚 |

所有已结束门的START/RUN、df、原始stdout/stderr原样gzip，SHA256SUMS覆盖evidence全体文件；未结束门本次不截断复制成“原始整跑日志”。官方Go1.22.2、锁定venv、显式隔离HOME/WP/短TMPDIR、本机临时PG；继承SH_/DINGWEI_未带入，无现网库/凭据。源码锚冻结后只补报告与证据。

## 撤修与真实失败

正式7刀的具体替换、命令和断言见tools/verify-inject-safety-mutations.py；raw在evidence/gates/fix/mutations及observations/inject-safety-mutations-final3-20261201。

未删掉失败：
- 早期完整门两轮rc1，包含可选adapter缺字段、AST取消夹具、模拟tmux未提供capture输出、新测试漏接统一HOME隔离；42例针对回归先过，再在最终锚重跑完整门rc0。旧粘贴/取消断言未删除或放宽，只给模拟tmux补真实空框/光标读数。
- 最初状态恢复把继承选项变成显式空值，真实等待探针红；已修为保留“未本地设置”的状态，最终真实长等待与正式测试均绿。固定61秒观测也可能早于5秒刷屏点，因此单列实测61.522秒，不伪称精确60秒墙钟完成。
- 初版tmux刀只删一处分支，最终复跑仍被另一检查挡住而rc0：**该次不算有效刀**。最终矩阵改删整个tmux输入检查，红在InjectionHeld/无混合提交断言。
- 真CLI首轮代理隔离让Claude在页面前启动可用性检查失败；旧Codex0.3秒取屏探针在负载下提前读取，后改等真实draft条件。另有新启动Codex直接到普通输入框、没有模态的run，预置条件不足，原记录保留，不能拿这些run声称模态保护通过或撤修有效。独立run在实际模态出现时才验证0按键，并保存实际屏幕。真CLI额外删保护的聚合脚本也有预置未成立的腿，其rc1/无效腿保留，不塞进7刀通过数。
- 额外VS解锁期限刀有效红（控制不得算用户写入活动）；正式回归保留人类输入仍续正常写期限、未授权403、混合控制/正文400。

recipes保留本机原始探针及runner（含本机路径）；重放时以独立clone根替换路径，不把临时HOME、凭据或私态带走。源工具在Git，消息只交坐标。

## 边界、风险和交付安排

1. 直接tmux客户端不受helper写锁控制：capture与send之间仍可能有人抢键，不能对第三方键盘作原子抢占承诺；本单按要求作非空/未知延期兜底，View事务是推荐主路径。未知CLI编辑画面保守等待，需人工处理而不猜测输入为空。
2. 真CLI四格观察的是新隔离配置下实际出现的登录/引导/主题模态；运行期权限确认的形态由正式回归钉住，没有调用真实账户执行受权操作。真Codex草稿腿只输入夹具草稿，不回车、不发送模型请求；本机provider为合成夹具，不借生产凭据。Claude启动的匿名可用性检查需要网络，不能宣称整个真CLI探针全程无网络。
3. 浏览器真实原生编辑和Unicode已跑；composition事件是测试驱动的边界，不声称覆盖某台Mac上所有系统输入法。页面崩溃/浏览器关闭会丢内存草稿，本单不增加草稿持久化。
4. 准备/控制不可用时保留投递，不强行发送；物理I/O结果未知时保留“不透明重注”的失败语义。未知通知使后续注入等待重同步，优先避免重复而可能影响可用性。
5. 完整View草稿事务需helper、Hub、View相应版本配套；旧Hub只使用本地模态/草稿守卫，旧页面不具备新提示恢复交互。上线、helper版本位和独立复核由组长另排，本单不自行部署或验收。
6. 原冻结分支未动；本候选完成必需验收后，按顺序开始S-VIEW-FILE-TREE-DESIGN，只写设计。额外整包/全量运行继续，待结束另补证据。

## 2026-12-01复核返工最新入口

以上保留原候选历史。最新候选见[REWORK.md](REWORK.md)，产品/常驻测试SOURCE2a3c16502cd9af8ec51236f890cbea0a1931b561。完整门rc0、全量浏览器80/80 rc0、12业务红撤修；额外真CLI两轮各4/5且失败格不同，明确不合成5/5，详见新报告。旧失败均保留，不自行验收。
