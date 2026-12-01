# Design

基 main edb83a83，输入 qwen09699d6a。IS-001/004：View保留原生textarea镜像，精确字符串、UTF16选择区/方向、scrollTop；输入法组合中不确认准备。冻结期间焦点转入独立原生编辑器，编辑按浏览器原生规则排队，恢复后才发布input或显式用户提交。

IS-005：既有/input写授权下新增typed控制字段，legacy仍核viewer/token；V2仍核page与VS签名、nonce/request。页面注册短租约；事务准备、逐页确认、grant/abort均绑定当前sessionClient，旧连接/重放拒绝。无写页时不等待；新页在事务期间不得成为已就绪写页。控制走短期内存，不持久历史、不带草稿正文。

IS-002/003：CLI注入前、拿写锁后重核当前屏幕，模态优先。tmux未知或非空输入不发任何字节/Enter。队列保留原ID，状态栏只显示数量/类别，60秒警告后仍不强制。直接tmux不受helper写锁控制，抓屏与send间仍有不可消除竞态；先检测后发送仅兜底，推荐View主路径，不声称能抢占第三方tmux客户端键盘。

IS-004：View已准备但未注入时异常发abort恢复；发送可能已开始时不得透明重注。断线恢复草稿、旧事务不得授权新连接。

## 2026-12-01返工：无草稿不等控制往返
按opus50tc2k派单对FAIL 5ea75e96返工：Hub已授权writer register带active布尔，空输入/无活动为false；旧页未带字段保守视为true。helper available与写页注册/释放时，Hub发送同认证连接epoch、单调version的view_state。helper只收当前epoch且递增版本，begin在inactive时建立本地granted事务而不产生prepare/commit事件，授权仍做连接CAS；draft继续原完整准备/恢复。提示延迟期间快路径完全不读写View草稿，故新键入仍在页面本地，不与CLI投递拼接。输入状态在HTTP注册完成后若变化即再报最新值，另沿原3秒续租；过期writer不计活动。

tmux capture与cursor共用180ms总预算，异常/耗尽判input_unknown而延期，不把未知当空。保留原150msCLI提交等待；性能比较从edb83a83提取原inject_text，用同一隔离PTY/tmux合成CLI交替配对，单列旧等待与新增开销。不把本机测量外推现网分位数。

发送成功程序清空输入时同样派发input更新活动，IME结束也刷新；pagehide在本地禁用前尝试keepalive的已授权release。release丢失时仍以原writer租约和available周期清理，不依赖页面成功发业务POST；恢复草稿原本已有input派发，继续复用。
