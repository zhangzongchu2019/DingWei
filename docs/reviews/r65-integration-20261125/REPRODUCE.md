# 复核入口

仓库工蜂 wego-ai/dingwei；fetch本交件分支 coder56solzzc/r65-integration-20261125。最终交件tip包含证据，产品/测试source固定48a4affa929038f4b71fc5c1cc36b9227af84340，构建/包都按此source。

1. 运行本目录VERIFY.py：SHA、Git父链/范围、三版本、官方构建原文哈希、包源/排除声明、十四Go整包、七刀、真实迁移与四代兼容、全量浏览器68套、strict/coords均机器核。二进制与源码包没有上传，不把日志验证冒称重新编译；需要时按TOOLCHAIN用官方Go及SOURCE重做build.sh、package_release.py。
2. B独立复核对象还需fetch review/qwen38mvb4/feishu-addr-b-review-20261125（至少含48c4ab9595ffdb697336ac3fe949036e4351c33f）；其它来源commit均为交件祖先，见COORDS.md。
3. 门命令/白名单环境/UTC/rc在evidence/*.json；本机临时目录需替换为复核方自己的独立HOME/TMPDIR/Go缓存/lock venv位置。不可恢复继承线上SH_、DINGWEI_或凭据。PG必须strict、skip_ok=0。
4. probes/four-helpers-ext-target.go.txt 是保留原全部断言的fixture扩展，用Go overlay指向正式m8测试原路径；old-helper全部从不可变Git归档解到临时HOME并断言真实__version__，不是修改版本参数伪造。prefix-attempt文件是旧.44/.45前缀问题的红形状，ordinary文件是四代共同格；两次都留原文，不互相替代。
5. 迁移复用B的migration-test，overlay仅替换辅助main；baseline用冻结21952da1，candidate用SOURCE。各自PG是临时schema，应用/history均临时库，不能把命令的路径换成现网库。重复、回退需B隔离规则，不能将该测试当生产回退授权。
6. probes/version-knives.py 只可在单独的SOURCE工作树运行，七次改动均finally恢复；不能与完整门在同一工作树同时修改。历史锚/lock/版本/路径保护不允许env跳过。
7. 浏览器原生完整runner默认Chromium与正式WebKit注册腿；本机shim只给WebKit准备可用26.6执行环境，未把Chromium腿伪称WebKit。实际engine版本/执行器路径在browser-versions。若需要任意额外引擎覆盖，应另记命令和读数，不能改现有断言。

所有证据只经Git交换；包和四个编译件仅本地/tmp，报告SHA供另席独立复打。不部署、不推main、不升任何席位。
