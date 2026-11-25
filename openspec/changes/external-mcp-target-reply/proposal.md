# Why

内部席位已经收到外部MCP Agent来信却不能按全名手动回复：目录跳过external、恢复入口拒绝external与跨owner短名重写共同造成不可达。最小修复必须复用现有授权关系和PG事务准入，不新增外部自动回程权限，并让升级后的helper能够识别既有外部持久收据，避免已送达仍反复恢复。

# What Changes

目录保留MentionCandidates已经核过的external候选；恢复入口现核身份/consent后按稳定Agent ID投递到原外部PG inbox；helper queued回执和状态查询ID仅加既有dw-ext_64位小写hex格式。沿用B审计与升级安排，实现期不占版本号。

# 来源

组长2026-11-25T10:05:30Z S-EXT-TARGET-FIX；只读定因工蜂review/qwen38mvb4/ext-target-ro-20261125@5711475e，基B交件d8b83ee440160e0dc82e1c3c74eb6283dba8e681。

## 待确认假设

真实MCP席位现场流量未授权；隔离PG/WS与冻结.41源码只能证明受控协议路径。

## 待PM决策

无新增决策。自动回程禁用名单及replyToOrigin门不变；静默跳过提示候选另登记，完整限频/去重提示及正式用例超过20行，不在本修复展开。

## 已核定增量

组长2026-11-25T10:15:52Z同意共享checked_outcome第三处白名单；2026-11-25T10:34:41Z（delivery dw-dlv_cf4fddf8dfc20cfd66812b5422361b36）同意ou_/oc_名称域窄补纳入本单。只有完整合法飞书三段走external_target；合法Agent全名查稳定目录、查无仍拒；Hub Agent恢复帧交回既有身份/consent门。旧.41源码不改；已存旧两段未知fence可查询，不自动重发。未新增版本/部署/升级授权。
