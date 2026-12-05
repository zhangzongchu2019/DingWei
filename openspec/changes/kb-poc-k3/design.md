## 背景与范围

复用 K1 的 GitReader、AdmissionGate、Builder 和 K2 Provider、SandboxPolicy；新增 kbpocdemo 包与独立启动命令，不注册 Hub、datad HTTP 或 Console。原 K2 重判说明 fetch 引用无需绑定发现查询，分页 cursor 仍须绑定；本单不修改该已核契约。

## 决策

1. K3-001：嵌入固定合成 corpus 与四 ref commit pins，空私有 /tmp 下由受控 Git plumbing 重建真实对象并核 commit，禁止运行期网络和真实工作区读取。启动时内部构建四代、可信 harness 预绑定 alpha/beta；HTTP 仅按随机会话能力查找既有 context，绝不把请求姓名送入 Bind。首页明确这些都是可选择的合成测试身份，并非生产认证。
2. K3-002：四 Provider 各自先授权后 Top5，全局按原子串 score、稳定坐标排序取五；没有新语义模型。服务端返回 ref@commit:path#chunk 与逐次核权的详情引用。持久审计写私有 JSONL 并 fsync；任一写错使整个演示拒绝继续，不把其它 ref 的部分结果当成功。
3. K3-003：SSR html/template 上下文转义，不执行 Markdown HTML。GET/HEAD 闭集；HEAD 不查询也不写审计，GET 检索只附带既有必要审计元数据，不能 ingest 或操作仓库。所有响应含 no-store；无脚本、SW、浏览器存储写入。切身份真实导航丢弃旧 DOM，跨身份 fetch 由 K2 拒绝。
4. K3-004：二十题答案在独立首提交冻结，18 正例（14 字面、4 改写）与2排除负例；不根据运行结果改题。以不可变四元组判断命中，独立报告漏召回与误报；问题原样作为查询，改写预计存在漏召回，绝不补关键词来伪造语义能力。
5. K3-005：专项新增两引擎 runner 与 Go overlay 撤修矩阵，禁止改被审源码。去转义、去 no-store、去方法守卫均须仅在相应业务断言红，恢复绿。缺浏览器环境作为具名环境失败而非静默跳过。

## 边界

演示只服务 loopback:0，HTTP 时间和头部有界。启动只接受新的空 0700 /tmp 目录，拒绝 symlink 和已有目录内容；固定 argv 与固定隔离 Git 环境，无 shell/fetch/hooks/filter。持久合成审计在沙箱内，退出清理由启动者负责。访问令牌只用于隔离会话选择，不对外宣称真实登录；任何可访问本机端口者都能从演示首页选择两种合成身份，这是本机 PoC，不可直接发布。

Browser HTTP 磁盘缓存内部实现不由本 PoC 直接取证；no-store 响应头、空 CacheStorage/localStorage/sessionStorage/无 SW 及身份切换正文不残留共同形成可复核证据，不宣称扫描了浏览器磁盘。新专项独立登记、旧全量 runner 不改，遵守只新增要求。
