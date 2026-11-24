# S-PWA-IMPL REWORK-2

Status: R2 and R3 are green on Chromium; R4's WebKit wait guard is corrected, but this host cannot launch WebKit, so the real-WebKit contract remains assigned to coder56 for supplementary verification. No deployment or `main` push was performed.

## Anchors and tested patch

- Source base: `81b52f2fb157d4f76a69bdecb5cf23532981f2b9`.
- Implementation branch: `togpt60lunazzc/pwa-impl-20261124`.
- REWORK-2 patch before commit: SHA256 of `git diff --binary` was `1b00705a859248d3b6b46a23ec9e6f490b69813e726f893ef8cb8bfc903e7381`.
- Strict OpenSpec validation: `/tmp/togpt-unknown-playwright/node_modules/.bin/openspec validate pwa-console-entry --strict`, rc 0 (`Change 'pwa-console-entry' is valid`).

## Review findings

| Finding | Change | Readout |
|---|---|---|
| R2: nested frame could write before safety monitor installation | The renderer installs the parent-provided monitor from an inline `<head>` bootstrap before renderer scripts run. Parent update checks reject a missing, stale, or not-ready document monitor, so a frame that cannot be monitored fails closed. Ordinary monitored fetch/XHR writes remain pending only until their request settles. | Chromium PWA contract: 44 assertions pass. The `trust-unmonitored-frame` mutant exits rc 2 at the business assertion `unmonitored frame with a server-held write remains unsafe`; restoring the guard returns rc 0. |
| R2: sendBeacon was cleared by a fixed one-second timer | An accepted beacon remains pending because the API only proves queue acceptance, not server completion. A rejected/throwing beacon is released; accepted pending state clears only when that document is replaced or closed. | The `release-beacon-after-one-second` mutant exits rc 2 at `held beacon remains pending beyond the former fixed timer`; restored code passes the Chromium contract. |
| R3: controls covered the send target and compressed the renderer | Console controls now sit in the existing `.console-toprow` flex toolbar. The top row gives tabs the remaining width; controls stay in normal flow. Login pages without that toolbar retain the fixed fallback. | PWA-only and PWA + renderer hotfix `b180987e`, each at 1280×900 and 393×900: all four rows pass, main height is 900/900, and hit targets resolve to the renderer iframe's `#humanInput` and `#sendBtn`. |
| R4: WebKit iframe helper accepted initial about:blank | The frame wait now requires the expected `/console/renderer-frame` pathname, `readyState === 'complete'`, and the renderer draft element before returning a locator. The existing business assertions were left unchanged. | The local Chromium PWA contract passes. Real WebKit launch is unavailable here; its named SKIP and exact missing-library list are recorded in `evidence/WEBKIT-ENVIRONMENT.txt`. Coder56 is assigned the WebKit supplementary run. |

The existing renderer mobile regression also passes 38/38. The two narrow mutants above are kept as separate evidence so the no-monitor and accepted-beacon guarantees cannot be masked by a broader “remove all freeze state” mutation.

## Gates

| Gate | Result |
|---|---|
| `HUB_TEST_PG_STRICT=1 TMPDIR=<short temp> go test -json ./internal/m8 -count=1` | rc 0; 1690 PASS, 0 FAIL, 45 SKIP events; package elapsed 308.446s. |
| `HUB_TEST_PG_STRICT=1 TMPDIR=<short temp> go test -json ./cmd/workpulse -count=1` | rc 0; 297 PASS, 0 FAIL, 9 SKIP events; package elapsed 222.159s. Named skip conditions are in `evidence/GO-SKIPS.md`. |
| `node view-service/console-pwa-regression.js --chromium` | rc 0; 44 assertions pass at 393×852. |
| `node view-service/console-pwa-layout-regression.js` | rc 0; 4/4 layout and hit-target cases pass (PWA-only and PWA + `b180987e`, desktop and 393px). |
| `node view-service/console-mobile-regression.js` | rc 0; 38 passed, 0 failed. |
| Full browser runner | rc 3; 61/64 suites rc 0. The two WebKit suites are environment-unavailable before assertions because required host libraries are absent. `renderer_flood_stress` was the other nonzero suite: 100,000 pushes, 4,828/s against 5,000/s, load average 31.53/28.57/17.46 before and 32.68/29.43/18.40 after; agents max gap 6,471ms; 42 longtasks, max 3,415ms. The separate late-order leg passed at 5,984/s. The original runner log is retained unchanged. This is the previously adjudicated full-run load-sensitive stress case, not evidence of an R2/R3 regression; it was not rerun to overwrite the result. |

Full-run receipt note: the browser runner records checkout HEAD `507c7d1dbfeaf32ceba169e8bdbb999459fc7973`; the tested REWORK-2 source was the dirty worktree patch identified by the diff SHA above. The runner log is retained so this distinction is explicit.

## Evidence files

Raw Chromium, layout, mobile, narrow-mutant, full browser, and strict Go logs are in `evidence/rework-2/`. The full m8 and cmd/workpulse JSONL are gzip-compressed without editing. Their stderr files are empty. `SHA256SUMS` covers the appended evidence set.

## Design note

The REWORK-1 note that described Console controls as fixed-position is historical and superseded by REWORK-2: Console controls now use the existing toolbar flow. The fixed fallback remains only for pages with no Console toolbar. The WebKit retired-worker cache behavior remains the accepted engine boundary from REWORK-1.
