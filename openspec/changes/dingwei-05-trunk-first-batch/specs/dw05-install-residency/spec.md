# Spec Delta

## Purpose

本变更把 bridge 的常驻形态从「随 Orca 插件 worker 起落」改为「操作系统自己的用户级常驻机制，基线是登录期间在线」，并把一键安装的边界定死在「全程不提权」，目的是让 Linux、macOS 与 Windows 三家用同一条不需要管理员的安装路径装起来。涉及三家常驻模板、安装脚本与 Orca 插件侧的适配器三处。

## ADDED Requirements

### Requirement: DW05-IN-001 一键安装不提权，常驻基线是登录期间在线

一键安装 MUST 全程不提权。常驻基线 MUST 是「登录期间在线」：Linux 用 `systemd --user` 且 MUST NOT 要求 `enable-linger`，macOS 用 LaunchAgent，Windows 用当前用户的登录自启计划任务。末次注销时常驻体 MUST 停止，重新登录时 MUST 自动恢复。LaunchDaemon 与 Windows 服务 MUST 只作为需提权的加强项单列一步。bridge 的 durable 队列 MUST NOT 依赖 Orca 插件 worker 的生命周期。

#### Scenario: DW05-IN-001-S01 Linux 基线不要求 linger

- **WHEN** 在 Linux 上按基线路径安装
- **THEN** 安装 MUST 只用 `systemd --user` 层面的命令，MUST NOT 要求 `loginctl enable-linger`、MUST NOT 要求任何 root 或 polkit 授权

#### Scenario: DW05-IN-001-S02 macOS 与 Windows 基线不要求管理员

- **WHEN** 在 macOS 上装 LaunchAgent，或在 Windows 上装当前用户的登录自启计划任务
- **THEN** 两者 MUST 都在用户自己的目录或用户任务范围内完成，MUST NOT 要求管理员；Windows 任务 MUST NOT 以最高权限运行

#### Scenario: DW05-IN-001-S03 末次注销时常驻体停止

- **WHEN** 该用户在某台机器上的最后一个登录会话结束（基线路径，未开 linger、未装 LaunchDaemon、未装服务）
- **THEN** bridge 常驻体 MUST 随之停止，该机器 MUST 不再接收消息；Hub 侧 MUST 把这台设备记为离线并把待投件留着，MUST NOT 据此发故障告警

#### Scenario: DW05-IN-001-S04 重新登录时自动恢复

- **WHEN** 该用户重新登录同一台机器
- **THEN** 常驻体 MUST 由该系统的登录自启机制自动起来、无需人工动作，并 MUST 按 `DW05-DL-003-S07` 续投原消息；三家 MUST 各有一条实测读数

#### Scenario: DW05-IN-001-S05 多会话时不提前停止

- **WHEN** 该用户在同一台机器上有多个登录会话，其中一个结束而另一个仍在
- **THEN** 常驻体 MUST 继续运行，MUST NOT 在非末次注销时停止

#### Scenario: DW05-IN-001-S06 加强项单列且显式标注

- **WHEN** 使用者想要「注销后仍在线」
- **THEN** 安装说明 MUST 把 Linux 的 `enable-linger`、macOS 的 LaunchDaemon、Windows 的服务各写成单独一步并显式标注「这一步需要管理员」，MUST NOT 把它们混进一键流程

#### Scenario: DW05-IN-001-S07 装插件只需一次看清权限后的同意

- **WHEN** 在 Orca 宿主上安装配套插件
- **THEN** 流程 MUST 是一条 install 命令加一次 `--approve`；安装包里 MUST NOT 含任何 token、凭据、env、飞书 AppSecret 或 Orca 配对链接

#### Scenario: DW05-IN-001-S08 常驻体不随 Orca 的生死连坐

- **WHEN** Orca 被停止、崩溃或升级
- **THEN** bridge 常驻体 MUST 仍在运行并持有 durable 队列与出站连接；Orca 侧插件只是断线，MUST NOT 导致消息丢失

#### Scenario: DW05-IN-001-S09 崩溃由操作系统拉起

- **WHEN** bridge 常驻体进程崩溃
- **THEN** 它 MUST 由所在系统的常驻机制自动拉起，恢复后实际交付次数 MUST 仍恰好为 1；重启限频触发时 MUST 在面板与日志里写明，MUST NOT 静默停住

#### Scenario: DW05-IN-001-S10 插件通道是本地 IPC 而不是监听端口

- **WHEN** 安装完成后检查该机器的监听面
- **THEN** bridge MUST NOT 出现任何 TCP LISTEN 项（含回环）；它与 Orca 插件之间 MUST 走仅当前用户可访问的本地 IPC，因此安装与启动 MUST NOT 触发防火墙入站弹窗、MUST NOT 需要任何入站例外

#### Scenario: DW05-IN-001-S11 源码只经 Git 取得

- **WHEN** 在任一系统上取得 bridge 与插件的代码
- **THEN** MUST 只经 Git 托管取源并钉死具体 commit；URL 里带 token 的取源方式 MUST 被拒；发二进制制品 MUST NOT 是 0.5 第一批的交付方式
