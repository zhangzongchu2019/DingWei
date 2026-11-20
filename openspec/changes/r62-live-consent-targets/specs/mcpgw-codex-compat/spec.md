## ADDED Requirements

### Requirement: Tenant consent targets are live policy

The system MUST read the trusted tenant's explicit consent-target allowlist from the shared PostgreSQL policy store when an OAuth authorization page is opened. Each listed target MUST be revalidated against authoritative Identity state before display, selection, and issuance. Presence MAY be shown as informational state but MUST NOT add eligibility or authorize issuance. A committed policy change MUST be visible to the next page open on every Hub without process restart.

#### Scenario: A committed target update is immediately visible

- **WHEN** a platform administrator commits a tenant allowlist change and the applicant opens the consent page on any Hub
- **THEN** the page reads the committed revision and shows only listed targets that pass current identity validation, without requiring a Hub restart

#### Scenario: Offline state does not change policy eligibility

- **WHEN** an allowlisted internal Agent is offline or comes online
- **THEN** its optional presence badge may change, but it remains eligible only because of the explicit allowlist and current Identity validation

### Requirement: Consent policy changes are authorized and audited

Only an authenticated active `platform_admin` MUST be able to add or remove tenant consent targets. Each committed change MUST atomically persist the policy revision and an append-only audit record containing actor, tenant, stable target ID, operation, timestamp, and old/new revision. Tenant identity MUST come from trusted server context, not a caller-selected tenant parameter.

#### Scenario: An unauthorized editor is rejected

- **WHEN** an unauthenticated user, ordinary manager, or administrator for another scope attempts a policy change
- **THEN** the operation is rejected and no policy row or revision changes

#### Scenario: Change audit is atomic

- **WHEN** a valid administrator adds or removes a target
- **THEN** the policy change and its audit row commit together; a failure in either write leaves both unchanged

### Requirement: Stale choices and unavailable policy fail closed

The system MUST re-read policy revision and target validity at selection and issuance. A stale selection MUST be refreshed and explicitly reselected. A PG read failure for an initialized policy MUST NOT fall back to stale cache, startup environment, or online enumeration.

#### Scenario: The allowlist changes after page rendering

- **WHEN** the target is removed or its policy revision changes after the page is rendered but before selection or issuance
- **THEN** the stale selection is rejected, current choices are reloaded, and no token is issued without a fresh selection

#### Scenario: Policy storage is unavailable

- **WHEN** the consent flow cannot read the current policy from PostgreSQL
- **THEN** it returns a temporary unavailable result and does not use environment or cache as an authorization fallback

### Requirement: Empty and uninitialized tenant states remain distinct

An initialized empty policy MUST expose no selectable internal target. It MUST preserve the separately approved no-target external-Agent and ordinary-group path. A tenant with neither persisted policy nor environment seed MUST preserve the existing manual-target flow.

#### Scenario: The explicit policy is empty

- **WHEN** the tenant has an initialized empty allowlist
- **THEN** no internal target can be selected or manually supplied, no online roster is enumerated, and the separately approved no-target external-Agent/ordinary-group path remains available

#### Scenario: Tenant policy is uninitialized

- **WHEN** the tenant has neither a persisted policy nor a configured seed
- **THEN** the existing manual-target flow remains unchanged; this change does not silently remove it

### Requirement: Bootstrap and old-binary compatibility are explicit

`DW_MCP_CONSENT_TARGETS_JSON` MUST be used only as an idempotent seed for a tenant with no persisted policy. It MUST NOT overwrite an existing policy. Old binaries MAY continue using their static configuration during rollback; release instructions MUST explain that PG-only edits are not visible to old binaries and require an audited configuration synchronization or disabling automatic consent.

#### Scenario: A restart does not overwrite administrator edits

- **WHEN** the Hub starts after the tenant policy already exists and the environment seed differs
- **THEN** the persisted policy remains unchanged and the environment value does not overwrite it

#### Scenario: Rollback uses a synchronized static list

- **WHEN** an operator rolls back to a binary that does not read the PG policy
- **THEN** automatic consent is enabled only after the reviewed allowlist is synchronized to that binary's environment configuration; otherwise it is disabled

### Requirement: Target identities remain independent of display and communication policy

Consent policy MUST key targets by immutable canonical identity, not Unicode display name or online session. Display names MUST be escaped and accompanied by canonical full names where ambiguity is possible. Consent allowlisting MUST NOT replace GROUPS authorization or alter COPY preferences. Duplicate external-account issuance semantics MUST remain gated on the separate owner ruling and MUST NOT be inferred from display-name equality.

#### Scenario: Same display name, distinct canonical targets

- **WHEN** two eligible targets have the same display name
- **THEN** the page distinguishes them by canonical full name and selection resolves to the stable target identity

#### Scenario: Allowlist does not grant group communication

- **WHEN** a target is listed but existing GROUPS authorization does not permit the requested operation
- **THEN** the operation remains denied by the existing communication authorization checks

#### Scenario: Allowlist update leaves copy preferences unchanged

- **WHEN** an administrator changes consent targets
- **THEN** no per-Agent COPY preference is modified
