# S-PWA-IMPL REWORK-1

## Scope and source

- Base product anchor: `2a0e2e0b0114314d4dce1fd34fd42b7110daabe4`; prior author tip: `319c6175fd9f2245c3b8989017599bf3d8ca43bd`.
- Review anchor: `review/coder56solzzc/pwa-impl-review-20261124@f8122504f705b317f38daae50305841119db6838`.
- This is an append-only continuation on `togpt60lunazzc/pwa-impl-20261124`. No deployment, main push, or online helper change.
- O1 is recorded as a WebKit compatibility boundary per the group ruling; PWA-S006's WebKit cell is “engine boundary, recheck at real-device acceptance”.

## Findings and red/green evidence

| Finding | Review red before repair | Repair and green after repair |
|---|---|---|
| R1 legacy `/console` cleanup | Review REPLAY: synthetic A→B login followed by real Console logout left B canary in CacheStorage in both Chromium and WebKit; `actual Console logout hook purges B canary` failed. | Added exact same-origin `/console` source exception while retaining `/console/` paths, origin check, and `/console/` worker scope. The standard PWA regression now visits `/console` without slash, verifies purge acknowledgement and canary removal, then invokes the real logout button with a new canary. Also ran the review's real Go handler/HTTP probe: 9 PASS, 0 FAIL (Chromium). Mutating the legacy alias back to reject returned rc=2 at the legacy-source assertion. |
| R2 renderer iframe safety | Review REPLAY: dirty renderer draft rejected activation; clearing it still rejected activation; closing the iframe allowed activation. | Parent scans every descendant same-origin frame, form/contenteditable state, pending fetch/XHR/beacon, and fails closed for inaccessible/unready frames. Worker asks top-level clients only because those clients recursively aggregate their nested frames; other top-level windows still must confirm. Real Go Console + actual renderer probe: 9 PASS, 0 FAIL (Chromium), including dirty reject, clear then activate, and close then activate. Standalone PWA browser test includes draft, pending-write, dirty activation and clean activation checks. Removing frame aggregation returned rc=2 at `dirty child renderer frame blocks update safety`. |
| R3 body-grid compression | Review REPLAY measured (height 900): Chromium 1280 `900→591.140625`, 393 `900→311`; WebKit 1280 `900→607.640625`, 393 `900→309.328125`. | PWA controls now live in a fixed-position wrapper, outside body grid flow. Production Go Console layout test measured main height 900 at widths 1280 and 393 for auto help, short (5-line) history, long (160-line) history, and install/update buttons: 6/6 pass. The same 6/6 pass in a temporary worktree with only renderer hotfix blob `b180987efb7cb1d3ec747b372ff6f374e724950c335033b77949b9c4361e6e58` applied; no merge commit was made. |
| R4 legacy fixtures | Review REPLAY: `console_mobile` failed at `fmt.Fprintf(w, \`` before its 38 assertions ran; `console_temp_groups_offstate` had PWA route 404 console errors. | Login response is again emitted through the fixture-compatible `fmt.Fprintf(w, \`` template, with PWA metadata retained. Offstate fixture serves the public PWA manifest, worker, client and asset routes and still records all console errors. `console_mobile`: 38 PASS, 0 FAIL; `console_temp_groups_offstate`: rc=0, zero Console errors and zero temp-group requests. |
| R5 runner WebKit leg | Review REPLAY found one Chromium-only `console_pwa` suite and no `--webkit` dispatch; a WebKit business red could not affect aggregate status. | Runner now registers separate `console_pwa_chromium` and `console_pwa_webkit` legs plus the Chromium production-layout suite. The runner routing selftest proves all-green→rc0, only-WebKit business red→aggregate rc2, and WebKit unavailable→rc3. Local WebKit PWA execution returns rc=3 before assertions with named missing libraries; this is an environment SKIP, not a business pass. Coder56 is assigned the real WebKit PWA run. Full runner result is recorded below after execution. |

## O1 boundary

Design and spec now state that WebKit may lose another application's cache response after retired-worker unregister even when the retired worker makes no `caches.delete` call. This is recorded as an engine compatibility boundary, non-blocking for this change. PWA-S006 WebKit is marked “engine boundary, recheck at real-device acceptance”; no claim is made that Playwright substitutes for device acceptance.

## Gates

| Gate | Result |
|---|---|
| PWA Chromium contract | 35 assertions PASS, 0 FAIL; log `evidence/rework-1/pwa-chromium.txt`. |
| Real Go handler + login/logout + renderer probe | 9 PASS, 0 FAIL; raw output `evidence/rework-1/real-console-chromium.txt`. |
| PWA layout, PWA only | 6/6 PASS, main=viewport=900 at 1280 and 393. |
| PWA layout + temporary composer hotfix | 6/6 PASS, main=viewport=900 at 1280 and 393. |
| console_mobile | 38 PASS, 0 FAIL. |
| console_temp_groups_offstate | rc=0; no console errors, zero temp-group requests. |
| PWA WebKit local leg | rc=3 environment unavailable before assertions; exact missing libraries in `evidence/rework-1/webkit-skip.txt`. |
| PWA-only-WebKit-red runner selftest | rc=0; simulated WebKit business rc=2 makes aggregate rc=2, restore yields rc=0; unavailable yields rc=3. |
| `internal/m8` PG strict | rc=0; 1690 PASS, 0 FAIL, 45 SKIP; exact named conditions in `evidence/rework-1/GO-SKIPS.md`; raw JSONL retained. |
| `cmd/workpulse` PG strict | rc=0; 297 PASS, 0 FAIL, 9 SKIP; exact named conditions in `evidence/rework-1/GO-SKIPS.md`; raw JSONL retained. |
| Full browser runner | 64 suites: 62 rc=0, two WebKit PWA legs rc=3 (missing host libraries), aggregate rc=3 per required environment-unavailable convention; no business suite returned nonzero. Receipt and full output retained. |
| OpenSpec strict | rc=0; 61 passed, 0 failed. |

Full original mutation matrix, final Go/browser/OpenSpec gates, SHA256SUMS, tip/tree, and `ls-remote` are appended after execution.

## REWORK-1 final evidence

### R1–R5 repair matrix

| Finding | Before (review anchor `f8122504`) | After (this worktree) |
|---|---|---|
| R1 legacy `/console` cleanup | `REPLAY.md`: same-origin purge from the exact legacy path was rejected; A→B canary remained in both browser engines. | Production Go Console/login + real HTTP/frame probe: 9/9 Chromium assertions, including A→B login purge, real logout purge, and legacy path. Full runner `console_pwa_chromium` rc=0. `legacy-source-reject` knife rc=2 on the source-alias business assertion. |
| R2 renderer iframe safety | `REPLAY.md`: dirty frame rejected update, clearing the draft still rejected it, and closing the frame restored update; real renderer changes were not aggregated. | Production Console + actual renderer iframe: draft blocks, clearing permits activation, closing permits activation; 9/9 Chromium assertions. `ignore-child-frames` knife rc=2 at “dirty child renderer frame blocks update safety”. Pending write in child frame also blocks. |
| R3 body-grid compression | `REPLAY.md` at 900px height: main was 591.14/607.64px at 1280px and 311/309.328px at 393px in Chromium/WebKit. | Fixed-position controls; main=900px at widths 1280 and 393 for help, 5/160-line history, and install/update buttons (6/6). Repeated with only renderer hotfix blob `b180987efb7cb1d3ec747b372ff6f374e724950c335033b77949b9c4361e6e58` in temporary worktree: 6/6. No hotfix merge committed. |
| R4 old fixtures | `REPLAY.md`: console_mobile extraction failed before 38 checks; offstate fixture had missing PWA route and Console 404 errors. | Restored literal `fmt.Fprintf(w, \`` fixture shape; console_mobile 38 PASS/0 FAIL. Offstate fixture serves PWA public routes; full runner confirms rc=0, no temp-group requests and no Console errors. |
| R5 WebKit runner leg | `REPLAY.md`: runner had only Chromium and did not dispatch a WebKit PWA leg. | Registered `console_pwa_chromium`, `console_pwa_webkit`, real Console Chromium/WebKit, and layout. Routing selftest rc=0 proves all green→0, WebKit business red→aggregate 2, and WebKit unavailable→3. Local Chromium PWA is 35/35; WebKit execution is a named rc=3 environment SKIP, not a pass; coder56 is assigned the supplementary WebKit run. |

### Mutation matrix

The unmutated PWA Chromium contract is 35 assertions PASS/0 FAIL. Each of these isolated mutations returned rc=2 on its intended business assertion; restoring the source returned the unmutated contract to 35/35:

| Mutation | Business assertion that went red |
|---|---|
| `cache-authenticated-response` | authenticated API response must never enter CacheStorage |
| `manifest-set-cookie` | manifest response must be public without Set-Cookie |
| `logout-no-clear` | real logout from legacy `/console` leaves no previous-user canary or private route |
| `no-hash-check` | all cached static resources match pinned SHA256 |
| `query-cache-key` | cache contains only exact public asset paths without query |
| `offline-http-error` | HTTP navigation error must not show cached offline success |
| `install-skip-waiting` | worker activation is confirmation-only |
| `scope-widen` | worker exact scope |
| `legacy-source-reject` | worker accepts the exact legacy `/console` alias and `/console/` paths, retaining origin validation |
| `ignore-child-frames` | dirty child renderer frame draft blocks update safety |

Runner routing/environment selftests both passed (rc=0). WebKit's exact launch output, including missing host libraries, is in `webkit-skip.txt` and `real-console-webkit-skip.txt`. S-PWA-S006 records the WebKit retired-worker side-app cache response loss as an engine compatibility boundary; its WebKit cell is “引擎边界，真机验收时复核” and is non-blocking under O1.

### Final local gates

- `TMPDIR=<short /tmp path> HUB_TEST_PG_STRICT=1 go test -json ./internal/m8 -count=1 -p 1 -timeout 90m`: rc=0, 1690 PASS, 45 SKIP, 0 FAIL; 4m50s. Skip names and each recorded condition are in `GO-SKIPS.md`.
- `TMPDIR=<short /tmp path> HUB_TEST_PG_STRICT=1 go test -json ./cmd/workpulse -count=1 -p 1 -timeout 90m`: rc=0, 297 PASS, 9 SKIP, 0 FAIL; 3m42s. Skip names and each recorded condition are in `GO-SKIPS.md`.
- `npm exec --offline --yes --package=@fission-ai/openspec@1.16.0 -- openspec validate --all --strict`: rc=0, 61 passed/0 failed.
- `python3 tools/run-browser-regressions.py --receipt evidence/rework-1/browser-full.receipt`: 64 suites; 62 rc=0, `console_pwa_webkit` and `console_pwa_real_webkit` rc=3, aggregate rc=3. This is the required WebKit-unavailable result; all Chromium PWA, real Console, layout, console_mobile, offstate, and other registered browser suites returned rc=0. The receipt records the actual test HEAD `319c6175fd9f2245c3b8989017599bf3d8ca43bd`; the working tree carried the REWORK-1 changes later committed below. Full raw output and receipt are preserved.
- Physical-device SKIPs remain pending owner acceptance: `PWA-S002-iOS-Safari-AddToHomeScreen-ColdStart`, `PWA-S002-Android-Chrome-Install-ColdStart`, `PWA-S007-iOS-LoginLogoutSessionRevocation`, `PWA-S007-Android-LoginLogoutSessionRevocation`.

## Final coordinates

Product implementation commit: `5052691452fb482d5c05288d21857398d6321715` (tree `5d9f31a06694a336bf7d565c9da97e884f7830b0`). Test-only commit: `8438344b54e7ac13f49e07ecc9f0dfe49966c20e` (tree `078b9fc3d6b4f8e3d54491f32bb44343d479e188`). The full browser receipt is deliberately retained with its original recorded HEAD; it ran against that HEAD plus the REWORK-1 working-tree changes that are now in these commits.

Evidence checkpoint `f82eefaf8b40f2d9c7ea4dbb83c5fff152896007` (tree `4288f285765c62ad72e6bb2d7f3655ba97559fc9`) was pushed and verified. Its exact `ls-remote` line was `f82eefaf8b40f2d9c7ea4dbb83c5fff152896007\trefs/heads/togpt60lunazzc/pwa-impl-20261124`. This final receipt note is a docs-only append on that checkpoint; the current final tip/tree and its `ls-remote` line are in the handoff message.

send.py helper receipt for the handoff: `{"request_id": "99b5826f0abe4bf7a2e6d6b13de73e07", "source_message_id": "e2f0ee069a864c60928726d7c7a3f296", "to": "opus50tc2k.zzc", "phase": "local_queued", "accepted_by": "local_helper", "outcome": "accepted", "reason": "", "retryable": false, "status_ref": "99b5826f0abe4bf7a2e6d6b13de73e07", "attempts": 0}`. The helper accepted it into its local queue; that receipt is not a Hub delivery confirmation.
