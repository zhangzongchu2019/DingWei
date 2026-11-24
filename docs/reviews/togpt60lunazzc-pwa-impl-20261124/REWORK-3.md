# S-PWA-IMPL REWORK-3

Date: 2026-11-24 UTC
Branch: `togpt60lunazzc/pwa-impl-20261124`
Repair base: `c90bbdc0f671e66c60ccf9c8f09af2b3f1ac2bbd`
Product and test commit: `5ef58d25b8627ddabffacb0329bda0cdce8bc041` (tree `ad16e60fb0fe56c232ca20aae2581e771456ee7b`)
Review basis: `review/coder56solzzc/pwa-impl-review-20261124` at `c67451f70d3437270c7376ff4f50fcf7e6414670`, `rereview2/REREVIEW-2.md`
Scope: R3-N and R4-N only. R2, original R3 and original R4 remain as previously accepted.

## Result

R3-N and R4-N are repaired. The new layout assertion passed at both desktop and mobile widths, with and without temporary renderer hotfix blob `b180987e…`. The restored PWA contract passes, and all 12 registered PWA mutation knives fail at their intended business assertions. The `ignore-child-frames` knife now mutates the live `ownSafety` aggregation and fails specifically at `dirty child renderer frame draft blocks update safety`.

## R3-N: mobile waiting-update hit target

At 393px, the toolbar help text could not shrink. When the waiting update control was shown, it extended beyond the viewport. The mobile help item now permits flex shrink while keeping the update button visible and hit-testable.

| Renderer variant | Width | Main / viewport height | Waiting update button bounds | Center | `elementFromPoint` |
|---|---:|---:|---|---:|---|
| PWA only | 1280 | 900 / 900 | left 1182, right 1280 | x=1231, y=20.5 | update button |
| PWA only | 393 | 900 / 900 | left 307, right 393 | x=350, y=22.984375 | update button |
| PWA + `b180987e` | 1280 | 900 / 900 | left 1182, right 1280 | x=1231, y=20.5 | update button |
| PWA + `b180987e` | 393 | 900 / 900 | left 307, right 393 | x=350, y=22.984375 | update button |

The test shows install help and a visible “等待中的更新” button together. It asserts the button center is inside the viewport and `elementFromPoint` returns that button at 393px. At each width, the renderer iframe input and send-button centers also hit their original targets. Desktop layout is unchanged by the mobile rule.

## R4-N: mutation anchor self-checks

All 12 registered PWA mutation knives now require at least one successful source-anchor replacement before the fixture can run. A stale anchor fails immediately with the knife name and a `matched 0; expected >= 1` message. This includes the manifest-cookie and scope-header fixture mutations.

`ignore-child-frames` now removes the current guard:

```js
const safe = pageClean && ownSafety?.monitorReady === true && ownSafety.pendingWrites === 0 && framesClean;
```

The mutation exits rc=2 at the expected business assertion: `dirty child renderer frame draft blocks update safety`. The unmutated Chromium PWA contract exits rc=0 with 44 assertions. Each of the 12 knife runs exited rc=2 at a business assertion; none passed through a zero-replacement path.

| Knife | Result | First business red |
|---|---:|---|
| cache-authenticated-response | rc=2 | authenticated API response must never enter CacheStorage |
| manifest-set-cookie | rc=2 | manifest response must be public without Set-Cookie |
| logout-no-clear | rc=2 | real logout leaves no previous-user canary |
| no-hash-check | rc=2 | cached static resources match pinned SHA256 |
| query-cache-key | rc=2 | cache contains only exact public asset paths without query |
| offline-http-error | rc=2 | HTTP navigation error must not show cached offline success |
| install-skip-waiting | rc=2 | worker activation is confirmation-only |
| scope-widen | rc=2 | worker exact scope |
| legacy-source-reject | rc=2 | exact legacy `/console` alias acceptance |
| ignore-child-frames | rc=2 | dirty child renderer frame draft blocks update safety |
| trust-unmonitored-frame | rc=2 | unmonitored frame with a server-held write remains unsafe |
| release-beacon-after-one-second | rc=2 | held beacon remains pending beyond former fixed timer |

## Gates

- Chromium PWA contract: 44 assertions, rc=0.
- Layout contract: 4 variant/width cases, rc=0; main height 900/900 in all cases.
- Full browser runner ran on the pre-commit worktree based at `c90bbdc0` with the exact REWORK-3 product/test diff later committed as `5ef58d25`: 62 suites rc=0; `console_pwa_webkit` and `console_pwa_real_webkit` rc=3. Both report `Host system is missing dependencies to run browsers`; WebKit cases remain in the runner for coder56's environment. Runner aggregate rc=3 for those two named environment skips.
- Strict Go m8: `HUB_TEST_PG_STRICT=1`, `-count=1 -p 1 -timeout 90m`, rc=0; 1690 test events PASS, 45 SKIP; elapsed 291.243s.
- Strict Go cmd/workpulse: `HUB_TEST_PG_STRICT=1`, `-count=1 -p 1 -timeout 90m`, rc=0; 297 test events PASS, 9 SKIP; elapsed 216.551s.
- OpenSpec 1.16.0 `validate --all --strict --no-interactive`, telemetry disabled: 61 passed, 0 failed.
- `scripts/run-build-tests.sh`, Python 3.12.3, isolated HOME and inherited environment removed: rc=1 before the helper cases ran. Both helper profiles report discovery failure because `test_desktop_endpoint`, `test_guide_staging`, `test_ipc_socket_path_isolation`, and `test_sessionhelper` had no collected cases. This is recorded as an outstanding gate, not a pass.

The full browser runner log is gzip-compressed without rewriting its contents; the receipt, Go JSONL, helper gate output, focused contract output, mutation outputs, and layout output are also in `evidence/rework-3/`. `SHA256SUMS` covers these files.

## 与 b180987e 合并注意

The renderer hotfix `b180987e` does not contain the PWA early-install bootstrap. The release integration must merge the PWA changes and the renderer hotfix while preserving that bootstrap. Replacing the PWA renderer file with the hotfix file alone does not establish that monitoring is installed before renderer writes. This report's overlay run is a temporary test composition only; no merge commit is submitted here.

## WebKit

WebKit remains a named local environment skip. No privileged dependency installation was attempted. The runner output records the missing-host-dependency message; coder56 is to supplement the PWA WebKit legs during review.
