两锚对照口径：本切片 helper 零改动（git diff 5248e813 -- tools/sessionhelper scripts/helper-test-files.txt scripts/run-helper-build-tests.py 空），
候选与基线 helper 字节逐字同 ⇒ 单跑×20 即两锚同码对照。机负载 loadavg≈6.4（共享机他席负载，本席未加人工负载）。
AdmissionDeadline 2/20（间歇，已知族）；guide_staging 边界 20/20（wait_for timeout=2.0s，test_guide_staging.py:369；
f7b32525 与 9d632ac1f 已在基线，该处残余 2.0s 窗未被覆盖）。DEDUP build-test-only-venv-r3 同基线同 env 双 profile 该格 ok（数小时前较低负载）。
归属：S-HELPER-FLAKE-2／AdmissionDeadline 族（组长 2026-11-17T22:31:52Z／2026-11-18T09:17:14Z 已裁转 helper 侧）。不修、不抹。
