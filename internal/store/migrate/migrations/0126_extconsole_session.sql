-- lite L03: independent browser sessions; never stores a seat bearer.
-- Additive only. No downgrade/drop migration; old tables and ledger rows are unchanged.
CREATE TABLE np_extconsole_session (
 session_hash text PRIMARY KEY CHECK(session_hash ~ '^[a-f0-9]{64}$'),
 principal_id text NOT NULL REFERENCES np_external_principal(id),
 seat_id text NOT NULL REFERENCES np_extseat(agent_id),
 auth_generation bigint NOT NULL CHECK(auth_generation>0),
 ag_generation bigint NOT NULL CHECK(ag_generation>=0),
 created_at timestamptz NOT NULL,
 expires_at timestamptz NOT NULL,
 revoked_at timestamptz,
 CHECK(expires_at>created_at AND expires_at<=created_at+interval '12 hours'),
 CHECK(revoked_at IS NULL OR revoked_at>=created_at)
);
CREATE INDEX np_extconsole_session_seat ON np_extconsole_session(seat_id);
CREATE INDEX np_extconsole_session_expiry ON np_extconsole_session(expires_at) WHERE revoked_at IS NULL;
