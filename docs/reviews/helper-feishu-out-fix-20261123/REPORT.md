# S-HELPER-FEISHU-OUT-FIX：send 最小兼容修复（待独立复核）

仓库工蜂wego-ai/dingwei，基main `2c16b482f210a4a454032aff9353a113cf5510fc`；分支 `coder56solzzc/helper-feishu-out-fix-20261123`。依据组长S-HELPER-FEISHU-OUT-FIX，诊断 `9fc06f8b155f24c8188833975530f4d40bd53311`。只修send，不动Hub、reply工具、版本号、依赖锁，不出发布制品、不触现网。交审由qwen判定，不自验收。

## 结果与实现

helper在入Agent-only队列前，仅对明确飞书地址走单次external sender。支持清单：

- `ou_<id>#<owner_key>#<BotName>`：个人。
- `oc_<id>#<owner_key>#<BotName>`：群。
- 旧两段 `ou_<id>#<owner_key>`／`oc_<id>#<owner_key>`：保留Hub既有默认bot解析。

ID字符为ASCII字母数字、下划线、横线，后缀非空；owner_key／BotName为1～128字母数字、下划线、点、横线。地址总长不超过512。没有增加其它外部渠道；不把拼错Agent名字或临时目录失败归类成外部。

产品分两提交：`ccb2e409e`（显式分流、持久no-replay fence），`d9ff32904`（新开户enrolled真实owner绑定）；测试另分 `64774a480`／`a02b649e0`。后一个测试含前15项最终集合；所有完整SHA见COMMITS.json。无已推提交改写。

### 持久未知边界

- 在原0600私有SQLite中新增独立 `outbound_external_request`，只存request_id、一次生成的source_id、有效sender地址、摘要、时间；不存正文，不进入Agent `outbound_request`，不被worker claim。
- **commit栅栏后才写WS**。相同ID同摘要并发／重启只返回原unknown，不再写；改摘要、Agent→external／external→Agent同ID换路均idempotency_conflict。旧Agent unknown不会被改成外部重发。
- 未提供外部提交回执，不添加Agent-only的outbound_receipt_v1／outbound_recovery_v1；结果始终 `unknown/accepted_by=unknown/retryable=false`、固定status_ref/source ID，不冒称Hub或飞书确认。
- WS写失败／取消／提交后连接换代都保守unknown；后续从不自动重发。初次无WS／未知enrolled身份则external_transport_unavailable、明确未接管、可重试且不建栅栏。
- 栅栏不自动清理，不因很旧就重开ID；external未知和Agent窗内记录共用MAX_RECORDS=65536。满额local_queue_full可重试但不写WS。**现实限制**：外部没有完成回执，本补丁不提供自动消除这些未知的机制，长期达到硬界会停止新增发送，不能以自动删栅栏解除去重。这是有界且失败关闭的选择，后续完整外部回执合同另立。

### 实际owner与当前连接

`outbound_receipt.py` 仅在现有nonce／current-WS／Hub来源校验成功后，从capability的认证From记录真实key，prepare／abort清除；不改线上协议字段。新开户SH_KEY_ID=enrolled是占位，不能作为owner本值。外部有效source用已验证key；旧literal-key连接保留原key路径。栅栏提交后再次核当前WS与有效source，变化则不写旧连接。状态查询若enrolled当前尚未取得可信身份，只返回external_identity_unavailable/unknown，不谎称原请求被拒、也不暴露旧source ID。

发现占位边界后，主动终止第一次旧实现完整门（143，140.553秒）；原始记录保留为CANONICAL-BEFORE-ENROLLED-FIX.json，不计通过。完成产品／测试追加后重新跑完整门，以下只引用最终运行。

### 剩余拒绝与retryable

| 类别 | 结果 |
|---|---|
| 非法ou_/oc_外部形状、空段、裸open_id／全角分隔符 | invalid_external_target或invalid_target，retryable=false |
| 不支持的其它多段、selector、子Agent、URI/email渠道 | outbound_recovery_unsupported，retryable=false |
| 外部owner不匹配、同ID冲突、确定sender变化 | permission_denied／idempotency_conflict／sender_identity_changed，retryable=false |
| 合法Agent缺目录绑定／目录暂不可得 | 保留target_identity_unavailable可重试，不直接写WS；已缓存稳定身份的原有离线接管规则不被改成绕行 |
| 初次外部未连接／可信身份未就绪、暂时本地容量失败 | 明确未接管，external_transport_unavailable／local_queue_full可重试 |
| 已有外部栅栏、WS写结果不明／代际变化 | unknown，不可自动重发；不是上述静态拒绝 |

## AMR与reply范围

组长已明确裁定沿用旧Hub AMR语义：保留原业务meta（含ipc_body_amr_v1），不剥标记，由既有Hub解析与权限检查处理正文提及；helper不新增fanout，也不做正文静态拒绝。**发往外部地址的正文若含提及，Hub会按既有AMR另行投递，与0.2.3.39相同；这是已知行为，非本单新增。** 外部返回始终unknown，不自动重发。若要改变外部正文AMR取舍，另立单；本单没有以字面化、筛邮箱／Markdown或新增扇出实现改变这一语义。

reply明确列r64b：driver的dw_reply_message本来不支持reply，desktop本来Agent-only confirmed；本分支完全未改这些路径，不宣称可回飞书。CLI／MCP对本次外部发送仍可显示unknown／非成功退出码，这表示无提交确认，不等于还在本地目录拒绝。

## 验收与变异

最终新正式 `ExternalSendCompatibilityTest` **15项**，追加已有test_outbound_queue.py，不新增test file，inventory保持97。真CPython3.10.22／3.12.3均绿；3.12定向outbound queue＋receipt共63例rc0。原Actor／目录拒绝与正向local_queued、外部四种形状、一帧／outbox零误入、未知不重发、取消／写失败、换代、quota、无正文栅栏、enrolled可信／伪造cap、状态身份均覆盖。

| 撤修／变异 | rc与红处 |
|---|---|
| 原基2c16同public handler探针 | rc1，EXTERNAL_ONE_SHOT_NOT_RESTORED，仍target_identity_unavailable／0帧 |
| 修后同探针 | rc0，unknown／1帧／Agent outbox0行，同ID不增帧 |
| 撤去显式分流 | rc1，同EXTERNAL_ONE_SHOT_NOT_RESTORED |
| 去掉既有fence不重发保护 | rc1，相同意图并发帧数应1，实际增帧 |
| 去掉提交后的当前代际保护 | rc1，旧WS帧应为空，实际出现1帧 |
| 去掉owner_key保护 | rc1，permission_denied判据，错误owner转成unknown并写出 |
| 恢复全部产品 | rc0，15项全绿 |

所有变异只在专用隔离worktree，最终恢复字节为测试产品；逐命令／源码SHA见MUTATIONS.json与RUN_MUTATIONS.py。不靠导入失败或语法错误算红。首轮变异脚本在owner修正后使用旧guard字符串而自检中断，更新精确匹配后完整矩阵重跑，最终机器清单仅记成功完成的矩阵，不改产品迁就。

### .39方法与Hub侧控制

`LEGACY_COMPARE.py` 从Git d26a342d的原_make_send_handler AST执行，对同一合成目标旧方法与新handler各写1帧；旧方法配兼容broker依赖，不冒称整套.39制品端到端实跑，也不模拟飞书确认。checked_outcome保留新版unknown结果。

六个现有Hub用例独立跑：外部同key路由、跨key拒绝、飞书出站观察、reply-to-origin本地outbound边界、稳定目标撤权物理门、目录失败非协议不支持。覆盖既有鉴权不因helper分流而删改，实际外部平台调用为零。结果见HUB-CONTROLS日志。

## 完整门与交付

完整 `scripts/run-build-tests.sh` 最终 **rc0**，UTC 2026-11-23T15:50:48Z→15:59:48Z、540.249秒；UID1001、隔离HOME、剥SH_/DINGWEI_等继承变量。claude／codex各1314/1314（1305+9），inventory97，Python27文件／shell2套全完成；末行BUILD_TESTS_OK，框架SKIP=0。测试锚a02b649e08b9172564f5ca74282eb896a88f1315，随后仅文档提交不改产品／测试字节。OpenSpec严格57/0；新变更helper-feishu-out-send维护proposal/design/context/tasks与SL-009、SL-S026～032。派单后fetch main仍2c16b482，未见主规格改动；本实现不直接归档待独立复核事项。

原始日志gzip、SHA256SUMS、VERIFY.py、命令／运行时／UTC都随报告入Git。source pin、产品与测试提交完整坐标见COMMITS.json；不抬版本、不构建发布制品。集成r64a时需保留另一helper PY310分支的错误审计／生命周期修复，合并recovery／receipt／既有测试文件时逐处核，不能覆盖其inventory或entrypoints计数。

真实业主飞书发信、现场0.2.3.39／修后新版双侧收信、真实BotName→devplatform配置与平台API消息ID **SKIP：按本令不得向真实业主飞书发送，发版后由组长安排**。本地fake WS及真实本地Hub队列控制不冒充上述现场验收。代码与证据交qwen独立复核，本席不签发布或部署GO。

## 范围裁定补记（2026-11-23）

本段按组长S-HELPER-FEISHU-OUT-FIX范围裁定追加。代码与测试保持8f8c1d46／实际门锚a02b649e字节不变；此前保留meta的实现与本次明确裁定一致，仅把已知正文提及会另行投递的行为写清。原完整门rc0沿用，不冒称本次重新跑了整套。
