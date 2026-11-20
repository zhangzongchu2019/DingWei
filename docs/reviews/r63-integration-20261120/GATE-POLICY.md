# r63 集成门口径

本轮m8不选格整包，固定新鲜串行5轮，不补轮择优。另在五轮完成后跑完整父格 TestViewMentionRoute count20，不与五轮并跑同包。

沿用Z-3窄名单仅用于逐名归因，不把失败改写成包rc0：TestNewSessionNameNotifiesFeishuOnceAndReconnectFlappingStaySilent；TestViewMentionRoute/a_peer_without_delivery_ack_v1_is_not_sent_to；TestSessionNameReconnectKeepsNameAndReleaseReuses。仅 interrupted(9)类，不扩大到HTTP404、空回执业务失败、panic/timeout或名单外失败。全部五轮 interrupted 为0时，按组长授权另起提交撤销r63当前例外并附原始五轮读数；否则保留名单、原rc及故障逐名上报。

PG strict=1，cmd/workpulse、store/...、extseat、extshared、tempgroup完整包，不用-skip。浏览器不选格完整runner；OpenSpec strict；每次官方build.sh自身执行canonical双helper profile。SOURCE_COMMIT固定候选锚，源码树全程不修改；两次官方构建的四产物逐字节cmp，制品只留本机不上传、不部署。工具链提前记录见TOOLCHAIN.txt。

命令与日志逐次落盘，预检、变异、控制、正式全门分开。不用定向绿覆盖全门红；SKIP逐名附条件。
