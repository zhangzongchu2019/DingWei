# Tasks

- [x] T-01 核main现行漏收口与计数链，固定范围和兼容设计、先行真实inbox/adapter断言。证据 `68280b6fa75e18a1aeeca6eec0def9d41087c27c:docs/reviews/helper-progress-close-20261203/evidence/MAIN-AUDIT.json`。
- [x] T-02 基线业务红与helper收口实现，所有未知写入/两提前返回各有真断言。证据 `68280b6fa75e18a1aeeca6eec0def9d41087c27c:docs/reviews/helper-progress-close-20261203/evidence/gates/baseline-helper/raw.log`；实现/专项 `51ef4c525a9d8711bd957e126e80a0a4eab23271:tools/sessionhelper/tests/test_inbox_progress.py`。
- [x] T-03 同源只读计数、旧库零重放、同ID完成投影及新旧端兼容，保护新鲜度。证据 `51ef4c525a9d8711bd957e126e80a0a4eab23271:internal/m8/inbox_progress_close_test.go`、`51ef4c525a9d8711bd957e126e80a0a4eab23271:view-service/inbox-lag-regression.js`。
- [x] T-04 各保护撤修业务红、双profile/PG/相关双引擎/strict门，以新SOURCE追加交件。证据 `68280b6fa75e18a1aeeca6eec0def9d41087c27c:docs/reviews/helper-progress-close-20261203/COUNTS.json`、`68280b6fa75e18a1aeeca6eec0def9d41087c27c:docs/reviews/helper-progress-close-20261203/SKIPS.md`。

## 交接记录

2026-12-03 coder56solzzc；基4dfa23ad。完成：主线仍1d，设计及四条先行helper断言已入Git；为每change不超过十条，将HPC四条从P2bc九条中独立。阻塞：无授权阻塞；测试尚未运行，不报绿。下一步：固定此基线运行真实业务红，再实施。

2026-12-03 coder56solzzc：SOURCE 51ef4c525a9d8711bd957e126e80a0a4eab23271；同源完整canonical rc0（双profile各1504、27 Python＋2 shell），三包PG strict rc0、相关双引擎receipt全绿，strict90/0，HPC9＋P2bc14刀均业务红。原真失败与中止完整保留；孤立审计dedf经组长d90授权只加三路径，待独立复核后集成席补PASS坐标。本单候选不自验收、不归档，不动main/部署/版本。
