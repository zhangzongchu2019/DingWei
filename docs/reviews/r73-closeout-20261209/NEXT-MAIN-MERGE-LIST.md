# 下一版在办分支并入新 main 清单（方案甲第 6 步）

新 main＝本结项归档提交快进后的值（由组长执行，本席不推 main）。下列在办分支须在下一个安全点只追加 merge 新 main，不改写已推提交；有冲突先停报。坐标为 2026-12-09T22:0xZ ls-remote 实读。

## r73.1（紧接本结项，以新 main 为基、只并 fc4c9c28）

| 席位 | 分支 | 当前 tip | 状态与下一步 |
|---|---|---|---|
| qwen38mvb4 | qwen38mvb4/feishu-image-slice2-20261206 | fc4c9c28683c1c77797fdd4224a9c831684958f0 | 飞书图片第二片实现，togpt60 复核 PASS 759c3589（设计 f36ccd2b／r3 b81a232c）。🔴 已冻结，不得改 fc4c9c28；候组长 r73.1 集成令，以新 main 为基只并此件。 |

## r74（下一版集成）

| 席位 | 分支 | 当前 tip | 状态与下一步 |
|---|---|---|---|
| k31t2075 | k31t2075/fix-outbound-intent-target-20261208 | 526579a813c7703bb969329943952160e627a6d6 | S-FIX-OUTBOUND-INTENT-TARGET，togpt60 复核 248d5dbe；随 r74 并入。 |
| k31t2075 | k31t2075/feishu-sender-display-20261209 | b3a127afd3aefd75660eba5a4565eb4ed2c4b9dd | S-FEISHU-SENDER-DISPLAY，togpt60 复核 9420d2b2（计划 ca323121）；与 S-VIEW-BUBBLE-TIME 同改气泡头部，须对齐避免冲突。 |
| k31t2075 | k31t2075/dss-s1-20261209 | eba6c163369675ca54f952f2168aa9a45aea9310 | DSS-S1，togpt60 复核 dbbe59a6；随 r74 并入。 |
| togpt60lunazzc | togpt60lunazzc/feishu-contact-role-b-impl-20261203 | 219eeae513173686d30346620a6bb7d44bf9d2d2 | 联系人 B 实施（迁移 0124；slice4 ec450d14）；随 r74 并入。 |
| qwen38mvb4 | qwen38mvb4/view-bubble-time-20261208 | 8865822f6ef5fc3e00006cbe308f00c6e78c5b8b | S-VIEW-BUBBLE-TIME（本席）；r73 交件后复工条件已满足（dw-dlv_7123d463），三问裁定 dw-dlv_1255eef3 复工时照办；当前 tip 为初修，裁定适配（timeline-order 夹具／cli-view 归一＋正向断言／flood 缓存）待续做。 |
| qwen38mvb4 | qwen38mvb4/codex-tool-event-empty-20261208 | 916d9ae80702cd8355e88eca2df4546a43244339 | S-CODEX-TOOL-EVENT-EMPTY（本席）；定因已交（916d9ae8），实现遵令暂停（裁定 dw-dlv_a1a0c357：共享 toolInfo(ev)、排序 b、completed 回合保持冻结合并布局）；与 S-VIEW-BUBBLE-TIME 同分支顺序提交（先时刻后工具）。 |

## 备注

- r73.1 与 r74 均以组长快进后的新 main 为基；本席 B／C 复工在 r73.1 集成令之后（组长派单次序）。
- 已冻结无需再并：qwen38mvb4/feishu-image-slice1-20261203 3ef678d7（已随 r72 并入）；r73 八件均已随发布提交并入。
- 未开工的已登记后续项（开新分支时基于新 main）：S-HUB-TERMINAL-EVENT-DURABILITY、O-FEISHU-MSGID-IN-ENVELOPE、O-EXTSEAT-PG-DEADLOCK-LOAD 等观察项排查（组长登记）。
