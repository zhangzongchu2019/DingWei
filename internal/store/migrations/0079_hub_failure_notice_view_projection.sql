-- Keep View/history projection state in its own idempotently creatable table.
-- A ledger-less legacy database can already have the notice outbox table; an
-- ALTER TABLE would then fail when the migration ledger is safely rebuilt.
CREATE TABLE IF NOT EXISTS hub_failure_notice_view_projection (
  notice_id TEXT PRIMARY KEY REFERENCES hub_failure_notice_outbox(notice_id) ON DELETE CASCADE,
  state TEXT NOT NULL DEFAULT 'pending',
  attempts INTEGER NOT NULL DEFAULT 0,
  next_attempt_ms INTEGER NOT NULL DEFAULT 0,
  lease_until_ms INTEGER NOT NULL DEFAULT 0,
  projected_at_ms INTEGER NOT NULL DEFAULT 0,
  last_error_class TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_hub_failure_notice_view_pending
  ON hub_failure_notice_view_projection(state,next_attempt_ms,lease_until_ms,notice_id);

-- Recover projections for notices written before this migration was installed.
INSERT OR IGNORE INTO hub_failure_notice_view_projection(notice_id)
SELECT notice_id FROM hub_failure_notice_outbox;
