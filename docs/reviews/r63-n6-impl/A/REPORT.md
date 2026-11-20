# R63 N-6 Slice A implementation report

## Frozen scope

- Branch: `togpt60lunazzc/r63-n6-impl`
- Base: R62 stage-two integration `444643076f5933c4657535f8b5f0e2511c16b4e4` (includes DCR migration 0115).
- Product/spec source commit: `177114a1e17e1867162913013f38b3d2a7d1ee30`.
- This checkpoint implements only the Hub SQLite portion of Slice A: exact ACK-v2 `failed/session_unavailable` terminalization and an isolated durable notice outbox. It does not implement View presentation, the negotiated helper consumer, or extseat PostgreSQL notice bridges.
- Migration: Hub SQLite `0078_hub_failure_notice_outbox.sql`; History DB and PG migration streams are separate.

## Behavior

`ApplySessionDeliveryACK` now writes `dead/session_unavailable` and its notice row in one SQLite transaction, only after the existing ACK-v2 identity/generation and lifecycle guards accept the terminal transition. The notice ID is derived from the original delivery ID and is unique by both notice ID and source delivery ID. Sender address and safe target label are recorded; the original body is not copied. Duplicate ACKs do not create a second row.

The new `hub_failure_notice_outbox` is separate from `session_delivery`; ordinary `ClaimSessionDelivery` returns no N-6 notice. The existing N-1b `queue_full` path is unchanged and remains governed by its ACK-v2 capability contract. The N-6 allowlist is separate from the legacy failure-notice allowlist.

The terminal classification table now includes C5 `dead/archived_pre_upgrade` as **do not notify**, based on `qwen38mvb4/c5-archive` `0f7bea51`, design §2. Regression `TestN6ArchivedPreUpgradeReasonNeverCreatesNotice` fails at its business assertion if this reason is added to the N-6 allowlist.

## Verification

| Gate | Result |
|---|---|
| Focused store tests | PASS: `TestN6ArchivedPreUpgradeReasonNeverCreatesNotice`, `TestDeliveryACKV2SessionUnavailableWritesIsolatedNoticeAtomically` |
| `go test ./internal/store -count=3 -p 1 -timeout 90m`, `HUB_TEST_PG_STRICT=1` | PASS, rc 0, 263.759s |
| `HUB_TEST_PG_STRICT=1 go test -v ./internal/m8 -count=5 -p 1 -timeout 90m` | One command with Go's `-count=5` repetition flag; rc 0, 1253.311s; 8,170 PASS and 225 SKIP markers including subtests; 0 FAIL markers; 0 `interrupted (9)` occurrences. This was not five separately invoked serial package runs and it has no per-invocation rc. |
| `PATH=/tmp/lockvenv/bin:$PATH DW_DESKTOP_INTEGRATION_PYTHON=/tmp/lockvenv/bin/python3 ./build.sh --test-only` | PASS, `BUILD_TESTS_OK helper_profiles=2 python=27 shell=2` |
| `PATH=/tmp/lockvenv/bin:$PATH DW_DESKTOP_INTEGRATION_PYTHON=/tmp/lockvenv/bin/python3 SOURCE_COMMIT=177114a1e17e1867162913013f38b3d2a7d1ee30 ./build.sh /tmp/r63-n6-build` | PASS on clean source commit; go1.22.2; four binaries built outside the repository (not a release artifact) |
| OpenSpec 1.16.0 `validate r62-n6-failure-notice --strict --no-interactive` | PASS, valid |
| `git diff --check` | PASS |
| C5 allowlist mutation: include `archived_pre_upgrade` in `N6FailureNoticeReasonAllowed` | RED, rc 1 at `N6_ARCHIVE_REASON_MUST_NOT_NOTIFY`; restored tree passes |

An initial build attempt used `/usr/bin/python3` and failed helper case discovery because the locked helper dependencies were not on that interpreter. Passing reruns prepended `/tmp/lockvenv/bin` and explicitly set `DW_DESKTOP_INTEGRATION_PYTHON`; the final `SOURCE_COMMIT` run also verified a clean source tree and built binaries under `/tmp`. The environment failure is not counted as a source failure.

The 45 unique m8 skip cases (135 top-level and 90 nested skip markers across the five Go repetitions) use the opt-in/environment conditions listed in `docs/reviews/r62-integration/evidence/second-segment/SKIP-CONDITIONS.md`; they were not treated as unexplained skips. Full raw m8 output is `evidence/m8-count5.log`. Slice B adds five separately invoked serial full-package runs and reports each invocation independently.

## Implementation limits at this checkpoint

The local outbox is durable and isolated, but no consumer or history projection is wired in this slice; pending rows remain for the later View/helper-consumer slice. No production environment was accessed or changed. No deployment or release artifact was produced.
