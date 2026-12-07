-- P2d-b sender withdrawal. Additive only: existing columns and rows keep their
-- meaning; NULL means no withdrawal intent. Existing terminal rows are not
-- backfilled or resurrected. Old explicit-column readers ignore these fields.
ALTER TABLE session_delivery ADD COLUMN withdraw_nonce TEXT;
ALTER TABLE session_delivery ADD COLUMN withdraw_from_state TEXT;
ALTER TABLE session_delivery ADD COLUMN withdraw_requested_at TEXT;
ALTER TABLE session_delivery ADD COLUMN withdraw_target_agent_id TEXT;
ALTER TABLE session_delivery ADD COLUMN withdraw_connection_seq INTEGER;

CREATE INDEX idx_session_delivery_withdrawing
 ON session_delivery(key_id,session_name,state,withdraw_connection_seq)
 WHERE state='withdrawing';
