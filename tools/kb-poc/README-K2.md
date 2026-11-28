# K2 受权检索沙箱

仅程序内隔离PoC，不启动生产服务、Console、helper或外部MCP工具。K1独立核收后按令合入指定main继续同分支；新增范围见K2 change与报告。

可信测试harness先用K1的本机bare GitReader、可信AdmissionGate和Builder构建完整代际；注册明确合成的SandboxPolicy，再NewProvider。NewProvider/RefreshVerifiedLocal在**内部初始化**读取已验证整代，形成Meta/body分离的只读catalog；用户Query绝不触发cold全库加载。CURRENT前进或suspect则拒绝，内部构建后显式Refresh才能读新代。

SandboxPolicy.Bind只可由可信harness基于预先批准的合成主体调用，不能拿请求中的姓名、owner、enterprise字段调用。真实NP/SP3/HTTP身份映射未实现。无绑定/错部署/缺owner-domain-visibility显式grant就NOT_FOUND_OR_HIDDEN。即使文档visibility=public，也不自动授权。

Query实现冻结datad.KBProvider并返回KBHit；其Source是不透明服务端引用。QueryPage返回命中、Meta、结构化SourceAnchor和不透明页cursor；Fetch逐次核权和引用绑定。scope固定为该provider构造时已核repository+ref；topK默认5、最大20，query最多256字节，片段围绕实际命中、最多400Unicode字符，fetch最多K1块预算16KiB。候选/索引限额沿K1，不使用FSGrep全目录检索。零匹配也统一拒绝，不借空数组代替授权判断。

默认子串engine只拿先授权CandidateSet；IDs是副本，Read校集合，wrapper再用Source ID关联同代强Meta、锚及块摘要。引擎不能提供任意owner/public/path。cursor绑定主体/企业/查询/scope/策略/权限revision/代际/排序位置；fetch引用绑定Source ID及相同权限域。策略变化、撤权、主体/代际变化都拒绝旧引用；进程重启随机HMAC key更新亦使旧引用失效，不回退猜测。

AuditSink返回可靠错误；DatadAudit复用datad.Store.AppendAudit而非旧void audit。每次检索/分页/fetch/拒绝写query_id、主体/企业/scope/ref/generation、仅受权候选/命中数、allow/deny与闭集理由、稳定Source IDs、UTC；不写原查询、正文、无权路径或全局规模。审计前后重新Resolve，失败不返正文。拒绝审计若也失败，响应仍拒绝且不虚称记录已提交。

Ingest(KBDoc)始终拒绝。BuildVerifiedLocal只是K1已验证具体Reader/Gate的**内部构建API**，不暴露UI/工具；旧HTTP没有可信context，即使误接本provider也不能用coordinator角色绕过。原FSGrep源码仍保留历史行为，不能把全索引Dir挂给它。正式一期接线前必须关闭/改造旧query/ingest旁路并单独复核，本单不声称现网已修。

## 复跑

普通用户、官方Go1.22.2，临时HOME/短TMPDIR，显式设置已有Go缓存路径，不继承生产SH/DINGWEI/DATAD连接参数。

```sh
go test -count=1 ./internal/kbpoc
# 无专用PG时仅该PG用例具名SKIP；不能据此报PG实跑
go test -race -count=1 -run '^TestK2' ./internal/kbpoc
python3 tools/kb-poc/test-k2-mutations.py --out "$PRIVATE_RESULTS_DIR"
python3 tools/kb-poc/run-k2-pg.py \
  --pgtool "$APPROVED_LOCAL_PGTEST_TOOL" --pg-cache "$LOCAL_PG_BINARY_CACHE" \
  --out "$PRIVATE_PG_RESULTS_DIR"
```

PG脚本只启动本人临时目录下的专用dingwei_test_kb_k2、创建专用角色/授权并运行datad与kbpoc测试；DSN仅进私有文件/子进程环境，不打印值，不导出私有PG日志。脚本关闭PG、确认本人postgres PID清理，删除私有角色/DSN目录；不操作其它实例。错误地址拒绝，缺环境明确失败或SKIP。原K1数据库/生产实例不复用。

完整交件仍须scripts/run-build-tests.sh、OpenSpec strict、正式正反/撤修/PG门；浏览器不适用（无UI）。构建初始化读整代的成本不等于查询body spy读数；不将合成身份或本机测试外推真实授权、物理侧信道消除、生产容量或正式发布。
