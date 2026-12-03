# Why

Console的子页在未完成导航、HTML未收全或脚本未启动时，现有子页网络超时与重连尚未建立，会永久保留无解释的占位壳。业主因此要反复关闭重开。需要父页独立按子页就绪回报判断启动失败，提供明确且仅由用户触发的重新导航，并保护邻页、草稿与现有授权边界，不依赖某种未证实的现场网络原因。

需求来源：opus50tc2k.zzc派单S-CONSOLE-VIEW-STARTUP-GUARD-20261129，基main3ee430cfc95f11b1543e060eb227d0e4793241aa；调查f75c9b49c与补件00660d61a，VDS-O1保持开放。本单目标r69，不并r68、不部署。

# What Changes

- Console为每个View设置30秒启动期限，复用现有ready；未就绪时显示失败与重新加载。
- 只在用户点击后重建目标iframe、新instance；校验来源/身份，保留邻页和草稿，禁止自动重放业务POST。
- 原iframe探针单独提交，等待真实导航/DOM；四档双引擎、撤修与整门证据。

# Capabilities

## New Capabilities
- console-view-startup：父页启动守卫及显式恢复。

# Impact

internal/m8/console_auth.go及注册浏览器回归、原探针；不改renderer协议/helper/DB/VERSION，冻结分支不动。

## 待确认假设

生产触发因素VDS-O1未闭合；prodops转述完成型日志缺行不能排除窗外或未完成请求，现网renderer实际SHA/Git来源与原机时刻待核。

## 待 PM 决策

D1：实施建议30秒单里程碑，依据串行上界24.2秒加余量；组长复核时定。当前不新增boot消息，保留ready的既有含义；后续如需拆脚本/状态阶段另行裁定。
