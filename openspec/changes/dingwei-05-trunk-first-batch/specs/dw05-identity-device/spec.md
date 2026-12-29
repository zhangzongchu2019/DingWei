# Spec Delta

## Purpose

本变更把 0.5 的人身份与设备发证从「计划里的一句原则」改为「飞书为唯一主身份源、设备码形状发证、发证时把主体与设备公钥绑死、bridge token 自持」的可验收契约，目的是让每台机器的投递权都能被追到一个已验证的自然人、并能被单枚或按代际撤销。涉及身份入口（飞书 OAuth 回调层、租户白名单）、公网入口（反代与证书）、设备码端点与 bridge 的 TokenStore 四处。

## ADDED Requirements

### Requirement: DW05-ID-001 飞书设备码发证、设备公钥绑定与公网入口两端点

系统 MUST 以飞书为唯一主身份源；设备发证 MUST 做成设备码形状——面板画本地二维码、手机扫码走现有 `/feishu/connect` 与回调、bridge 出站轮询换 token。兑换 MUST 同时满足三件：本人在手机侧显式确认该设备、请求以设备私钥对服务端一次性挑战签名（持钥验证）、设备码单次消费。发证 MUST 在同一事务里把「已验证主体、该设备公钥、`auth_generation`、有效期」四者绑成一条设备记录。公网 HTTPS 入口 MUST 只开「登录」与「设备码（含轮询）」两条路径。身份唯一键 MUST 沿用 `provider|tenant_key|issuer|subject` 并过租户白名单。

#### Scenario: DW05-ID-001-S01 扫码换到设备 token 的成功路径

- **WHEN** 已验证自然人在面板上点「绑定此设备」，bridge 带着本设备公钥向 Hub 取得 `device_code`／`user_code`／`verification_uri`，人用手机扫码完成飞书授权，bridge 按返回的 `interval` 轮询
- **THEN** Hub MUST 在一个事务里把该 `device_code` 标为已验证、把主体与该设备公钥、当前 `auth_generation` 与有效期绑成一条设备记录，并在授权完成后的首次轮询里返回设备 token；明文 MUST 只在这一次响应里出现，服务端 MUST 只存摘要

#### Scenario: DW05-ID-001-S02 发证把主体、设备公钥、代际与有效期四者绑死

- **WHEN** 检查任意一条已签发的设备记录
- **THEN** 它 MUST 同时载有已验证主体、该设备公钥指纹、签发时的 `auth_generation` 与有效期；四者中任一项缺失 MUST 使该记录不可用于校验，MUST NOT 以「只要签名能验过」为由放行

#### Scenario: DW05-ID-001-S03 扫码必须确认设备且单次消费

- **WHEN** 同一个 `device_code` 或 `user_code` 被第二次提交兑换，或被另一台设备（公钥指纹不同）提交兑换
- **THEN** 第二次兑换 MUST 被拒：`device_code` MUST 单次消费，兑换 MUST 校验提交方的设备公钥指纹与发起时登记的一致；手机侧确认页 MUST 显示该设备指纹的可读摘要供人核对

#### Scenario: DW05-ID-001-S04 换机必须重新发证

- **WHEN** 同一个人在一台新机器上启动 bridge，该机生成了新的设备公钥
- **THEN** 系统 MUST 要求重新走一次扫码发证并另建一条设备记录；旧机的 token MUST NOT 被转移、复制或在新机上生效

#### Scenario: DW05-ID-001-S05 换钥即换绑定

- **WHEN** 某台已绑定机器轮换了自己的设备密钥
- **THEN** 系统 MUST 要求重新绑定并把旧公钥的绑定置为已撤销；用旧私钥签署的入站消息与续期请求 MUST 在撤销生效后一律被拒

#### Scenario: DW05-ID-001-S06 租户不在白名单即拒

- **WHEN** 回调取回的 `user_info` 的 `tenant_key` 不等于服务端配置的允许租户
- **THEN** 发证被拒且不创建任何主体或设备记录，失败原因按既有白名单措辞回报，MUST NOT 泄漏上游错误与目标名

#### Scenario: DW05-ID-001-S07 open_id 缺失或显示名取不出即拒

- **WHEN** 回调取回的 `user_info` 里 `open_id` 为空，或显示名无法由服务端规范化得出
- **THEN** 发证被拒，MUST NOT 以手机号、邮箱或 union_id 作为替代身份锚

#### Scenario: DW05-ID-001-S08 反代只放行两条路径

- **WHEN** 对公网入口请求「登录」与「设备码」之外的任何 Hub 路径
- **THEN** 反代 MUST 不转发该请求；File 服务只在回环上的内部面 MUST 在任何配置下都不被反代

#### Scenario: DW05-ID-001-S09 自签证书不可用于公网入口

- **WHEN** 公网入口配置的是自签证书，或证书不属于那个专用子域
- **THEN** 入口 MUST 拒绝对外提供服务并在启动日志写明原因；私钥 MUST 只在目标机上生成与持有，MUST NOT 出现在任何可下载的包里

#### Scenario: DW05-ID-001-S10 证书到期告警

- **WHEN** 入口证书距到期不足告警阈值，或自动续期连续失败
- **THEN** 系统 MUST 发出告警，且该告警链路 MUST NOT 依赖 Hub

#### Scenario: DW05-ID-001-S11 飞书回调只消费 state 与 code

- **WHEN** 飞书回调请求带有 `state` 与 `code` 之外的查询参数
- **THEN** 回调 MUST 只消费 `state` 与 `code` 两个值、其余一律忽略，MUST NOT 因为存在多余参数而拒绝该请求；被忽略的参数 MUST NOT 进入任何判定或日志里的可信字段

#### Scenario: DW05-ID-001-S12 异域或异证书的回调仍被拒

- **WHEN** 回调请求的主机名不是登录页所在的那个子域，或走的不是同一张证书
- **THEN** 该回调 MUST 被拒；这条与 S11 并存：忽略多余参数 MUST NOT 放宽同子域同证书这道闸

#### Scenario: DW05-ID-001-S13 非飞书通道不得换取 bridge token

- **WHEN** 任何邮箱或短信身份试图换取 bridge 的设备 token，或被当作审批人
- **THEN** 请求 MUST 被拒：0.5 不开邮件短码这一路，短信 MUST 只保留接口形状；邮箱将来只配最低权限档，MUST NOT 换 bridge token、MUST NOT 当审批人

#### Scenario: DW05-ID-001-S14 兑换必须由本人在手机侧显式确认

- **WHEN** 一个 `device_code` 等待兑换
- **THEN** 兑换 MUST 以「该主体已在手机侧的确认页上显式确认这台设备」为前提：确认页 MUST 显示设备指纹的可读摘要与设备自报的机器名，并要求一次明确的确认动作；MUST NOT 因为飞书授权已通过就自动兑换、MUST NOT 由 agent 代为确认

#### Scenario: DW05-ID-001-S15 兑换必须验证持钥

- **WHEN** bridge 提交兑换请求
- **THEN** 请求 MUST 携带用该设备**私钥**对服务端一次性挑战所作的签名，服务端 MUST 用发起设备码时登记的公钥验过该签名才予兑换；只出示公钥或指纹 MUST NOT 足以兑换，使得抄到指纹的第三方 MUST NOT 能换走 token

#### Scenario: DW05-ID-001-S16 单次消费在并发与重放下都成立

- **WHEN** 同一个 `device_code` 被两个请求并发兑换，或被一个已消费过的请求原样重放
- **THEN** 并发兑换 MUST 恰好成功一个、另一个 MUST 被拒；已消费的码重放 MUST 被拒且 MUST NOT 签发第二枚 token；消费记录 MUST 持久化并跨 Hub 重启存活

### Requirement: DW05-ID-002 bridge token 自持、范围固定、可撤销可轮换

设备 token MUST 由 bridge 常驻体自持，MUST NOT 存入 Orca 插件 secrets。保管抽象为一个 TokenStore 接口三实现，地板是属主可读的受保护文件；Windows MUST 同时做到 DPAPI 加密与目录 ACL 收紧，任一做不到 MUST 拒绝启动。范围 MUST 按 bridge 专用 audience 加一套固定 scope、不做子集。有效期 15 天滑动，滑动起点 MUST 取上一次成功鉴权的**服务端**时刻，到期边界 MUST 为左闭右开。每次续期 MUST 轮换，且 MUST 区分「后继只生成一次」与「同一次续期的结果可按幂等键重取」，重取 MUST 仍走撤销检查。撤销 MUST 分单枚、设备、主体三档，且 MUST 优先于在途续期。

#### Scenario: DW05-ID-002-S01 无头 Linux 上不经插件 secrets

- **WHEN** bridge 跑在没有 gnome-keyring／kwallet 的无头 Linux 上
- **THEN** 发证与续期 MUST 全程不调用 Orca 插件 secrets，token 落 bridge 自己状态目录下的受保护文件，启动不因 keyring 不可用而失败

#### Scenario: DW05-ID-002-S02 Windows 上 DPAPI 与 ACL 任一失败即拒启

- **WHEN** 在 Windows 上无法用 DPAPI（CurrentUser 作用域）加密，**或**无法把 token 目录 ACL 收紧到仅当前用户——两者任一成立
- **THEN** bridge MUST 拒绝启动并说明失败的是哪一件，MUST NOT 以纯文件形式静默降级运行；MUST NOT 要求两件同时失败才拒启

#### Scenario: DW05-ID-002-S03 Windows 四种组合全覆盖

- **WHEN** 分别构造「DPAPI 成功＋ACL 成功」「DPAPI 失败＋ACL 成功」「DPAPI 成功＋ACL 失败」「DPAPI 失败＋ACL 失败」四种组合各启动一次
- **THEN** 只有第一种 MUST 启动成功，其余三种 MUST 各自拒绝启动并分别点明失败项；四种组合 MUST 都有对应用例，MUST NOT 只测两头

#### Scenario: DW05-ID-002-S04 POSIX 权限位不对即拒启

- **WHEN** Linux 或 macOS 上 token 文件不是 `0600` 或其父目录不是 `0700`
- **THEN** bridge MUST 拒绝启动并打印实际权限位，MUST NOT 自行改权限后继续

#### Scenario: DW05-ID-002-S05 保护档位可见

- **WHEN** bridge 启动，或有人在面板上查看本机状态
- **THEN** 启动日志与面板 MUST 各打印一次当前实际使用的保护档位（受保护文件／DPAPI＋ACL／钥匙串），让人看得见自己处在哪一档

#### Scenario: DW05-ID-002-S06 范围不做子集

- **WHEN** 调用方请求一枚 scope 为固定集合真子集的 token，或请求复用 MCP 的 audience
- **THEN** 请求 MUST 被拒：audience MUST 是 bridge 专用的那一个，scope MUST 是那一套固定集合

#### Scenario: DW05-ID-002-S07 续期校验受众、设备绑定与撤销状态

- **WHEN** 收到一个续期请求
- **THEN** 系统 MUST 在换发之前依次校验 audience 是 bridge 专用那一个、请求的签署设备公钥与该 token 的设备绑定一致、该绑定与该代际均未被撤销；任一不符 MUST 拒绝换发，MUST NOT 只凭旧 token 摘要能对上就放行

#### Scenario: DW05-ID-002-S08 后继只生成一次，旧枚不可再续

- **WHEN** 一枚仍在有效期内的 token 成功鉴权并换发了后继
- **THEN** 该次续期 MUST 只**生成**一枚后继：系统 MUST 换发新摘要、把旧枚在一个极短重叠窗口后置为已撤销；旧枚 MUST NOT 再被用来**生成**第二个后继（可重取不等于可再生成，见 `DW05-ID-002-S10`）；明文 MUST 只在生成那一次的响应里出现，服务端 MUST NOT 存明文

#### Scenario: DW05-ID-002-S09 并发续期只生成一个后继

- **WHEN** 同一枚 token 被并发提交两次续期，两次带同一个请求幂等键
- **THEN** MUST 只**生成**一个后继；另一次 MUST 要么按该幂等键**重取**到同一个后继，要么被拒，MUST NOT 生成两枚各自有效的后继。若两次带的是不同的请求幂等键，MUST 恰好一次成功、另一次被拒

#### Scenario: DW05-ID-002-S10 同一次续期的结果可重取

- **WHEN** 后继已在服务端生成，但响应在回程中丢失，bridge 手上仍只有旧枚
- **THEN** 旧枚 MUST 在重叠窗口内可按**同一个请求幂等键重取**那一枚已生成的后继；重取 MUST NOT 被当作一次新的生成、MUST NOT 产生第二枚；重叠窗口过后 MUST 只能重新扫码发证，MUST NOT 自动静默生成第二枚

#### Scenario: DW05-ID-002-S11 撤销优先于在途续期，且只及于本次续期的派生物

- **WHEN** 一枚 token 的续期请求在途期间该 token 被单枚撤销，而同一设备上另有一枚**独立签发、未被本次撤销点名**的有效 token
- **THEN** 撤销 MUST 优先生效：该续期 MUST 失败且 MUST NOT 产生任何可用的后继；**本次续期派生出的、已生成但尚未送达的后继 MUST 随本次续期一并取消**——它是被撤销那一枚的派生物，MUST NOT 被算作「同设备上的另一枚 token」
- **AND** 同一设备上那枚独立有效的 token MUST 保持可用：它 MUST 仍能鉴权、仍能各自续期，MUST NOT 因为这次单枚撤销而失效
- **AND** 上面两项 MUST 在**同一个**用例里一并断言（既验派生后继被取消，又验独立 token 仍可用），MUST NOT 拆成两条各自只验一半、互相打架的场景

#### Scenario: DW05-ID-002-S12 无效请求不延寿

- **WHEN** 续期请求因 audience 不符、设备绑定不符、已撤销或已过期而被拒
- **THEN** 该 token 的有效期 MUST NOT 因为这次请求而延长；失败的续期尝试 MUST NOT 刷新滑动窗口

#### Scenario: DW05-ID-002-S13 15 天边界与时钟回拨

- **WHEN** 客户端时钟被回拨或快进，或续期恰好落在 15 天有效期边界的前后一刻
- **THEN** 判定 MUST 一律以服务端时刻为准：边界之前 MUST 可续、边界之后 MUST 拒续并要求重新扫码；客户端自报时间 MUST NOT 参与任何有效期判定

#### Scenario: DW05-ID-002-S14 按代际一刀切撤销

- **WHEN** 需求方或管理员对某个主体或设备递增 `auth_generation`
- **THEN** 该主体或设备下所有旧代际的 token MUST 立即失效，在线连接 MUST 被断开并给出可区分的撤销原因

#### Scenario: DW05-ID-002-S15 失效只断本机投递

- **WHEN** 本机 token 被撤销或过期
- **THEN** 已入库消息 MUST NOT 受影响，bridge MUST 退回「未绑定」并在面板提示重新扫码，MUST NOT 自动重试换新 token

#### Scenario: DW05-ID-002-S16 重取时仍检查撤销状态

- **WHEN** bridge 按请求幂等键重取一枚已生成的后继，而在生成之后、重取之前该 token、该设备绑定或该代际被撤销
- **THEN** 重取 MUST 被拒且 MUST NOT 返回那枚后继：重取路径 MUST 与生成路径跑同一套撤销检查，MUST NOT 因为「结果已经生成了」就跳过撤销判定

#### Scenario: DW05-ID-002-S17 到期边界的判定是明确的

- **WHEN** 一次鉴权或续期恰好落在有效期边界上
- **THEN** 判定 MUST 一律用服务端时刻与该 token 持久化的 `expires_at` 比较，区间 MUST 定义为**左闭右开**——服务端时刻严格小于 `expires_at` 时有效、等于或大于时已过期；客户端自报时刻 MUST NOT 参与该比较

#### Scenario: DW05-ID-002-S18 滑动窗口的起点是上一次成功鉴权

- **WHEN** 一枚 token 被成功鉴权
- **THEN** 新的 `expires_at` MUST 按「本次成功鉴权的服务端时刻 ＋ 15 天」计算，而不是按签发时刻或上一个 `expires_at` 顺延；被拒的鉴权与被拒的续期 MUST NOT 移动该起点（见 `DW05-ID-002-S12`）

#### Scenario: DW05-ID-002-S19 撤销分三档且影响面明确

- **WHEN** 执行撤销
- **THEN** 系统 MUST 支持且只支持三档：**单枚**（只撤这一枚 token）、**设备**（撤该设备绑定及其名下全部 token）、**主体**（递增该主体的 `auth_generation`，撤该主体名下全部设备的全部 token）；每次撤销 MUST 记录它用的是哪一档与影响到的条数

#### Scenario: DW05-ID-002-S20 三档撤销各自不越界

- **WHEN** 分别执行三档撤销各一次
- **THEN** 单枚撤销 MUST NOT 影响同一设备上**其他独立签发**的 token，也 MUST NOT 影响设备绑定；设备撤销 MUST NOT 影响同一主体名下其他设备的 token；主体撤销 MUST 影响该主体全部设备。三条 MUST 各有一条越界负测，撤销范围大于该档时 MUST 转红
- **AND** 「其他独立签发的 token」MUST NOT 包括被撤销那一枚的**未送达派生后继**：那枚后继按 `DW05-ID-002-S11` 随本次续期一并取消，取消它 MUST NOT 被判成单枚撤销越界

#### Scenario: DW05-ID-002-S21 设备级与主体级撤销时在途续期一并取消

- **WHEN** 一个续期请求在途期间，该设备绑定被撤销，或该主体的 `auth_generation` 被递增
- **THEN** 撤销 MUST 优先生效，该续期 MUST 失败且其派生后继 MUST 一并取消；与单枚撤销不同的是，此时该设备（或该主体全部设备）名下的**全部** token MUST 一并失效，这是 `DW05-ID-002-S19` 定义的档位差别，MUST NOT 与单枚撤销的影响面混为一谈
