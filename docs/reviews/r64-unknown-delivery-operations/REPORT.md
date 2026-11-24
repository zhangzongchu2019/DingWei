# S-UNKNOWN-IMPL author report

Status: implementation and author gates complete; awaiting independent qwen review. No deployment or main-branch push was performed.

## Anchors and scope

- Base: `e29d27cb5ec073d090a6fc210d4c6c04d4aff4eb`.
- Implementation: branch `togpt60lunazzc/unknown-impl-20261124`; source/test/OpenSpec commit `afd38e5b51f2c531ed491ab0fea8cd8e0e2fdc71`, tree `c7504becde58f7677f1480aae6549cc4bbe8787e`.
- Migration: SQLite `0084_unknown_delivery_operations.sql`, as assigned by request `fd85c051`; no PG migration was needed. Baseline lacks 0083 because it is reserved for Feishu A. The implementation retains 0084 and does not renumber around the integration dependency.
- No helper changes. Existing r64a CLI dry-run/zero-write behavior for UI-007 was verified; it was not rewritten.

## Requirement coverage

| Requirement | Implementation/evidence |
|---|---|
| UI-001 authoritative unknown-delivery snapshot | Store read model uses durable `session_delivery` metadata and does not expose envelope bodies; HTTP API requires authenticated Console scope. Store and m8 tests are in the gate JSONL. |
| UI-002 consistent pages | Snapshot metadata and IDs are materialized under a read transaction; signed cursor is bound to actor/Agent scope and state filter. Tests cover page continuity, no duplicate or missing rows, filtering, and tampered/cross-scope cursor rejection. |
| UI-003 authorization | Owner, stable Agent ID, key and session scope are resolved from the authenticated principal/grant, not request parameters. Tests cover unauthorized scope and revoked-session replay. |
| UI-004 archive | Preview/confirmation is bound to selected IDs and snapshot; commit is transactional, persists archive state and audit, and is idempotent. Existing rows are retained. |
| UI-005 retry | Retry requires eligible `admission_unknown`, replayable envelope and exact stable target identity; deterministic retry ID and original→retry link are committed atomically. Replays reuse the committed result. |
| UI-006 concurrent changes | Version/snapshot compare-and-swap rejects stale batches without partial archive; actor/session authorization is rechecked at commit. |
| UI-007 CLI zero-write | Existing r64a `OpenSQLiteZeroWrite` dry-run behavior was inspected and left unchanged. |
| UI-008 existing population/batch handling | Snapshot is bounded and paginated; it never performs a bulk-clear operation. Archived entries remain auditable and are excluded from the active snapshot. |
| Inbound ① evidence wording | Waiting-for-idle, possibly-delivered/unconfirmed, and admitted-without-terminal-evidence use separate evidence-backed wording. Generic unknown no longer claims “Agent busy”. |
| Inbound ② admitted long-tail reconciliation | Read-only API exposes original delivery/turn, admitted age, last progress and missing evidence; historical rows and current runtime are separate. No resend, processed mutation or helper write occurs. |

The formal OpenSpec change is `openspec/changes/r64-unknown-delivery-operations`; strict validation passed. The SQLite migration is additive. Rollback may remove operation/audit/retry metadata and `target_agent_id`, but must not delete or replay already-enqueued ordinary delivery rows.

## Verification

All Go commands used `HUB_TEST_PG_STRICT=1`, `-p 1`, and the short temporary directory `/tmp/unknown-final-tmp`. Raw JSONL is retained under `evidence/` in gzip form; SHA256 values are in `SHA256SUMS`.

| Gate | Command/result |
|---|---|
| `internal/m8` | `HUB_TEST_PG_STRICT=1 go test -json ./internal/m8 -count=1 -p 1 -timeout 90m`; rc 0, 1,011 top-level PASS (1,688 PASS events including subtests), 45 SKIP, 0 FAIL; 295.004 s. |
| `internal/store/...` | `HUB_TEST_PG_STRICT=1 go test -json ./internal/store/... -count=1 -p 1 -timeout 90m`; rc 0, 826 PASS events, 5 SKIP, 0 FAIL. Packages: store 105.894 s, migrate 57.027 s, pgtest 10.398 s. |
| `cmd/workpulse` | `HUB_TEST_PG_STRICT=1 go test -json ./cmd/workpulse -count=1 -p 1 -timeout 90m`; rc 0, 296 PASS events, 9 SKIP, 0 FAIL; 218.784 s. |
| Helper | `env -i PATH=/tmp/r64a-helper-venv/bin:/usr/local/bin:/usr/bin:/bin HOME=/tmp/unknown-helper-home TMPDIR=/tmp/unknown-helper-tmp LANG=C.UTF-8 LC_ALL=C.UTF-8 scripts/run-build-tests.sh`; rc 0, both profiles 1,344/1,344, Python 27, shell 2. Python was `/tmp/r64a-helper-venv/bin/python3`, version 3.12.3. |
| Chromium full browser runner | `NODE_PATH=/tmp/togpt-unknown-playwright/node_modules python3 tools/run-browser-regressions.py --receipt ...`; 62 suites, every suite rc 0, aggregate rc 0. Unknown delivery browser suite `DELIVERY_STATUS_BROWSER_PASS checks=20`; it covers 393px and desktop layouts. |
| OpenSpec | `OPENSPEC_TELEMETRY=0 npx --yes @fission-ai/openspec@1.16.0 validate r64-unknown-delivery-operations --strict --no-interactive`; valid, rc 0. |
| WebKit | Named SKIP. `playwright.webkit.launch({headless:true})` returned rc 3: executable `/home/dev/.cache/ms-playwright/webkit-2215/pw_run.sh` is absent. No root/system install was attempted; independent reviewer should run the WebKit leg. |

Named Go and browser skips with conditions are listed in `SKIPS.md`. Browser receipt and full runner log are preserved. The receipt's `commit_sha=f2ba1a2d...` is the Git HEAD label captured when the runner started; at that time the tested implementation was in the worktree and not yet committed. The implementation files were not changed between the run and source commit `afd38e5b`; that commit now identifies the tested content. Existing known defect messages emitted by unrelated suites remain visible in the full log; all 62 runner suite return codes and aggregate result are zero.

## Mutation checks

Eleven temporary, restored mutations were checked. Each listed mutation made a business assertion fail; restoration was followed by the relevant passing tests. No mutation remains in the worktree.

| # | Mutation | Red business assertion |
|---:|---|---|
| 1 | Bypass trusted-origin guard | `cross-origin preview status=200` |
| 2 | Remove active Console session check on committed replay | Revoked-session replay expected conflict but returned nil |
| 3 | Remove stale-batch CAS | Stale batch unexpectedly committed |
| 4 | Remove stable target identity binding | Cross-generation retry expected conflict but returned nil |
| 5 | Disable retry action path | Retry result omitted retry ID |
| 6 | Disable archive terminal state | Archived-state assertion observed `delivered` |
| 7 | Make audit insert a no-op | Audit count assertion observed zero |
| 8 | Disable committed idempotency replay | Replay returned conflict instead of committed result |
| 9 | Disable cursor signature/scope validation | Cross-scope/tampered cursor was accepted |
| 10 | Disable page state filter | Second filtered page contained a nonmatching row |
| 11 | Disable archived-row read filter | Snapshot count included archived row |

After restoration, targeted m8 tests passed (`rc=0`, three named tests) and targeted store tests passed (`rc=0`, five named tests). Full final Go gates above also passed on the restored source.

## Evidence inventory

- `evidence/m8.jsonl.gz`, `store.jsonl.gz`, `cmd-workpulse.jsonl.gz`: strict Go gate output.
- `evidence/helper.log.gz`: helper build/test output.
- `evidence/browser.log.gz`, `browser.receipt`: full browser run and machine receipt.
- `SKIPS.md`: named skip conditions, including WebKit unavailable reason.
- `SHA256SUMS`: hashes of all retained evidence files.
