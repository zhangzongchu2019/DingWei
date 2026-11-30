# r69 浏览器门唯一红定因：item6 与 main 预存 HD2 回归的规格冲突（非负载、非环境、非多件相互作用）

## 现象

全量浏览器（SOURCE ea72111ad，82 格不选格，Chromium＋WebKit）aggregate_rc=2。唯一红：console_hide_dissolved_chromium 与 console_hide_dissolved_webkit，各 1 例＝HD2「dissolved group external leaves menu on refresh; valid-group external stays; history stays」，page.waitForFunction Timeout 8000ms。其余 80 格全 rc0（含组长点名 console_pwa_webkit／console_pwa_real_webkit 两腿 rc0，及 item1／item5／item6 各自新格全绿）。

## 隔离与对照（全部本席环境实跑，原始日志在各自目录）

| 树 | HD2 chromium | HD2 webkit | 证据 |
| --- | --- | --- | --- |
| 集成 SOURCE ea72111ad（全量） | FAIL | FAIL | browser-final/ |
| 集成 SOURCE（隔离复跑，load 9.4） | FAIL rc2 | FAIL rc2 | browser-hd2-isolate/ |
| main edb83a83（隔离） | PASS rc0 | PASS rc0 | browser-hd2-mainedb/ |
| main edb83a83＋item6 8a2742b6 scratch 合并（隔离） | FAIL rc2 | FAIL rc2 | browser-hd2-mainplus6/ |

⇒ 非负载 flake（隔离仍红）、非本席环境（main 同环境绿）、非多件相互作用（main＋item6 单件即红）。item6 候选 tip 8a2742b6 自身基线 3ee430cf 不含 console-hide-dissolved-regression.js（该格由 fec4f5a31 引入，fec4f5a31 不是 3ee430cf 祖先，实核）⇒ item6 复核（togpt60 PASS a5b6f0d8）的门从未跑过 HD2；r68 集成复核跑 HD2 绿时尚无 item6。冲突只在 r69 集成面暴露。

## 根因（代码级，定点探针实证）

HD2 属 main 预存格 view-service/console-hide-dissolved-regression.js（fec4f5a31「fix(console): dissolved state overrides stale online snapshot」引入，r68 线）。其断言（行 166-170）：解散后左栏 nav 内 #tempGroupsList 仍须含 AG8 与「已解散」（把左栏列表当「management history」）。

item6（coder56solzzc/console-hide-dissolved-groups-20261130）按自家已复核规格实现：
- TGM-001：左栏 MUST 排除已解散／到期编组 ⇒ console_auth.go renderTempGroups() 对 #tempGroupsList 加 .filter(tempGroupMenuActive)。
- TGM-002／TGM-S003：管理表仍含失效编组 ⇒ renderTempGroupWorkspace() 的 #tempGroupItems 用未过滤 tempGroupSnapshot；item6 自家新格 console-temp-group-menu-regression.js 断言「management history retains all six groups」（#tempGroupItems）且左栏过滤，两引擎 rc0。

定点探针（browser-hd2-probe/，脚本随附）：
- 集成树：HD2 行 161 过（bob 离 #a 菜单）；#tempGroupsList 仅 AG7、无 AG8、无「已解散」⇒ 行 166 waitForFunction 永等超时。开管理工作区后 #tempGroupItems 含 AG7＋AG8（AG8「已解散（owner）」）⇒ 历史未丢，只是按 item6 规格移到管理表。
- main edb83a83 树：#tempGroupsList 含「AG8 · bob_AG8.owner — · 已解散（owner）」⇒ HD2 绿。

## 定性

两个均已复核的件对同一 DOM 元素（左栏 #tempGroupsList）编码了互斥要求：main 预存 HD2 要求解散项留左栏带「已解散」标签；item6 TGM-001 要求左栏隐藏解散项（历史保留在管理表 #tempGroupItems）。item6 实现与其自家规格自洽，无实现缺陷；冲突是规格层，集成方无权改写候选或 main 回归，须组长裁定。

## 候裁定选项（供组长，不自行处置）

- 甲：授权集成分支追加一个回归对齐提交（孤立、test-only），把 HD2 的「history stays」断言从左栏 #tempGroupsList 改指管理工作区 #tempGroupItems（与 item6 TGM-002 及 item6 自家新格一致），引本定因件与 item6 复核 PASS a5b6f0d8；不改候选、不改产品运行码。
- 乙：退 item6 作者返工（若组长裁定左栏仍须留解散历史，则与 TGM-001 冲突，需先改规格）。
- 丙：r69 剔除 item6，五件先发（VERSION／SOURCE 须重定）。

裁定前集成分支不动（冻结于 SOURCE ea72111ad＋本证据提交）。
