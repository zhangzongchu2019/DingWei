# N-6 REWORK B-5 implementation and author gates

## Implementation

Product implementation anchor: `866d4c5ae909baa5c51af6058ee07f074690689c`.

`handleSessionEventEnvelopeContext` now captures the authenticated connection's stable `metricsAgentID` when it queues AMR work. `amrRouteJob` carries that identity across the worker boundary; the worker attaches it to its route context. `routeToSession` accepts the captured identity only when the original key and session address match. It performs no endpoint lookup and leaves the B-4 same-name re-anchor guard intact.

The checkpoint probe is now permanent as `TestReviewN6AMRTurnPinsIdentityBeforeTerminalACK` in `internal/m8/n6_b5_amr_identity_ingress_test.go`. It preserves both reconstruction timings: replacement after enqueue and before terminal ACK, and replacement after notice creation but before history projection. Both subtests pass by default. A temporary ingress mutation that queued no identity failed both with `N6_B_AMR_ROOT_IDENTITY_LOST`; restoring the authenticated identity returned both to green. The red and restored-green JSONL are retained in `/tmp/n6-b5/` for this run; the permanent test and its run output are checked in here.

`BACKGROUND-ROUTE-IDENTITY.md` records the repository-wide producer audit, including Agent-authored WS/IPC, AMR, outbound recovery, sub-agent routes, console and Hub-authored notices, Feishu, view input, admin control, file relay, and MCP. It records each identity source or why Agent identity does not apply. No other authenticated Agent-origin path was found that creates a background context and then routes; no B-4 behavior was relaxed.

Commit separation: implementation `866d4c5a`; regression test `f1aedbc8`; route audit `1bd78f40`.

## Author gates at `1bd78f40c3609d159004e5af88a1788e614118c8`

| Gate | Result |
| --- | --- |
| Canonical `./build.sh --test-only` | PASS, rc 0, 533.536s. Used isolated Python 3.12 venv installed from `requirements-runtime.lock`; inventory 97, two helper profiles, Python 27 and shell 2. The initial attempt with system Python lacked locked `websockets`/`pexpect` dependencies and was not counted as the gate result. |
| `HUB_TEST_PG_STRICT=1 go test -json ./internal/store -count=3 -p 1 -timeout 90m` | PASS, rc 0; 2,049 pass, 15 skip, 0 fail. |
| `HUB_TEST_PG_STRICT=1 go test -json ./internal/store/... -count=3 -p 1 -timeout 90m` | PASS, rc 0; store/migrate/pgtest packages, 2,391 pass, 15 skip, 0 fail. The five existing migration/history skips repeated three times. |
| `HUB_TEST_PG_STRICT=1 go test -json ./cmd/workpulse -count=1 -p 1 -timeout 90m` | PASS, rc 0; 282 pass, 8 skip, 0 fail. |
| m8 fresh Z-3 rounds 1–5, each separate `go test -json ./internal/m8 -count=1 -p 1 -timeout 90m` | Rounds 1–4 PASS, rc 0, each 1,660 pass / 45 skip / 0 fail. Round 5 rc 1 with one out-of-list failure: `TestViewMentionRoute/a_peer_without_delivery_ack_v1_is_not_sent_to`, assertion `view_mention_route_test.go:420: 回执=[]`; parent test also failed. Its output included lease release `interrupted (9)`. This test is not in the unchanged Z-3 allowance, so the five-round Z-3 gate is **not green**. The failure was retained, not suppressed or reclassified. |
| m8 diagnostic round 6 | PASS, rc 0; 1,660 pass / 45 skip / 0 fail. |
| `TestViewMentionRoute/a_peer_without_delivery_ack_v1_is_not_sent_to -count=10` diagnostic | PASS, all 50 subtest executions passed. This does not replace the round-05 full-package result. |
| Full browser runner | PASS, rc 0, 56/56 suites, 1028.170s; receipt names source commit `1bd78f40`. The runner emitted the existing T-166 known-defect diagnostic in renderer C2; all suite results and aggregate rc are in the receipt. |

Disk check before browser gate: `/tmp` on overlay, 443G total, 366G used, 60G available (87%).

All raw gate logs, receipts, six independent m8 JSONL runs, target diagnostic, timestamps, and SHA-256 manifests are in `evidence/`. The unchanged Z-3 allowed list was not expanded. Because round 05 has an out-of-list failure, this report records the work and evidence but does not claim all author gates green or freeze the candidate.

## Follow-up diagnosis (append-only)

The failed assertion's response was temporarily expanded to include HTTP status and body. In a 20-repeat run of the complete `TestViewMentionRoute`, two executions returned `404 session unavailable` with no mention receipts; the other executions passed. A second 20-repeat run with temporary logging at the view-input route boundary passed all executions and did not reproduce the underlying route error. This narrows the symptom to intermittent session resolution before mention routing; it does not establish a cause or justify changing the Z-3 allowlist. Both temporary source edits were restored, and the worktree is clean. The two diagnostic JSONL files are archived in `evidence/m8/` with the refreshed SHA manifest.
