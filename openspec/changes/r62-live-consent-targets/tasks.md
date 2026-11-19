## Design completion

- [x] Record current static-env behavior and compare explicit PG policy with online enumeration.
- [x] Define tenant/target identity, platform-admin authorization, audit, revision and multi-Hub consistency.
- [x] Define empty list, PG outage, seed behavior, and old-binary rollback.
- [x] Distinguish uninitialized tenants from explicitly empty policy; preserve the approved no-target GROUPS path.
- [x] Record NAME, GROUPS, COPY, and duplicate-account coordination boundaries.
- [x] Document migration-number coordination and broad effort estimate.

## Before implementation

- [x] Incorporate qwen's 08:27 duplicate-account read-only findings relayed by the lead.
- [ ] Obtain the pending owner decision on deduplication semantics.
- [ ] Confirm separately whether the legacy manual-target flow should ever be removed for tenants without policy.
- [ ] Reconcile the final r62 migration ledger; do not assume 0115 is reserved.
- [ ] Confirm the admin page/API integration point and existing platform-admin auth hook.
- [ ] Freeze the target-row cap (default proposal: preserve 64 per tenant).
- [ ] Implement PG policy, revision, audit, idempotent seed and tenant isolation.
- [ ] Replace the startup-only target source with per-open PG reads and fresh selection/issuance checks.
- [ ] Add admin interface and cross-Hub freshness behavior.
- [ ] Add rollback runbook and old-binary config synchronization procedure.
- [ ] Run PG, browser, multi-Hub, failure, mutation, and r62 NAME/GROUPS/COPY integration gates.
