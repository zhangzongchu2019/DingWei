# 切片计划验证记录

本交件仅docs/与openspec/，产品、版本、SQL迁移均0改动。计划SOURCE `3b483f7a04a500735788edde4957a5372de84176`，基线 `29657998e3a69abebd4da691dea9455948b5aa39`；后续提交仅追加文档证据。

- 完整 `bash scripts/run-build-tests.sh`：rc0，2026-12-04T11:46:20.763518+00:00 至 2026-12-04T11:57:42.311856+00:00；双profile原始计数见下及[evidence/canonical.log.gz](evidence/canonical.log.gz)。末行 `BUILD_TESTS_OK helper_profiles=2 python=27 shell=2`，不是只跑helper子集。
- profile逐项原报告：`[{"actual": 1497, "actual_SH_DRIVER": "claude", "expected": 1497, "files": 109, "groups": [1485, 12], "profile": "claude", "rc": 0}, {"actual": 1497, "actual_SH_DRIVER": "codex", "expected": 1497, "files": 109, "groups": [1485, 12], "profile": "codex", "rc": 0}]`。
- OpenSpec `validate --all --strict --no-interactive`：最终实际结果见[evidence/strict-final.RUN.json](evidence/strict-final.RUN.json)及原始压缩日志。
- 8片均含文件、门、业务撤修刀、双profile/浏览器及估算；11源费用行逐行分摊，合计31.5–53.5人日。机器复核见structure-check.json及BUDGET.json。
- main重核 `1d5941bc690182d7c54250833e665229f9614cb5`，仍不含296；设计tip仍33775b52。rulings更新至 `f35619ced8246e441be6c6a124c5075dca17dc46`，新增249–256已读，未改lite冻结裁定；存储>=100GB已执行。精确读数见refs-recheck.json。
- 本次仅验证计划与原仓完整构建门。L01–L08业务门、各片撤修刀、全量浏览器runner、lite专项PG/race、真飞书/Mac/WAN/发布签名/部署/迁移全部NOT_RUN，尚未实施，不构成lite功能验收。
- 无新凭据、外部服务、系统包安装；迁移0126未占号，开写前报号；复核方由组长另派。实际实施与R8插队按计划交接。

[evidence/MANIFEST.json](evidence/MANIFEST.json)记录原始与压缩存储SHA256，SHA256SUMS及VERIFY.py用于独立核验；私有env文件不入Git。scratch清理结果在交件后续文档记录，工作树保留在办。

## 交件后清理

首次证据推送并ls-remote核对 `151b9131edbaeab29e814845669d941d86b6cb77` 后，删除仅本件scratch，表观占用 `640578299` bytes→0；无进程cwd占用。canonical私有/tmp目录已由trap删除；实施工作树保留在办，不清共享缓存或其它席文件。前后df原文与删除清单见[evidence/cleanup.json](evidence/cleanup.json)。

## 后续实施阶段界定

以上是计划首交3b483f7a至b88b31ac的历史验证范围；L01随后按核准开工，产品SOURCE为9d1b1e6fd651f06ec1e21de4ec51fc499d7cb2e8，实施与实际门见[本片检查点](../../reviews/lite-helper-l01-20261204/REPORT.md)。计划门原文保留，不代表后续产品分支仍是docs-only。
