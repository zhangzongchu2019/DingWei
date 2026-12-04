# Context

按仓AGENTS与openspec/config.yaml读取feishu-pm-access和console-feishu-contacts-panel的context/spec、contact-code-ttl-1h增量。r70.1 SOURCE b8f440c3已有右侧属性页和共享独立页、60分钟常量及PG0122联系人表。

变更入口internal/m8/console_feishu_contacts.go；飞书端中性提示核对internal/m8/feishu_contacts.go。回归入口internal/m8/feishu_contact_ttl_test.go、view-service/console-feishu-contacts-panel-regression.js、feishu-contact-regression.js。两浏览器套件已经登记，复用不新增runner。

基线隔离工作树/tmp/wt-coder56-feishu-contact-role-20261202；只用本机PG与合成浏览器身份，剥继承SH_/DINGWEI_，明确HOME/WP/TMPDIR。不接现网、不修改凭据或应用权限。B权限实测申请coder56-contact-role-b-readonly-request-20261202已发组长，结果未到不宣称已开权限。
