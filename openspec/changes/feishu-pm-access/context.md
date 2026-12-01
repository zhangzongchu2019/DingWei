基线 r69 SOURCE 03884457bd78c862f9bb0d32c87cee37f43338bf。读取既有feishu-reply-route、身份与Console上下文后实施。普通消息已有FeishuAccountProof；必须核原生来源、机器人域、主体及内容摘要。旧FR1 owner-only记录不改造成PM身份。

实现与验证入口：internal/identity/feishu_contacts.go、internal/m8/feishu_contacts.go、internal/m8/console_feishu_contacts.go；PG0122六张加性表；WP_FEISHU_CONTACTS_ENABLED默认开，0应急关；send.py正式交件。最终产品与常驻测试锚8501d6a8；可复跑撤修驱动57802ecc用--source锁定锚。证据与失败历史在docs/reviews/feishu-pm-access-20261201/REPORT.md；不接真实飞书，不改helper/VERSION，不部署。独立复核未开始，当前无代码阻塞。
