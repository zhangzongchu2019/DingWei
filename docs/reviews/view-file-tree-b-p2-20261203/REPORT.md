# View file tree B — P2 review evidence

This is the P2 implementation handoff, not self-acceptance, a main merge, deployment, or production authorization. C-01 remains subject to the requested coder56 design-deviation review.

## Source and scope

- P1 frozen base: `71baa9b9bd79ea5c687d471b4742b96435cdd224`; no P1-branch append was made.
- Implementation checkpoint: `78aa121bc21ded7ec6495a7a73217b3ff000d68e`.
- Fixed implementation-plus-test SOURCE: `194aaf634dbe133ba22ce7722d8c6799000212a4`. The second commit only completes tests and mutation gates.
- Main `1d5941bc690182d7c54250833e665229f9614cb5` was fetched and merged before handoff (`Already up to date`). Product paths did not change after the fixed SOURCE.
- Approved deviation ㊿-补250 C-01 甲: the trusted View parent uses the existing md-render-core to generate srcdoc. The iframe has neither `allow-scripts` nor `allow-same-origin`; the server still owns authorized originals and immutable snippet/image closures.

## Final gate results

| Gate | Result |
|---|---|
| Standard `run-build-tests.sh` | **rc0**; Claude 1485/1485 and Codex 1485/1485, `BUILD_TESTS_OK helper_profiles=2 python=27 shell=2` |
| Six-package PG strict, complete package runs | rc0 for every package; aggregate **1864 top-level PASS, 24 named SKIP, 0 FAIL** |
| All-repo Go compile, repotree vet and race | all rc0; race 133.382s |
| Direct bundled Chromium | PASS, 127.0.6533.17 / Playwright v1124; 80 requests, image fetch once, maximum image inflight 2 |
| P1 tree Chromium regression and md-render-core | PASS; 9 tree requests and 12 core tests |
| Direct WebKit | **NOT_RUN**; v2035 installed but host dependencies are unavailable; no root install-deps |
| Full browser runner | **rc3 in WebKit preflight**, receipt bound to `194aaf634`; no suite started, so these are NOT_RUN rather than business passes/failures |
| Backend mutation knives | 6/6 red on named business assertions; restored source green |
| Browser mutation knives | 10/10 red on named business assertions; unmodified source green before and after |
| OpenSpec local pinned 1.16.0 | `validate --all --strict --no-interactive` rc0; **88 passed, 0 failed** |

The final strict aggregate uses repotree/store/migrate/specread/workpulse from the correct-environment parallel invocation and a subsequent complete m8 invocation. It is a per-package result set, not a claim that one combined invocation exited zero. Exact composition and package `ok` lines are in `raw/pg-strict-final-summary.txt` and `raw/pg-strict-final-package-results.txt`.

## Mutation coverage

- Backend: real image dimensions, animation data exclusion, preview source closure, full service authorization, NUL classification, and preview size.
- Browser: dangerous schemes, closed-set images, script execution, HTML escaping, total pixels, compressed bytes, image count, duplicate imageId, concurrency 2, and late responses after instance close.
- Normal browser coverage also includes a forged oversized-header response, animation download-only behavior, authorized-image deduplication, and closed-instance state not being mutated by a late response.

Each backend mutation has a patch, raw red log and rc. Browser mutations are defined in the pinned regression harness; raw red logs and restored-green logs are preserved. Red never relies on a compile error, timeout, or a test that did not run.

## Retained environment and flaky-test records

- One strict attempt omitted the helper venv from `PATH`; helper children reported `ModuleNotFoundError: websockets`. The failed log is retained. Both affected cases passed with the corrected PATH before the full retry.
- The correct-environment parallel run hit the pre-existing 300ms HIO timing assertion. Its source is zero-diff from main. An isolated count=10 control was 9 PASS / 1 FAIL and is retained. The subsequent complete m8 strict run passed 1117 / 11 SKIP / 0 FAIL; standard build also ran m8 green. None of these attempts is hidden or represented as a P2 business failure.
- WebKit remains an environment exception accepted for P1; the reviewer is expected to run both engines in a suitable environment.

No real mirror, production credential, external service, live-system action, main merge, deployment or version promotion was performed.
