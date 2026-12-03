# S-FEISHU-CONTACT-ROLE A 候选交件

A已批范围完成；仅交候选，不自验收、不部署、不推main。B身份字段／查询另设计，不在本分支实施。

## 坐标与范围

- 仓库`ssh://git@git.code.tencent.com/wego-ai/dingwei.git`，分支`coder56solzzc/feishu-contact-role-20261202`。
- 基线r70.1 `b8f440c39ef91dd6362839ec9bcbf96afa8fca80`。
- 产品与常驻回归SOURCE **1493dedd15fbcadf6f27585b952dd753b70c90a6**；证据tip在交件信及ls-remote原行，不用tip替代SOURCE。
- 依据`review/opus50tc2k/rulings` `9e5ca49b`，㊿-补247。

只改生产文件`internal/m8/console_feishu_contacts.go`三处用户可见称呼：API生成notice中的“指定PM”→“指定联系人”，共享HTML中的“该 PM”→“该联系人”，共享JS生成状态中的“指定PM”→“指定联系人”。Console右侧属性页和保留独立页复用同一HTML/JS，因此同时生效。未在页面写版本号。

`internal/m8/feishu_contacts.go`全部contactReply成功、失败、格式与停用提示原已中性，核对后未改；其PM仅是内部注释。r9规格决策等真正需要PM角色的提示不在本次联系人称呼变更范围，不做全仓盲替换。

反向恢复三个文案后，生产文件与b8f440c3字节完全一致（WORDING-ONLY-PROOF.json）；业务分支、字段、租户、owner、鉴权、60分钟一次性、上限20、撤销、审计与双向收发未改。helper、VERSION、迁移均零改。

## 常驻回归与旧文案反例

- `feishu_contact_ttl_test.go`现有真实PG handler生成用例追加中性notice断言，保留原TTL／一次性／机器人说明检查。
- 两个既有浏览器套件追加真实共享HTML与生成状态的文案断言，保留XSS、授权载荷、生成撤销、失败清码、邻页与移动/双引擎检查；套件原已登记，不新增runner。
- 改实现之前，旧页面＋新增回归：独立页Chromium红在`FCR_CONTACT_COPY`，属性页WebKit红在`FCR_PANEL_CONTACT_COPY`；这两次receipt如实标dirty（只改测试／文档，原生产文案未动），不称为干净SOURCE门。
- SOURCE上只撤JS状态文案（私有readFile前置夹具）→`FCR_CONTACT_GENERATE_STATUS`业务红；只撤API notice文案（Go overlay，真实PG）→`FCR_CONSOLE_CONTACT_NOTICE`业务红。两刀rc1均保留，未改实际SOURCE工作树；不算编译、依赖、权限或接口失败。
- SOURCE修复版两套浏览器均Chromium＋WebKit rc0；面板含1280/390宽度、独立页与五邻页不变。API notice由真实PG用例验证，浏览器mock notice不冒充真实API/飞书验收。

## 门读数

- `scripts/run-build-tests.sh` rc0，2026-12-03T03:50:15.192588+00:00～2026-12-03T04:00:23.526378+00:00；helper claude/codex各1485例、109文件；另Python 319例／27套、shell2套。
- `go test -v -count=1 -timeout=45m ./internal/m8` PG strict rc0，2026-12-03T03:50:15.237669+00:00～2026-12-03T04:00:27.117641+00:00；结果行（含子例）1922 PASS／24 SKIP／0 FAIL；顶层1113 PASS／9 SKIP／0 FAIL。TestContactInviteConsoleOneHourAndRobotPG与TestGroupReplyMCP均PASS。
- 两套浏览器各自Chromium与WebKit均rc0；属性页含1280/390与独立页共6个通过场景，独立页套件2个引擎场景。
- OpenSpec all strict **93通过／0失败，rc0**。
- 旧文案反例2次＋单项撤修2次均预期rc1，分别红在业务断言；不冒充正式SOURCE门失败或绿门。

命令原文、UTC、SOURCE、dirty/前后status、df和raw均在evidence/gates。环境只用白名单，剥继承SH_/DINGWEI_，显式隔离HOME、WP_DB_PATH、WP_ADDR、WP_INTERNAL_ADDR与短TMPDIR；Go1.22.2、锁定Python及本机临时PG，浏览器实际WebKit26.6，不装系统包。

基线两次预期红、两个文案撤修红与正式绿门分别存目录，不把红换算成rc0。SKIP具名与相邻原始原因在SKIP.txt；正式采用的source gates都干净且锁定同一SOURCE。初次独立页浏览器结束时status_after出现整门瞬时未跟踪.esc.err（断言仍绿），原RUN.json不改；整门结束后以browser-standalone-replay单独重跑，前后干净、双引擎rc0，正式取重跑记录。无真实飞书消息发送、无外部API权限变更。

## 复算与待办

`python3 docs/reviews/feishu-contact-role-20261202/VERIFY.py`校验SHA、SOURCE范围、生产文件反向字节等价及绿红业务断言。日志已git add -f；SHA256SUMS只覆盖该交件目录文件且不含自身。

B设计取证申请`coder56-contact-role-b-readonly-request-20261202`已由Hub持久受理，资料权限/外租户读取结果尚未核实；B不靠猜测填“已开通”，不阻挡本次A候选交件。
