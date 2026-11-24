# Context

本能力当前尚无独立实现。基线以 r64a 热修源码 `e29d27cb5ec073d090a6fc210d4c6c04d4aff4eb` 为准；冻结需求来自 `review/coder56solzzc/r64-design-20261123@73cfe6e6295e6697e11a716df0c13d1e4867788f` 的 S-UNKNOWN-ITEMS 与 `review/coder56solzzc/inbound-stuck-ro-20261124@00328a0b7a9bac9fdffff0810a164726e9df81aa` 的 FINDING §七。

现有数据源为 `internal/store/migrations` 中应用库 `session_delivery`；View 未知条目 `waitingDeliveries` 只由当前 renderer 已收到的投递事件构成，helper inbox_lag 是独立自报聚合，不可作为数据库全量。现有 `OpenSQLiteReadOnly`／`OpenSQLiteZeroWrite` 提供只读 opener。`model.SessionDelivery` 含 stable source Agent ID、状态与 ACK v2 的 injected/turn 字段；归档列由 C5 标记。

基线 UI 以 `view-service/renderer-canary-sse.html` 渲染；现有入站长尾尚无 Console 对账端点。新接口须走 `internal/m8` Console principal/Agent 授权及应用库只读读取；不得接入 helper 写操作或修改 processed。首次交付测试、接口与数据字段随实现补录。
