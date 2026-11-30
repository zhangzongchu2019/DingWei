# S-CONSOLE-HIDE-DISSOLVED-GROUPS-20261130 候选交件

本次补上临时编组条目本身的左栏过滤：已解散或已到期的不再显示，有效编组保持名称、顺序与点击行为。管理历史仍在原编组工作区，不新增“已解散N个”折叠入口。以下是作者本地验证，不代替独立复核；未部署，目标r69。

## 来源与坐标

- 派单：S-CONSOLE-HIDE-DISSOLVED-GROUPS-20261130；裁定 `review/opus50tc2k/rulings@97d472c63`，㊿-补217。按用户指定从 main `3ee430cfc95f11b1543e060eb227d0e4793241aa` 建分支。
- 仓库：`ssh://git@git.code.tencent.com/wego-ai/dingwei.git`。
- 分支：`coder56solzzc/console-hide-dissolved-groups-20261130`。
- 固定产品/测试 SOURCE：`7c8858fa23721467e6b97fb2afac7948f8c647c8`。正式门从该提交的隔离工作树运行；最后只追加任务记录、报告与原始证据，产品与测试字节不再变。
- 最终tip、tree及ls-remote原行在交件信，源码/提交范围和文件hash见evidence/SOURCE-FILES、scope/SOURCE-SCOPE。

## 行为与实现

`internal/m8/console_auth.go` 新增纯显示判据 `tempGroupMenuActive`：`dissolved_at`有值即隐藏；可解析的`expires_at <= Date.now()`也隐藏。`renderTempGroups`只对左栏使用`.filter`结果，不原地修改快照。过滤后为空则隐藏整个左栏栏目。

没有增加折叠入口，是因为既有编组管理工作区仍按完整快照显示失效历史，可沿原入口检查详情。过滤不改变后端API/权限/存储，未改到期或解散语义；缺失或无效的期限沿用旧的兼容显示，避免误隐藏旧形状条目。时间每次渲染重算，沿用原刷新，不新增计时器。后端仍独立拒绝失效编组的通信，菜单不是授权边界。

运行产品改动仅该Go模板中的一个判据与一处列表过滤。另有正式浏览器回归 `view-service/console-temp-group-menu-regression.js`、全量runner两引擎登记，以及OpenSpec最小基线/增量。未改helper、协议、VERSION、r68已交付的外部会话/页签策略或任何冻结分支。

## 双引擎回归与撤修

使用真实Go Console模板和本机HTTP合成API；无生产数据或在线席位。Chromium、WebKit各执行以下五格：

| 格 | 业务断言 |
|---|---|
| HG01 混合快照 | 已解散（期限仍在未来）、仅到期、恰好到期均不出现在左栏；未来有效与旧形状未知期限项保序保名；管理历史完整 |
| HG02 全失效 | 左栏栏目隐藏、按钮为0，快照和管理表仍保留三条失效历史 |
| HG03 本地到期 | 客户端时间到已知期限，未收服务器dissolved_at也能在重新渲染时隐藏，不额外请求 |
| HG04 读取失败 | 已成功的有效列表不被503清空，邻页状态不变 |
| HG05 用户解散 | 成功POST后服务器仍保留历史行，刷新即移除左栏按钮；只有用户确认的那一次POST |

五邻页检查真实iframe/tab对象、src、contentDocument、合成输入草稿及原选中状态。用户主动打开编组工作区后，选中变化是正常动作，该阶段只核五邻页对象/文档/草稿不重建。

最终同脚本在独立`3ee430cf`工作树两引擎均红于HG01 `MENU_INACTIVE_VISIBLE`，而非依赖或启动失败；测试脚本作为已知新增文件复制过去运行，完成后仅移除该复制件，基线产品字节不变。固定源码上两引擎各5/5绿。

三类撤修分别只去解散判据、去到期判据、撤掉整个过滤。每类在两引擎均红于HG01可见条目断言（共6有效红刀）；每引擎矩阵前后五格均绿。变异只改实际模板生成HTML的对应产品片段，锚点必须唯一，未修改Go源码。原始命令/输出及矩阵JSON均入evidence/knives-inner。

## 完整门

| 门 | 实测结果 |
|---|---|
| 旧产品最终同脚本，双引擎 | 各rc1，准确红在HG01失效菜单可见断言 |
| 固定产品双引擎及矩阵恢复 | Chromium/WebKit各5/5、rc0，五邻页稳定 |
| 撤修 | 每引擎解散/到期/整段过滤3刀rc1，全在HG01业务断言红；矩阵前后各5格绿 |
| m8整包PG strict，基线3ee | rc0；1850 pass/29 skip/0 fail；顶层1068/11/0 |
| m8整包PG strict，候选7c | rc0；1850 pass/29 skip/0 fail；顶层1068/11/0 |
| SKIP双向差集 | 仅基线0、仅候选0；完整用例名和跳过输出附证据 |
| 全量browser runner | rc0；76/76，含新双引擎登记，无选格；真实180秒空闲门原样执行 |
| 完整run-build-tests | rc0；helper Claude/Codex各1368（1356＋12），Python27文件共316例，shell2；BUILD_TESTS_OK |
| OpenSpec strict | 固定SOURCE all strict 72/0；文档收口后再核72/0、rc0 |

每门前先df，普通uid1001；allowlist环境，独立HOME/短TMPDIR/测试库和loopback地址，剥离在线SH/DINGWEI变量及凭据。m8候选和基线均为完整包，未选用例；全量browser没有选格或加速真实空闲时间。复用runner的environment说明残留旧单的“no whole PG/browser package claim”，不控制执行；本次范围以明确的RUN.command、Go JSON和76套receipt为准，旧metadata未改写。

## 兼容试合

在Git对象中分别对冻结r68-v2 `a1c2a44f`及启动守卫候选`5e8f698e`执行merge-tree，均rc0、无冲突。原始输出及临时树hash入scope。只写临时对象，没有移动这些分支、没有在本候选合入它们；不声称已完成r69实际集成或发布验收。

## 原始失败与环境边界

早期进展误沿用其他分支的78套browser和Python313例；正式按本次清单与原日志核为76套（3ee的74加本次2）、Python27文件316例（view_service47例）。实际门命令及退出码未变，旧进展不改写。

首版回归在旧产品两引擎准确红于HG01。加产品过滤后，首轮历史表断言得到0行，因为夹具还没有打开懒创建的管理工作区；这是测试初始化缺失，不是产品历史丢失。补上先打开工作区、再建立五邻页基线后，两引擎五格通过；又用最终相同脚本在旧产品确认HG01业务红。所有初轮记录保留，未抹除或重标成功。

浏览器使用既有用户态环境：Chromium API1.56.1/浏览器141.0.7390.37；WebKit通过既有adapter转API1.63.0/浏览器26.6。相关文件现算hash与先前已核环境一致；未装系统包、未改工具适配器。runner与日志分别记录真实引擎，不把两者笼统写成同一个API版本。

原始日志gzip逐字节保存，INDEX记压缩前后hash，SHA256SUMS覆盖全部证据（不含自身）。本单不宣布独立PASS，也不因本候选获得部署权限。历史缺口只读诊断及默认规则下发依派单在本单交件后另行推进。
