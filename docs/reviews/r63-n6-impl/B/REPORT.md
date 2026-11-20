# N-6 Slice B implementation report

**Branch:** `togpt60lunazzc/r63-n6-impl`  
**Base:** accepted Slice A `d71478a94` (lineage includes migration 0078; 0078 remains reserved for N-6)  
**Slice B product commits:** `c24c99291`, `d317a7a2b`, `4750f9aa8`  
**Separate test commits:** `b6c0ac32c`, `910807134`  
**Scope:** View failure-notice event/history projection, bounded History retry and gap alert, modal close/deduplication across refresh.

## Implementation

- Migration `0079_hub_failure_notice_view_projection.sql` adds a separate projection-state table. It backfills existing N-6 notice IDs idempotently and does not alter accepted migration 0078.
- The View projector claims bounded batches with a lease, writes History using stable-ID `AppendIdempotent`, and only then publishes the live event. Append/identity/disabled failures leave the outbox retryable with bounded backoff and a fixed `n6_history_projection_gap error_class=...` log; no body, owner, delivery ID, or credentials are logged.
- The History append context is bounded to 10 seconds against a 30-second lease. If a process stops after the History commit and before outbox completion, the retry returns the existing History cursor rather than writing a duplicate.
- The renderer places the fixed notice in the Activity dock and presents a non-modal alert dialog. Close button and Escape persist dismissal by owner + session + notice ID; repeated live events, History replay after refresh, and other tabs consult/synchronize the same dismissal key.
- Migration 0079 initially used `ALTER TABLE ... ADD COLUMN`. The required store ledger-recovery test exposed duplicate-column errors on an existing outbox. That approach was replaced by the isolated table above. The initial full store run was rc=1 with the same deterministic failure in all three repetitions; `evidence/migration-ledger-duplicate-column-repro.log` preserves the exact pre-fix migration reproduction. The corrected three-run store gate passes.

## Verification

All m8 runs below were **five separately invoked**, serial `go test -json ./internal/m8 -count=1 -p 1 -timeout 90m` commands with `HUB_TEST_PG_STRICT=1`; this is not one `-count=5` command. Full raw JSON logs are in `evidence/`.

| Gate | Result |
|---|---|
| `scripts/run-build-tests.sh`, locked helper venv and explicit integration Python | PASS, final rc=0; `BUILD_TESTS_OK helper_profiles=2 python=27 shell=2`; inventory=97 |
| `go test -json ./internal/store -count=3 -p 1 -timeout 90m`, PG strict | PASS, rc=0; 260.742s; 0 failed tests; 15 skip events; 0 `interrupted (9)` |
| m8 run 01 | PASS, rc=0; 266.942s; 1,651 PASS events; 45 SKIP events; no failed grid; 0 `interrupted (9)` |
| m8 run 02 | PASS, rc=0; 269.496s; 1,651 PASS events; 45 SKIP events; no failed grid; 0 `interrupted (9)` |
| m8 run 03 | PASS, rc=0; 259.953s; 1,651 PASS events; 45 SKIP events; no failed grid; 0 `interrupted (9)` |
| m8 run 04 | PASS, rc=0; 271.300s; 1,651 PASS events; 45 SKIP events; no failed grid; 0 `interrupted (9)` |
| m8 run 05 | PASS, rc=0; 263.363s; 1,651 PASS events; 45 SKIP events; no failed grid; 0 `interrupted (9)` |
| Full browser runner | PASS, 56/56 suites, `aggregate_rc=0`; includes renderer failure-dock suite 5/5. It ran at `910807134`; subsequent `4750f9aa8` changes only store migration/repository code, not renderer or browser fixtures. |
| Focused History retry test | PASS after migration correction: `TestN6FailureNoticeHistoryAppendRetryAndStableLiveEvent` |
| Focused renderer contract | PASS: `renderer-failure-dock-regression.js` 5/5; `test_renderer_iter2.py` 7/7 |
| OpenSpec 1.16 strict | PASS: `Change 'r62-n6-failure-notice' is valid`, rc=0 |

The 45 m8 skip-event identities/conditions are the frozen integration inventory at `docs/reviews/r62-integration/evidence/second-segment/SKIP-CONDITIONS.md`; the m8 JSON logs retain the exact per-run skip events. Store skip events are separately present in the store JSON log.

The browser runner emitted the existing T-166 known-defect diagnostic during `renderer_c2`; the registered suite itself returned rc=0 and the runner aggregate was 0. This is recorded as an existing diagnostic, not attributed to N-6.

## Mutation checks

Both mutations were applied only to temporary working copies, logs were retained, and tracked product files were restored byte-for-byte.

| Mutation | Result |
|---|---|
| Make `n6FailureNoticeDismissed` always return false | Expected red, rc=2: business assertions reported duplicate live notice after close and duplicate History notice after refresh. See `evidence/mutation-modal-dismiss.log`. |
| Replace projector `AppendIdempotent` with ordinary `Append` | Expected red, rc=1: retry after simulated crash failed at the unique `session_history_event.event_id` constraint. See `evidence/mutation-history-idempotency.log`. |

## Evidence integrity and limits

The initial failed store log is intentionally preserved alongside the corrected store log. `run-build-tests.log` likewise preserves the first failure caused by a stale renderer source-string assertion; `test_renderer_iter2.py` now asserts the notice-specific branch, and the final build log is green. Full browser coverage was run before the final store-only migration correction; renderer/test bytes were unchanged by that correction. No Hub deployment, main push, or release artifact was made.

## Slice A F1 rework: verified subagent sender route

The independent review found that `enqueueHubFailureNoticeTx` resolved only the envelope `From` endpoint. For child-agent deliveries, that address is not sufficient to recover the verified root/node route, so the delivery could become `dead` while no notice was queued. The fix is isolated from Slice B: it reads the persisted route associated with the source delivery, validates the complete root/node/generation/full-name/path binding, and stores that verified source identity in a dedicated route sidecar for the isolated notice queue. It does not infer a route by truncating a name or redirect to a current same-name endpoint. If a child sender has no valid persisted binding, resolution fails closed. Parent sender behavior is retained.

The product change and regression tests are separate append-only commits. The SQLite regression exercises the validated route through ACK v2 terminal failure, confirms the root/node identity is retained for notice delivery, checks duplicate ACK idempotency, and adds a same-name endpoint collision so a current endpoint cannot substitute for the persisted child identity. A mutation that removes the persisted-route lookup makes the regression red at the business assertion (`notice=0` while the source delivery is dead and its ingress route remains present).

F1-specific verification is recorded separately from the Slice B gates above; the Slice B m8 five-run results predate F1 and are not claimed as F1 verification.

| F1 gate | Result |
|---|---|
| `go test ./internal/store -count=1` | PASS, rc=0; 85.383s |
| `go test ./internal/store -run '^TestDeliveryACKV2SubAgentSenderNoticeRetainsVerifiedRoute$' -count=1 -v` | PASS; child root/node/generation and stable recipient route retained; duplicate ACK leaves exactly one notice and route |
| `go test ./internal/m8 -run '^TestN6FailureNoticeHistoryAppendRetryAndStableLiveEvent$' -count=1 -v` | PASS |
| F1 route-lookup mutation | Expected red, rc=1 at `child notice route missing`; delivery is dead with `session_unavailable`, notice count=0, persisted ingress route count=1 |
| Isolated `scripts/run-build-tests.sh` | PASS, rc=0; `BUILD_TESTS_OK helper_profiles=2 python=27 shell=2`; inventory=97 |

Raw logs: `evidence/f1-store-count1.log`, `evidence/f1-route-regression.log`, `evidence/f1-history-retry.log`, `evidence/f1-mutation-verified-route.log`, and `evidence/f1-run-build-tests.log`.


## N-6 c60 author-gate completion and m8 skip register

**Frozen product/source anchor:** `c60e0eaa5364e379350b679fb1526bc70e7e35e2`. The following evidence was collected against that exact source commit; this section is append-only.

### Author gates

| Gate | Result | Evidence |
|---|---|---|
| Full browser runner | PASS, rc=0, 56/56 suites; elapsed 901.640s | `/tmp/n6-m8-reruns/c60e0eaa-browser-full.receipt` (receipt generated 2026-11-20T05:18:38Z; `aggregate_rc=0`) |
| A-2 positive regression | PASS, rc=0; 5 pass, 0 fail, 0 skip; 3.454s | `TestN6RootSenderToChildTargetStillGetsNotice`; `/tmp/n6-m8-reruns/a2-green.jsonl` |
| B-3/B-4 positive regressions | PASS, rc=0; 4 pass, 0 fail, 0 skip; 2.840s | `TestN6ProjectorStartsAfterIdentityWiring`, `TestN6PendingRootNoticeKeepsOriginalIdentityAfterSameNameReenrollment`, `TestN6LegacyRootNoticeWithoutStableIdentityFailsClosed`, `TestRouteToSessionPersistsAuthenticatedSenderAgentID`; `/tmp/n6-m8-reruns/b3-b4-green.jsonl` |
| A-2 required-red mutation | EXPECTED RED, rc=1; 3 pass, 2 fail; business assertion `N6_ORIGIN_TARGET_MATRIX: source_child=false target_child=true notices=0 want=1` | `/tmp/n6-m8-reruns/a2-must-red.jsonl`; SHA-256 `6ab1f9b9416f324831219e6dc51dde3a945ba71f699eceb5bf15bd1ef6afc99c` |
| B-3 required-red mutation | EXPECTED RED, rc=1; 0 pass, 1 fail; `N6_PROJECTOR_STARTS_BEFORE_IDENTITY_WIRING` | `/tmp/n6-m8-reruns/b3-must-red.jsonl`; SHA-256 `6dc67afc9e1e87c01054b61efe3fa81f938b9f04a20eddcbbaf726d8e44e6257` |
| B-4 required-red mutation | EXPECTED RED, rc=1; 1 pass, 1 fail; `TestRouteToSessionPersistsAuthenticatedSenderAgentID` failed after mutation blanked authenticated `SourceAgentID` | `/tmp/n6-m8-reruns/b4-must-red.jsonl`; SHA-256 `dfde2abce4390a85316a42a83f7831b1ae1e2acd19676a1e0a72513761815f2f` |

All mutations were run in an isolated temporary worktree at c60 and the worktree was verified restored clean. No product source edits were made after c60. The five-round Z-3 decision relies on the original five serial full-package runs and the approved interrupted-only failure form; rounds 6 and 7 were also run serially and passed (rc=0 each), as extra retained evidence.

### Five-round m8 skip names and conditions

The following 45 unique tests were skipped once in each of the five original serial rounds (45 skip events per round). Conditions are listed per test.

## `internal/m8` (45 unique names)

| Test | Skip condition |
|---|---|
| `TestBlockerAcrossRealHTTPHelperIPCMCP` | Requires `DW_DESKTOP_INTEGRATION_PYTHON` to run the real helper IPC/MCP integration. |
| `TestChangeEvidenceConsoleBrowser` | Requires `CHANGEFLOW_PLAYWRIGHT` to point to the installed Playwright module. |
| `TestConsolePlatformPayloadDump` | Runs only when the browser payload-extraction gate sets `DW_CONSOLE_PLATFORM_PAYLOAD_OUT`. |
| `TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel` | Deliberate K13 deferral: case-record model is absent, so started state cannot yet be derived. No environment opt-in exists. |
| `TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread` | Requires `DW_ACK_V2_E2E_PYTHON` and the actual CLI/Hub acceptance fixture. |
| `TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist` | Requires `DW_ACK_V2_E2E_PYTHON` and the actual CLI/Hub acceptance fixture. |
| `TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread` | Requires `DW_ACK_V2_E2E_PYTHON` and the actual CLI/Hub acceptance fixture. |
| `TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist` | Requires `DW_ACK_V2_E2E_PYTHON` and the actual CLI/Hub acceptance fixture. |
| `TestDeliveryACKActualCLICancelAtomicBoundary/claude` | Requires `DW_ACK_V2_E2E_PYTHON` and the actual CLI/Hub acceptance fixture. |
| `TestDeliveryACKActualCLICancelAtomicBoundary/codex` | Requires `DW_ACK_V2_E2E_PYTHON` and the actual CLI/Hub acceptance fixture. |
| `TestDeliveryACKActualCLILateWireTerminal` | Requires `DW_ACK_V2_E2E_PYTHON` and the actual CLI/Hub acceptance fixture. |
| `TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude` | Requires `DW_ACK_V2_E2E_PYTHON` and the actual CLI/Hub acceptance fixture. |
| `TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex` | Requires `DW_ACK_V2_E2E_PYTHON` and the actual CLI/Hub acceptance fixture. |
| `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude` | Requires `DW_ACK_V2_E2E_PYTHON` and the actual CLI/Hub acceptance fixture. |
| `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit` | Requires `DW_ACK_V2_E2E_PYTHON` and the actual CLI/Hub acceptance fixture. |
| `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex` | Requires `DW_ACK_V2_E2E_PYTHON` and the actual CLI/Hub acceptance fixture. |
| `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected` | Requires `DW_ACK_V2_E2E_PYTHON` and the actual CLI/Hub acceptance fixture. |
| `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm` | Requires `DW_ACK_V2_E2E_PYTHON` and the actual CLI/Hub acceptance fixture. |
| `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected` | Requires `DW_ACK_V2_E2E_PYTHON` and the actual CLI/Hub acceptance fixture. |
| `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm` | Requires `DW_ACK_V2_E2E_PYTHON` and the actual CLI/Hub acceptance fixture. |
| `TestDesktopMCPRoundTripAcrossRealHub` | Requires `DW_DESKTOP_INTEGRATION_PYTHON` / the isolated desktop Hub round-trip gate. |
| `TestDeviceClaimAcrossActualClientAndHub` | Requires `DW_DESKTOP_INTEGRATION_PYTHON` / the isolated desktop Hub round-trip gate. |
| `TestDeviceClaimAcrossActualClientAndPostgres` | Requires `DW_DESKTOP_INTEGRATION_PYTHON` / the isolated desktop PostgreSQL enrollment gate. |
| `TestEnvelopeReadTimeoutEnvironmentChild` | Child-process-only test; exercised by parent `TestEnvelopeReadTimeoutDerivesFromEnvironment`, which sets `M8_TIMEOUT_CHILD=1`. |
| `TestFailureNoticeDriverTurnEndToEnd` | Requires `DW_FAILURE_NOTICE_PYTHON` to select the locked helper runtime. |
| `TestGroupReplyMCP` | Requires `DW_SPEC_E2E_PYTHON` for the locked helper runtime. |
| `TestHelper0232MixedVersionEndToEnd` | Requires pinned `DW_HELPER_E2E_RELEASE_COMMIT`, `DW_HELPER_E2E_FACTORY_COMMIT`, and `DW_HELPER_E2E_HUB_BINARY` for the immutable old-release compatibility fixture. |
| `TestHelperSelfUpdateEndToEnd/install_restart_confirm` | Requires immutable release pins and `DW_HELPER_E2E_PYTHON` (or `DW_SPEC_E2E_PYTHON`) plus the isolated self-update fixture. |
| `TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason` | Requires immutable release pins and `DW_HELPER_E2E_PYTHON` (or `DW_SPEC_E2E_PYTHON`) plus the isolated self-update fixture. |
| `TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory` | Requires immutable release pins and `DW_HELPER_E2E_PYTHON` (or `DW_SPEC_E2E_PYTHON`) plus the isolated self-update fixture. |
| `TestHostedBodySendAcrossRealHub` | Requires `DW_DESKTOP_INTEGRATION_PYTHON` for the isolated real-Hub sender fixture. |
| `TestHostedBodySendSameRequestIDAcrossCLIProcesses` | Requires `DW_DESKTOP_INTEGRATION_PYTHON` for the isolated multi-process sender fixture. |
| `TestLegacyIngressBurstKeepsFIFOAndCommittedACK` | Requires `DW_DESKTOP_INTEGRATION_PYTHON` for a real legacy helper process. |
| `TestLegacyIngressDefaultCycleLongBusinessKeepsPong` | Requires `DW_DESKTOP_INTEGRATION_PYTHON` for a real legacy helper process. |
| `TestLegacyIngressLimitedWirePongCompetition` | Requires `DW_DESKTOP_INTEGRATION_PYTHON` for a real legacy helper process. |
| `TestLegacyIngressReadPauseResumesWithoutDisconnect` | Requires `DW_DESKTOP_INTEGRATION_PYTHON` for a real legacy helper process. |
| `TestLegacyIngressSmallControlBlockedPhysicalWrite` | Requires `DW_DESKTOP_INTEGRATION_PYTHON` for a real legacy helper process. |
| `TestLegacyIngressSmallControlReadPause` | Requires `DW_DESKTOP_INTEGRATION_PYTHON` for a real legacy helper process. |
| `TestMuxProductHTTP1EightSeats` | Requires `MUX_PUPPETEER` to point to installed `puppeteer-core`. |
| `TestPilotQuestionAcrossRealHTTPHelperIPCMCP` | Requires `DW_DESKTOP_INTEGRATION_PYTHON` for the isolated loopback helper/MCP fixture. |
| `TestPilotTemplateAcrossRealHTTPHelperIPCMCP` | Requires `DW_DESKTOP_INTEGRATION_PYTHON` for the isolated loopback helper/MCP fixture. |
| `TestProjectContextAcrossRealHTTPHelperIPCMCP` | Requires `DW_DESKTOP_INTEGRATION_PYTHON` for the isolated loopback helper/MCP fixture. |
| `TestR60OutboundControlBackpressureRecoversWithSendStatus` | Requires `DW_DESKTOP_INTEGRATION_PYTHON` for the isolated helper IPC integration. |
| `TestSessionHistoryTwentyAgentPublishP99` | Opt-in performance gate; requires `DW_SESSION_HISTORY_PERF=1`. |
| `TestSpecMCPEndToEnd` | Requires `DW_SPEC_E2E_PYTHON` for actual helper/MCP subprocesses. |


## N-6 final handoff additions

### Round 05 Z-3 failure event evidence

Read from the original `m8-z3-round-05.jsonl`; the fail stream contains the named leaf test and package summary only:

```text
{"Test":"TestNewSessionNameNotifiesFeishuOnceAndReconnectFlappingStaySilent","Package":"github.com/zhangzongchu2019/dingwei/internal/m8"}
{"Test":null,"Package":"github.com/zhangzongchu2019/dingwei/internal/m8"}
```

The named leaf output contains `interrupted (9)` and no got/want assertion text:

```text
=== RUN   TestNewSessionNameNotifiesFeishuOnceAndReconnectFlappingStaySilent

2026/11/19 20:24:34 amr startup mode=route_all structured_failure_min_version=0.1.3.0

2026/11/19 20:24:34 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s

2026/11/19 20:24:34 session version warning key_id=FB-u1-20261120-7beb48b6 owner=u1 session=u1-home-48b6 version="" required=0.2.3.41: 未上报版本,要求 0.2.3.41

2026/11/19 20:24:34 session handshake timing key_id=FB-u1-20261120-7beb48b6 session=u1-home-48b6 total=1ms auth=0s accounts=0s owner=0s register=0s accept=0s conn_seq=0s onboard=0s register_lock=0s

{"conn_seq":1,"event":"session_end","last_worker_type":"unknown","limit":"none","peer_close_code":1000,"phase":"online","physical_write_active":false,"physical_write_reason":"none","pong_age_ms":"unknown","queue_bytes":0,"queue_items":0,"queue_peak_bytes":0,"queue_peak_items":0,"reader_age_ms":"unknown","reader_frame_bytes":0,"reader_frame_type":"unknown","reason":"peer_normal","session":"u1-home-48b6","utc":"2026-11-20T04:24:34.279004126Z","waiting_writers":0,"worker_age_ms":"unknown","write_age_ms":0,"write_budget_ms":5000,"write_bytes":4344}

    hub_test.go:3741: interrupted (9)

--- FAIL: TestNewSessionNameNotifiesFeishuOnceAndReconnectFlappingStaySilent (0.14s)

```

### Required-red mutations and restored-green reruns

Each mutation below was applied in an isolated temporary c60 worktree, produced the expected red result, was restored clean, and then its positive regression was rerun on c60 and passed.

| Area | Mutation red | Restored green |
|---|---|---|
| A-2 | rc=1; 3 pass, 2 fail; target matrix assertion `notices=0 want=1`; `/tmp/n6-m8-reruns/a2-must-red.jsonl` | rc=0; 5 pass, 0 fail, 0 skip; `/tmp/n6-m8-reruns/restored-green/a2.jsonl` |
| B-3 | rc=1; 0 pass, 1 fail; `N6_PROJECTOR_STARTS_BEFORE_IDENTITY_WIRING`; `/tmp/n6-m8-reruns/b3-must-red.jsonl` | rc=0; 4 pass, 0 fail, 0 skip across the B-3/B-4 positive set; `/tmp/n6-m8-reruns/restored-green/b3-b4.jsonl` |
| B-4 | rc=1; 1 pass, 1 fail; authenticated sender identity regression failed; `/tmp/n6-m8-reruns/b4-must-red.jsonl` | included in the same restored-green B-3/B-4 run above |

### Portable five-round m8 logs

The five original serial full-package run logs are committed as gzip files under `docs/reviews/r63-n6/evidence/m8-z3-c60e0eaa/`. Verify compressed artifact bytes with the adjacent `SHA256SUMS` using `sha256sum -c SHA256SUMS` from that directory.


## Z-3 adjudication and seven-round evidence (append-only)

The leader adjudicated the round-05 interrupted event as an existing flake, not an N-6 regression. The allowed Z-3 test is `TestNewSessionNameNotifiesFeishuOnceAndReconnectFlappingStaySilent`; its failing output is the SQLite `interrupted (9)` event at `hub_test.go:3741`, and that wait path is byte-identical between c60 and the pre-N-6 merge-base. The targeted samples are evidence of the same mechanism on both sides; their sample sizes do not support a claim that the candidate improves the failure probability.

| Targeted anchor | Source commit | Runs | Pass | Fail | rc | Elapsed | Failure form |
|---|---|---:|---:|---:|---:|---:|---|
| N-6 candidate | `c60e0eaa5364e379350b679fb1526bc70e7e35e2` | 30 | 30 | 0 | 0 | 22.604s | none |
| Corrected baseline | `444643076f5933c4657535f8b5f0e2511c16b4e4` | 30 | 28 | 2 | 1 | 20.915s | both failures are the same test at `hub_test.go:3741: interrupted (9)` |
| Earlier comparison anchor (valid same-mechanism evidence; not the corrected base) | `2937a5009e00a5eb0bdcdd913c00ceac72559edc` | 30 | 28 | 2 | 1 | 21.243s | same test; retained as supplemental evidence |

The 2937a500 result remains valid evidence that the mechanism occurs on a tree without the final N-6 change; it is not labeled as the corrected merge-base comparison. Raw JSONL and run metadata for all three targeted samples are alongside the round logs in `docs/reviews/r63-n6/evidence/m8-z3-c60e0eaa/`, covered by `SHA256SUMS`.

### Full-package rounds 1 through 7

Rounds 1–4 and 6–7 passed; round 5 had the one approved interrupted-only failure. The final decision is **6 green rounds out of 7, plus the allowed interrupted-only round; m8 gate PASS**. Rounds 6 and 7 each ran serially at c60 with PG strict, `-count=1 -p 1 -timeout 90m`, and returned rc=0, 1,657 pass events, 0 fail events, and 45 skip events. Round 6 elapsed 268.740s (2026-11-20T04:44:24.028990Z–04:48:52.769091Z); round 7 elapsed 266.602s (04:49:05.766260Z–04:53:32.368775Z). All seven full-package round JSONL files are committed as `.jsonl.gz` in the same evidence directory; every entry in the updated SHA256SUMS verifies.

### Host load and disk evidence

The round-05 output event carries timestamp `2026-11-20T04:24:34.279105296Z` (converted from its `-08:00` offset). Uptime was not captured directly for that round. Back-projecting from round 6's recorded start (`2026-11-20T04:44:24.028990Z`, uptime `2940763.13s`) gives an approximate round-05 event uptime of `2940763.13 - 1189.75 = 2939573.38s`; this is an estimate, not a direct sample. The historical `df -h /tmp` snapshot from the round-05 window was not retained. The available current sample, taken 2026-11-20T05:27Z, is `overlay 443G total, 365G used, 60G available, 86% used` mounted at `/`; it cannot establish the exact earlier disk state.


## Freeze review: full browser runner evidence

The full browser regression runner completed against source commit `c60e0eaa5364e379350b679fb1526bc70e7e35e2`: **rc=0**, **56/56 suites passed**, **0 failed suites**, **901.640s** elapsed. The runner logs explicit assertion counters in four suites: 131 + 87 + 17 + 220 = **455 explicitly counted assertions**; all four reported zero failures. The runner does not emit one aggregate assertion count across suites that report checks in different formats, so 455 is the sum of explicit `assertions=` counters only.

The raw runner log is `docs/reviews/r63-n6/evidence/m8-z3-c60e0eaa/browser-full-c60e0eaa.log`; SHA-256: `707bc1eb26c4d92f703fb6013f332ce822e9035ad34c74dfbff1b4f8b6b29548`. Its receipt is stored alongside it, and both files are included in `SHA256SUMS`.


## N-6 temporary-directory evidence archive completion

All top-level `.jsonl` files and the `.receipt` file present in `/tmp/n6-gates-c60e0eaa/` and `/tmp/n6-m8-reruns/` at archival time are now represented in `docs/reviews/r63-n6/evidence/m8-z3-c60e0eaa/` as compressed JSONL artifacts (the browser receipt remains uncompressed). This includes the store and cmd/workpulse gates, the five original rounds, rounds 6–7, the three targeted 30-run samples, focused green/red mutation logs, and the round-05 excerpt. SHA256SUMS covers all archived artifacts and verifies cleanly. Temporary worktree source files and fixture JSONL files inside old clone subdirectories are not part of the top-level N-6 run-output set.
