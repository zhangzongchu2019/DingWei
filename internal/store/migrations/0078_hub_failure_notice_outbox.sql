-- N-6 notices are isolated from session_delivery so old Claim/drain binaries
-- cannot observe or inject them into the ordinary user-input adapter.
CREATE TABLE IF NOT EXISTS hub_failure_notice_outbox (
  notice_id TEXT PRIMARY KEY,
  source_delivery_id TEXT NOT NULL UNIQUE,
  sender_key_id TEXT NOT NULL,
  sender_session_name TEXT NOT NULL,
  recipient_address TEXT NOT NULL,
  target_label TEXT NOT NULL,
  reason_code TEXT NOT NULL,
  created_at TEXT NOT NULL,
  state TEXT NOT NULL DEFAULT 'pending',
  attempts INTEGER NOT NULL DEFAULT 0,
  next_attempt_at TEXT NOT NULL,
  lease_until TEXT,
  delivered_at TEXT
);
CREATE INDEX IF NOT EXISTS idx_hub_failure_notice_pending
  ON hub_failure_notice_outbox(state,next_attempt_at,created_at,notice_id);
