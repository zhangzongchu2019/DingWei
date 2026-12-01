# Context
已读helper-outbound-recovery主规格与config/app/CLI/三入口。基main edb83a83；现场提供selfhost私态目录与启动脚本坐标，不取得/不改私有env。源交换只经Git。

新增stdlib模块sessionhelper/ipc_discovery.py，安装到~/.dingwei/ipc_discovery.py，记录在私有ipc-endpoints；不含key/env/正文，不打包私态。package_release既有白名单sessionhelper/*.py包含此模块，无需改包格式或制作升级包。新增test_selfhost_send_sock登记scripts/helper-test-files；环境读取机械白名单计数不放宽，仅更新app写入与独立send入口说明。

测试本机隔离HOME/WP地址/DB/短TMPDIR，剥继承SH_/DINGWEI_，真实helper只连本地WS，CLI不调用模型；容器格模拟目录布局，不冒称进入lgx机器或Docker部署。

最终固定SOURCE1ca7818a；完整构建两profile及strict绿，实进程/基线/变异证据见docs/reviews/selfhost-send-sock-20261201。官方.51六入口文件等于edb，现场私有脚本仍未取得，不宣称现场定因全闭合或Mac/Docker实机验收。源码冻结后仅追加文档证据。
