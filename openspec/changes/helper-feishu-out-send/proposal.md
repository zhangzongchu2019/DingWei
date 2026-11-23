# helper 飞书外部 send 兼容修复

## Why

r60 把普通 IPC 发送统一交给只支持稳定 Agent 身份的恢复队列，导致升级后的 helper 向合法飞书 open_id 地址主动发信时，在尚未写 Hub 前被本地目录查找拒绝。旧版已有飞书外部发送通路；本变更按组长派单恢复这一明确地址类型，同时保持发送结果未知、禁止自动重发及 Agent 身份防降级边界，避免用虚假的确认成功掩盖外部回执合同缺失。

需求来源：组长 `opus50tc2k.zzc` 的 S-HELPER-FEISHU-OUT-FIX（2026-11-23，本席回执 request_id=48bf60c0b4fa），依据诊断 Git 坐标 `9fc06f8b155f24c8188833975530f4d40bd53311`（docs/reviews/helper-feishu-out-diag-20261123/REPORT.md）。不从代码作者推导需求。

## What Changes

- 明确 ou_/oc_ ID#owner_key[#BotName] 为外部 one-shot send，先落不重发栅栏，最多写当前WS一次。
- 结果始终unknown；相同ID重试／重启只查询未知，不新发。Agent业务仍走原稳定身份恢复队列，不能在身份或权限失败后降级。
- 静态不支持形状明确不可重试；外部receiver/渠道权限最终由Hub校验。
- 新开户enrolled占位key须使用当前WS、nonce已验证Hub capability给出的真实owner key，不能以配置占位拒合法目标。

## 待确认假设

无新增必需假设。按本派单已授权“恢复.39发送行为”，本席采用保留输入业务meta（包括ipc_body_amr_v1）的最小兼容解释，不在helper新增AMR解析或剥掉标记；既有Hub AMR解析／权限校验保持。通信8005566dee83曾询问是否另需限缩；后续说明沿用既有授权的实现选择，而非把未回复当新增授权。

## 待 PM 决策

本单无新增必需PM决策。若后续要求禁止原有外部正文AMR，应另定范围与可判定协议，不用Python猜测Go解析器或粗筛所有邮箱／Markdown。当前按已授权旧行为保留原标记与既有Hub鉴权；不新增扇出权限。

## Non-goals

不扩展driver/desktop的dw_reply_message，不提供飞书平台接受/已读确认，不新增其它外部渠道，不改Hub、版本号、发布件或在线helper；reply列r64b。
