## ADDED Requirements

### Requirement: KBK2-001 明确主体及企业权限
适配器 MUST 每次从可信绑定解析稳定主体、企业、策略与revision，只接受显式owner-domain-visibility三元组；不从请求字符串、服务账户或public默认推导权限。

#### Scenario: KBK2-001-S01 未绑定与换企业
- **WHEN** 没有可信context或使用另一部署的同名主体
- **THEN** 拒绝且不返回正文、私有锚或全局数量

### Requirement: KBK2-002 先受权候选再读体计分
Query MUST 在engine枚举/读体/计分之前构建受权CandidateSet，且不在冷Query中读取整代正文；当前generation与内部已验证catalog不符时失败关闭。

#### Scenario: KBK2-002-S01 高分私有条目
- **WHEN** 私有条目具有最高分但当前主体无权
- **THEN** engine IDs和body spy均不见该项，其分数不影响受权topK

### Requirement: KBK2-003 同代强Meta与服务端锚
命中 SHALL 按当前Source ID关联已验证Meta/commit/块摘要及服务端锚；缺owner、错版本、未知/重复ID或非法score不得返回。

#### Scenario: KBK2-003-S01 错代清单
- **WHEN** 清单Meta缺失或块/版本与本代不符
- **THEN** 内部刷新拒绝且请求不读取新非法代正文

### Requirement: KBK2-004 分页和fetch逐次绑定
cursor与不透明引用 MUST 绑定主体、企业、查询或Source ID、scope、policy/revision及generation；每页及fetch重新授权。

#### Scenario: KBK2-004-S01 撤权和换代
- **WHEN** 主体撤权、换主体、改查询/策略或代际前进
- **THEN** 旧引用/页cursor拒绝，不借旧缓存返回内容

### Requirement: KBK2-005 可靠审计失败关闭
每次检索、分页、fetch及拒绝 MUST 记录闭集审计；成功读取须先可靠写入，审计失败不返正文。审计只记录受权阶段数量、query_id与稳定ID，不记原正文/查询或全局候选规模。

#### Scenario: KBK2-005-S01 写入故障
- **WHEN** 审计sink或实际PG写入失败
- **THEN** Query/fetch返回统一错误和空结果，不能成功返回正文

### Requirement: KBK2-006 统一拒绝语义
无权、不存在、无匹配、坏引用及底层错误 SHALL 返回NOT_FOUND_OR_HIDDEN，不在错误/结果携带无权内容或全库计数。

#### Scenario: KBK2-006-S01 hidden与notfound
- **WHEN** 请求隐藏项或不存在项
- **THEN** 错误值/字符串一致且失败结果为空，拒绝审计无私有内容

### Requirement: KBK2-007 构建通路和旧入口隔离
适配器 MUST 拒绝Ingest(KBDoc)，仅保留K1验证过的内部具体构建通路；不得挂载全索引给FSGrep或以旧coordinator角色绕过绑定。

#### Scenario: KBK2-007-S01 旧HTTP调用
- **WHEN** 旧query或coordinator ingest指向本provider而没有可信绑定
- **THEN** 均失败，不写索引、不返回正文

### Requirement: KBK2-008 沙箱边界与可复核证据
本变更 MUST 只新增隔离PoC文件，运行正式负测、撤修、专用临时PG和完整仓库门；不改Console/helper或连接生产。

#### Scenario: KBK2-008-S01 缺PG环境
- **WHEN** 未提供专用测试库或地址不匹配K2沙箱
- **THEN** 具名SKIP或拒绝，不能声称PG实跑；正式交件另附专用PG与进程清理读数
