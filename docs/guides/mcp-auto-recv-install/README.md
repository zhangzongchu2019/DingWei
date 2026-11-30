# 自动收信安装与定时检查

本目录配合 `tools/mcp-auto-recv/recv.py`，要求 Python 3.10 以上与 Linux/macOS 用户环境。仅使用标准库，不自动安装解释器、升级客户端或安装系统服务；Windows 返回 unsupported_profile。请从经审核的 Git commit 取得这些文件，安装前核对 Git tree；本实现不提供下载包、签名二进制或自动更新。

默认是回合钩子：只在客户端已有回合边界检查，空闲不启动模型。有待收时只注条数与固定领取说明，正文由该回合通过 MCP 显式领取、处理后确认。钩子不自动 ACK。独立定时模式由本人开启：空检不启动模型；真正领取正文后先本机持久保存、再 ACK received，最后调用单独的无工具摘要程序。ACK 表示本机接收，不表示模型已处理。

## 检测与安装

以下命令中的程序、HOME、Agent ID、网关及公共 OAuth 客户端坐标均由本人确认，不从消息内容提取。多客户端时 auto 只列候选，不猜测。

```sh
python3 tools/mcp-auto-recv/recv.py plan --client auto
python3 tools/mcp-auto-recv/recv.py --root "$RECV_PROFILE_DIR" install \
  --client codex --home "$CLIENT_HOME" --origin "$DW_PUBLIC_ORIGIN" \
  --agent-id "$AUTHORIZED_AGENT_ID"
```

每个 profile 使用独立目录。macOS 默认 `~/Library/Application Support/dingwei-mcp-recv/default`；Linux 默认 `~/.local/share/dingwei-mcp-recv/default`。root 为0700，profile/配置/journal/正文/摘要为0600。明确 HOME 仅支持标准客户端目录：`.codex/hooks.json`、`.claude/settings.json`、`.gemini/settings.json`、`.config/opencode/plugins/`。非标准 CODEX_HOME、CLAUDE_CONFIG_DIR、多个应用 home 必须先核对并另行适配；不要把标准目录安装结果当其它 profile 已生效。

已核查的配置版本表：Codex CLI 0.172.0、Claude Code 2.1.215/2.1.331、Gemini CLI 0.70.0/0.71.0、OpenCode **V1 1.19.6**。版本只决定配置 schema 是否可写，不等于实机通过；未知版本不改配置。OpenCode V2 单独拒绝，不能套用 V1 插件。安装前发现已知系统受管配置时返回 unsupported_profile；未发现也不代表组织政策允许，仍须本人核对客户端策略。

配置以 JSONC 语法树定位，仅插入自己的事件节点；保留用户其它节点和注释。重复键/坏语法/软链接/他人属主/被改过的 owned 节点拒绝。写前 hash CAS 与同目录 fsync/replace，并有 manifest 和无秘密安装 journal；安装中断后重跑同一命令恢复。不要拿整文件备份覆盖用户后改的配置。安装器更新 runtime 时检查原文件 hash，用户改过则停止。解析器不改 TOML。

## 独立授权与身份绑定

安装器不读任何其它客户端的私有凭据库，不改其 OAuth 后端，不导出其账户登录凭据。使用安装器自己的公共 OAuth 客户端，须先由服务管理员登记该 **独立公共 client_id** 与精确本机 callback（默认用户端口49199、`/callback` 路径）。不能借用其它客户端 ID。未登记或首次本人浏览器授权未完成，保持 installed_pending_auth。

```sh
python3 tools/mcp-auto-recv/recv.py --profile "$RECV_PROFILE" auth \
  --client-id "$INSTALLER_PUBLIC_CLIENT_ID"
python3 tools/mcp-auto-recv/recv.py --profile "$RECV_PROFILE" bind
```

流程固定 PKCE S256、一次性 state、精确 issuer/resource、原四 scope：list_online/send_message/wait_for_messages/ack。只在本机浏览器完成；回调地址/授权码不要发给别人。拒绝远端HTTP、跨源OAuth endpoint及所有HTTP重定向；不关闭TLS验证、不继承HTTP代理。测试模式仅允许内核回环地址。响应上限256KiB、单HTTP请求超时2.5秒；hook总预算3.5秒。网络失败不打印服务器原文。

macOS 用 Security.framework 直接访问 Keychain，不通过 `security -w` 的 argv 写密码；Linux 默认 Secret Service（需 secret-tool，写入走stdin）。无钥匙串时，**本人明确选择** `install --credential-backend file`，仅在该仓外私有profile目录存0600令牌。不自动从钥匙串降级到文件。不把授权头、令牌放进钩子配置、argv、日志或摘要prompt。

当前服务若没有 `/api/external/self`，`bind` 会失败而不会伪造已核。本人在服务控制台核对精确 origin/resource、所授权Agent后，才可使用 `bind --confirm-agent-binding`。此记录明确标为人工确认；不是服务端 self 证明。profile不能变Agent/origin；新身份另建profile，不移交旧journal。重新OAuth后清除旧绑定，需重新核对；401/403停自动处理，重新授权后需人工对账journal中的停止状态（不要盲删未处理消息）。

## 本人信任钩子

安装完成保持 pending。必须在真实客户端审阅/信任钩子，完成一次实际事件观察，然后记录：

```sh
python3 tools/mcp-auto-recv/recv.py --profile "$RECV_PROFILE" trust --confirm-hook-observed
python3 tools/mcp-auto-recv/recv.py --profile "$RECV_PROFILE" doctor
```

这个确认只记录本人已观察，**不代替客户端自身的信任按钮，不修改组织策略**。Codex 桌面版按官方 Hooks 页可审阅钩子，但具体桌面版本是否使用同一 home、是否触发事件及空闲唤醒仍需首台实测。默认 installed_active 仅指已授权绑定及本人确认的交互hook，定时器与桌面唤醒状态另列。Stop/AfterAgent遇递归标志直接放行；同批摘要本地去重一小时，不循环阻止退出。

## 明确开启定时模式

定时器每60秒检查；每Agent/精确origin一个本地worker锁，每批最多8条、每小时最多12次。不同机器由本人指定唯一收件主机，不能靠本地锁保证跨机唯一。中途休眠不密集补跑；HTTP错误退避，401/403停止，429遵循Retry-After，退避最长15分钟。

摘要程序是本人核查过的**无工具专用程序**：固定绝对可执行文件，无消息派生参数；stdin接有界不可信数据，stdout仅返回摘要。不共享人工会话、不猜最新session、不授予shell/发信/写文件/MCP工具权限。程序本身需要在实际客户端验证权限约束，不能只凭prompt文字声称只读。程序hash变了接收器拒绝启动。另附可选 `tools/mcp-auto-recv/summary_claude.py`，冻结支持的Claude Code以空tools列表、独立无持久session、空MCP和禁用继承settings启动；仍需本人在真实机器验证后选为worker。当前包不自动选择各家带工具的CLI作为worker；未提供经核程序时明确 unsupported_wake。尤其 Codex Desktop 不假定存在外部唤起当前会话接口。需要另装CLI时由本人选择安装，本程序不会代装。

```sh
python3 tools/mcp-auto-recv/recv.py --profile "$RECV_PROFILE" enable-timer \
  --scheduler launchd --worker "$REVIEWED_NO_TOOLS_SUMMARY_PROGRAM" \
  --confirm-model-budget --confirm-single-host --confirm-worker-no-tools
```

可选 scheduler 为 cron、systemd、launchd；生成的 **owned模板位于profile的scheduler目录**。命令只开启本地收件开关并生成模板，不偷偷注册系统任务。本人核对后，将模板安装到当前用户的 crontab、systemd user 或 LaunchAgents；只加载此profile的标签。请用模板内的实际绝对路径，不手工拼含消息内容的命令。systemd 用 `systemctl --user daemon-reload` 与 `enable --now` 指定本profile `.timer`；launchd 用 `launchctl bootstrap gui/$(id -u)` 指定该plist；cron只追加本profile一行，保留原内容。不得sudo、启用system服务、打开linger或保存登录密码。卸载前先停止并移除本人注册的owned任务。

生成模板不等于系统已加载；status明确输出需要本人安装/激活。用户退出/钥匙串锁住/无DBus时不能保证后台可用，必须按首机清单实测。不支持的模型权限或scheduler环境保持pending。只想手动隔离核验时执行一次 `tick`，不要将生产凭据用于测试。

## 本地状态、故障与卸载

正文 SQLite journal 使用同步 FULL 事务；每条提交后才 ACK 同 delivery_id/generation。上限500条/256MiB，原文每条≤2MiB；超过容量/磁盘失败无ACK。跨代际同ID不重新执行模型；旧代际ACK失效允许check/recv重领并更新tuple，不用旧gen冒认。已处理正文24小时后移除，留下有界去重墓碑；未处理超过7日告警并停止，不能静默清空腾空间。500个去重墓碑满后需本人受控交接/维护，不自动遗忘并重复执行。

模型启动前持久记录running。超时、退出非0、结果丢失、结果保存失败或重启看见running，均停在model_outcome_unknown；不会自动重跑。模型stdout/stderr是私有临时文件，设文件大小上限和120秒超时，超时仅结束自己的进程组。模型成功输出后保存0600 `last-summary.json` 再标done。ACK后本机丢失会丢未处理正文，这是本机接收责任的残余风险，备份只用本人授权的私有介质且不带凭据。未知批次必须人工核对，不能直接删journal解除栅栏。

```sh
python3 tools/mcp-auto-recv/recv.py --profile "$RECV_PROFILE" status
# 仅在本人私有终端查看摘要，不用于共享日志/锁屏通知：
python3 tools/mcp-auto-recv/recv.py --profile "$RECV_PROFILE" status --show-summary
python3 tools/mcp-auto-recv/recv.py --profile "$RECV_PROFILE" disable-timer
python3 tools/mcp-auto-recv/recv.py --profile "$RECV_PROFILE" uninstall
```

disable-timer 与本Agent运行锁串行；worker仍在跑则返回busy，待其结束后再关闭。关闭成功后旧进程tick再检查磁盘开关，不会新唤模型。卸载只删manifest中hash/节点仍匹配的owned配置，用户改过则拒绝。私有journal、摘要、授权数据均保留以便本人对账；既有账户或共享凭据不删。本地删除不等于服务端吊销，输出 server_revocation_pending；本人通过服务控制台另行吊销并确认旧授权失效。

## 验证与官方资料

隔离测试：`python3 tools/mcp-auto-recv/test_recv.py`；撤修：`python3 tools/mcp-auto-recv/mutations.py`。均用临时HOME、假网关/假摘要程序，不启动在线helper、不消费真实模型额度。实测状态见 [VALIDATION.md](VALIDATION.md)，首台步骤见 [MACOS-FIRST-HOST.md](MACOS-FIRST-HOST.md)。

配置参考（按冻结版本核查）：openai/codex 的 rust-v0.172.0 hooks 与 CLI help、Claude Code Hooks reference、google-gemini/gemini-cli 的 v0.71.0 hooks/reference、anomalyco/opencode 的 v1.19.6 plugin接口。OpenCode当前官网已为V2，应使用所支持V1的冻结资料核查；资料核查不是本机实测证明。
