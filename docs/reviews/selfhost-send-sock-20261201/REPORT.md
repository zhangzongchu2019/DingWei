# S-SELFHOST-SEND-SOCK-20261201 候选交件

## 坐标与范围

基main edb83a8345e4599caf938b65c36b38e453fdd9fd；分支coder56solzzc/selfhost-send-sock-20261201。受检SOURCE `1ca7818afda0f34f448fb5e534a8890b750dca96`，tree `2a3a38694ed9f7808a4b6ee6f482ee06526e2c44`；最终证据提交只补docs/openspec。目标r70，不部署、不推main、不自验收，无升级包制作或上传，无真实席位发信。

产品改app.py、cli.py、send_dingwei.py，新增stdlib ipc_discovery.py；另加测试/清单及OpenSpec，环境入口机械检查的计数没有放宽，仅更新既有写入理由。未改Hub、VERSION、MCP授权、投递协议或JSON回执语义。

## 定因与证据边界

原config.py:258接受SH_MCP_IPC_SOCK优先、DINGWEI_MCP_IPC_SOCK别名；原app.py:1861安装上传命令时仅导出DINGWEI，且受upload_policy.enabled条件限制，安装send脚本并不导出SH。原send_dingwei.py:27却仅读SH，无值硬回落/run/sessionhelper/dingwei-mcp.sock。故helper知道正确自部署路径不等于其CLI中的send.py知道：上传/shim常能看到DINGWEI，而send只看SH。

官方0.2.3.51 SOURCE `06572d796840e4bc7cf674fe419bbbfa4bc90fd4`的app/config/cli/send/dingwei-file/mcp_shim六文件与edb逐字相同（BASELINE-PROOF各SHA），可确认该已发布构建仍含上述机制。lgx现场的代理启动脚本没有取得，实际脚本是否还清理了子进程env为UNKNOWN；不冒称已读现场脚本或登录该机。现场已确认主动发送/补全可用，本单不重修寻址或Hub缓存。

|布局/入口|已核路径/逻辑|证据来源|
|---|---|---|
|lgx selfhost|~/.dingwei-sumcue9b-lgx/dingwei-mcp.sock；启动脚本~/.dingwei-sumcue9b-lgx/bin/start-helper-with-proxy.py|派单截图转述；实际私有脚本未取得|
|仓库setup/profile|独立state_dir/dingwei-mcp.sock，主要写DINGWEI_MCP_IPC_SOCK|setup.py:57～63，profile启动环境仍以本席值为准|
|容器约定|/run/sessionhelper/dingwei-mcp.sock|旧send默认及隔离测试的live-path保护约定；本次没有读取现网容器配置|
|旧send.py|SH变量→硬编码/run，无发现文件|send_dingwei.py:27及ipc_send|
|dingwei-file|--socket优先，默认DINGWEI；缺失parser.error|dingwei_file.py:73～84，未改该读取逻辑|
|mcp_shim|仅DINGWEI，默认空、无发现，按原不可用路径返回|mcp_shim.py:90～92，未改该读取逻辑|

PTY原为直接继承；Claude/Codex/OpenCode driver使用native环境副本。tmux是额外缺口：new-session连已有server时不会自动获得任意客户端新变量，故本件也显式传入socket设置。

## 修复

app.py:278在构造任何适配器前调用安装/导出；1989起将实际cfg socket绝对化并同时写SH与DINGWEI，禁用时清空，独立于上传开关；PATH和原CLI/模型认证继承不改。cli.py:300起用env明确给tmux新会话带入两个socket变量及发现路径，仅这3个非凭据值，不复制整套env到命令行。

helper原子写HOME/.dingwei/ipc-endpoints私有记录，文件名含席位及socket哈希，0600，目录不可被组/其他用户写；内容只有版本、席位、helper PID/进程起始标识和socket路径，无key/env/正文。新stdlib模块随send.py安装到同目录，send只按精确同目录加载，不从其他席位PYTHONPATH借模块。package_release现有sessionhelper/*.py白名单已包含新模块，无需改包格式。

send.py优先SH、其次DINGWEI；两者缺失时，精确发现路径或固定HOME记录目录都必须通过当前UID、私有权限、无symlink、活祖先PID及起始标识、实际Unix socket与唯一性检查，最多64文件/64级祖先/单文件8KB。陈旧、其他进程、歧义均失败，不选任一可连接socket，也不默认尝试/run。记录仅防意外错席，不是认证密钥或加密证明，既有IPC权限与Hub授权仍生效。

无法定位或连接时stderr清楚提示SH_MCP_IPC_SOCK及DINGWEI_MCP_IPC_SOCK；stdout仍为unknown/ipc_confirmation_unavailable、原request_id/status_ref、retryable=false，不假报拒绝/已接受，不换ID重发。显式路径错误不会偷偷改投另一发现记录。旧CLI不属于当前helper祖先链、或脱离helper的旧tmux进程且丢失所有明确配置时失败并要求显式配置；不为便利猜其他席位。新tmux正常路径已显式传入变量。

## 真进程端到端与基线

新test_selfhost_send_sock启动独立真实helper进程，由其真实CLIAdapter拉起模型替身程序，再执行helper实际安装的send.py，走真实Unix socket、SQLite责任队列、WS和同nonce校验的本机Hub契约替身。每种布局跑3种模式：正常继承、删SH/DINGWEI两变量、再删发现提示变量；各3条消息accepted并进入本席队列、到达模拟Hub，唯一source ID/意图均为3，无其他socket连接。

容器格只模拟临时run/sessionhelper目录布局；没有进入真实Docker部署。selfhost格用HOME下独立state目录。模型与远端Hub是合成契约，不宣称真实模型、现网收件方或Hub生产数据库已验收。端到端使用CLI/PTY路径；tmux命令有业务断言，未宣称已在真实tmux server或Mac实机验收。Linux/proc进程身份路径已实测，其他POSIX的/bin/ps回落实现未作实机声明。

同一最终测试文件SHA `acbf636d92581a98f27566ac43d1d1e2c7420025a4cf614904707ef376d43c1f`在edb只作test-only注入，tracked产品diff空，RUN如实dirty/untracked：selfhost与容器各一真实helper例均rc1红在SOCK_ENV，缺少SH导出；未把缺依赖当基线红。测试client有Unix连接白名单屏障，在系统调用前阻止旧/run默认路径触碰在线helper；合法夹具socket仍是真连接/协议，屏障不伪造成功回执。

固定SOURCE专项11/11绿；8把撤修全部rc1业务红：删SH导出、删缺变量发现、放行非祖先、放行宽文件权限、歧义挑首个、允许symlink、删tmux环境、删配置错误提示；原源码还原后11/11绿。MUTATION-MATRIX逐把对应实际源码替换、目标业务断言与原始输出，无编译/依赖红。所有修改只在隔离撤修工作树进行，作者源码冻结。

## 完整门

|门|结果|UTC起止|
|---|---|---|
|build-release|rc0|2026-12-01T01:16:55.666797+00:00～2026-12-01T01:26:34.667371+00:00|
|focused-release|rc0|2026-12-01T01:16:55.701486+00:00～2026-12-01T01:16:58.937422+00:00|
|strict-release|rc0|2026-12-01T01:16:55.640657+00:00～2026-12-01T01:16:56.390642+00:00|
|restored-release|rc0|2026-12-01T01:18:26.303538+00:00～2026-12-01T01:18:29.437424+00:00|
|receipt-release|rc0|2026-12-01T01:16:55.686106+00:00～2026-12-01T01:16:56.111568+00:00|

完整run-build-tests BUILD_TESTS_OK，Claude/Codex各1375例、101文件，Python配置执行合计3066（重复配置计数，不是独立用例数）；OpenSpec all strict 74/0。整门开始/结束源码干净；所有门先df、普通用户、白名单剥继承SH_/DINGWEI_，显式HOME/WP_DB_PATH/WP地址/短TMPDIR，仅本机隔离数据和服务。SKIP记录共0条，逐名与条件见SKIP-DETAILS.json；SKIP不计成执行通过。

## 真实失败与交付限制

首轮SOURCE5a832439两个helper配置虽各1375绿，完整门仍rc1：test_helper_inventory_rejects_each_missing_file_and_manifest_entry硬编码100，本席新增测试后漏同步，实际101。已只将此钉值100→101，逐文件/清单删除负测完整保留；这一步产品文件及端到端探针字节不变。新SOURCE重新跑完整门及全部专项/撤修，旧失败原样保留，不归为环境或充绿单。

中间SOURCEec2完整门虽rc0，复查另发现新提示直接对resp.error调用startswith，非字符串字段会先抛AttributeError，改变原回执。本件补isinstance字符串守卫，保留原回执处理；同一外部回包probe验证edb rc0→ec2 rc1（SOCK_RECEIPT_COMPAT）→当前SOURCE rc0，None/bool/int/dict四格保持原accepted结果。该probe只替换IPC回包检查CLI处理，不冒称传输E2E；真实传输另由双布局实进程证明。当前SOURCE重新整跑全部门，未用中间门充最终绿单。

初版开发专项虽绿，但强停helper时本地WS夹具打印ConnectionClosedError，原输出保留；后版仅对正常夹具关闭忽略ConnectionClosed，不吞业务断言或产品异常。最终基线红和8把撤修红均另列，未改成PASS。没有现场环境转储、key/env文件或凭据入证据。

升级需后续正式发布并受控重启helper以导出新环境；本件不改现网启动脚本、不改lgx私有配置、不重启、不自验收。独立于外部补全逻辑，与既有冻结分支无交叉提交。

证据evidence/INDEX.json、BASELINE-RELEASE-PROOF.json、MUTATION-RELEASE-MATRIX.json、各门RUN/df/raw.log.gz及SHA256SUMS完整入Git；gzip只压缩原字节，所有SHA可复核。
