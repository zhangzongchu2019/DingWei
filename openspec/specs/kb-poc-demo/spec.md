# kb-poc-demo Specification

## Purpose
本能力约束知识库 PoC 的 K3 隔离演示：固定合成语料与预绑定合成身份、复用 K1／K2 受权检索与不可变坐标、只读转义与无个人缓存、先冻结二十题后测量、双引擎与撤修证据。由 kb-poc-k3 变更归档形成；不接现网、不宣称语义检索或真实授权映射。

## Requirements

### Requirement: K3-001 隔离固定资料与合成身份
演示 MUST 仅使用固定四 ref 合成 Git 对象和预绑定测试身份，不接生产 Console、PWA、Hub 或真实账号；启动仅接受新的私有沙箱。

#### Scenario: K3-S001 只读本地启动
- **WHEN** 在新 0700 沙箱启动演示
- **THEN** 固定 commit 校验成功后只监听回环随机端口，已有目录或 symlink 被拒且内容不变

#### Scenario: K3-S002 切身份
- **WHEN** beta 查到私有 canary 后切到 alpha
- **THEN** 旧 DOM 被丢弃、alpha 查不到私有正文且复用 beta 引用被拒

### Requirement: K3-002 复用受权检索与不可变坐标
演示 MUST 复用 K2 先授权后计分、逐次核权 fetch 和失败关闭审计；跨 ref 结果携不可变 ref、commit、path、chunk；不得宣称语义检索。

#### Scenario: K3-S003 四 ref 命中
- **WHEN** 查询固定四 ref 各自存在的短语
- **THEN** 结果坐标与冻结 Git 一致且详情可读，任一审计失败时不返回部分正文

### Requirement: K3-003 只读转义与无个人缓存
演示 MUST 转义查询、片段与详情；仅允许 GET/HEAD，所有响应 no-store，不写个人正文到浏览器存储。

#### Scenario: K3-S004 XSS 与方法
- **WHEN** 查询带 HTML 标签的固定资料或用 POST 查询
- **THEN** 标签作为文字显示且不创建注入节点，POST 返回405且无结果正文

#### Scenario: K3-S005 存储
- **WHEN** 查询私有正文、切身份及刷新
- **THEN** 响应保持 no-store，CacheStorage、localStorage、sessionStorage 无个人正文且无 SW 注册

### Requirement: K3-004 先冻结二十题后测量
评估 MUST 在首次检索前把二十条问题与期望不可变坐标提交 Git；按原问题原样查询，报告 Top5、命中、漏召回、误报和失败样本，不得为提分改题。

#### Scenario: K3-S006 真实子串局限
- **WHEN** 对固定输入运行二十题
- **THEN** 字面命中与自然改写漏召回分别列出，raw 不命中而 REPORT 结论命中，排除负例单列不计召回分母

### Requirement: K3-005 双引擎与撤修证据
K3 MUST 跑 Chromium/WebKit 专项，缺环境具名报；三项保护各有业务红、恢复绿原始日志，完整证据哈希在全新克隆核验。

#### Scenario: K3-S007 撤修
- **WHEN** 分别撤掉转义、no-store、只读方法守卫
- **THEN** 对应业务断言红且恢复后绿，不以编译或依赖错误算有效刀
