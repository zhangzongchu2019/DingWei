# Why

PM 经常外出与商家沟通，十五分钟内未必能看到联系人绑定确认码。本变更依业主㊿-补243把有效期改为六十分钟，统一生成与持久校验的真源，并同步页面和机器人说明；保持一次性、身份域、授权审计和每业主二十码限制，避免只改生成端导致全部被拒。

# What Changes

- 共享identity.ContactInviteTTL，生成、校验和文案共用。
- 六十分钟边界、六十一分钟拒绝、一次性、原短码不延长及并存码计数回归。
- 不改迁移/helper/VERSION；不改冻结r70分支，不部署。

## 需求来源

工蜂wego-ai/dingwei，review/opus50tc2k/rulings@c80b61c0de669c7063e7c8b4bfb07c6d7335baf2，docs/rulings/S-TEAM-MIGRATE-HOSTED-20261017.md ㊿-补243；派单S-FEISHU-CONTACT-CODE-TTL-1H。基74bd0fbf。

## 待确认假设

无新增需求假设；现有计数SQL含已使用但未到期码的事实按原样保留并在报告说明。

## 待 PM 决策

无。本单不重新裁定20码计数口径，也不延长已有码的绝对到期时间。
