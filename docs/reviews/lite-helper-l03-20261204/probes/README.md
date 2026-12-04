# L03 复跑说明

这些原始驱动记录了作者的固定工作树、原文目录和既有工具位置。复核从Git独立fetch SOURCE后，将W/E/S等路径改为自己的私有目录，按各RUN.json的命令数组执行；不复制作者私有env.json。它未进入Git，驱动引用该路径不表示分发凭据。

所需非凭据环境为普通用户的PATH（Go1.22.2、Node22、锁定Python及Playwright）、HOME、GOCACHE、TMPDIR、PGTEST_BIN、PG_TEST_STRICT=1、HUB_TEST_PG_STRICT=1、HUB_TEST_PG_SKIP_OK=0，以及DW_DESKTOP_INTEGRATION_PYTHON的现成锁定解释器路径。不能缺工具后临时安装系统包。保持PG工具真实fsync语义；每包/用例用自有临时PG，不提供外部或生产DSN。所有身份提供者只用两台loopback TLS假服务。

Go测试TMPDIR必须使用真实、短、私有的/tmp子目录（避免Unix socket107字节上限，且cmd崩溃子进程固定/tmp前缀）；不要用symlink，Stop hook会按原有安全门拒绝link父目录。GOCACHE等大缓存可留在/data本件专用子目录。canonical本身使用短/tmp/rbt并自行清理。跑大门前先df，结果推送核验后仅清本件临时目录。

撤修副本与依赖均从同SOURCE Git树导出；third_party本地replacement必须存在。每刀rc1必须有具名测试失败及指定业务oracle，编译/启动失败不算；恢复对照回到原SOURCE。旧二进制探针从L02父4f836b66独立编译，PG仅合成夹具；实际旧Hub二进制执行bootstrap-admin到已有管理员拒建门，不启动HTTP服务。
