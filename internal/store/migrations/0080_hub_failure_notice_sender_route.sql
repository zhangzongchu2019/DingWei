-- Preserve the already-validated child sender binding for the isolated N-6
-- queue without making it visible to ordinary session_delivery claims.
CREATE TABLE IF NOT EXISTS hub_failure_notice_sender_route (
  notice_id TEXT PRIMARY KEY REFERENCES hub_failure_notice_outbox(notice_id) ON DELETE CASCADE,
  route_json TEXT NOT NULL
);
