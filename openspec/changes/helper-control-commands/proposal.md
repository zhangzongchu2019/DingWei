## Why
现有消息投递以普通模型输入为中心，平台上的真人无法可靠触发本席 CLI 的会话控制命令。真实管道实测表明斜杠命令不回显 isReplay，直接套用普通投递的等待与信封包装会造成错误或超时；本变更建立明确来源校验、串行执行和原渠道结果回报，同时保持普通消息的证据要求。

## What Changes
- 四条精确白名单、Hub 认证的 owner 来源证明、helper 防御校验。
- Claude 原始管道控制帧及原生 result 完成；Codex compact；用量统计兜底。
- 沿用本席 FIFO，结果回 Console／飞书。

## Impact
internal/m8、sessionhelper；目标 r70，不部署、不修改版本位。

## 需求来源
review/opus50tc2k/rulings@a6110ddf274be649d67be1b0ca1befdddf4ad79a，㊿-补237；S-HELPER-CTRL-CMDS。

## 待确认假设
H1 现网失败的具体层级待关联日志确认；本地测得机制不等于现网定因。

## 待 PM 决策
无新增决策。OpenCode 本轮不接入：现文件仅有接口说明，未发现可复用 compact 方法，如实返回不支持。
