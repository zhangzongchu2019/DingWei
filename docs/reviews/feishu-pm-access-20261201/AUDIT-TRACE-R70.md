# r70 审计追溯非阻断跟进

依据组长对 FPM-AUDIT-OPENID-01 的裁定：当前候选不返工，本跟进独立于冻结候选。基 `2e494cb6d42662386b104a02249b04dc776ad00a`（产品 SOURCE acc84f98），分支 `coder56solzzc/feishu-pm-audit-trace-20261201`。不改产品实现、DDL、VERSION，不部署、不推 main。

审计以摘要加 grant 关联可追溯 open_id，不以明文列存放。

新增 `TestFPMAuditGrantOpenIDTraceabilityPG`：两个不同合成 PM 经原真实 PG store 完成授权；只从 `code_used` 审计行的 target_id JOIN grant，读回各自 `Principal.OpenID`，断言两条均存在、不串号、actor_hash 与原主体确定重算值相等，审计字段无 open_id 明文。不是从哈希逆推身份，也不是调用方先传入 open_id 后原样回显。

首轮测试 SQL 误用保留字 grant 作别名导致语法失败；已改为 g，失败原文保留，不计为产品缺陷或有效撤修。后续源提交与干净门结果追加本节。
