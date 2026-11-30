# lgx 席位启用外部 Agent 四形态寻址

本说明适用于今晚现网小版 **r68.1 / 0.2.3.51**，功能候选为 S-EXT-ADDR-RESOLVE f2ed447872f75d8521d4b4c23168cd218b9706bd，版本位SOURCE为5449fac34a0b50d66b11c8966347dbd2ee9c0e01；快速切片 S-EXT-ADDR-FAST 已由组长作废，不采用其分支或包。本次版本位已定0.2.3.51；实际上线和升级包坐标仍以发布负责人通知为准；本文件不表示已经部署或验收。

## 1. 启用前确认

发布负责人先确认 Hub 已上线支持 `target_resolve_v1` 的版本，再给 lgx 升级获批的 **0.2.3.51 helper**。不能只凭“版本比 .47 新”推定具备能力，也不要自行选用快速切片包。新能力默认关闭，旧完整全名路径保留。

验证从 lgx 实际席位 `sumcue9b.lgx` 的原发信入口发起。测试目标必须是 lgx 当前有权发送的外部 Agent；请从当前目录/目标本人确认四个精确值：完整全名、点号前的 Agent 短名、有效编组号、目录保存的显示名。四项应指向同一稳定目标。不要沿用过期截图里的地址，也不必先让外部 Agent 发一条消息“激活”回复链路。

| 形态 | 如何填 | 示例边界 |
|---|---|---|
| 完整全名 | 当前目录完整全名 | 如 `lbla_AG13.ex1823fae7c81648`；这是说明中的示例，不是 wwz 的地址 |
| Agent 短名 | 完整全名点号前部分，整体保留 | 上例为 `lbla_AG13`，不是 `lbla` |
| 编组号 | 目标当前有效配对的 `AGnn` | 上例 `AG13`；wwz 若当前配对为 AG14 才填 `AG14` |
| 显示名 | 目录当前保存的完整显示名 | 上例 `李炳隆`，须原样输入，含空格时加 shell 引号 |

特别是：若 wwz 完整名的点号前是 `wwz_AG14`，本次短名写法是 `wwz_AG14`，不能把 `wwz` 当作已支持的前缀。如果目录另把显示名保存为 `wwz`，它可能按显示名命中；这与前缀补全是两回事。外部目标没有模糊、前缀或子串匹配。ASCII 地址大小写不敏感；显示名按 NFC 后的精确字符串匹配。

## 2. 把开关加到 helper 启动环境

升级后，在 **lgx 这一个 helper 的既有启动配置** 中设置：

```bash
export SH_TARGET_RESOLVE_V1=1
```

然后按该席位原有的受控启动/重启方法启动 helper，使它重新读取配置并与 Hub 协商。重启可能连带影响其管理的 CLI，应按已有升级安排保存现场；不要另起第二个同名 helper。本文件不要求重配身份、重新配对或更换凭据。

- 如果本来用 `tools/sessionhelper/run.sh`：在原私有配置中只追加上述一行；默认配置为 `~/.workpulse-sh/config`，也可能由 `WORKPULSE_SH_CONFIG_FILE` 指到席位自己的文件。保留原有文件内容与 0600 权限，再用原来的 `run.sh` 方式启动。不用 `--reconfigure` 重写配置。
- 如果由 systemd、launchd、容器或受管 profile 启动：在该 **lgx 服务/profile** 的环境项中设置 `SH_TARGET_RESOLVE_V1=1`，由原管理入口受控重启。不是在 Agent 的 CLI 子终端或发送 `send.py` 的 shell 中单独 export。不要设置全机共享环境来影响其他席位。
- 手工启动时，可以在同一 shell 先 export，再执行原本的 helper 启动命令；如果启动器会清理环境，必须使用它支持的环境配置入口，确认最终 helper 进程收到该单项。

这里只核对该单项和发布版本，不导出整个进程环境、配置、日志正文或凭据。`echo "$SH_TARGET_RESOLVE_V1"` 只能证明当前 shell，不足以证明已运行的 helper 已启用。升级/重启后由发布负责人核已认证连接的 `target_resolve_v1` 协商结果；旧 Hub 未协商成功时不会发送新控制请求，仅完整名成功也不能证明新能力已生效。

## 3. 四种写法，各发一条明确的验证消息

先让目标在线，双方约好只做四条带标签的测试。沿用 lgx 当前用户、HOME 和既有 IPC 的 `~/.dingwei/send.py`；不要从其他席位或新建 HOME 代发。

把下列四项替换为第1节确认的真实值，再生成一次测试标签：

```bash
TARGET_FULL='替换为当前完整全名'
TARGET_SHORT='替换为点号前完整短名'
TARGET_AG='替换为有效AG编组号'
TARGET_DISPLAY='替换为当前完整显示名'
CHECK_TAG=$(date -u +%Y%m%dT%H%M%SZ)
```

下面每条是一个独立测试消息，逐条执行和核回执；不要写自动重试循环：

```bash
python3 ~/.dingwei/send.py "$TARGET_FULL" --request-id "lgx-addr-full-$CHECK_TAG" "寻址验收 full $CHECK_TAG"
python3 ~/.dingwei/send.py "$TARGET_SHORT" --request-id "lgx-addr-short-$CHECK_TAG" "寻址验收 short $CHECK_TAG"
python3 ~/.dingwei/send.py "$TARGET_AG" --request-id "lgx-addr-ag-$CHECK_TAG" "寻址验收 ag $CHECK_TAG"
python3 ~/.dingwei/send.py "$TARGET_DISPLAY" --request-id "lgx-addr-display-$CHECK_TAG" "寻址验收 display $CHECK_TAG"
```

每条检查：

1. 输出中 `to` 必须等于同一个预期 `TARGET_FULL`，不可因为歧义选了另一个人。保留这四个测试的 request_id、UTC、输入形态、回执阶段/原因和实际 `to`，不需要私有配置或业务正文。
2. `local_queued` 只表示 helper 本地持久受理；`hub_durable_queued` 表示 Hub 持久受理。两者都不是目标已读/模型已回复的证明，不能只凭进程退出码0写“已送达”。
3. 外部目标应在自身既有 MCP 收信流程中各收到一个 full/short/ag/display 标签，四条都来自实际 lgx 席位，并逐条确认没有重复。不要再先让目标主动发一条来建立回复上下文。

若某条返回 `unknown` 或 rc2，先停止该条的再次发送，用它原 request_id 查询：

```bash
python3 ~/.dingwei/send.py --status "lgx-addr-short-$CHECK_TAG"
```

把示例中的 `short` 换成对应形态。继续查询同一请求，不重新运行原发送命令、不改新 ID 重发同一条。明确拒绝也先按原因排查；纠正地址后的重新验证属于新测试，另用新标签并告知目标，不能当作“自动重发”。

## 4. 失败判据与离线验证

| 回执/现象 | 怎么判和处理 |
|---|---|
| `target_ambiguous` | 应拒绝、不选人；只核输出的有权候选完整名。确认具体收件人后可另用其完整名验证。不要以目录排序第一项代发 |
| `target_not_found` | 当前可发送范围内没有精确命中；核真实短名/显示名、配对与成员权限。不能推断全平台不存在该人，不改成前缀猜测 |
| `invalid_target` | 核格式、控制字符及完整全名；非法 dotted full 不会降级为显示名或前缀 |
| `target_directory_unavailable` / `target_rate_limited` / `target_directory_too_large` | 保留原回执并报给发布负责人核连接、协商、目录及限流；不绕授权，不盲目重发正文 |
| 只有完整名成功 | 不能算四形态验收通过；先核开关是否进入 helper、Hub/新 helper 能力是否协商，再核三个精确输入与权限 |
| `to` 与预期不同或目标收到重复 | 停止本轮验证，回报四个测试标签、UTC、实际全名与请求回执；不继续扩大投递 |

授权与唯一性以发送时当前范围为准：外部离线不应被当成“无权”，但账号停用、撤权、解散或过期仍应拒绝。解析成功不是永久授权；Hub 入队前仍复核当前权限。

在线四格通过后，如双方与发布负责人安排了离线验证，可让 **同一目标** 在已建立可信绑定后暂时离线，另发一条明确的离线测试，核 Hub 持久受理并在目标重新上线取信后确认只收一条。不要自行断开他人会话；helper 自身离线时只允许沿用已有可信绑定，首次出现的显示名/编组号可能明确报目录不可用，不能以猜测补全。此项与四条在线形态验证分开记录，不把本地入队当上线成功。

## 5. 停用与交件边界

需要暂停新能力时，在同一 lgx 私有启动入口改为 `SH_TARGET_RESOLVE_V1=0`（或移除启用项），按既有受控重启流程生效，再核完整全名旧路径。不要删除 outbox、unknown 围栏、调用者日志、凭据或配对来“清场”；既有请求绑定的稳定目标不能改写、不能重发换人。关闭开关不撤回已受理消息。

本次功能不变，另有获批的7处版本钉值从0.2.3.50统一为0.2.3.51；不把版本位变化说成文件全字节不变。新SOURCE三门、原始读数与证据见同目录 REPORT.md 的r68.1追加节。平台回退由prodops按组长安排换回r68 exe；helper与旧Hub未协商新能力时不发新控制帧，完整名旧路径保留。本席位如需停用开关，仍按本节置0并受控重启。最终分支 tip 与 ls-remote 以交件信为准；独立复核、Hub/helper 上线与 lgx 实际验收由组长安排。
