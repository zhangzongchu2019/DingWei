# S-R64A-CLOSEOUT B：方案甲第1～3步

基57c3e86700ec3faba706b4e658c12ab235a9c80f（含Hub81b52f2f、renderer B180热修），只做清账/归档/门。A结项证据独立复核PASS在另分支review/coder56solzzc/r64a-closeout-review-20261124（547e65ec891dcd4af11b952175f8751e9ec97894），不把文档归档当现场验收。main仍2c16b482，是发布源祖先；第4～7步留组长，未推main、未部署、未触现网。

## 清账

16个未归档change、155条原任务逐条记录MANIFEST/TABLE。旧11项沿用r63已核事实与未完成边界；不据r64a上线声称真实提供方、权限、QA或功能GO自动完成。

新补勾1条：helper-feishu-out-send T-06，qwen独立PASS 7f33add5可git cat-file读取。其余原已勾项全部保留层次；新增2条显式待办：mobile2 T-10业主真实iPhone目视、composer-bottom-fix T-07业主桌面/手机目视。两者原交接/热修FINAL明记pending，因此不让“作者实现任务全勾”抹掉现场未完成项。不是新增产品范围或授权现场测试。

原check_coords.py逐字复制到本目录，仅由其相对TABLE位置读取本次表；未改正则/规则。最终SUMMARY checked=553 missing=0；其中历史坐标与同报告重复引用如实保留，不冒称553份独立实验证据。取件范围见EVIDENCE-REFS.md。

## 归档3项

| change | 命令/规格 |
|---|---|
| helper-feishu-out-send | archive -y；SL-009并入现有helper-outbound-recovery |
| r64a-integration-stage1 | archive -y --skip-specs；纯集成任务，无规格增量 |
| r64a-reply-identity-archive-readonly | archive -y；N6-006与C5A-008并入现有r62-n6-failure-notice/c5-delivery-archive |

均实际执行OpenSpec1.16.0，rc0，目录为2026-11-24-<change>，没有--no-validate。归档工具对N6旧空行的格式规范化已恢复，三个主spec完整保留旧正文，仅追加各增量原文。三个主spec原先已存在，Purpose已有实际用途，无新建主spec/TBD占位句；三份context均补r64a当前代码/证据/已知边界。归档目录内原proposal/design/context/增量规格字节不改，tasks仅本次补勾与交接。

## 未归档13项、28条未勾

| change | 未完成项与原因 |
|---|---|
| agent-http-mcp-gateway | T-04/T-10/T-13：真实标准客户端双向/自主循环闭环及subscriptions/listen取舍未齐 |
| composer-bottom-fix | T-07：真实业主桌面/手机目视待办，运维门通过不替代 |
| feishu-agent-sticky-default | T-08/T-09：真实飞书桌面/移动端/重启/迟到并发与原独立F-01最终闭环未齐 |
| hub-graceful-shutdown | T-11：已上线，但S011独立QA专属验收/证据回写未齐 |
| mobile2 | T-10：原交接记真实iPhone目视未完成，WebKit不能冒充真机目视 |
| r1-identify-high-risk-changes | T-03/T-05/T-08：真实提供方ACL/接口/双端接线与隔离MR QA未齐 |
| r11-freeze-legacy-console-spec | T-05/T-07/T-08：业主只读旧列表、依赖矩阵与授权预发证据未齐 |
| r5-render-openspec-readonly | T-07/T-08：真实获权/失权主体验收与授权预发网络/审计/凭据路径未齐 |
| r6-coordinate-review | T-07/T-08：真实受控Git/独立主体QA与授权预发出站/提醒未齐 |
| r62-live-consent-targets | Integration follow-up：沿r63交接，0116+0117甲源组合已测，但原任务指定组合后的独立qwen复核未见精确报告；待组长补派或调整责任 |
| r7-confirm-immutable-version | T-03～08：真实提供方/ACL/bridge、有效性/提醒/历史实现与QA/预发未齐 |
| r8-evidence-driven-change-lifecycle | T-03/T-08：真实审批/PM/委员会/主体事实与全场景QA未齐 |
| r9-pm-decision-request | T-10：默认关闭能力的独立验收与功能GO未齐，不以版本上线替代 |

每份保留tasks均有本次完成/阻塞/下一步交接，旧责任分工保持。helper本实现单明确不向真实飞书发信，其任务T-06只要求独立复核；真实飞书/live双向pilot继续等待组长授权窗口，reply另单。该未执行边界继续披露，不把本实现任务归档等同现场发信或双向pilot验收。

## 门与边界

清账源码锚d362a6cc52323b27b84e51741d861e21c482bbfc，产品/测试/版本相对57c3e867零差异。八包整包PG strict（cmd/workpulse、internal/changeflow、coordinatereview、specconfirm、specread、taskdispatch、store、m8）、完整run-build-tests与OpenSpec strict输出落evidence，最终读数见GATES.md。最终八包整包PG strict rc0、完整canonical rc0、strict58/0与坐标553/0均已收齐，门绿后推送交付。不宣称额外./...或internal/version整包绿。

VERIFY.py检查155原任务逐条无丢/无撤勾、仅T-06新勾、2个未完成追加、3归档/13保留/28未勾、原归档正文不改、主规范只追加精确增量与产品边界；--gates检查最终输出与SHA。
