# S-R64B-INTEGRATION 冲突与语义交叉

基线 `5e7bd343d2766ea08ef5d9a6803d8dd04e6abb82`，只按委派顺序 no-ff 合入五个冻结提交。每个 merge 的双亲见 `evidence/MERGES.json`；没有 rebase、force 或改写冻结输入。

| 步 | 路径／交叉 | 最终取舍及验证 |
|---|---|---|
| A | `internal/m8/reply_to_origin.go` 文本冲突 | 保留现网 r64a 的身份来源说明和 `job.sourceAgentID`；同时保留 A 的 `job.sourceCredential`。没有退回请求原席或同名查询。 |
| A | `internal/store/sqlite.go` 自动合并 | r64a 零写只读打开逻辑与 A 的 FR1 持久字段并存，不改已归档迁移。 |
| B | `tools/run-browser-regressions.py` 文本冲突 | 取并集：保留 r64a 三套 renderer 热修格，再加入账号页格。没有删除 suite。 |
| B | `internal/m8/console_auth.go` 自动合并 | 账号本人查看链接与现网 Console 布局、认证守卫并存。 |
| 未知投递 | `internal/store/sqlite.go` 三处文本冲突 | enqueue 的 16 个列、占位、实参一一对应，同时保留 `FR1OperationID` 与 `TargetAgentID`；SELECT/Scan 24 列保持同序。FR1 非空缺省和目标 nullable 处理分别保留。隔离库正式 API 两字段 roundtrip 及旧投递留存均通过。 |
| 未知投递 | `session_delivery_ack_v2_migration_test.go` 文本冲突 | 旧表夹具同时声明 FR1 列与目标列；没有删除原 ACK 断言。 |
| 未知投递 | `r63_integrated_migration_inventory_test.go` 文本冲突 | 固定清单为 83，尾部同时列 0083/0084；注释改为本次集成都已包含。不是删除固定清单或改为宽松下限。 |
| 未知投递 | Console 路由、认证、Hub、model 自动合并 | 保留 FR1 物理写前 admission 与新平台身份来源；未知投递新增 session 投影认证、TargetAgentID、快照管理器及接口。FR1 的 OperationID 不被替换为目标身份。四包全包及迁移 roundtrip 覆盖。 |
| PWA | Console 路由、认证、登录页自动合并 | PWA 公共静态入口、严格 SW scope、安全头及登录/登出 purge，与 B 的被动观察说明和本人查看入口、未知投递认证接口并存。 |
| PWA | renderer 与 `57c3e867` 三方自动合并 | 基为 `81b52f2f`，保留首部 PWA frame bootstrap，保留现网两行 grid、首屏主动 history、稀疏补页 5 页/8 秒上限及跨页 gap 合并，同时加入未知投递 UI。不得直接拿热修单文件覆盖 PWA。 |
| PWA | runner / selfhost 自动合并 | suite 并集从基线 62 到 68；保留 Chromium 和真 WebKit 的 PWA 正式腿、热修三套及账号页；selfhost 的通过计数和连接清理同时保留。 |
| MCP 文档 | 第五次 merge | 来件相对 merge-base 的新增改动全部在 docs/，没有额外产品修改。 |

## 实跑发现的语义冲突与最小修正

未知投递新下拉框首项没有 HTML `selected`。浏览器隐式选中后 `selected=true` 而 `defaultSelected=false`，PWA 原有 select 草稿保护因此把干净 renderer 当作未保存修改。两引擎原断言 `clean real Console and iframe allow confirmed activation` 都失败；这不是环境红。

产品提交 `d07cfba5b` 只给该下拉首项声明 `selected`。`internal/m8/pwa-assets/client.js` 与冻结 PWA 原件字节相同，没有绕过草稿、子 frame、在途写或来源保护。测试另提交：既保留原断言，又增加初始默认、改变筛选阻止更新、恢复默认允许更新三条。由于该区域无未知项时折叠，夹具显式打开 details，并用 force 选项选择真实 select；没有替换产品安全逻辑。中间两次夹具可见性超时如实留在 evidence，不计作通过。

双引擎正向各 12/0；隔离副本只撤 `selected`，替换次数=1，均 rc1，原业务断言必红。刀不修改主执行工作树。见 `PWA-COMPAT-KNIFE.json` 与两引擎 raw 日志。

## 版本元数据

单独提交 `1653c2e80` 升根 VERSION、Go、helper 到 0.2.3.45；version_test 的上一版改为 0.2.3.44。`TestR60ReleasePins` 的旧钉值 0.2.3.40 按本次版本改为 0.2.3.45，保留根/Go/helper 三项比较和 runtime lock 精确 SHA 断言；没有并入 r64b 登记的读 VERSION 重构或其他清单项。页面源码未写入 0.2.3.45。

## 本地操作错误与修复边界

初次本地冲突解决脚本断言失败后，因 shell 未启用 set-e 仍生成了含冲突标记的未推送中间 merge。随后修正，按原五输入和同顺序重建了**从未推送**的第三至第五 merge，最终树与修正后本地恢复树精确一致。第一、第二 merge 保持原提交。`LOCAL-REBUILD.json`、原日志及重建日志保留审计；错误中间 merge 不在交付祖先链。所有后续变更命令启用 set-e，源文件冲突标记核零。未改写任何受审冻结件或远端已推提交。
