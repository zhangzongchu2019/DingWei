# 离线核验与实跑重放

在本目录运行 `python3 VERIFY.py`：只核Git对象、SHA清单、门元数据、包/运行件记录；不启动服务、不访问现网。

真正重跑须独立检出 SOURCE 147a1cfcde249bba2208d41a3f565f0ab95621ae，使用UID1001、隔离HOME、剥继承env、lock Python、官方Go1.22.2、PG strict1/skip_ok0。evidence各门JSON保留具体命令、白名单环境、起止UTC与源状态。不要原样执行probe脚本中本席绝对路径；先复制并改成自己的临时目录与工具链路径。完整build只走SOURCE_COMMIT=<上述SHA> ./build.sh；该脚本原样调用完整run-build-tests。包不上传、不安装。

浏览器最终环境采用此前候选件验证过的用户态WebKit26.6 TLS wrapper及私有NODE_PATH（WEBKIT-TLS-ENVIRONMENT.json保留文件readlink/SHA）；不改共享安装，无sudo。全量runner不选格且不加--quick。首轮错误环境已SIGINT停止本席进程组、无残留，未算通过。

rolling-order.py直接从Git取旧_serve_events方法体，与新方法共用同一组受控依赖；HTTP上游为固定帧夹具，成本投影为真实临时SQLite实现，分别检查四个组合和精确unsequenced projection。不是实机切换演练。版本刀在独立临时工作树执行，每刀恢复源并检失败Test名；不能用编译失败代替业务红。

所有二进制/升级包/测试DB仍在私有/tmp，不随Git报告提供下载。交付仅Git坐标；现场MAC/nginx与生产操作仍待独立授权。
