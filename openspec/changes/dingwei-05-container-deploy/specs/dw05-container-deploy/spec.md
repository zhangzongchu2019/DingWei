# Spec Delta

## Purpose

本变更把 0.5 Hub 的部署形态写成一套可评审的容器制件，每条判据各带校验脚本与变异，目的是让建用户、建目录、起容器时逐条有靶子可打。涉及容器构建定义、宿主落点与权限、systemd 常驻与资源限额、备份与恢复演练、nginx 入口 include 与同源会话补偿、上线前只读核查六处。

## ADDED Requirements

### Requirement: DW05-CT-001 容器制件与可复现构建

0.5 Hub 的镜像 MUST 只含 0.5 Hub 自己，MUST NOT 含 PostgreSQL、Redis、Kafka 一类外部组件，也 MUST NOT 含 shell 与包管理器。构建 MUST 可复现：工具链钉死、不注入构建时间、基础镜像按 digest 钉死。产物版本 MUST 与 git 坐标绑定，且二进制自报的 commit MUST 与注入值一致。构建上下文 MUST 按 commit 导出，MUST NOT 把活工作树整个送进构建。镜像层落在哪块盘 MUST 写进文档并由只读命令核实。

#### Scenario: DW05-CT-001-S01 最终镜像里只有一个 Hub 可执行件

- **WHEN** 把最终镜像展开成根文件系统并扫描
- **THEN** 可执行的常规文件 MUST 恰好一个且为 `/app/dw05hub`，MUST NOT 出现 PostgreSQL／Redis／Kafka／MySQL／Mongo／nginx 一类组件，MUST NOT 出现 shell、包管理器、curl/wget 或任何解释器，且 MUST NOT 出现 `.env`、私钥一类凭据件
- **AND** 该二进制 MUST 是静态链接的 ELF（distroless/static 里没有动态链接器可用）

#### Scenario: DW05-CT-001-S02 产物版本绑 git 坐标

- **WHEN** 执行发版构建
- **THEN** `SOURCE_COMMIT` MUST 必填且为 40 位小写十六进制、MUST 等于 HEAD、工作树 MUST 干净，否则构建 MUST 拒绝
- **AND** 构建 MUST 用 `-trimpath -buildvcs=false` 并把 commit 注入 `internal/version.Commit`，MUST NOT 注入构建时间
- **AND** 镜像 MUST 带 `org.opencontainers.image.revision` 等于该 commit，且构建层内 MUST 核对二进制自报的 commit 与注入值一致
- **AND** 两个基础镜像 MUST 按 digest 钉死；digest 未填时发版构建 MUST 拒绝

#### Scenario: DW05-CT-001-S03 构建上下文与构建闸的位置

- **WHEN** 准备 docker 构建上下文
- **THEN** 上下文 MUST 由 `git archive <commit>` 导出，MUST NOT 是当前工作树（未跟踪的 env 与凭据因此进不了上下文）
- **AND** 构建闸 MUST 在宿主上、在 docker build 之前跑过；构建阶段 MUST NOT 为了在层内跑闸而安装解释器
- **AND** 构建 MUST 为多阶段，最终阶段 MUST NOT 出现任何 `RUN`

#### Scenario: DW05-CT-001-S04 镜像层不落系统盘

- **WHEN** 评估容器化对目标机容量的影响
- **THEN** 文档 MUST 写明镜像层、容器可写层与构建缓存全部落 docker 的 data-root `/srv/docker-data`，因此 MUST NOT 计入 `/` 的用量
- **AND** 上线前核查单 MUST 用 `docker info` 读出 data-root 实际值，MUST NOT 按记忆断定

### Requirement: DW05-CT-002 宿主落点、系统用户与权限

0.5 MUST 用一个专用的、不可登录的系统用户，uid/gid MUST 固定且与容器运行 uid 同号。数据目录 MUST 全部落在 `/data` 下，`/` 上 MUST 只有体积以 KB 计的配置文件。目录与文件权限 MUST 在清单里写死并按绝对值校验，MUST NOT 依赖 umask。库、WAL 与备份目录的位置与权限 MUST 各自写明。

#### Scenario: DW05-CT-002-S01 专用系统用户

- **WHEN** 在宿主上创建 0.5 的运行账号
- **THEN** 它 MUST 是 uid/gid 均为 2005 的系统用户，登录 shell MUST 是 nologin 或 false，MUST NOT 建 home
- **AND** 容器 MUST 以 `--user 2005:2005` 运行；宿主属主与容器 uid MUST 同号，否则 bind mount 写不进去

#### Scenario: DW05-CT-002-S02 数据落 /data，/ 上不放数据

- **WHEN** 核对落点清单
- **THEN** 每一条数据落点 MUST 在 `/data/` 之下；`/` 上只允许两类非数据落点——配置 `/etc/dingwei-dw05/` 与代码 `/opt/dingwei/dw05/`，两者合计 MUST NOT 超过六个条目，且其中 MUST NOT 有 runtime 条目（运行期自己长出来的即数据）
- **AND** 清单里标为 required 的落点 MUST 都已存在

#### Scenario: DW05-CT-002-S03 权限按绝对值写死

- **WHEN** 校验落点权限
- **THEN** 每条路径的 mode MUST 等于清单里写的四位八进制值，MUST NOT 按「不比 umask 松」这种相对口径判
- **AND** 建目录命令 MUST 显式给 mode（`install -m` 或 `chmod`），MUST NOT 依赖进程的 umask
- **AND** 清单**自身**MUST 过权限下限：任何条目 MUST NOT 带 group/other-write 位；`db` 与 `backup` 之下的条目 MUST NOT 带任何 group/other 位；只有 `image.env` 允许 other-read 且 MUST 在用途字段里写明「无密钥」
- **AND** 部署手册里那张落点表 MUST 与清单逐行一致（路径与 mode），少抄、多抄、值不同都 MUST 判红
- **AND** 判据脚本的循环 MUST NOT 写成管道子 shell：那样「权限不合格」会丢掉退出码、调用方读成绿

#### Scenario: DW05-CT-002-S04 库、WAL 与备份目录各自的位置与权限

- **WHEN** 核对库与备份面的落点
- **THEN** 主库目录 MUST 是 0700、主库与 WAL、shm 文件 MUST 是 0600 且 MUST 与主库同目录同卷
- **AND** 备份目录 MUST 是 0700，备份目录下的**任何**文件 MUST 是 0600（不只是刚产出的那一刻）

### Requirement: DW05-CT-003 常驻、只监听回环、资源限额与日志

0.5 Hub MUST 以 systemd 单元常驻并带重启限流。宿主侧 MUST 只在回环上发布端口，MUST NOT 出现 `0.0.0.0` 发布、`--publish-all` 或 `--network host`。资源限额 MUST 落在容器侧（单元侧的 `LimitNOFILE`／`MemoryMax` 管不到容器内进程），取值 MUST 有依据。日志 MUST 去 journald，MUST NOT 落容器 json-file。镜像引用 MUST 按不可变的 ID 钉死。

#### Scenario: DW05-CT-003-S01 宿主侧只在回环发布（静态判据）

- **WHEN** 校验 systemd 单元的 `ExecStart`
- **THEN** 它 MUST 恰有一条 `--publish` 且为 `127.0.0.1:8905:8905`，MUST NOT 出现 `--publish-all`／`-P`，MUST NOT 出现 `--network host`，并 MUST 显式写 `--network dw05-net`
- **AND** 容器内监听 `0.0.0.0:8905` MUST 被视为本方案要求的形状（容器在自己的 netns 里），本条判据的作用域 MUST 是宿主 netns
- **AND** 发布项 MUST 按 `-p`／`--publish`／`--publish=`／`--expose`／`-P`／短选项聚合**全部解析出来**后判，集合 MUST 恰好一条；只按 `--publish` 计数 MUST NOT 算判到位（并列再加一条 `-p 0.0.0.0:9905:8905` 时它数不出来）
- **AND** 容器 MUST 挂在 0.5 专用网络 `dw05-net` 上，MUST NOT 挂默认桥：默认桥 `icc=true`，同机其它容器可直连 8905 而不经回环发布端口；该路径 MUST 被写成已知边界

#### Scenario: DW05-CT-003-S02 运行期只监听回环（现场判据）

- **WHEN** 在宿主上读 `ss -ltn` 的 8905 端口
- **THEN** 该端口 MUST 至少有一个 LISTEN，且全部 LISTEN 的本地地址 MUST 在 `127.0.0.1` 或 `[::1]`
- **AND** 容器端口映射 MUST 由 `docker inspect` 枚举**全部**宿主端口绑定后逐条判，每条的 HostIp MUST ∈ {`127.0.0.1`, `::1`}（白名单语义：空串、`0.0.0.0`、`::`、任意路由地址一律不合规）；只排除几个已知坏值的黑名单写法 MUST NOT 算判到位
- **AND**「端口上没有任何监听」与「一条绑定都读不到」MUST NOT 算通过

#### Scenario: DW05-CT-003-S03 常驻与重启策略

- **WHEN** 校验单元
- **THEN** 它 MUST 有 `Type=exec`、`Restart=always`、`RestartSec`、`StartLimitIntervalSec`、`StartLimitBurst`、`ExecStop`、`TimeoutStopSec`，`docker run` MUST 带 `--rm`
- **AND** `systemd-analyze verify` MUST 不报语法或未知指令；该命令对未知指令仍返回 0，因此判定 MUST 按输出判而不是按退出码判
- **AND** 标量指令 MUST 按**生效值**（最后一次赋值）判，MUST NOT 按「文件里出现过」判：systemd 取最后一次赋值，末尾追加一行 `Restart=no` 就能翻盘
- **AND** `--on-host` MUST 判**真机那份** unit（`/etc/systemd/system/…`）并另判 `systemctl cat` 的输出（含 drop-in）；只判仓内副本 MUST NOT 算判到位——drop-in 里 `ExecStart=` 清空再给一行就能把发布映射整条换掉
- **AND** `ExecStart=`／`EnvironmentFile=` 的**空赋值重置** MUST 判红

#### Scenario: DW05-CT-003-S04 资源限额落在容器侧

- **WHEN** 校验限额
- **THEN** 容器侧 MUST 有 `--memory 2g`、`--memory-swap 2g`、`--pids-limit 512`、`--cpus 2`、`--ulimit nofile=65536:65536`，加固 MUST 有 `--read-only`、`--cap-drop ALL`、`--security-opt no-new-privileges`
- **AND** 单元侧 MUST 另有 `LimitNOFILE=65536` 与 `MemoryAccounting=yes`，并 MUST 在注释里写明它们只作用于 docker 客户端；只写单元侧 MUST NOT 算限额已落地

#### Scenario: DW05-CT-003-S05 日志去 journald

- **WHEN** 校验日志去向
- **THEN** `docker run` MUST 带 `--log-driver journald`，MUST NOT 用 `json-file`，单元 MUST 带 `SyslogIdentifier=dingwei-dw05-hub`

#### Scenario: DW05-CT-003-S06 镜像按不可变 ID 钉死

- **WHEN** 校验镜像引用
- **THEN** 单元 MUST 从 `/etc/dingwei-dw05/image.env` 读 `${DW05_IMAGE}`，`image.env` 里的值 MUST 是 `sha256:` 加 64 位小写十六进制
- **AND** `ExecStart` 里 MUST NOT 直接写可变标签

### Requirement: DW05-CT-004 备份、恢复演练与回滚

备份 MUST 走 SQLite 在线备份接口，MUST NOT 直接 cp 活动库。备份件 MUST 自带完整性校验与 sha256 且权限 MUST 是 0600。恢复演练 MUST 能在本机真跑一遍并给读数；只核对备份文件存在 MUST NOT 算通过。回滚 MUST 分成镜像回退与数据回退两条路径，MUST NOT 混为一步。

#### Scenario: DW05-CT-004-S01 备份走在线接口而不是 cp

- **WHEN** 在有活动写入方、且已提交事务仍在 WAL 里时做一次备份
- **THEN** 备份 MUST 走在线备份接口，恢复后的行数与逐行摘要 MUST 与备份时刻一致
- **AND** 改用 `cp` 拷活动库主文件时，该演练 MUST 转红；此时恢复后的 `integrity_check` 仍会读到 `ok`，因此这条 MUST 由行数与摘要比对判出，MUST NOT 只靠 `integrity_check`

#### Scenario: DW05-CT-004-S02 备份件自证

- **WHEN** 一次备份结束
- **THEN** 备份件 MUST 通过 `PRAGMA integrity_check`，MUST 产出 sha256 与一份记录体积与方法的 meta，三件权限 MUST 都是 0600
- **AND** 这份备份「好不好」MUST 由一个**独立于备份脚本的校验器**判出：它 MUST 自己重算 sha256 与落地件比对、MUST 自己数表与逐表行数（表数 MUST 排除 `sqlite_` 前缀的系统表）、MUST 在「一张业务表都没有」时判红；没有行数基准时，恢复当天「把行数对一对」这一步无对可对
- **AND** 备份脚本自己 MUST NOT 对「这份备份好不好」下任何结论：它 MUST NOT 数表、MUST NOT 数行、MUST NOT 印 `OK`／`ALL_OK`、MUST NOT 声称自己成功；它的退出码 MUST 只表示「跑到哪一步」。理由：**一个什么都不断言的脚本，不可能假断言**
- **AND** meta MUST 只记不需要判断就能写下的事实（时间、来源路径、件名、尺寸）；它 MUST NOT 记由备份脚本算出来的结论（表数、行数、行数合计、时延）

#### Scenario: DW05-CT-004-S03 恢复演练必须真的恢复

- **WHEN** 执行恢复演练
- **THEN** 它 MUST 覆盖造库、写入、备份、损坏、恢复、逐行核对六步，任一步不符 MUST 非零退出
- **AND** 演练 MUST 只在演练工作目录内动，MUST NOT 碰生产库目录；恢复点语义 MUST 被断言（备份之后写入的行在恢复后 MUST 缺席，并作为已知丢失窗口入账）

#### Scenario: DW05-CT-004-S04 回滚分两条路径

- **WHEN** 需要回退
- **THEN** 镜像回退 MUST 只改 `image.env` 的一行并重启，MUST NOT 碰库目录；数据回退 MUST 先停服、验备份、隔离现库、清陈旧 WAL、放回快照、定权限、校验，MUST NOT 在服务运行时替换活动库
- **AND** 两条路径 MUST 分别成文，MUST NOT 合并成一套步骤
- **AND** 镜像回退那一节里 MUST NOT 出现任何动 `/data/dingwei-dw05/db` 的命令（判据按**节**判，不按全文件判）
- **AND** 数据回退换下来的现库 MUST 挪进落点清单里的 `backup/quarantine`，该目录 MUST 显式给 mode 0700，MUST NOT 靠 umask 现建

#### Scenario: DW05-CT-004-S05 只核对文件存在不算通过

- **WHEN** 把备份校验退化成「备份文件存在即通过」
- **THEN** 一份被人为损坏的备份 MUST 被该退化校验放行，演练 MUST 据此转红；严格校验 MUST 同时给出该备份不可用的读数

#### Scenario: DW05-CT-004-S06 integrity_check 读到 ok 不足以证明备份可用

- **WHEN** 有人把 `PRAGMA integrity_check` 的 `ok` 当作「这份备份可以用来恢复」的判据
- **THEN** 该判法 MUST 被判为不成立：`integrity_check` 判的是文件结构是否损坏，MUST NOT 被当作内容完整性的证明：用 `cp` 拷活动库得到的库可以连表都没有，而 `integrity_check` 仍读到 `ok`
- **AND** 备份可用与否 MUST 由行数与逐行内容摘要同备份时刻比对判出
- **AND** 回滚手册与备份脚本 MUST 在显眼处写明这一条，使后来人在动手前读到；校验脚本 MUST 能判出该说明是否仍在

#### Scenario: DW05-CT-004-S07 「只读核对」那一段必须真的只读

- **WHEN** 从一份**来路不明**的备份恢复，并按手册核对它的表数与各表行数
- **THEN** 读备份件的每一条 `sqlite3` MUST 带 `-readonly`；表名 MUST 经 `format('%w', …)` 引用、标签 MUST 经 `format('%Q', …)` 引用，MUST NOT 把表名裸拼进 SQL；表数 MUST 排除 `sqlite_%` 系统表
- **AND** 裸拼写法下，一张名字里藏着 `"; ATTACH DATABASE … ; CREATE TABLE …; --` 的表会让这段「只读核对」**在库外真的建出一个文件**，而 stdout 看起来就是一份正常的行数清单、stderr 干净、rc=0
- **AND** 两层 MUST 都在：`-readonly` 让攻击被拒，正确引用让它压根不成为一条语句

### Requirement: DW05-CT-005 入口 include 接口

0.5 的公网入口 MUST 沿用现有 `hub.example.com`，只改 URI。nginx 片段 MUST 是一个独立 include 文件，旧版那个 server 块 MUST 只加一行 include。放行面 MUST 只有 `/dw05/login/` 与 `/dw05/device/`，其余 `/dw05/...` MUST 一律 `return 404`。片段 MUST NOT 带 `default_server`、MUST NOT 写成正则、MUST NOT 落在 `/api/` 下。上线与回退 MUST 先过 `nginx -t`。本变更 MUST NOT 实现任何证书签发。

#### Scenario: DW05-CT-005-S01 独立 include 片段

- **WHEN** 校验片段
- **THEN** 它 MUST 只含 location，MUST NOT 含 `server`／`http`／`upstream` 块，MUST NOT 含 `listen` 与 `ssl_certificate`（沿用现有证书，不签新证、不要 DNS 记录、不要 DNS-01 令牌、不要 webroot）

#### Scenario: DW05-CT-005-S02 放行面恰好两条，其余 404

- **WHEN** 校验片段的 location 集合
- **THEN** MUST 恰好四条：`^~ /dw05/login/`、`^~ /dw05/device/`、`^~ /dw05/`、`= /dw05`；前两条 MUST `proxy_pass http://127.0.0.1:8905;` 且 MUST NOT 带 URI 部分；后两条 MUST `return 404` 且 MUST NOT 转发
- **AND** 不带尾斜杠的 `/dw05` MUST 由精确匹配兜住：`^~ /dw05/` 不覆盖它，该请求会落回旧版 server 块的 `location /`
- **AND** 片段里 MUST NOT 出现 `proxy_cookie_path`、`proxy_cookie_domain`、`proxy_redirect`、`add_header Set-Cookie`、`more_set_headers`：它们能在边缘把 Cookie 的 `Path` 改回 `/`，使 `DW05-CT-006-S02` 的补偿失效——与「`proxy_pass` 带 URI」是同一件事换个指令
- **AND** `proxy_pass` 带 URI 会剥掉 `/dw05/` 这一层，使上游下发的 Cookie Path 退化成 `/`，因此 MUST 判红

#### Scenario: DW05-CT-005-S03 不带 default_server、不写正则、不落 /api/

- **WHEN** 校验片段
- **THEN** 它 MUST NOT 出现 `default_server`，MUST NOT 出现正则 location（正则按书写顺序匹配，会影响宿主已有的规则），MUST NOT 把新前缀放在 `/api/` 之下

#### Scenario: DW05-CT-005-S04 先 nginx -t 后 reload，失败即撤那一行

- **WHEN** 装上或撤掉那一行 include
- **THEN** MUST 先 `nginx -t`，通过才 `systemctl reload nginx`；reload 失败 MUST 立刻回滚那一行 include 并重新 `nginx -t`
- **AND** 回滚手册 MUST 写明这一顺序与撤那一行的具体命令

#### Scenario: DW05-CT-005-S05 目标 server 块写明在件里，不靠推断

- **WHEN** 校验片段与回滚手册
- **THEN** 两者 MUST 各写明 include 要落进哪个 server 块，形式是一行机器读的标记
  `DW05-INGRESS-TARGET: server_name=<名> listen=<端口与参数>`，其中 `server_name` MUST 是
  `hub.example.com`、`listen` 的端口 MUST 恰为 `443`
- **AND** 标记写成别的端口或别的主机名 MUST 判红：TLS 在 nginx 终止，只有 443 那块能承
- **AND** 标记整行缺失 MUST 判红：落在哪一块不许靠推断

### Requirement: DW05-CT-006 同源会话补偿

0.5 的登录面与旧版 console 同源，这是一处削弱：旧版的会话 Cookie 若 `Path=/`，会被浏览器一并发给 0.5 的两条路径；旧版 console 若有 XSS，0.5 的会话面同样会被波及。下列四条是补偿，MUST NOT 被当作等价替代。Cookie 名 MUST 自带 0.5 前缀且 MUST NOT 与旧版任何 Cookie 同名。Path MUST 限死在 `/dw05/` 之下。SameSite MUST 至少 Lax。授权判定 MUST NOT 只凭 Cookie。

#### Scenario: DW05-CT-006-S01 Cookie 名自带 0.5 前缀且不与旧版同名

- **WHEN** 读 0.5 登录面下发的 Set-Cookie
- **THEN** 每个 Cookie 名 MUST 以 `dw05_` 开头，且 MUST NOT 等于旧版在用的任何一个 Cookie 名
- **AND** 旧版 Cookie 名清单取自仓内常量，它 MUST NOT 被当成旧版实际下发的全集；上线前 MUST 另取一次真实响应头与之对账

#### Scenario: DW05-CT-006-S02 Path 限死 /dw05/

- **WHEN** 读 0.5 登录面下发的 Set-Cookie
- **THEN** 每个 Cookie MUST 带 Path 属性且 MUST 在 `/dw05/` 之下；写成 `/` MUST 判红，缺省 Path MUST 判红
- **AND** 更窄的子路径（如 `/dw05/device/`）MUST 被接受

#### Scenario: DW05-CT-006-S03 SameSite 收紧

- **WHEN** 读 0.5 登录面下发的 Set-Cookie
- **THEN** SameSite MUST 是 Lax 或 Strict；若回跳那一步确实需要 None，则 MUST 同时带 Secure 并 MUST 在一份按 Cookie 名写明理由的说明文件里单独说明
- **AND** 每个 Cookie MUST 带 Secure 与 HttpOnly

#### Scenario: DW05-CT-006-S04 授权判定不得只凭 Cookie

- **WHEN** 对一个受保护端点发两次请求：一次只带 Cookie 不带令牌，一次只带带范围的令牌不带 Cookie
- **THEN** 只带 Cookie 的那次 MUST 被拒（401 或 403），只带令牌的那次 MUST 被放行（200）
- **AND** 两条读数 MUST 同时取；只验前者会把「整个端点都是 403」误判成通过，只验后者则根本没测到这条。探针打不通 MUST NOT 算通过


### Requirement: DW05-CT-007 上线前只读核查单

上线前 MUST 有一份可照抄的只读核查单。它 MUST 查清宿主上每一个对外监听端口归谁，并 MUST 用 `nginx -T` 存档。单内每一条 MUST 是只读的。它 MUST 核实 uid/gid 与回环端口未被占用。

#### Scenario: DW05-CT-007-S01 查清对外端口的监听者

- **WHEN** 执行核查单
- **THEN** 对每个不认识的对外端口，它 MUST 给出 LISTEN 读数、监听进程的可执行路径／命令行／cgroup 归属、所属 systemd 单元
- **AND** MUST 同时给出三条「不是 docker 发布的」证明：`docker ps` 端口列里没有它、进程名不是 `docker-proxy`、cgroup 不在 docker 之下；查不清 MUST NOT 放行上线

#### Scenario: DW05-CT-007-S02 nginx -T 存档并核 default_server

- **WHEN** 执行核查单
- **THEN** 它 MUST 用 `nginx -T` 把整份有效配置存档，并 MUST 读出 443 上哪一块是默认块、是显式还是隐式
- **AND** 读不到 MUST 停下回报：此时「0.5 的 location 不带 default_server」这条判据的安全前提不成立

#### Scenario: DW05-CT-007-S03 核查单全部只读

- **WHEN** 校验核查单里的每一条命令
- **THEN** MUST NOT 出现改服务状态、改容器状态、改文件或进程、安装软件一类写操作
- **AND** 唯一允许的写 MUST 是把读数存到 `/tmp` 或仓内 evidence 目录下的存档件

#### Scenario: DW05-CT-007-S04 uid/gid 与端口的占用

- **WHEN** 执行核查单
- **THEN** 它 MUST 核实 uid/gid 2005 与用户名 `dingwei-dw05` 在目标机上未被占用，并 MUST 核实回环端口 8905 上当前没有监听
- **AND** 任一项已被占用 MUST 停下回报换号，MUST NOT 覆盖已有账号或端口
