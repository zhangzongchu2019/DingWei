# P2b/P2c Hub 持久排队与终止收敛

## Why

P2a已冻结，仍未改变Hub按时间或重试次数终止已受理消息的行为。本变更按投递积压设计第8节的分期建议，把P2b持久化和P2c终止收敛放在一个候选中研究与实施，避免分别改动同一状态机。长期离线但目标未删除时须保留原投递，不因观察超阈而放弃；同时必须保留授权、ACK原代际与模型入场未知不自动重放的既有保护，不能把无限重试误做成重复执行。

需求来源：[业主补248](https://git.code.tencent.com/wego-ai/dingwei/tree/986fbf9e/docs/rulings)、设计qwen38mvb4/delivery-backlog-design-20261202@6f9ae7dd第8节，以及组长P2a核收后允许自70a8baf4另开下一期候选的通知。

## What Changes

- 取消transport年龄/尝试次数到点终止，保留相同delivery/source ID的持久等待与退避。
- 核queue_full拒收后重排、失败通知与ACK代际的事务交互。
- 按可信目标身份/权限/会话事实确认永久不可达；暂时失败不冒充撤权或删除。
- 提供已dead存量只读盘点方案，不复活、不隐式重发。
- 按S-HELPER-PROGRESS-CLOSE扩围：修当前main的观察漏收口，统一真实待交付与结果不明计数；同ID完成只做受权显示投影，不改r52 ACK或重放。

## 待确认假设

- 设计的PG加性迁移是预估，不是已核实事实。当前session_delivery实表与投递事务在应用SQLite；是否需要新字段/迁移须先逐项实核，不能先造PG迁移或计数。
- “持久续投”仅指未确认helper持久收件的传输；ACK v2 delivered/injected/admission_unknown已有原生不重放契约，不允许直接回queued或隐式bump generation。
- queue_full尚未在helper落账；session_unavailable则可能已有本地failed+原ACK链，二者不能视为同一重排操作。后一类需进一步核明，不能伪装已闭合。

## 待 PM 决策

暂无新增业主授权取舍。既定30分钟提示/4小时告警、长期离线不自动终止、旧helper撤回拒绝、存量显式重发与飞书无限退避保持原裁定。若实核发现会改授权或需突破模型未知不重放边界，单独报告，不自行扩大。

技术协商采用加性观测能力：旧inbox-progress/v1头保留；只有新能力头存在才发v2计数闭集。未提供完整有界明细时显示未知，不把只读完成观察写为持久processed。依据为组长000d05f9、1b2e7756派单，不是新增授权取舍。

## Out of Scope

P2d撤回接口、P2e飞书fanout、P2f lite透传；不改冻结P2a分支、不并main、不部署。联系人B实施令到达即安全点提交推送本分支并转入。
