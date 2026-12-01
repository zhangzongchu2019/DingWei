基线 r69 SOURCE 03884457bd78c862f9bb0d32c87cee37f43338bf。读取既有feishu-reply-route、身份与Console上下文后实施。普通消息已有FeishuAccountProof；必须核原生来源、机器人域、主体及内容摘要。旧FR1 owner-only记录不改造成PM身份。

实现与验证入口：internal/identity/feishu_contacts.go、internal/m8/feishu_contacts.go、internal/m8/console_feishu_contacts.go；PG0122六张加性表；WP_FEISHU_CONTACTS_ENABLED默认开，0应急关；send.py正式交件。最终产品与常驻测试锚8501d6a8；可复跑撤修驱动57802ecc用--source锁定锚。证据与失败历史在docs/reviews/feishu-pm-access-20261201/REPORT.md；不接真实飞书，不改helper/VERSION，不部署。独立复核未开始，当前无代码阻塞。

再提速改令的新基为r69.1 SOURCE34e85549，产品验证锚acc84f98（原分支追加merge，不改写），新报告R691-REBASE.md，证据r691-evidence。m8/cmd PG strict、run-build-tests、涉及Console浏览器先跑，全量浏览器复核补；不部署/main。原850为历史源，不用旧门替代新门。

acc84f98新锚所选门已结束，r691-evidence含新START/RUN/df/raw、SKIP、17刀及MERGE-PROOF，附SHA256SUMS。新基报告R691-REBASE.md为当前入口，旧REPORT中的850为历史，不替代新门；全量浏览器由复核补。

r70非阻断跟进独立分支coder56solzzc/feishu-pm-audit-trace-20261201：TestFPMAuditGrantOpenIDTraceabilityPG以双PM真PG验证审计→grant→OpenID及摘要一致性；不改生产实现、DDL或冻结原候选。
