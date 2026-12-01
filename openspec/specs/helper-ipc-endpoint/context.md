# helper-ipc-endpoint 上下文

本主规格由r691b结项方案甲归档建立；发布SOURCE acc84f98cf1f871acfc36e48196573d6d8ef9a0f。归档是文档结项，不新增发布或产品授权。

ipc_discovery.py、app.py、cli.py、ipc_listener.py 与 send.py 实现实际地址继承及v2本席身份/path/dev/inode绑定。首轮FAIL已在最终返工PASS中复核；同UID绑定不是抵御任意进程环境篡改的认证证明。真进程测试使用合成Hub契约，不声称Mac或Docker现场验收。

任务逐项证据见 docs/reviews/r691b-openspec-closeout-20261201/TABLE.md；未完成项及独立缺陷见同目录HANDOFF.md。

## 原变更上下文（历史记录）

# Context
已读helper-outbound-recovery主规格与config/app/CLI/三入口。基main edb83a83；现场提供selfhost私态目录与启动脚本坐标，不取得/不改私有env。源交换只经Git。

新增stdlib模块sessionhelper/ipc_discovery.py，安装到~/.dingwei/ipc_discovery.py，记录在私有ipc-endpoints；不含key/env/正文，不打包私态。package_release既有白名单sessionhelper/*.py包含此模块，无需改包格式或制作升级包。新增test_selfhost_send_sock登记scripts/helper-test-files；环境读取机械白名单计数不放宽，仅更新app写入与独立send入口说明。

测试本机隔离HOME/WP地址/DB/短TMPDIR，剥继承SH_/DINGWEI_，真实helper只连本地WS，CLI不调用模型；容器格模拟目录布局，不冒称进入lgx机器或Docker部署。

最终固定SOURCE1ca7818a；完整构建两profile及strict绿，实进程/基线/变异证据见docs/reviews/selfhost-send-sock-20261201。官方.51六入口文件等于edb，现场私有脚本仍未取得，不宣称现场定因全闭合或Mac/Docker实机验收。源码冻结后仅追加文档证据。

2026-12-01复核返工：新增DINGWEI_MCP_IPC_IDENTITY（配置身份，不是凭据），version2发现记录；ipc_listener.listen后on_bound同步发布、app绑定回调与tmux第四变量。新增2用例，总专项9+环境检查4=13；测试文件数仍101。旧候选3e0e4d4d保留，不改写。

