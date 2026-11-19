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
