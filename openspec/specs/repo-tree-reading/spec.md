# repo-tree-reading Specification

## Purpose
本变更把View从不能浏览Git提交内容改为按授权读取Hub本地bare镜像的分支、目录与受限预览，目的是提供只读、可撤权且有界的数据面。涉及repotree、PG、Hub和View，不影响旧specread、终端输入、执行与部署。

## Requirements

### Requirement: RTR-001 全部仓默认零授权
服务 MUST 先核服务端repo注册表，再每请求现核principal或AG的read grant；内部与外部均无默认仓权限。授权不得由编组、终端查看或GitHub binding推导，不得缓存。慢读结束返回字节前 MUST 再核一次，撤权后不得因内容缓存或ETag返回数据/304。

#### Scenario: RTR-S001 未授权与中途撤权
- WHEN 内部或外部principal无显式grant，或慢读期间唯一grant被撤销
- THEN 分别返回403，慢读所得字节丢弃；相同ETag条件请求也不得返回304

### Requirement: RTR-002 AG世代与平台管理授权
group grant MUST 同时绑定AG code和subject_generation，并核有效期、未解散及席位未吊销；principal的generation固定0。世代变化不得继承旧grant。授予/撤销接口 MUST 经Console principal与平台管理员双门及同源变更校验。

#### Scenario: RTR-S002 新AG不继承
- WHEN 某principal曾通过AG1 generation1获权，AG进入generation2或席位被吊销
- THEN 旧grant立即失效，管理员对新generation显式授予后才恢复

### Requirement: RTR-003 分代镜像原子发布
同步单写者 MUST 只fetch到分代staging；成功时先留存当前旧代，再以fsync＋rename原子发布新manifest。读者 MUST 只读取published与已发布retained并pin(gen,commit)；失败或半写不得暴露部分新refs。v1保留最近两个历史代及活动pin保护代，不prune对象。

#### Scenario: RTR-S003 双分支部分失败
- WHEN 新代一个分支已fetch、另一个失败，或manifest在truncate后尚未完整写入
- THEN 读者仍只见上一完整快照，不见混合分支、半写JSON或未成功发布代

### Requirement: RTR-004 pin与真实读取期限
每仓请求准入 MUST 在该仓稳定flock内完成闭集核对、pin计数和登记；活动并发不超过8，活动与残留pin总数不超过64。读请求 MUST 有自准入起120秒总deadline及取消/杀子进程。锁、IO或时钟活动性不可判时不得清理；v1不设平台全局pin上限。

#### Scenario: RTR-S004 第65个pin与异常清理
- WHEN 同仓已有64个有效或不可判pin，或锁/时钟不可读
- THEN 新准入被拒绝；同步不清理相关代，不以本进程无请求推定其它读进程已结束

### Requirement: RTR-005 固定commit的本地Git目录读取
Branches/ListDir/ReadBlob MUST 只使用published∪retained闭集中的40hex commit，并以cat-file核类型。仓根只取注册表路径；用户ref不得进入argv。路径、模式、命令模板、单目录10万项、每页500、ls-tree 8MB、blob 2MB+1及子进程15秒 MUST 有界；越界失败关闭，不回退branch解析。

#### Scenario: RTR-S005 注入与对象边界
- WHEN 输入闭集外commit、option/ref表达式、`..`/绝对/反斜线路径，或条目为symlink/submodule
- THEN 拒绝且不执行用户构造的revision/path命令；blob只按同源ls-tree验证的OID读取

### Requirement: RTR-006 完整绑定的分页cursor
cursor MUST 为固定字段序JSON与HMAC-SHA256，绑定v、repo_id、commit、dir、last_name、iat；使用持久私有key和常数时间比较。上下文不符返409，篡改返400，超1800秒返410，未来超过60秒返400。续位 MUST 按当前ls-tree输出中last_name的位置，失效一律从头分页。

#### Scenario: RTR-S006 跨commit复用
- WHEN 旧commit首屏cursor被带到在其末名前新增条目的新commit
- THEN 返回ERR_CURSOR_CONTEXT且不跳过新条目；删绑定检查的变异必须红在该断言

### Requirement: RTR-007 有界blob、下载与缓存
blob MUST 核mode 100644/100755、ls-tree声明size与实际字节一致、UTF-8和NUL；预览软限1MB、硬限2MB。不可变缓存键含repo/commit/path或OID，命中前后仍核授权。动画与二进制下载 MUST 走同一grant、对象绑定与双次核权，不得复用无关文件URL或转为页内播放。

#### Scenario: RTR-S007 异常blob与撤权下载
- WHEN blob声明与实际不符、含NUL、超限，或动画下载途中撤权
- THEN 分别拒绝预览/返回安全错误，下载字节不得返回；缓存与既有下载链接不得绕过

### Requirement: RTR-008 父页生成隔离预览
按㊿-补250，View父页 MUST 用现有md-render-core生成srcdoc，服务端确定授权原文及snippet/image闭集。iframe MUST 不含allow-scripts、allow-same-origin或top-navigation；预览不得执行脚本或自动加载外网资源。危险scheme、闭集外图片与脚本执行三刀 MUST 各红在业务结构/计数断言。

#### Scenario: RTR-S008 注入与闭集外资源
- WHEN Markdown含HTML/危险scheme，父页被注入闭集外imageId或预览尝试执行脚本
- THEN 注入节点/危险锚点不存在、闭集外资源拒取、脚本执行计数为0；不得以关闭CSP制造刀红

### Requirement: RTR-009 授权图片解码预算
图片 MUST 每请求核权并限MIME、2MB、整页8MB和50张，取图并发不超过2。头部四步顺序固定；宽高各不超过4096、单图不超过16777216像素、整页活跃不超过67108864像素。同imageId去重并在实例结束释放；动画GIF/WebP v1只占位和授权下载，不页内播放。

#### Scenario: RTR-S009 伪造头与迟响
- WHEN 外部声明小图但真实头为6000×6000、重复请求同imageId，或实例退出后响应迟到
- THEN 不解码超限图、只取图/解码一次、旧响应被丢弃；失败或中止释放预占

### Requirement: RTR-010 复制确认与显式弹窗
按P3-01甲，父页可信DOM MUST 只提供当前实例服务端snippet闭集的选择与复制入口，iframe保持零脚本且其任何postMessage/text/snippetId均被忽略。父页从可信原文映射冻结request_id/snippetId/hash/instance，经明确确认后复制并写前重算hash。待确认时新请求一律忽略不排队；权限失败不得报成功。链接只允许http/https/mailto且noreferrer/noopener，仅真实用户点击可弹窗，绝不写CLI。

#### Scenario: RTR-S010 确认竞态与伪造复制
- WHEN 用户按下ONE确认按钮期间父页收到另一合法snippet TWO请求，或iframe发送任意text/snippetId postMessage
- THEN TWO被忽略且仍复制ONE冻结快照；iframe发信前后父页无任何状态变化；撤待确认守卫后必须红在原快照断言
