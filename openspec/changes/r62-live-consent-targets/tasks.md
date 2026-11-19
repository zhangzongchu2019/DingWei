## Design completion

- [x] Record current static-env behavior and compare explicit PG policy with online enumeration.
- [x] Define tenant/target identity, platform-admin authorization, audit, revision and multi-Hub consistency.
- [x] Define empty list, PG outage, seed behavior, and old-binary rollback.
- [x] Distinguish uninitialized tenants from explicitly empty policy; preserve the approved no-target GROUPS path.
- [x] Record NAME, GROUPS, COPY, and duplicate-account coordination boundaries.
- [x] Document migration-number coordination and broad effort estimate.

## Before implementation

- [x] Incorporate qwen's 08:27 duplicate-account read-only findings relayed by the lead.
- [x] Owner chose dedup A (㊿-补139①); separate implementation, no table writes here.
- [x] Preserve the legacy uninitialized manual flow; removal is explicitly outside this assignment.
- [x] Leader assigns 0117 (0115 DCR, 0116 dedup); baseline ledger checked before implementation.
- [x] Admin hook and platform tab checked; see docs/design/LIVE-TARGETS-IMPLEMENTATION.md (implemented at f0a68772f; checkpoint-two report).
- [x] Leader freezes MaxTargets=64, no environment override.
- [x] PG contract checkpoint at 54ce66d6c: policy, revision, audit, seed, tenant isolation; evidence in docs/reviews/live-targets-checkpoint1/.
- [x] Replace startup-only source with per-open PG reads and fresh selection/issuance checks (f0a68772f:internal/feishulogin/live_targets.go; docs/reviews/live-targets-checkpoint2/).
- [x] Add admin interface and cross-Hub freshness behavior (f0a68772f:internal/extwire/live_targets_http_pg_test.go; checkpoint-two FINAL-GATES.json and VERIFY.py).
- [x] Add rollback runbook and static config synchronization procedure (569c367a1:tools/live-targets/run-old-source-rollback.py; 04c9c75b4:docs/runbooks/LIVE-TARGETS-ROLLBACK.md; docs/reviews/live-targets-final/PRE-FREEZE.md).
- [ ] Run PG, browser, multi-Hub, failure, mutation, and r62 NAME/GROUPS/COPY integration gates.
