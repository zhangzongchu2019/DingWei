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

Full author gates are pending until this B-6 source/test/doc anchor is settled; they are to run once on the final B-6 anchor under the group's order.
