## Why

The Feishu OAuth consent page currently derives eligible targets from `DW_MCP_CONSENT_TARGETS_JSON`, parsed once when the optional gateway starts. A policy change therefore requires a Hub restart, so the authorization page does not always show the current tenant choice set. Owner ruling ㊿-补134② says the list is current (“所有的名单都是当下的”).

This change designs a tenant-scoped, platform-admin-managed PostgreSQL allowlist which the consent flow reads when opened and revalidates before selection and issuance. It does not enumerate online internal Agents as the allowlist.

## What Changes

- Replace the startup-only consent-target source with a live, tenant-scoped policy source in PostgreSQL.
- Add a platform administration surface with audited add/remove operations.
- Keep `DW_MCP_CONSENT_TARGETS_JSON` only as an idempotent initial seed and a documented old-binary rollback input.
- Define multi-Hub freshness, fail-closed behavior, empty-list behavior, compatibility with the r62 NAME/GROUPS/COPY slices, and the unresolved duplicate-account decision.
- Compare the live allowlist with automatic online-Agent enumeration and document why enumeration is not the default.

## Capabilities

### Modified Capabilities

- `mcpgw-codex-compat`: tenant consent targets are read from current policy and checked again at authorization boundaries.

## Impact

Design only. Expected future impact: PostgreSQL migration, consent target repository and authorization flow, platform-admin API/page, audit records, and integration tests. No product code, migration, version, environment, or live system is changed by this proposal.

## Source and coordination

- Owner ruling: `review/opus50tc2k/rulings` tip `059641fa`, ㊿-补134②.
- Existing behavior supplied by the lead from snapshot `4a349ee5`; current-main code independently confirms startup parsing in `cmd/workpulse/r53_extseat.go` and immutable target configuration in `internal/extwire/defaults.go`.
- Related r62 slices: NAME `ceab869c`, GROUPS `4fd154f8`, COPY `bd8d238b` (conditional freeze). They are separate candidate slices and are not asserted to be integrated.
- Migration number is intentionally unallocated. r62 planning currently uses 0112–0114; DCR 0115 is tentative and requires coordination against the final integration ledger.
