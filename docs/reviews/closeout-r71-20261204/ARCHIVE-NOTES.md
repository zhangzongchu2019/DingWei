# 归档执行记录

使用钉版 OpenSpec 1.16.0，依次执行：

```sh
openspec archive -y def-guide-staging
openspec archive -y delivery-backlog-p2a
openspec archive -y feishu-contact-role-copy
openspec archive -y r71-integration
```

四次均 rc0，均有规格增量，未使用 `--skip-specs` 或 `--no-validate`。归档目录日期为 2026-12-04，与 UTC 执行日一致。原始输出见 `evidence/archive/`。

新建主能力 `guide-staging`、`delivery-backlog` 的 Purpose 占位句已替换为实际用途，并分别补 `context.md`。`feishu-pm-access` 与 `release-quality-gates` 为既有主能力增量，不产生 Purpose 占位。
