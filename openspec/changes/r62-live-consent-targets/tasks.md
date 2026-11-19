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
- [x] Admin hook and platform tab checked; see docs/design/LIVE-TARGETS-IMPLEMENTATION.md (implementation pending).
- [x] Leader freezes MaxTargets=64, no environment override.
- [x] PG contract checkpoint at 54ce66d6c: policy, revision, audit, seed, tenant isolation; evidence in docs/reviews/live-targets-checkpoint1/.
- [ ] Replace the startup-only target source with per-open PG reads and fresh selection/issuance checks.
- [ ] Add admin interface and cross-Hub freshness behavior.
- [ ] Add rollback runbook and old-binary config synchronization procedure.
- [ ] Run PG, browser, multi-Hub, failure, mutation, and r62 NAME/GROUPS/COPY integration gates.
