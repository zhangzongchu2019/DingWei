# 设计

详见同一产品分支`../delivery-backlog-p2bc/design.md`的S-HELPER-PROGRESS-CLOSE扩围节。本change只含HPC-001～004四项；P2bc保留其九条既有增量，不因扩围超过单change十条。

所有生命周期观察在原事务成功后执行，失败仅使观察不可用，不推进ACK。原生processed提前返回只更新progress。统一只读SQL投影不修改既有inbox/ACK。升级旧库不触发新claim或模型请求。

保持X-DW-Inbox-Progress=v1，新X-DW-Inbox-Projection=inbox-projection/v1才选schema v2。v2未知明细属于当前计数闭集，旧Hub/旧helper均回退原v1。Hub只复用认证入站与已获权历史页的完成事件，最多4096ID，不扫描历史库，不在租约/查单增加I/O；同ID显示扣减与归档扣减取并集。截断明细不冒充完整计数。

projection_seq是加性公共观察版本，不是ACK代际。相同采样的新投影不延长deadline；连接、实例、采样与投影倒退均拒绝，未提供新字段视0。

当前样本最多256个未收口引用在4096完成事实总上限内优先保留；不得因其它4100完成事件挤出当前已排除ID而计数反弹。临时unknown清空record后，last仍保存原采样deadline上限。审计扩展只加三指定路径（dedfbd85，组长d90授权），待独立复核，不冒称PASS。

P2BC-R3测试澄清：projection probe在读取deadline前验证存在/有限/未到期；先完成初始fresh等待再暂停虚拟时钟，原期限不延长及5s/10s到期业务断言保持。只增加测试契约与反例，不改变HPC-004或产品状态机。原null TypeError是本件探针缺陷，不作main既有豁免。
