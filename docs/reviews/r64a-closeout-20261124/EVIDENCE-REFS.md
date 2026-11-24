# Git独立取件与对象边界

业务源与证据只走工蜂wego-ai/dingwei；本分支基57c3e86700ec3faba706b4e658c12ab235a9c80f，祖先含main 2c16b482f210a4a454032aff9353a113cf5510fc及Hub发布81b52f2fb157d4f76a69bdecb5cf23532981f2b9。

TABLE前半保留r63逐条清账与历史45项坐标，不能把重复引用553次说成553份独立报告。继承的外部对象获取要求见docs/reviews/r63-closeout-20261123/EVIDENCE-REFS.md；新克隆仅fetch本分支不保证拥有所有非祖先复核对象。

本次额外必须可取：

- review/qwen38mvb4/helper-feishu-out-fix-review-20261123 @7f33add5aa4d75bb8af26a6098c0f7af3038dc4f，T-06独立PASS。
- review/prodops/r64a-prod-closeout-20261124 @270b8d80807fb49d31274d4d98dd8e1a0674d8b2，Hub结项、catalog、pilot证据。
- review/prodops/r64a-renderer-hotfix-20261124 @54d7bba33f13f57af446cd4adf931fa175f8fba8，最终热修及保留的首次STOP；业主目视仍pending。
- review/prodops/r64a-build-repro-20261123 @3504c2ef6ac29ceac6fd035900ddd8b10bdb8332，只用round-81b52f2f官方构建轮，历史0752轮不作发版锚。

按上述ref fetch后以精确SHA:path复核，若ref前进仍不以新tip替代冻结SHA。运行check_coords.py以及VERIFY.py；对象缺失时应补fetch，不能改checker或把missing当SKIP。readonly生产边界：不对任何现网数据库/服务执行命令。
