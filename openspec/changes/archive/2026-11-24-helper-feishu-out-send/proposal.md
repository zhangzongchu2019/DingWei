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

无。组长已在S-HELPER-FEISHU-OUT-FIX范围裁定中明确沿用旧Hub AMR语义，先前可选范围问询已闭合。

## 已确认范围与待 PM 决策

保留原业务meta（含ipc_body_amr_v1），由既有Hub解析／权限处理提及；helper不新增fanout、不做正文静态拒绝。外部正文含提及会由Hub按既有AMR另行投递，与0.2.3.39相同，是已知行为而非本单新增。外部返回始终unknown、不自动重发。若要改变AMR取舍另立单；本单无待PM决策。

## Non-goals

不扩展driver/desktop的dw_reply_message，不提供飞书平台接受/已读确认，不新增其它外部渠道，不改Hub、版本号、发布件或在线helper；reply列r64b。
