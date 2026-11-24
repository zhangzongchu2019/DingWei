# S-PWA-IMPL

Status: **REWORK / verification incomplete**. Implementation and Chromium-side checks are prepared on the requested branch, but the mandatory WebKit leg and consequently the full browser runner are blocked by missing host libraries. This is reported as an environment failure, not a product pass or a business assertion failure. No deployment or `main` push was performed.

## Anchors

- Design: `review/coder56solzzc/r64-design-20261123` at `73cfe6e6`.
- Source base: `81b52f2fb157d4f76a69bdecb5cf23532981f2b9` (version remains 0.2.3.44).
- Implementation branch: `togpt60lunazzc/pwa-impl-20261124`.
- Product changes: `internal/m8/console_pwa.go`, `internal/m8/pwa-assets/`, Console/login integration, and exact routes in `cmd/workpulse/console_routes.go`.
- Formal OpenSpec change: `openspec/changes/pwa-console-entry/`.

## Requirement matrix

| Requirement | Implementation and evidence | Result |
|---|---|---|
| PWA-001 stable manifest and canonical entry | Fixed `/console/` manifest `id`, `start_url`, `scope`, standalone display; protected exact `/console/` route reuses existing principal auth; legacy `/console` remains; unknown path route sweep checked. | Implemented; Go route test included in final Go gate. |
| PWA-002 icons and install guidance | Deterministic stdlib generator creates 192 any, 512 any, 512 maskable and 180 Apple touch icons. Android prompt, menu fallback, iOS Safari instructions, standalone suppression. Brand art is a DW text mark on a solid blue field; **brand image pending owner approval**. | Implemented; real device installation remains manual. |
| PWA-003 exact public cache and identity cleanup | Hashed exact asset allowlist only; fetch uses omitted credentials, no-store and redirect error; verifies status/type/hash and rejects cookie variance. API, HTML, login/logout, SSE, writes and query variants remain network-only. Logout and successful user entry request purge; browser canary audits CacheStorage for previous-user residue. | Implemented; Chromium canary and mutation knives; WebKit blocked. |
| PWA-004 offline behavior | Only rejected `/console/` navigation receives the generic public offline page. HTTP errors remain responses; API/SSE/write requests are not cached or queued/replayed. | Implemented; Chromium canary and mutation knife. |
| PWA-005 controlled update | Install does not skip waiting or claim clients; user confirmation and all-window safe checks precede activation; checks are throttled to 15 minutes and reload guarded per asset version. | Implemented; Chromium two-window/draft canary. |
| PWA-006 retirement/rollback | Fixed `/console/pwa/retire-sw.js` endpoint serves the self-scoped retirement worker; it clears only its cache prefix and unregisters without DB action or forced reload. | Implemented; Go and Chromium contract checks. Deployment routing still requires release operations. |
| PWA-007 auth and CSP | Reuses existing auth flow; no credential storage. PWA CSP limits manifest/worker to same origin; public resources and login pages are no-store where applicable. | Implemented; Go response-header/auth tests. |

## Gates

| Gate | Command / evidence | Result |
|---|---|---|
| OpenSpec strict | `openspec validate --all --strict --no-interactive` | See `evidence/openspec-final.log`; 61 passed, 0 failed. |
| Go | `HUB_TEST_PG_STRICT=1 TMPDIR=/tmp/pwa-tmp go test -json ./internal/m8 ./cmd/workpulse -count=1 -p 1 -timeout 90m` | rc=0. `internal/m8`: 1689 PASS, 0 FAIL, 45 SKIP, 320.367s. `cmd/workpulse`: 296 PASS, 0 FAIL, 9 SKIP, 226.142s. Counts are test events, excluding package summary events. |
| Existing version baseline | `TMPDIR=/tmp/pwa-tmp go test -json ./internal/version -count=1 -p 1` | rc=1 only on unchanged `TestR60ReleasePins`: `0.2.3.40 r60 integration requires root/Go/helper pins; 0.2.3.39 r59 is the prior release`. Four other tests passed. This is the pre-existing version-pin red explicitly treated as baseline; no version file changed. |
| PWA Chromium | `node view-service/console-pwa-regression.js` with Playwright Chromium, viewport 393×852 | rc=0, 25 assertions PASS. Includes manifest, install cues, exact cache content and hashes, A/B canary cleanup, network-only behavior, offline/error behavior, two-window update safety. |
| PWA WebKit | Tried locked Playwright 1.56.1/WebKit 26.0 build 2215 and, per group direction, user-level `npx playwright install webkit` (Playwright 1.65.1/WebKit 27.2 build 2388). | 27.2 downloaded successfully, but host validation and both direct launches report missing system libraries before any PWA assertion. No sudo or system package installation was used. Per group ruling, coder56 is the replacement runner and will run all PWA WebKit cases as part of independent review. See `evidence/WEBKIT-ENVIRONMENT.txt` and compressed raw logs. |
| Full browser runner | `PLAYWRIGHT_BROWSERS_PATH=/tmp/pwa-browser-pinned NODE_PATH=/tmp/r64a-browser-env/node_modules python3 tools/run-browser-regressions.py --receipt ...` | rc=3 `ENVIRONMENT_UNAVAILABLE: PWA WebKit launch probe failed`; the locked Chromium probe passed and the required WebKit probe listed missing libraries before suites ran. This is not a full-browser pass. Post-install receipt/log are `evidence/browser-full-after-npx.*`; the original pre-install run is also retained. |
| iOS / Android physical-device acceptance | Manual install, cold start and authenticated flows | SKIP pending owner device acceptance: `PWA-S002-iOS-Safari-AddToHomeScreen-ColdStart`, `PWA-S002-Android-Chrome-Install-ColdStart`, `PWA-S007-iOS-LoginLogoutSessionRevocation`, `PWA-S007-Android-LoginLogoutSessionRevocation`. |

## Mutation knives

Eight registered mutations each fail at a product/business assertion with rc=2; restored baseline passes with rc=0. Exact run output is `evidence/pwa-mutations-final.log.gz`.

| Mutation | Business assertion that failed | Observed |
|---|---|---|
| `cache-authenticated-response` | Authenticated API response never enters CacheStorage. | Mutant rc=2; restored baseline rc=0. |
| `manifest-set-cookie` | Manifest is public and has no Set-Cookie. | Mutant rc=2; restored baseline rc=0. |
| `logout-no-clear` | Logout purge is acknowledged and previous-user canary is absent. | Mutant rc=2; restored baseline rc=0. |
| `no-hash-check` | Every cached asset matches pinned SHA256. | Mutant rc=2; restored baseline rc=0. |
| `query-cache-key` | Cache contains exact public paths without query. | Mutant rc=2; restored baseline rc=0. |
| `offline-http-error` | HTTP navigation errors never become cached offline success. | Mutant rc=2; restored baseline rc=0. |
| `install-skip-waiting` | Worker activation remains confirmation-only. | Mutant rc=2; restored baseline rc=0. |
| `scope-widen` | Worker scope stays exact. | Mutant rc=2; restored baseline rc=0. |

## Generated icon provenance

Generation command: `python3 internal/m8/generate_pwa_icons.py` (Python standard library only). The script embeds no personal identity or remote asset dependency. Sizes and SHA256 values are recorded in `evidence/icon-generation.json`. The generated DW wordmark is a temporary traceable visual; final brand approval is pending.

## Outstanding acceptance

The group ruled that WebKit cannot run on this host and assigned coder56 to run all PWA WebKit cases as part of review; the previous offer for the group machine to run them is withdrawn. Local WebKit remains a named environment SKIP with the original missing-library output recorded. The required two-engine/full-browser gate remains incomplete until coder56 supplies the supplementary result. Physical iOS/Android acceptance is also pending. The product version was not bumped; no database migration was added.
