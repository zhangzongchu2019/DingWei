# 范围核对：历史ou_/oc_名称域碰撞

本件主路径（asist_AG17等外部全名）真实PG/WS/CLI已通过；不是最终交件。产品/测试源c7c9881078744c3aa0f34b1806883c0d0be81ffb。

额外只读探针已实红：B已协商时，带outbound_recovery_v1的合法ou_AG17.owner目标被internal/m8/external_send.go:206–210的isAddressableFeishuID前缀判成Feishu，普通Agent恢复帧被消耗。探针原文../probes/b-prefix-scope.go.txt，命令/红句在本目录日志。它只覆盖传输分流，不冒称完整席位实测。

另外代码实核：.44/.45与当前B的OutboundQueue.external_target先看startswith(ou_,oc_)，对含点全名ou_AG17.owner判invalid_external_target，即使目录有该合法外部Agent。.41没有该飞书分流。两处均为本单前的既有实现，本单C2主路径修复没有改它们。

可选窄补：helper按合法Agent全名域走原稳定身份目录（查无仍拒，绝不通用降级到飞书）；Hub把明确Agent恢复协议帧留给handleRecoverableOutbound现核身份/consent，不能被B旧Feishu回退守卫吞掉。所有旧B downgrade反例必须保留；要新增前缀交叉负测、撤修刀及完整门。它会增加outbound_queue.py和external_send.go两件产品改动，超出C2列出的面，先交组长裁定本单纳入或另单。未就此前缀项改产品，B冻结分支保持原样。
