# P1 ruling supplement — DEF-GUIDE control and WebKit attempt

Final documentation tip: `2fa885c070b2035d2029c1f2c5b0e56d8739634a`. It changes only `openspec/changes/view-file-tree-b/tasks.md`; the product tree is unchanged from tested SOURCE `5435ecb0bce28b87de3e7a20003fe54fbd139eb5`.

This supplement is used with the original evidence archive. It does not claim the standard gate is green and does not constitute acceptance.

## DEF-GUIDE scratch control

- A detached scratch worktree was created at `5435ecb0b`. Only `tools/sessionhelper/tests/test_guide_staging.py` was replaced by the version from qwen tip `0b67f7d18b5c3d3efaf10146a8cf7b707eb64496` (which contains `27efefd5`). The file was not committed to the implementation branch.
- Replacement SHA256: `b041e9ad84edbbf03865a18e60f8bac433aa493f1e16349e7f0b1f37aca16076`; original: `5a19f7f535ef01e318a51a474335f4ec5f1fe414b8f992aa3fb4121976e0cac0`.
- The exact standard runner's `run_profile(root, 'codex', files)` ran the complete Codex profile, not just the isolated case. Result rc0, expected/actual 1485/1485, groups 1473 + 12; both groups `OK`.
- The standard gate on the unmodified implementation tip remains rc1. The clean-main same-case red control and helper zero-diff evidence are in the original archive. After DEF-GUIDE enters main, main must be merged and the formal standard gate rerun.

## WebKit

- Existing Playwright was not upgraded: version `1.45.3`.
- Its own CLI installed WebKit build `v2035` at `/home/is3/.cache/ms-playwright/webkit-2035`; install rc0.
- Direct WebKit launch then failed rc1 because host dependencies are missing. Per ruling, no root `install-deps` or apt action was attempted. WebKit is **NOT_RUN**, not a business failure and not a pass.
- Version, build, path, install log, host dependency diagnostic and launch rc are preserved under `webkit/`.

T-03/T-06 are checked under the lead's explicit baseline-control and WebKit NOT_RUN rulings. OpenSpec strict remains NOT_RUN because the CLI is unavailable.
