-- Preserve the authenticated root identity that originated a durable delivery.
-- N-6 must not rebind a pending failure notice to a later same-name enrollment.
ALTER TABLE session_delivery ADD COLUMN source_agent_id TEXT NOT NULL DEFAULT '';
ALTER TABLE hub_failure_notice_outbox ADD COLUMN sender_agent_id TEXT NOT NULL DEFAULT '';
