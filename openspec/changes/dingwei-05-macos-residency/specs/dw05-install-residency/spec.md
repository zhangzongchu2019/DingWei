# Spec Delta

## Purpose

在通用安装基线之上补一组 macOS 与 Windows 专条：token 保管、常驻方式的边界、目录权限、重启与重登后的恢复、出站代理、安装前提，以及 Windows 的拉起与保活。通用基线仍以 `DW05-IN-001` 为准。

## ADDED Requirements

### Requirement: DW05-IN-002 macOS 的 token 保管：钥匙串与 Time Machine 排除两条都做

macOS 上的 token 保管 MUST 两条一起做，MUST NOT 以其一替代另一。一、钥匙串可用时档位 MUST 为 `keychain`，可用 token MUST NOT 明文落盘，且 MUST NOT 存在任何回落到明文的分支；钥匙串不可用时档位退为 `posix-file`（0600 文件加 0700 目录加启动校验权限位，不对即拒启）。二、**只要配置了备份目的地，token 目录就 MUST 在排除名单里**——判据 MUST 写成这条条件式规则，MUST NOT 写成「本机是否会被带走」。安装 MUST 执行 `tmutil addexclusion` 并用 `tmutil isexcluded` 回读核对，两个档位都 MUST 做；常驻体 MUST 在每次启动时再核一次。可核的判据是「备份里不得出现可用的 token」。

#### Scenario: DW05-IN-002-S01 钥匙串档下可用 token 不明文落盘

- **WHEN** 在有桌面会话、钥匙串可用的 Mac 上以 `keychain` 档启动常驻体
- **THEN** 可用 token MUST 只在钥匙串里，落盘文件 MUST NOT 含可用于鉴权的明文；`Describe()` 报的档位 MUST 是 `keychain` 并打进启动日志

#### Scenario: DW05-IN-002-S02 token 目录被显式排除在 Time Machine 之外

- **WHEN** 跑基线安装
- **THEN** 清单的 `timeMachine.exclusions` MUST 含 token 目录，`timeMachine.rule` MUST 把判据写成「只要配置了备份目的地，token 目录就必须在排除名单里」这条条件式，安装 MUST 对它执行 `tmutil addexclusion` 并以 `tmutil isexcluded` 回读到 `[Excluded]`
- **AND** 实跑这一半的证据 MUST 是**调用序列算完之后的最终排除状态**（add 之后又 remove 的 MUST 减掉），MUST NOT 只证明「曾经 add 过」，更 MUST NOT 以日志里出现某个词作为证据——`token` 这类子串在权限日志行里无条件出现，拿它当证据等于没核
- **AND** 下面三条变异 MUST 各自使本条转红：把 token 目录从**清单**的排除名单里拿掉；把 token 目录从**安装件实际执行的**排除名单里拿掉（例如只排日志目录）；add 之后再 `removeexclusion`（曾经排除过、最终没排除）

#### Scenario: DW05-IN-002-S03 两条都做，不以其一替代另一

- **WHEN** 档位为 `keychain`
- **THEN** Time Machine 排除 MUST 照做（清单的 `timeMachine.requiredRegardlessOfStore` MUST 为真），MUST NOT 因为「已进钥匙串」而跳过；清单的 `tokenStore.plaintextFallback` MUST 为假

#### Scenario: DW05-IN-002-S04 备份里不得出现可用的 token

- **WHEN** 在一台配了 Time Machine 目的地、装过 bridge 之后完成过至少一次备份的机器上，按核法说明的三步检索最近一份快照
- **THEN** 检出的每一份候选凭据 MUST 全部不能通过鉴权；只要任何一份能通过即判红。命中路径本身不判红，命中「可用的 token」才判红
- **AND** 该核法 MUST 是可执行的：核法脚本里每个变量 MUST 在同一段里赋值；检索词 MUST 由「读那个 token 文件」的命令替换得来；`grep -F` 的实参 MUST 是那个检索词变量的引用，**MUST NOT 是写死的字面前缀**。**这一条的承诺到此为止**：它只核**书写形状**，**MUST NOT 被当作「检索词真的取自当前 token 文件」的保证**——取样后用常量覆盖、改读仿造的兄弟文件、路径变量指向仿造路径等写法都绕得过去。

#### Scenario: DW05-IN-002-S05 排除失败即拒绝完成安装

- **WHEN** `tmutil` 不可用，或 `tmutil addexclusion` 失败，或回读不是 `[Excluded]`
- **THEN** 安装 MUST 以非零退出并点明失败项，MUST NOT 静默继续、MUST NOT 落下 plist
- **AND** 把失败吞掉（例如在该调用后接 `|| true`）MUST 使本条转红

#### Scenario: DW05-IN-002-S06 每次启动再核一次排除状态

- **WHEN** 常驻体启动
- **THEN** 它 MUST 用 `tmutil isexcluded` 再核一次 token 目录的排除状态；配置了备份目的地而该目录不在排除名单里时 MUST 报出来，MUST NOT 当作正常启动过去
- **AND** 清单的 `timeMachine.recheckOnEveryStart` MUST 为真并写明理由（备份目的地可能在安装之后才被配置）；把它改成假 MUST 使本条转红

### Requirement: DW05-IN-003 macOS 常驻方式：LaunchAgent 基线与 LaunchDaemon 特权增强的边界

LaunchAgent 在有人交互登录之前不会运行，把它当常驻服务器用时这是硬限制。安装说明 MUST 写明这一点；需要无人值守常驻的那一路 MUST 明确指向 LaunchDaemon 这个需要管理员的特权增强项，MUST NOT 让人以为 LaunchAgent 能兜。常驻方式 MUST 只在清单里声明一次，清单、plist 模板与安装件三处 MUST 一致；把落点从 LaunchAgent 偷换成 LaunchDaemon 而不同步改文档 MUST 被校验拦下。装常驻体这一步（含写 plist 与 `launchctl` 装载）任何一处失败时，安装 MUST 以该步专属的非零码退出并点明失败项。

#### Scenario: DW05-IN-003-S01 安装说明写明重启后到登录前不在线

- **WHEN** 读安装说明
- **THEN** 说明 MUST 含「这台机器重启之后，在有人交互登录之前，LaunchAgent 不会运行」这一事实与「把它当常驻服务器用时这是硬限制」的提醒
- **AND** 删掉该句 MUST 使本条转红

#### Scenario: DW05-IN-003-S02 无人值守常驻指向 LaunchDaemon 且标注需要管理员

- **WHEN** 使用者需要「无人登录时也在线」
- **THEN** 说明 MUST 有一节单独写 LaunchDaemon 并显式标注「需要管理员」，MUST NOT 出现任何把 LaunchAgent 说成能在无人登录时运行的表述
- **AND** 说明 MUST 把「注销期间仍在线」写成**已知缺口**并点名归到 LaunchDaemon 那一批，且 MUST 写明这是**有意分批**；只写「基线是登录期间在线」MUST NOT 被当作已经交代过
- **AND** 删掉该节、加入一句把 LaunchAgent 说成能兜的话、或删掉那条已知缺口，三者 MUST 各自使本条转红

#### Scenario: DW05-IN-003-S03 常驻方式三处一致，偷换即红

- **WHEN** 清单的 `residency.mode`、`residency.installPath`、plist 模板与 `install.sh` 的单一声明处被比对
- **THEN** 四者 MUST 一致为 `agent` 与 `~/Library/LaunchAgents`；任何一处改成 LaunchDaemon 形态而安装说明未同步改 MUST 使本条转红

#### Scenario: DW05-IN-003-S05 自动登录不作为无人值守的替代

- **WHEN** 文档提到「开启自动登录」
- **THEN** MUST 同时写明它的代价（开机即解锁的会话暴露给任何能接触该机器的人），MUST NOT 把它写成达成无人值守常驻的推荐做法
- **AND** 删掉代价那句 MUST 使本条转红

#### Scenario: DW05-IN-003-S06 安装任一步失败都非零退出并点明失败项

- **WHEN** 安装过程中任何一步失败（缺少常驻体路径参数、`launchctl` 不可用、plist 写入失败、权限位回读不符、Time Machine 排除失败）
- **THEN** 安装 MUST 以该步专属的非零码退出，并打印 `INSTALL_FAIL rc=` 加失败原因，MUST NOT 以零退出、MUST NOT 落下半套
- **AND** **参数校验 MUST 在动任何东西之前做**：参数不全时 MUST 零副作用——不建目录、不建文件、不执行任何 `tmutil` 排除、不写 plist
- **AND** plist 写入失败这一路（`rc=7`）MUST 有一个用例，它在 Linux 上就能造（把模板拿走即可）
- **AND** 把失败出口改成零退出 MUST 使本条转红

#### Scenario: DW05-IN-003-S07 plist 模板与生成结果里不得出现明文 token

- **WHEN** 核 plist 模板与安装生成出来的那份 plist
- **THEN** 两者的任何 `string` 或 `data` 取值 MUST NOT 是 token、凭据、口令或任何不透明的长串，键名 MUST NOT 是 token、secret、password、credential 一类；**不透明长串的判法 MUST 是「先放过结构上不可能是凭据的形态（绝对路径、模板占位），再判机密形态，最后才看白名单」**——机密形态至少要认：带点的 JWT、以及**剥掉分隔符后 24 位以上且大小写与数字齐全**的串（这一条覆盖带斜杠、带加号、带连字符、带等号与点分多段的 base64／base64url）。白名单 MUST NOT 排在机密判之前：那样它会把带点、带斜杠、带连字符的机密整串吞掉；plist 是这套件里唯一 0644 的落点，把机密放进去等于把 0600 那条地板绕开
- **AND** 下面五条变异 MUST 各自使本条转红：往 `EnvironmentVariables` 塞一枚明文 token；往 `ProgramArguments` 塞一枚明文 token；塞一枚**不含 token 字样的 JWT**；塞一串**带斜杠的 base64**；塞一串 **base64url 带连字符的 43 位密钥**

### Requirement: DW05-IN-004 macOS 的目录与权限：0700 与 0600，且不依赖调用方 umask

安装 MUST 对每个目录与文件显式设定权限位并回读核对，MUST NOT 依赖调用方的 `umask`：在 `umask 000` 与 `umask 077` 两种环境下装出来的权限位 MUST 都是 0700 与 0600。回读不符时 MUST 拒绝并点明哪一个路径不符，MUST NOT 默默改权限、MUST NOT 继续装。安装说明 MUST 写明权限位不防同一用户下的其他程序。

#### Scenario: DW05-IN-004-S01 两种 umask 下权限位都对

- **WHEN** 分别在 `umask 000` 与 `umask 077` 下跑安装
- **THEN** 状态目录、token 目录、日志目录 MUST 都是 0700，token 文件 MUST 是 0600
- **AND** 把 `chmod` 放松成 0755 与 0644 MUST 使本条转红

#### Scenario: DW05-IN-004-S02 权限位不符即拒且不默默改

- **WHEN** token 文件被改成 0644 之后再跑一次权限回读
- **THEN** 安装 MUST 以非零退出并打印 `PERM_BAD` 加期望值与实读值，MUST NOT 把它悄悄改回去就当通过
- **AND** 去掉回读拒绝（让回读恒返回成功）MUST 使本条转红

#### Scenario: DW05-IN-004-S03 说明里写明权限位不防同一用户

- **WHEN** 读安装说明
- **THEN** 说明 MUST 含「权限位不防同一用户下的其他程序」这一句
- **AND** 删掉该句 MUST 使本条转红

#### Scenario: DW05-IN-004-S04 别的用户读不到该文件

- **WHEN** 以另一个本机账号读 token 文件
- **THEN** 读取 MUST 失败

### Requirement: DW05-IN-005 macOS 的重启、注销与重新登录后的恢复

常驻体 MUST 由 launchd 负责拉起：plist 模板 MUST 同时带 `RunAtLoad` 与 `KeepAlive`，进程崩溃由 launchd 拉起而不是由任何看门狗脚本拉起。注销与重登的恢复语义沿用 `DW05-IN-001-S03` 与 `DW05-IN-001-S04`，本能力只补 macOS 侧的落点，MUST NOT 另立一套状态语义。

#### Scenario: DW05-IN-005-S01 注销重登后自动恢复

- **WHEN** 该用户在这台机器上注销后重新登录
- **THEN** 常驻体 MUST 由 launchd 自动起来、无需人工动作，并按 `DW05-DL-003-S07` 续投原消息

#### Scenario: DW05-IN-005-S02 plist 模板带 RunAtLoad 与 KeepAlive

- **WHEN** 核 plist 模板
- **THEN** 模板 MUST 同时含 `RunAtLoad` 为真与 `KeepAlive` 为真，清单的 `residency.crashRestart` MUST 为 `launchd-keepalive`
- **AND** 删掉 `KeepAlive` MUST 使本条转红

#### Scenario: DW05-IN-005-S03 崩溃后由 launchd 拉起

- **WHEN** 对常驻体执行一次 `kill -9`
- **THEN** 它 MUST 由 launchd 在重启限频之内自动拉起；限频触发时 MUST 在面板与日志里写明

### Requirement: DW05-IN-009 出站支持代理是一等要求，TLS 拦截型代理不得静默降级

bridge 的出站 MUST 能走系统代理或显式配置的代理：MUST 读系统代理设置（macOS 侧为 `scutil --proxy` 的那组开关），MUST 另给一个显式覆盖入口（只登记键名，值不进仓）。TLS 拦截型代理会替换证书链；遇到证书链被替换时，bridge MUST 拒绝连接并报出可排查的原因，MUST NOT 静默降级成不校验证书，MUST NOT 提供任何跳过校验的开关或回落分支。

#### Scenario: DW05-IN-009-S01 读系统代理设置

- **WHEN** 核清单与安装说明
- **THEN** `proxy.readSystemProxy` MUST 为真并写明它读的是哪组系统设置；安装说明 MUST 写明「bridge 的出站必须能走系统代理或显式配置代理」
- **AND** 把 `proxy.readSystemProxy` 改成假、或删掉说明里那一句，MUST 各自使本条转红

#### Scenario: DW05-IN-009-S02 显式覆盖入口只登记键名

- **WHEN** 核清单
- **THEN** `proxy.explicitOverrideKey` MUST 有值且只登记键名，MUST NOT 在仓内写任何代理地址、主机名或凭据
- **AND** 删掉该键 MUST 使本条转红

#### Scenario: DW05-IN-009-S03 证书链被替换时拒绝并报可排查的原因

- **WHEN** 出站握手时发现证书链被替换（TLS 拦截型代理的典型表现）
- **THEN** `proxy.tlsInterception.onChainReplaced` MUST 为 `refuse-and-report`、`insecureSkipVerify` MUST 为假、`degradationPaths` MUST 为空数组；安装说明 MUST 写明「遇到证书链被替换时拒绝并报可排查的原因，不静默降级成不校验」
- **AND** 下面两条变异 MUST 各自使本条转红：把 `insecureSkipVerify` 改成真；把 `onChainReplaced` 改成「警告后继续」

### Requirement: DW05-IN-010 安装前提：目标机不必装 Go

安装件有 `--bridge-bin` 这个入参，所以「目标机装了 Go」MUST NOT 被当作前提。默认路径 MUST 是「发预编译的原生制品、安装时经 `--bridge-bin` 指路」；「只发源码、目标机自己 `go build`」MUST 降级为可选路径并写明它要求目标机自备 Go 与 Xcode command line tools。

#### Scenario: DW05-IN-010-S01 目标机不必装 Go 写成明确前提

- **WHEN** 核清单与安装说明
- **THEN** `prerequisites.targetMachineRequiresGo` MUST 为假，安装说明 MUST 含「目标机不必装 Go」这一句，默认路径 MUST 是预编译原生制品经 `--bridge-bin` 指路
- **AND** 把该字段改成真、或删掉说明里那一句，MUST 各自使本条转红

#### Scenario: DW05-IN-010-S02 源码自建是可选路径且写明它的前提

- **WHEN** 读安装说明
- **THEN** 说明 MUST 把「只发源码、目标机自己 `go build`」写成**可选**路径，并写明它要求目标机自备 Go 与 Xcode command line tools
- **AND** 删掉该句 MUST 使本条转红

### Requirement: DW05-IN-011 Windows 常驻：「拉起」与「保活」是两条，各自验

登录自启的计划任务只管把进程起起来，进程被强行结束后它不会再拉。因此 Windows 侧的常驻 MUST NOT 只写一个登录自启任务：**「拉起」与「保活」MUST 写成两条分开的判据，各配变异**；MUST NOT 把「任务注册成功、启动后两秒内拉起」当作常驻已验。保活 MUST 由二者之一提供：给任务配失败重启设置（重启次数与间隔），或另置看门狗。

#### Scenario: DW05-IN-011-S01 拉起：登录自启任务把常驻体起起来

- **WHEN** 以当前用户、`RunLevel=Limited` 注册登录自启任务并启动它
- **THEN** 常驻体 MUST 被拉起，且全程 MUST NOT 需要管理员

#### Scenario: DW05-IN-011-S02 保活：强杀之后必须有人把它拉回来

- **WHEN** 常驻体被强行结束
- **THEN** 它 MUST 在限定时间内被重新拉起；**登录自启任务本身不提供这一条**，所以 MUST 另给保活机制（任务的失败重启设置或另置看门狗），并 MUST 把它写成与 `S01` 分开的一条判据
- **AND** 把保活机制改写成「由登录自启任务顺带提供」MUST 使本条转红

