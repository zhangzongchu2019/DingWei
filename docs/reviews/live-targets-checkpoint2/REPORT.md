# LIVE-TARGETS 检查点二

范围已实现：人类 cookie/拒 bearer/active platform_admin 管理 API 与 PG 重核；平台管理 tab；每次打开实读 PG；选择与签发分别核 revision 和稳定 ID；名单变化重新选择；PG 错误不回退 env；双 HTTP Hub 跨连接新鲜度、空名单无目标路径与跨租户拒绝。固定源 `f0a68772f557a143d4d8f9625e7bc8af75042628`，tree `2280eca6cd66faa749b11aad929747a5997f5861`；基线仍为 5248e813，不引入 0116、不改 VERSION。

此为检查点二，不是全件 PASS，也不请求 qwen 提前复核。回退手册/旧件配置同步夹具，以及最终 canonical、m8 五轮、完整 PG 包、race、浏览器全量等仍在下一段。0117 槽最终交件前再与组长对号。

## 已跑且本席独立持有原输出

- checkpoint2-policy-frozen：rc0，{'pass_all': 48, 'pass_top': 42}；SKIP []；命令 ['go', 'test', '-json', '-p', '1', '-timeout', '30m', './internal/consenttargets/', './internal/extseat/', '-run', 'LiveTargets|ConsentPolicy', '-count=3']。
- checkpoint2-http-login-frozen：rc0，{'pass_all': 624, 'pass_top': 330}；SKIP []；命令 ['go', 'test', '-json', '-p', '1', '-timeout', '30m', './internal/feishulogin/', './internal/identity/httpapi/', './internal/extwire/', '-count=3']。
- checkpoint2-wiring-frozen：rc0，{'pass_all': 102, 'pass_top': 67}；SKIP []；命令 ['go', 'test', '-json', '-p', '1', '-timeout', '30m', './cmd/workpulse/', './internal/m8/', '-run', 'TestR53|TestNewPlatform|TestWireNewPlatform|TestLiveTargets', '-count=1']。
- strict：rc0；逐项结果在压缩原日志，不以定向校验替代 --all --strict。

后端 22 刀每刀独立编译 rc0、业务断言红、原 SHA 逐字节恢复、同格恢复绿；浏览器 cap/escape/revision 三刀均 AssertionError rc1，无 TimeoutError，恢复后七格 rc0。每刀编辑点、命令、退出码、断言名、原/恢复 SHA 均在 checkpoint2-mutations.json 与 checkpoint2-mutation-gates.json，浏览器另表。测试单独提交，不把编译错误、panic 或超时当有效刀。

生产接线格调用真实 wireNewPlatform 与 wireR53，真实隔离 PG，验证一次 seed→管理 API→实际 OAuth 页面、PG 显式清空后修改 env 甚至为畸形值仍不影响当前进程页面。双 Hub 格是同一测试进程中两套独立 HTTP handler/PG 连接/加密状态库和真实席位服务，飞书上游为桩；不宣称真实飞书/客户端或两台部署主机验收。

## 事务与集成交叉

finishConsent 在签发事务的既有去重/淘汰工作之后调用，只读 0117 policy/member；任一失败整笔回滚。测试用前置夹具在真实事务中暂改旧 generation/revoke 后制造名单拒绝，旧 bearer 仍有效、无新令牌/席位；它不是 0116 实现本身，集成后必须在真实 dedup 组合上再跑。限权 PG 角色仅有 0117 SELECT 仍可执行 GuardTx。replace/seed 身份行锁在政策锁之前，实际 pg_locks 观测相互等待避免锁反转。

## 保留的首轮失败与修正

- API 首轮把既有 disabled 会话预期写成403，实际N3既有401；只改预期，未放宽门。checkpoint2-api-initial.jsonl.gz保留。
- 双 Hub 首夹具把两个带参数SQL放入一次prepared Exec，pgx拒绝；拆夹具语句，非产品修法，原输出保留。
- extwire 表清单新增0117三表后仍期待10，导致两批首轮失败；将固定数改13，保留逐表原文比对，重新完整跑三遍，不拼接。checkpoint2-http-login-final.jsonl.gz及其他早期失败均保留。

所有原始日志含历史非最终版本读数，按 FINAL-GATES.json 才是本检查点固定源门；其余不得当最终 PASS。RAW-MANIFEST 逐件绑定解压原 SHA，失败未删除。
