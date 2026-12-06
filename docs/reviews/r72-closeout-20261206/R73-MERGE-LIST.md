# r73 在办分支并入新 main 清单（方案甲第 6 步）

新 main＝本结项归档提交快进后的值（由组长执行）。下列在办分支须在下一个安全点只追加 merge 新 main，不改写已推提交；有冲突先停报。坐标为 2026-12-06T15:1xZ ls-remote 实读。

| 席位 | 分支 | 当前 tip | 状态与下一步 |
|---|---|---|---|
| k31t2075 | k31t2075/delivery-backlog-p2d-20261204 | b4c1b5ea5c1e847780032f334d451325b3dd8aaf | P2d-c 阻断返工中（f9f4de80 未进 r72）；修复复核通过后随 r73 并入 |
| coder56solzzc | coder56solzzc/lite-helper-impl-20261204 | 1af39b5539097d6848eb711ccbcc2c1cfde299e9 | L04＋续做（r72 已并 2995607f）；lite 条件注册后续项随 L05 |
| qwen38mvb4 | qwen38mvb4/kb-phase1-20261203 | 58a1c3d7e9c78e91616c932711f869a07445ed96 | B4 已冻结（k31 R2 PASS 62026fca）不进 r72；B5／B6 续做后随 r73 并入 |
| qwen38mvb4 | qwen38mvb4/notice-toast-impl-20261206 | bed8e23409653dde602e22be21b9b5b8977f4f94 | S-NOTICE-TOAST 实现已交（基 r72 SOURCE a73d2715），候组长裁定与复核；docs 分支 notice-toast-20261206 b1e240ed 同步 |
| togpt60lunazzc | togpt60lunazzc/feishu-contact-role-b-impl-20261203 | 219eeae513173686d30346620a6bb7d44bf9d2d2 | 联系人 B 实施（迁移 0124）；slice4 分支 9891bccd83d0ed93215b83d63a2a19be98ebb440 同步 |

## 已冻结、无需再并（除非追加）

- k31t2075/view-file-tree-b-p3-20261204 a8e37a9b（已随 r72 并入）。
- qwen38mvb4/feishu-image-slice1-20261203 3ef678d7（已随 r72 并入；后续图片切片另开新分支）。
- k31t2075/r72-p2-dedup-fix-20261205 c96ff1ba、qwen38mvb4/kb-b2-demo-v3-refresh-20261205 8f4afe0b（修复件已随 r72 并入）。

## 未开工的已登记后续项（开新分支时基于新 main）

- S-HELPER-NULL-ACK-BACKFILL（qwen38mvb4，期限 2026-12-10T18:00Z，批甲限定）。
- S-HUB-TERMINAL-EVENT-DURABILITY（组长登记，终态事件持久化硬化）。
- S-FIX-R31-ADMIN-DETIME（组长另立，R31 admin 并发撤销三用例去时序化，不归 qwen）。
- lite 条件注册（开关关零路由，随 L05，coder56）。
- O-FEISHU-MSGID-IN-ENVELOPE、O-EXTSEAT-PG-DEADLOCK-LOAD 等观察项排查（组长登记）。
