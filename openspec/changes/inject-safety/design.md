# Design

基 main edb83a83，输入 qwen09699d6a。IS-001/004：View保留原生textarea镜像，精确字符串、UTF16选择区/方向、scrollTop；输入法组合中不确认准备。冻结期间焦点转入独立原生编辑器，编辑按浏览器原生规则排队，恢复后才发布input或显式用户提交。

IS-005：既有/input写授权下新增typed控制字段，legacy仍核viewer/token；V2仍核page与VS签名、nonce/request。页面注册短租约；事务准备、逐页确认、grant/abort均绑定当前sessionClient，旧连接/重放拒绝。无写页时不等待；新页在事务期间不得成为已就绪写页。控制走短期内存，不持久历史、不带草稿正文。

IS-002/003：CLI注入前、拿写锁后重核当前屏幕，模态优先。tmux未知或非空输入不发任何字节/Enter。队列保留原ID，状态栏只显示数量/类别，60秒警告后仍不强制。直接tmux不受helper写锁控制，抓屏与send间仍有不可消除竞态；先检测后发送仅兜底，推荐View主路径，不声称能抢占第三方tmux客户端键盘。

IS-004：View已准备但未注入时异常发abort恢复；发送可能已开始时不得透明重注。断线恢复草稿、旧事务不得授权新连接。
