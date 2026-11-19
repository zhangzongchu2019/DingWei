-- Durable View/history projection status is separate from helper-consumer state.
ALTER TABLE hub_failure_notice_outbox ADD COLUMN view_state TEXT NOT NULL DEFAULT 'pending';
ALTER TABLE hub_failure_notice_outbox ADD COLUMN view_attempts INTEGER NOT NULL DEFAULT 0;
ALTER TABLE hub_failure_notice_outbox ADD COLUMN view_next_attempt_ms INTEGER NOT NULL DEFAULT 0;
ALTER TABLE hub_failure_notice_outbox ADD COLUMN view_lease_until_ms INTEGER NOT NULL DEFAULT 0;
ALTER TABLE hub_failure_notice_outbox ADD COLUMN view_projected_at_ms INTEGER NOT NULL DEFAULT 0;
ALTER TABLE hub_failure_notice_outbox ADD COLUMN view_last_error_class TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_hub_failure_notice_view_pending
  ON hub_failure_notice_outbox(view_state,view_next_attempt_ms,view_lease_until_ms,created_at,notice_id);
