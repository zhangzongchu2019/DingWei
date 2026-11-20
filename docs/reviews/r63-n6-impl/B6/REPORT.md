# N-6 B-6 implementation checkpoint

## Anchors

- Product changes: `06d249057cd87d04bc792ef5090be0bade81ed57` (first-event freeze, mismatch rejection and counter) and `159a94063373c8a7f082ba9978360f62d1681a76` (route job takes identity from the frozen turn; `internal/m8/amr.go` only). Final source anchor: `159a94063373c8a7f082ba9978360f62d1681a76`.
- Permanent tests: `70295fea79221bfe437cdc9277d2513192c2e157` (`internal/m8/n6_b6_partial_turn_identity_test.go` only; separate test commit).
- Probe source: coder56 review branch `review/coder56solzzc/r63-n6-a-review-20261119`, tip `4844bb1bcbdf097ebb1a5ea540a209041368954a`, file `docs/reviews/r63-n6-b5-pre-review-20261120/evidence/PROBE-partial-turn-before-queue_test.go.txt`. The permanent cross-identity test preserves its route/History business assertions and adds explicit turn disposition, no-notice, and fresh-B routing checks. SHA-256 of the review probe is in `evidence/review-probe.sha256`.

## Behavior

The first admitted authenticated session event stores its stable `sourceAgentID` on `amrTurn`. If a later event with the same key/session/delivery/turn comes from a different stable Agent ID, AMR removes and seals the old partial turn, rejects the event, increments `eventsRejected`, `failed`, and `partialTurnIdentityRejected`, emits one `partial_turn_identity_mismatch` log containing the cumulative rejected count, and does not queue or route the old text. A later fresh turn from replacement B still routes with B's stable ID. Reconnection with the same stable ID continues the existing partial turn.

## Targeted verification

Go 1.22.2, `HUB_TEST_PG_STRICT=1`, `-p 1`:

```text
PATH=/tmp/lockvenv/bin:/usr/local/bin:/usr/bin:/bin GOTOOLCHAIN=local HUB_TEST_PG_STRICT=1 go test -json ./internal/m8 -run '^(TestReviewN6AMRTurnPinsIdentityBeforeTerminalACK|TestN6B6)' -count=1 -p 1 -timeout 10m
```

Restored source rc=0. Four leaf/subtest cases passed: both B-5 ACK/projection windows, cross-identity partial turn rejection plus fresh B route, and same-AgentID reconnect. There were 0 failures and 0 skips. Raw JSONL: `evidence/b5-b6-targeted-green.jsonl`.

The required identity-freeze mutation was business-red: rc=1, the permanent cross-identity test failed because replacement B History got 1 failure notice where it must get 0. Raw JSONL is `evidence/identity-freeze-removed-red.jsonl`; exact mutation diff and description are `evidence/identity-freeze-removed.diff` and `evidence/mutation-description.txt`. The implementation file was restored byte-for-byte (`cmp` returned 0). The same targeted command passed after restoration.

## Full repository route inventory

`../../r63-n6-b5/BACKGROUND-ROUTE-IDENTITY.md` has the B-5 full ingress list extended with the required cross-event accumulation and identity-freeze column. AMR is the only authenticated Agent-origin path in the inventory that accumulates a multi-event turn before background routing; the other rows identify request-time or durable-record freeze points, or why Agent source identity does not apply.

## Full author gates

The requested full author gates ran serially once at documentation/gate anchor `71bda1f3c45b685822e55cca23fe2b4832dd6f4a` (tree `8b7a5fdf9ad55e44eac0f48df689067a713ae137`), whose product source is the B-6 anchor `159a94063373c8a7f082ba9978360f62d1681a76`. No product or test source changed during these gates. Raw output, JSONL, receipts, UTC start/end stamps, and SHA-256 sums are in `evidence/author-gates/`.

| Gate | Result |
| --- | --- |
| `./build.sh --test-only` | rc 0; 545 s (08:40:15Z–08:49:20Z); `BUILD_TESTS_OK helper_profiles=2 python=27 shell=2`, inventory 97. |
| `HUB_TEST_PG_STRICT=1 go test -json ./internal/store -count=3 -p 1 -timeout 90m` | rc 0; 299 s; 2,050 PASS, 15 SKIP, 0 FAIL. |
| `HUB_TEST_PG_STRICT=1 go test -json ./internal/store/... -count=3 -p 1 -timeout 90m` | rc 0; 517 s; store 2,050 PASS/15 SKIP, migrate 139 PASS, pgtest 205 PASS; total 2,394 PASS, 15 SKIP, 0 FAIL. |
| `HUB_TEST_PG_STRICT=1 go test -json ./cmd/workpulse -count=1 -p 1 -timeout 90m` | rc 0; 243 s; 284 PASS, 7 SKIP, 0 FAIL. |
| m8 Z-3 rounds 1–5, each separately: `HUB_TEST_PG_STRICT=1 go test -json ./internal/m8 -count=1 -p 1 -timeout 90m` | Rounds 1, 2, 4, 5 rc 0, each 1,664 PASS / 45 SKIP / 0 FAIL. Round 3 rc 1, 1,662 PASS / 45 SKIP and one leaf failure plus its package failure event: only `TestSessionNameReconnectKeepsNameAndReleaseReuses`, with output `hub_test.go:3505: interrupted (9)`. No got/want assertion appeared. The test and interruption line match the already documented Z-3 interrupted cell (`docs/reviews/r61-integration-stage2-n3/evidence/z3-admissibility-audit.json`, including prior baseline target runs); the unchanged three-cell allowance was not expanded. Thus this is four fully green rounds and one allowed interrupted-only round, not five rc-zero rounds. |
| Full browser runner: `python3 tools/run-browser-regressions.py --receipt …` | rc 0; 1,029 s (09:34:24Z–09:51:33Z); 56/56 suites rc 0, aggregate_rc 0. The existing T-166 diagnostic appeared in `renderer_c2`; it did not fail a suite. Receipt records the exercised suite results; raw runner log and receipt are retained. |

All store, migrate, pgtest, workpulse, and m8 SKIP counts and event records are preserved in their raw JSONL; no skips were inferred or omitted. Browser receipt SHA and every other retained gate file are listed in `evidence/author-gates/SHA256SUMS`.
