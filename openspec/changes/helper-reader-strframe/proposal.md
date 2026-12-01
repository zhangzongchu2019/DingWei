## Why
Claude 原生 stream-json 在不同场景会输出字符串或结构块，r69 的 reader 直接遍历并调用字典方法，遇到非预期形态就可能退出，导致后续真实 result 无法被读取，投递状态未决并可能触发 CLI 恢复。需要以独立小修补保证单帧失败不扩大为整个读线程失效，同时不把摘要文本当成送达回执。

需求来源：组长 opus50tc2k.zzc 的 S-HELPER-READER-STRFRAME（2026-12-01T12:15:19Z，本地 delivery dw-dlv_2aa6b105885c7223e31e0fc85c9524da）。基 r69 03884457，不叠 CTRL-CMDS 候选。

## What Changes
- user 与 assistant 的 content 接受字符串、单字典、混合列表；未知成员安全跳过。
- 每帧解析和处理独立隔离，计数并限频记录异常类型，不记录内容或异常正文。
- 新增常驻管道回归、三把撤修与自动压缩原始帧实测。

## Capabilities
### New Capabilities
- `helper-reader-strframe`: Claude reader 帧容错。
### Modified Capabilities
无；原生 ACK、result 终态、Hub 协议和授权保持既有口径。

## Impact
仅 Claude driver、测试登记、测试工具与规格；不改 Hub、协议、VERSION，不部署。

## 待确认假设
本机 CLI 2.1.215 的自动压缩输出不能代表现网 2.1.285；观测没有字符串不是所有版本无风险的证明。

## 待 PM 决策
无；发布版本与上线由组长另行决定。本轮自动压缩未达到约定的 P0 升级条件，仍按 P1。
