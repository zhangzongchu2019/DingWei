# DingWei 0.5（dw05 分支）

这条分支只放 0.5：Hub、投递与账本、Orca 与 bridge 的接口、容器部署制件、规格与判据。它与 `main` 没有共同历史，`main` 上原有内容一字未动。

**第一版只支持 Linux 主机。** macOS 与 Windows 放到后续版本；仓里与它们有关的条文、安装件和报告照旧留着，本版的判据面不为它们背书。

## 构建与测试

要完整克隆：验收判据会取本分支一个提交里的源码来核，浅克隆会红。

```bash
scripts/dw05/run-gate.sh
```

## 配置

仓内没有真实主机名、地址或凭据，只有键名与示例值。

- 部署与判据：`deploy/dw05/site.env.example`。
- 运行时：systemd 的 `EnvironmentFile` 加载 `/etc/dingwei-dw05/image.env` 与 `hub.env`，键见 `cmd/dw05hub/README.md`。
- 按真实主机跑入口判据时，先把片段渲染成自己的副本，再用 `--file` 传进去。

## 报告与判据

- 条文在 `openspec/changes/`，判据在各包测试、`tests/` 与 `deploy/dw05/checks/`。
- `docs/readings/reports/` 是报告，写结论与「摘掉什么会红在哪一条」。读数原件不在本仓，`docs/readings/INDEX.md` 列编号与摘要哈希。
- 本仓不判、或判不稳的判据逐条列在 `docs/criteria-private-side.md`：哪些由私有侧承，哪些本版不做，哪些没有人承。

## 不得照用的旧件

`main` 分支上的 `deploy/install.sh` 是旧单机形状，**不得用于生产**，也不是 0.5 的安装办法。0.5 的部署手册向维护者取。
