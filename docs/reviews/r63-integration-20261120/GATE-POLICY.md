# r63 集成门口径

本轮m8不选格整包，固定新鲜串行5轮，不补轮择优。另在五轮完成后跑完整父格 TestViewMentionRoute count20，不与五轮并跑同包。

Z-3 当前例外已按组长条件授权撤销。固定源码 a95117f1e5831efc87f0412741497acf7ebc2b95 的五轮完整 m8 新进程严格串行，5／5 rc0、每轮1714 PASS／29条件SKIP，interrupted(9) 均为0；具体UTC、日志原SHA、命令与计数见 Z3-RETIREMENT.json，原JSONL随最终证据提交。今后 r63 集成门不再以旧三格名单豁免任何红；冻结历史片的报告和既往归因记录保持原样。

PG strict=1，cmd/workpulse、store/...、extseat、extshared、tempgroup完整包，不用-skip。浏览器不选格完整runner；OpenSpec strict；每次官方build.sh自身执行canonical双helper profile。SOURCE_COMMIT固定候选锚，源码树全程不修改；两次官方构建的四产物逐字节cmp，制品只留本机不上传、不部署。工具链提前记录见TOOLCHAIN.txt。

命令与日志逐次落盘，预检、变异、控制、正式全门分开。不用定向绿覆盖全门红；SKIP逐名附条件。
