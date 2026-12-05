# L02 身份与本地 IPC 检查点

本片沿用冻结设计33775b52与核准L02计划，只实现身份/OAuth、唯一持令牌owner、external profile与受限IPC基座。实际验证只用本地假身份提供者；不把模拟成功称为真实飞书验收。

源码入口 `tools/sessionhelper/run-lite.sh`；lite包中同名入口固定external，不走内部安装的配对或共享状态。安装后用`/bin/sh <明确版本>/run-lite.sh`选择准备好的版本路径运行（准备文件权限0644），不在本片改current。`--login` 使用浏览器public DCR/code/S256，`--status` 只读持锁身份的公共状态，`--mcp-config` 输出绝对shim路径和本地socket配置，`--run` 持owner锁运行本地broker。不得在本轮对真实issuer执行登录；默认正式issuer只保留为后续受控集成配置。

只有owner持有bearer：`~/.dingwei-lite/identity/token.json`0600，目录0700；锁在读取或DCR前取得。身份文件固定issuer/resource/scope，不保存refresh token；初始expiry只是OAuth快照，Hub滑动租约的当前事实由服务端认证决定。状态不声称在线、授权已续期或CLI已启动。同UID恶意进程仍能读取本用户文件，此处不声称OS级隔离。

子环境采用允许清单，不继承内部SH_SECRET/代理/身份变量；MCP配置只给external/profile和私有Unix socket，不给bearer或身份文件参数。shim复用原stdio框架，只列四工具`list_online/send_message/wait_for_messages/ack`和本地`lite_status`；IPC再次校验同一白名单与闭集参数，拒绝内部工具/任意操作。owner不会将包含自身bearer的响应转发给子进程。

L04尚未装配：运行broker四通讯工具返回`component_not_ready`，不直接消费Hub Wait或发送ACK，不启动CLI，不绕过持久化落盘/received/FIFO/规则屏障。Transport仅作为owner的固定端点基座，测试通过注入本地假处理器核验Authorization归属。真实CLI启动、会话持久化、外部服务联调、资源工具和自动升级分别留给后续切片。

本地假提供者仅在显式`--local-test-provider`下允许numeric loopback HTTP；`localhost`、远程HTTP、异源metadata/token端点、代理与重定向不获例外。生产回调绑定127.0.0.1随机端口、随机精确路径与Host，state/issuer/code单值匹配、一次消费；verifier仅内存，回调页固定文本且无脚本，不向浏览器返回bearer。

验证文件：`test_lite_identity.py`、`test_lite_oauth.py`、`test_lite_profile.py`及`view-service/lite-oauth-loopback-regression.js`双引擎；浏览器两槽已登记全量runner，不新增环境覆盖变量。完整build门仍使用双profile库存114；全量浏览器/PG整包/真实Mac/真实OAuth/CLI与升级闭环本片NOT_RUN，不能从局部门推断整体上线就绪。
