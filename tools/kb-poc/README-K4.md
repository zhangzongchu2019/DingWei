# K4 隔离演示整包

交付形式是完整 Git 分支与确定 commit/tree、脚本、固定输入和原始证据，不是源码压缩包或文件服务下载。K1/K2/K3 原文件零改动，合成20题仍先冻于 b6bbf7f813b97eb09dcbd5f7a56328d701789548。

单一入口：在干净候选克隆中，使用已准备好的官方 Go1.22.2、锁定 Python、OpenSpec1.16.0、Playwright 两引擎及专用 PG 工具，执行
python3 tools/kb-poc/run-k4-bundle.py --out /tmp/your-new-private-k4-evidence --pgtool /path/to/pgtest --pg-cache /path/to/prepared-pg-cache --openspec /path/to/openspec

源码、依赖和工具由独立准备步骤取得；不把在线席位环境带入测试。入口只继承所需工具路径，重建私有 HOME/WP/TMPDIR；输出目录必须为空且在源码树外。Go缓存必须准备好；新入口Go命令使用GOPROXY=off，旧PG适配器使用既有明确缓存。没有操作系统级网络隔离证明，不宣称在OS层封网；KB运行代码不fetch、不读生产Git或授权。

O-1 修复（kb-phase1 B1）：canonical 与各 Go 段的内嵌 PG 现在与专用 pg 段同源使用 --pg-cache——入口在私有目录生成 PGTEST_BIN 包装器，把 -cache-root 固定为同一缓存（见 run-k4-bundle.py pgtest_wrapper）。离线宿主只要 --pg-cache 已备好二进制即可整门绿，无需人工符号链接或预热私有 HOME。

入口先编译临时原K3演示（非发布制品），检查真实回环GET/no-store；正常和人为失败两档均等待本进程退出并清理自有sandbox。然后相关Go、K1合成演示、7把路径刀、K1/K2增补、K3双引擎/三刀、专用PG、strict、完整canonical，任一非零就停止并保留真实结果，不截取格子或把红换成绿。

已存在sandbox的“重跑”有两层真实测试：原K1 Builder在原索引上重建、失败标suspect再可信重建；原K3合成索引关闭后重新用K2 Builder/Provider加载，20题/身份矩阵复算。重开函数只在测试文件；运行期Build仍拒非空目录。恢复仅使用本次已核的合成快照，不复制生产私态库，也不把旧suspect当缓存供用户读。

结果必须保留4个自然语言改写漏召回：正例Top5 14/18=77.78%，全20题14命中/4漏召回/0误报/2正确排除；没有语义模型。浏览器存储API为空与no-store不等同磁盘取证。K2 source/fetch无需绑定发现它的query，但仍逐次绑定主体/权限/代际，沿用d47646ca重判口径。

报告、矩阵、正式一期清单与SHA复算入口见 docs/reviews/kb-poc-k4-20261202/REPORT.md（交件时生成）。独立复核另派，不自验收；不接现网、Console/PWA、Hub、helper，不部署。
