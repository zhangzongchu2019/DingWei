# Why

L01已完成安装准备与信任根门，但helper仍走内部enrollment且stdio工具面过宽。按组长授权续L02，先实现外部OAuth身份、单owner令牌托管和明确的external profile入口，使本地CLI只通过受限IPC访问四通讯工具，避免误读内部SH_SECRET或把席位bearer带入CLI、浏览器、配置和日志。需求来源：S-LITE-HELPER-IMPL L01核收续L02通知与冻结33775b52。

# What Changes

加身份/本地IPC与OAuth；通信持久化及规则留L04，当前未装配入口诚实not_ready。无Go/SQL/Hub授权面、真实凭据或部署。

## 待确认假设

无新产品假设。客户端不凭OAuth初始expires_at假称滑动续约；L04按Hub成功交互事实接线。

## 待 PM 决策

无新增；真实飞书/新凭据资源门仍关闭。
