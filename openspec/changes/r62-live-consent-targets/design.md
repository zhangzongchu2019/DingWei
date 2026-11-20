## Context

At current main `206d41b2`, `cmd/workpulse/r53_extseat.go` parses `DW_MCP_CONSENT_TARGETS_JSON` while wiring the optional gateway. `internal/extwire.ConsentTargets` stores an immutable map; `internal/feishulogin.Handler` reads `Allowed(tenant)` and calls `Valid` for every candidate. `Valid` resolves the canonical full name in Identity PG and rejects inactive or external Agents. `DefaultTargets` explicitly says it never enumerates online sessions. This is a static policy source with live identity validation, not a live policy list.

The lead cited snapshot `4a349ee5` for the startup line and conclusion. The current checkout independently confirms the same behavior at `cmd/workpulse/r53_extseat.go:139`, `internal/extwire/defaults.go:15-18,48-55`, and `internal/feishulogin/defaults.go:12-17,45-71`.

## Goals / Non-Goals

Goals: live tenant policy updates without Hub restart; show only targets allowed by policy and currently valid; preserve canonical identity and existing authorization checks; make change ownership and audit explicit; keep all Hub instances consistent.

Non-goals: automatically grant consent to every online Agent; change OAuth, target authorization, AG membership, or identity semantics; expose internal presence as a prerequisite; resolve duplicate external-account creation in this change; allocate a migration number or implement anything.

## Decisions

### D01 — PostgreSQL tenant allowlist (preferred design A)

Store an explicit policy per trusted Feishu tenant in the shared platform PG database. Each target row is keyed by `(tenant_key, canonical_agent_id)` (or another immutable Identity-PG Agent key), with canonical full name resolved for display. Never key authorization by display name, Unicode NAME display field, online session name, or mutable short name. Keep a monotonically increasing tenant policy revision and update it transactionally with each change.

Only an active `platform_admin` may change a tenant list through the Platform Administration surface. The current owner performs this role operationally; this does not authorize ordinary `manager` users. Each accepted change records actor ID, tenant, operation, stable target ID, old/new policy revision, timestamp, and a bounded reason. Audit rows are append-only to normal application roles; failed attempts are security-audited without copying credentials or OAuth payloads.

At every consent-page open, read the tenant's current allowlist from PG and resolve each row through the existing authoritative `Valid`/Identity checks. The displayed list is the intersection of configured rows and currently valid internal Agents. A missing/invalid target is omitted with a generic unavailable count or safe status; do not reveal why an identity is invalid. An optional online badge may be fetched separately and is informational only: online status never adds a target or controls admission.

Recheck current policy membership and `Valid` on selection POST and immediately before token/seat issuance. Bind the selection to the policy revision shown on the page; if the revision changes, reload the choices and require the applicant to select again. This closes the page-open/submit race without relying on cache invalidation for authorization.

### D02 — Multi-Hub consistency and cache

PG is the sole source of truth. Default consent-list reads are uncached (or use only request-local memoization). This makes a committed change visible to the next page open on any Hub. If implementation later adds a shared cache, cache keys include tenant and revision, writes publish invalidation after commit, and a bounded TTL is only a performance fallback. A Hub must not serve a stale cached list when it cannot establish the current revision; fail closed with a temporary-unavailable response. Never fall back to that Hub's startup environment snapshot for live authorization.

The policy update and audit insert commit in one PG transaction. A concurrent page request observes either the prior complete revision or the next complete revision, never a partial list. Selection and issuance use a fresh read in their own transaction and reject stale revision or removed membership.

### D03 — Environment seed and empty list

The tenant has three distinguishable states: (1) uninitialized, with neither a persisted policy nor an environment seed; (2) initialized from the one-time seed; and (3) explicitly administered, including an explicit empty list. In state (1), preserve the current manual-target flow exactly; this change does not silently remove manual input. Whether to remove that legacy manual path is a separate owner decision. A supplied `DW_MCP_CONSENT_TARGETS_JSON` is a one-time bootstrap seed only when a tenant has no persisted policy. Seeding is idempotent, validated through current canonical target checks, and never overwrites an existing policy or later administrator edits. A malformed seed fails gateway setup visibly; it must not create a partially seeded list.

An explicitly empty policy means no selectable internal target from this allowlist. It must not block the already approved GROUPS route that creates an external Agent without a temporary pairing target and then permits ordinary-group membership/communication under GROUPS rules. It also must not create a target choice, accept a manually supplied internal target, or enumerate online Agents. The no-target onboarding/group route is a separate supported branch, not a fallback target. If PG is unavailable while evaluating an initialized policy, return a temporary error and do not use environment or stale cache. Recovery of an uninitialized tenant is the existing manual flow or an explicit seed/admin action, not an implicit open allowlist.

For rollback, old binaries continue to use their static environment allowlist. Keep the seed value available in deployment configuration during the rollback window and document that it is a frozen compatibility snapshot; edits made only in PG will not reach an old binary. Before rollback, export the current approved list through an audited operator procedure and update the old-binary configuration, or disable automatic consent. Do not silently claim live-list semantics on old binaries.

### D04 — Online enumeration (alternative B, rejected as default)

Enumerating all online internal Agents would expose internal directory names and activity to an external OAuth applicant before consent, including service, unpublished, or otherwise unintended Agents. Presence is transient, may flap between page and submit, and has no natural privacy-safe upper bound. A cap would make the result arbitrary unless a separate curated eligibility policy existed; tenant filtering alone does not express which Agents owners intend to expose.

If reconsidered, enumeration would require explicit tenant policy, a fixed conservative cap, privacy review, stable IDs, a non-disclosing “more targets exist” behavior, and fresh authorization checks. That would effectively reintroduce an allowlist. Therefore only explicit PG policy rows are eligible; presence can be a non-authoritative badge for those rows.

### D05 — Relationship to r62 NAME / GROUPS / COPY

- NAME (`ceab869c`): canonical agent ID/full name remains the authorization key. A Unicode `display_name` is presentation-only and is HTML-escaped. Duplicate display names remain distinguishable by canonical full name. A rename does not change target identity or allowlist membership.
- GROUPS (`4fd154f8`): this allowlist determines which internal targets the OAuth consent flow may offer; it does not grant or replace ordinary-group/temporary-AG communication authorization. At issuance, the existing group/target checks still apply. A target removed from the live list cannot be newly selected even if group membership remains valid.
- COPY (`bd8d238b`, conditional freeze): consent-target policy is independent of per-Agent Feishu-copy preference, its default, and opt-out. Updating the target list must not enable/disable or retarget copy settings. If the list is used to render copy destinations in future work, that is a separate reviewed contract.

### D06 — Duplicate external account creation is unresolved

The current schema makes `np_external_principal` unique on `(provider, tenant_key, issuer, subject)` (`0105_extseat.sql`). `IssueToken` serializes principal creation by `ph = digest(provider, tenant_key, issuer, subject)` (`internal/extseat/service.go:110`) and reuses the principal/owner (`:122`). For each issuance it generates a new seat/Agent ID (`:74`, `:139`), unconditionally calls `CreateTempGroup` (`:141`), and inserts a new seat/token; the temporary-group sequence allocates a new AG code. GROUPS adds a “restore prior seat” choice, but it is gated by `allowReauthentication` and defaults to a new target; `Reauthenticate` does not revoke the old token. These are the qwen 08:27 read-only findings relayed by the lead. The owner’s deduplication choice remains pending.

Implementation is gated on the owner ruling. The live policy key `(tenant_key, canonical_agent_id)` and the account-deduplication key are independent: changing target eligibility must not change whether an existing external seat is reused. Any dedupe key must use verified principal identity and tenant boundaries, never display name or `union_id` alone. The proposed remediation is to reuse by verified principal four-tuple plus short name and selected target, but this remains for owner decision. The decision must specify whether repeat OAuth creates a new external seat, reuses a live seat, or rejects/re-authenticates, and how consent attempts and tokens remain idempotent. Until settled, tests must not assert one of those product outcomes.

## Data and migration coordination

Likely additive tables: a tenant policy/revision row, target membership rows, and append-only audit rows. Exact names, constraints, row ownership, retention, and bootstrap transaction are implementation design items. No migration number is reserved here. r62 candidates use 0112 (NAME), 0113 (GROUPS), and 0114 (COPY); DCR 0115 is only tentative. Before implementation, reconcile against the final merged migration ledger and obtain an explicit slot. Rollback should leave the additive tables/data intact; old binaries ignore them.

## Decisions / open owner confirmations

- The lead specifies platform administrators as editors; this design follows that instruction using the existing `platform_admin` authorization boundary. Confirm whether additional operators are ever desired before implementation.
- Duplicate-account remediation is described from the qwen 08:27 read-only findings relayed by the lead; the exact remediation remains blocked on the owner ruling; see D06.
- Whether to remove the existing manual-target path for tenants with no policy is a separate owner decision. This design preserves that path only for the uninitialized state.
- Maximum target rows per tenant should retain the current 64-entry cap unless implementation review establishes a different reviewed cap. The UI must show a visible capacity error and never truncate silently.

## Test and mutation plan

1. PG policy CRUD, tenant isolation, revision CAS, append-only audit, and concurrent writers. Verify uninitialized/no-seed preserves current manual targeting; initialized empty has no internal target choices but still permits the approved no-target external-Agent/ordinary-group path; seed is idempotent.
2. Consent page reads the current policy on each open across two Hub instances; after one Hub changes the list, the other sees the committed revision without restart.
3. Identity validation filters missing, inactive, external, and revoked targets; online/offline presence changes only the optional badge.
4. A stale page selection after policy revision change reloads choices; removal between selection and issuance prevents issuance.
5. PG unavailable or policy read failure returns temporary error and never uses stale cache/environment or enumerates presence.
6. NAME integration: Unicode display text is escaped; duplicate display names show distinct canonical names; canonical target ID is unchanged.
7. GROUPS integration: live target-list membership cannot bypass the existing group/AG permission check.
8. COPY integration: changing allowlist leaves all COPY preference rows unchanged.
9. Old-binary rollback fixture reads only the documented static seed; PG-only edits are explicitly shown as unavailable until config is synchronized.
10. Mutation cuts: remove fresh policy check at selection/issuance; key rows by display name; serve stale cache on revision mismatch; treat online enumeration as eligibility; overwrite admin edits with env seed; let non-platform-admin edit; omit audit row; make explicit empty policy fall back to manually supplied or online-enumerated internal targets. Each must fail a named business assertion. Positive companion: explicit empty policy still permits the approved no-target external-Agent/ordinary-group route.

## Rollback

This is a docs-only proposal. For a future implementation, rollback is code-first to an old binary only after synchronizing the audited PG allowlist into its static environment setting or disabling automatic consent. Do not drop PG policy/audit tables. Forward recovery restores the new binary and re-reads the PG revision. Schema rollback is not part of the routine rollback.

## Effort estimate

Rough implementation estimate: 7–14 engineer-days, excluding the unresolved duplicate-account redesign and production rollout. Breakdown: PG schema/store/audit/seed 2–4d; platform-admin API/page and auth 2–4d; OAuth read/revision/revalidation flow 1–2d; multi-Hub, rollback, and browser/PG regression work 2–4d. Add 2–5d if the duplicate-account ruling requires changing seat/token idempotency or data reconciliation. Estimates are broad because the final admin page integration and migration ledger are not yet inspected at implementation time.

## Implementation ruling — 2026-11-19

Leader ruling 15:38:41Z freezes MaxTargets=64 (constant, no env override), migration 0117, human-cookie-only active platform_admin authorization plus transaction-time role recheck. Owner dedup A is decided and implemented separately; no dedup-table writes belong here. The legacy manual path remains for uninitialized tenants. Exact implementation contracts and the three delivery checkpoints are in docs/design/LIVE-TARGETS-IMPLEMENTATION.md. The original pending-decision text above is historical design context, superseded by these rulings.
