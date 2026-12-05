# 设计

开工对齐与里程碑见 docs/design/KB-POC-KICKOFF-20261126.md，当前实现契约见 tools/kb-poc/README.md，K1续做证据见 docs/reviews/kb-poc-k1-complete-20261126/REPORT.md。只新增相对bce1e1ee的路径，不改原生产包/依赖/版本，不接服务。

## Reader 与准入

KBK-001～003：四个精确逻辑ref固定完整commit/tree；D-K1-01已裁定main/preprod加docs/runbooks，tasks仍仅根runbooks。GitReader只接/tmp私有本机bare克隆；命令白名单无网络/checkout/hooks，配置include/alternates/链接/克隆变化拒绝，commit/tree/blob内容与ID逐层校验。列树只读元数据，CheckPath、模式、entry绑定、大小和可信Meta在正文读取之前。不得把路径准入当用户授权。

内容UTF-8与秘密形状筛查后，强Meta校验owner企业/域、visibility/type、active、源commit/time、锚；code/artifact精确绑定本tree，external仅观测记录不抓取，deploy拒绝。MANIFEST只投影少量摘要字段，不追raw/URL。Meta由可信准备者逐文档供应；真实库缺映射只列清单，不默认public/owner。所有拒收固定标签，不含正文/路径/摘要/偏移。

## 完整代际

KBK-005：每ref tip/policy变化均完整重建，块按UTF-8保留正文、含稳定来源及摘要。旧代先置suspect；新代完整写入/fsync/rename后以CURRENT原子rename发布。注入失败、超限、实际SIGKILL下旧完整代保留且恢复可重建；不同ref指针独立。发布后的目录fsync失败可能产生已提交完整新代的“不明”，需读CURRENT对账；不把进程kill测试说成断电证明。

文件2MiB、正文128MiB/ref、候选1万、块2万、块16KiB、树20万、60s/ref；存储最多16代/512MiB，满则失败关闭。标题长度限制、构造中块限额与分文档有界JSON写入避免先无限扩容再拒。时间是上下文截止/检查点，不能强行中断内核fsync；RSS为实测且非OS硬限制。无旧代自动GC，生产保留策略留后续。

## 未实现与抢占

LoadCurrent仅可信本机检查，K2必须另加先授权/审计失败关闭后才能面向用户。原datad无授权query/ingest不作演示捷径；不接Console/helper/HTTP。独立复核待组长另派。KBK-004/r67返工优先，暂停只停本席测试并保存真实读数，不操作在线进程。
