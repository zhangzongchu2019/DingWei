-- S-UNKNOWN-IMPL. This migration is additive: no existing delivery rows are
-- rewritten. Rollback drops operation/audit/retry metadata only; already
-- enqueued retry deliveries are ordinary durable deliveries and must not be
-- deleted or replayed as originals during rollback.
ALTER TABLE session_delivery ADD COLUMN target_agent_id TEXT;

CREATE TABLE unknown_delivery_operation (
  operation_id TEXT PRIMARY KEY,
  actor_id TEXT NOT NULL,
  console_session_id TEXT NOT NULL,
  key_id TEXT NOT NULL,
  session_name TEXT NOT NULL,
  agent_id TEXT NOT NULL,
  action TEXT NOT NULL CHECK (action IN ('archive','retry')),
  request_sha256 TEXT NOT NULL,
  selection_json TEXT NOT NULL,
  snapshot_sha256 TEXT NOT NULL,
  confirmation_token_sha256 TEXT NOT NULL,
  expires_at TEXT NOT NULL,
  state TEXT NOT NULL CHECK (state IN ('previewed','committed','rejected')),
  result_json TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  committed_at TEXT
);
CREATE INDEX unknown_delivery_operation_actor_time
  ON unknown_delivery_operation(actor_id,created_at);

CREATE TABLE unknown_delivery_retry_link (
  original_delivery_id TEXT PRIMARY KEY,
  retry_delivery_id TEXT NOT NULL UNIQUE,
  operation_id TEXT NOT NULL,
  actor_id TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE INDEX unknown_delivery_retry_link_operation
  ON unknown_delivery_retry_link(operation_id);

CREATE TABLE unknown_delivery_operation_audit (
  audit_id TEXT PRIMARY KEY,
  operation_id TEXT NOT NULL,
  actor_id TEXT NOT NULL,
  key_id TEXT NOT NULL,
  session_name TEXT NOT NULL,
  action TEXT NOT NULL,
  original_delivery_id TEXT NOT NULL,
  retry_delivery_id TEXT NOT NULL DEFAULT '',
  outcome TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE INDEX unknown_delivery_operation_audit_scope
  ON unknown_delivery_operation_audit(key_id,session_name,created_at);
