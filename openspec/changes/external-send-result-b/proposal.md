# Why

现行外部send只写一次WS并返回unknown，即使飞书已接受，Agent仍无法凭原request查询可靠结果。把结果关联与持久状态放在Hub并在API返回后先落盘，再由helper查询，可减少误判而不制造重复外发；同时必须保留旧helper、旧未知fence和既有FR1权限栅栏，不能以乐观提示代替真实证据。

# What Changes

可选external_send_receipt_v1、三元认证结果键、SQLite加性结果域、外发单次尝试栅栏、本地旁表、只读查询和API接受成功形状。详细状态和兼容见../../../docs/reviews/feishu-addr-b-checkpoint-20261125/DESIGN.md。2026-11-25T07:3xZ组长已核定D-B01/02/03，进入实施；未授权部署/升级/main。

# 来源

rulings㊿-补173@83aaaa587c64b39ffc099bd98ba2a3e7b1661dee，方案fd6a09c83bd5814338f5ee3b97e0309d552f6670，派单S-FEISHU-ADDR-B。

## 待确认假设

原生Gateway的受控fake HTTP可用于验证一次发送；真实飞书丢应答的可恢复能力尚未证明。不是业务exactly-once或已读承诺。当前为单Hub SQLite所有权。

## 已核定决策

D-B01：B调整C专属冻结审计的路径/新负测（建议保留不可变C锚，逐项准许B）。D-B02：正常运行与条件故障分母分别报告的1‰测量定义。D-B03：30天详细结果＋永久反重放tombstone、容量/限流与native稳定身份能力范围。三项均获组长核定；D-B03特别限定永久tombstone只保存键摘要与终态。实现期不抬版本，冻结时统一占号、恢复带helper同号并解除C-O1。
