# S-UNKNOWN-IMPL REWORK-1

## Scope and disposition

Base reviewed: `b46f9a475850cf53f6c8f31f1f094dcc72ba6bb7`. This rework addresses F1 and F2 and the requested O1/O3/O4/O5 observations. SQLite remains on migration `0084`; no PG migration or helper change was made.

## F1 — newplat session projection

Added `RequireConsoleAgentWithSession` and routed unknown-delivery list, preview, commit, and operation-result handlers through it. In newplat mode the middleware authenticates using the N3 session cookie, resolves the authorized projection from that authenticated identity, synchronizes the projected user, and installs principal/session context before the handler runs. Request query parameters cannot choose the owner or session. Legacy mode delegates to the existing guard.

Permanent HTTP coverage exercises list, preview, and archive/retry commits in both legacy and newplat modes. The newplat test supplies forged owner, principal, key, and session query parameters and verifies the authenticated user's rows remain authoritative. The Qwen F1 probe is now a normal test. Mutation `K-F1-old-guard` restores the old newplat guard and goes red at `preview status=404`; the same test passes with the new projection in place (see `m8-strict.jsonl`).

## F2 — retry derivatives cannot be retry roots

The store rejects a retry source if it has a `retry_link` child marker or an `r52_retry_of` envelope marker. The HTTP preview and commit handlers also reject derivatives; commit repeats the check in the transaction to cover changes after preview. Permanent tests build A→B and verify B→C conflicts without creating C, a retry link, or an audit record. They also exercise the HTTP preview rejection and a derivative introduced between preview and commit.

`K-F2-store-guard` and `K-F2-http-guard` each disable only the corresponding guard and fail on business assertions; restored code passes in the full m8/store gates.

## Observation items

- **O1:** `archive_cutoff` now records the snapshot cutoff captured when the operation preview is built. `archived_at` and `updated_at` remain the commit time. Tests assert this distinction.
- **O3:** `TestUnknownDeliveryOperationsConcurrentArchiveCompeteForSameBatch` starts two commits against the same snapshot batch. It requires one commit, one conflict, one committed operation, and no duplicated archive audit. It passed 50 consecutive repetitions (`evidence/concurrent-archive-50.jsonl`, rc=0).
- **O4:** the browser regression collector reports its actual check total. `DELIVERY_STATUS_BROWSER_PASS checks=31` is emitted by the run; no expected-check count is hard-coded. The authoritative full runner receipt has 62/62 suites at rc=0.
- **O5:** list and preview share exact target eligibility. Empty target rows are archive-only: list reports `can_archive=true, can_retry=false`; retry preview rejects them. Legacy HTTP tests cover the parity.
- **O6:** no additional cleanup was needed. O2 remains outside this rework.

## Mutation knives

| Knife | Mutation | Expected business assertion | Evidence |
|---|---|---|---|
| F1 old guard | Restore newplat guard without projected session | Preview must not return 404 | `evidence/K-F1-old-guard.log` |
| F2 store | Remove store derivative check | Reject A→B→C with conflict | `evidence/K-F2-store-guard.log` |
| F2 HTTP | Remove HTTP derivative preview/commit checks | Reject derivative preview and commit race | `evidence/K-F2-http-guard.log` |
| retry reuses original ID | Force retry ID to source ID | Derived retry ID must be stable and distinct | `evidence/K-ID-reuse.log` |
| generic wording says Agent busy | Restore generic busy wording | Generic unknown copy must not claim Agent busy | `evidence/K-agent-busy-copy.log` |
| cross-owner visibility | Remove owner scoping defenses | Other owner's delivery must never appear | `evidence/K-cross-owner.log` |
| archived row counted | Remove archive exclusion from snapshot | Archived unknown row must not count | `evidence/K-archive-excluded.log` |

All seven rework mutations produced the expected business-level red and were restored before the author gates. The original delivery report also retains its 11 earlier mutation checks; these seven specifically cover the REWORK-1 requirements. Their logs are immutable evidence; none is a product change.

## Gates

| Gate | Result |
|---|---|
| `HUB_TEST_PG_STRICT=1 go test -json ./internal/m8 -count=1 -p 1 -timeout 90m` | rc=0; 1695 PASS, 45 SKIP |
| `HUB_TEST_PG_STRICT=1 go test -json ./internal/store/... -count=1 -p 1 -timeout 90m` | rc=0; 830 PASS, 5 SKIP across store/migrate/pgtest |
| `HUB_TEST_PG_STRICT=1 go test -json ./cmd/workpulse -count=1 -p 1 -timeout 90m` | rc=0; 296 PASS, 9 SKIP |
| `scripts/run-build-tests.sh` | rc=0; helper profiles=2, Python=27, shell=2; local Python 3.12.3 |
| OpenSpec strict | rc=0; `r64-unknown-delivery-operations` valid |
| Full browser runner, Chromium | rc=0; 62/62 suites rc=0; `DELIVERY_STATUS_BROWSER_PASS checks=31` |

Each Go gate used `HUB_TEST_PG_STRICT=1`, serialized package execution, and short `/tmp` paths. PASS counts are Go JSON Test events, including subtests. SKIP names and exact skip conditions are in `SKIPS.md`. The complete browser log and receipt are `evidence/browser-retry.log` and `evidence/browser-retry.receipt`; log SHA256 is `0eb5c9d8b71a7ec2a8e35483d639def70fd7d0e11c9d994aab94acd19df3c50c`, receipt SHA256 is `a5f4ce185e34e73ffde8a036e8ef141112c4e8682ce2412340e7af97375f0fb1`.

The first browser attempt is retained separately as `browser.log`/`browser.receipt`; it used an isolated HOME without an explicit Go module cache and was not used for acceptance. It also had to terminate the `renderer-cli-view` process after G1–G13 passed because its teardown did not exit within two minutes. The authoritative rerun supplied existing Go caches, completed naturally, and has every suite rc=0.
