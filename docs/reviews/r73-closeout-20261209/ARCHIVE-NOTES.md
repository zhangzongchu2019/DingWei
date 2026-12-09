# 归档执行记录

使用钉版 OpenSpec 1.16.0（node /tmp/qw-openspec/node_modules/.bin/openspec，OPENSPEC_TELEMETRY=0），在发布提交 913cc1bef69e009391f74e288fa167d29e5f74aa 之上依次执行：

```sh
openspec archive delivery-backlog-p2d -y
openspec archive ext-helper-lite-l05a -y
openspec archive ext-helper-lite-l05b -y
openspec archive version-030 -y
openspec archive helper-null-ack-backfill -y
openspec archive view-failure-notice-toast -y
openspec archive view-delivery-terminal-reconciliation -y
```

七次均 rc0，**均有规格增量，未使用 --skip-specs 或 --no-validate**。view-failure-notice-toast 先于 view-delivery-terminal-reconciliation（同能力 view-unknown-ux 加性叠加：VUX-004 修改、VUX-011 新增、VUX-010 新增，需求名无冲突）。归档目录日期 2026-12-09 与 UTC 执行日一致。原始输出见 evidence/archive/（7 份 rc0 日志）。

## 新建主能力（2 个）

`lite-terminal-input`（ext-helper-lite-l05a，+8 需求）、`lite-readonly-view`（ext-helper-lite-l05b，+4 需求）。两者的 Purpose 占位句（TBD - created by archiving ...）已替换为实际用途，并各补 context.md（来源变更、实现与证据坐标、边界）。

## 既有主能力增量（6 个）

`delivery-backlog`（delivery-backlog-p2d，+2/~1）、`helper-release-order`（version-030，+3）、`helper-delivery-evidence`（helper-null-ack-backfill，+1）、`view-unknown-ux`（view-failure-notice-toast +1/~1 与 view-delivery-terminal-reconciliation +1 叠加）、`unconfirmed-delivery-operations`（view-delivery-terminal-reconciliation，~1）、`r62-n6-failure-notice`（view-failure-notice-toast，~1 修改）。不产生 Purpose 占位。

## 归档后规格长度修正（1 处，语义不变）

view-failure-notice-toast 的 delta 将 `r62-n6-failure-notice` 的 N6-004 需求正文改写为 570 字符，触发 openspec --strict 的「需求正文 >500 字符」告警（首轮 validate 103 passed／1 failed）。按告警指引把冗余括注（「持久可回看记录，气泡消失后仍在」「从最后一条起」「自第一条起」「既有事件字段」等）精简，正文降至 525 字符、openspec 判 valid；**全部 MUST 行为与 15 秒／60 秒／3 条数值保留，六个场景与具名刀断言原文不动**。修正后复跑 validate --all --strict 全绿。

## 归档后校验

`openspec validate --all --strict`：rc0，**104 passed／0 failed**（27 变更＋77 主规格），原文 evidence/openspec-all-strict.log。
