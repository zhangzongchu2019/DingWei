# R62 live consent targets — design

This page summarizes the proposed live target policy in [`openspec/changes/r62-live-consent-targets/design.md`](../../openspec/changes/r62-live-consent-targets/design.md). It is design only; no product code or migration is included.

## Recommendation

Use a PostgreSQL allowlist scoped to the authenticated Feishu tenant. Platform administrators edit it in Platform Administration; the OAuth consent flow reads it on each page open and revalidates targets at display, selection, and issuance. This implements owner ruling ㊿-补134② while keeping eligibility intentional and consistent across multiple Hub processes.

Do not infer eligibility from online presence. An optional online badge is informational only. A tenant with no persisted policy and no seed remains on the current manual-target flow. An explicitly empty list has no selectable internal targets, but does not block the separately approved no-target external-Agent/ordinary-group path. A PG outage fails closed for initialized policy; it does not use stale cache or environment as a live authorization fallback.

## Relationship and outstanding gate

The allowlist stores stable canonical target identity; NAME display names are presentation-only. GROUPS remains the authority for communication permissions. COPY settings are independent. Qwen's duplicate-issuance findings are incorporated in the design; the owner's dedupe ruling remains pending, and this proposal does not choose whether repeated consent reuses or creates an external seat.

Migration number is not reserved. Coordinate after reconciling r62's 0112–0114 candidates; DCR 0115 remains tentative.

## Alternatives

Automatic enumeration of every online internal Agent is rejected as the default because it discloses internal directory and presence information to an external applicant, has no stable privacy-safe upper bound, and makes transient presence affect the consent surface. Any future reconsideration needs a separate privacy policy and explicit eligibility controls.

See the OpenSpec design for data shape, audit fields, revision semantics, cache policy, rollback, tests, and effort range.
