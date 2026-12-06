# 归档执行记录

使用钉版 OpenSpec 1.16.0（node /tmp/qw-openspec/node_modules/.bin/openspec），在发布提交 5fec7fa5335bbe4102f62d6ae7b31f7502422e29 之上依次执行：

```sh
openspec archive kb-poc-k1 -y
openspec archive kb-poc-k2 -y
openspec archive kb-poc-k3 -y
openspec archive kb-poc-k4 -y
openspec archive delivery-backlog-p2bc -y
openspec archive ext-helper-lite-l01 -y
openspec archive ext-helper-lite-l02 -y
openspec archive ext-helper-lite-l03 -y
openspec archive helper-progress-close -y
openspec archive p2bc-pwa-toolbar-fix -y
openspec archive view-file-tree-b -y
```

十一次均 rc0，均有规格增量，未使用 `--skip-specs` 或 `--no-validate`。kb-poc-k1 先于 kb-poc-k2（同能力 knowledge-base-poc 加性叠加，KBK-／KBK2- 需求名无冲突）。归档目录日期 2026-12-06 与 UTC 执行日一致。原始输出见 `evidence/archive/`（首轮误带 `--no-interactive` 的 rc1 原文未保留于该目录，正式执行以本目录 11 份 rc0 日志为准；该选项仅 validate 支持，archive 不支持，属命令语法更正，非业务失败）。

## 新建主能力（9 个）

`delivery-persistence`、`lite-install-trust`、`lite-identity-profile`、`lite-external-console`、`inbox-progress-closure`、`kb-poc-demo`、`kb-poc-bundle`、`console-pwa`、`repo-tree-reading`。

其中前 7 个的 Purpose 占位句（TBD - created by archiving ...）已替换为实际用途；`console-pwa` 与 `repo-tree-reading` 的 Purpose 来自变更 delta 原文、无占位。9 个均补 `context.md`（来源变更、实现与证据坐标、边界）。

## 既有主能力增量（3 个）

`knowledge-base-poc`（kb-poc-k1 KBK-001～005＋kb-poc-k2 KBK2-001～008）、`r61-n1b-queue-full`、`r62-n6-failure-notice`（delivery-backlog-p2bc）。不产生 Purpose 占位。

## 归档后校验

`openspec validate --all --strict --no-interactive`：rc0，103 passed／0 failed（28 变更＋75 主规格），原文 `evidence/openspec-all-strict.log`。
