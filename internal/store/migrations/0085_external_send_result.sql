-- Additive B result domain. No original messages/deliveries are rewritten.
CREATE TABLE external_send_result (
 key_hash BLOB NOT NULL PRIMARY KEY CHECK(length(key_hash)=32),
 sender_agent_id TEXT NOT NULL,
 owner_domain TEXT NOT NULL,
 source_message_id TEXT NOT NULL CHECK(length(source_message_id)=32),
 job_id TEXT NOT NULL UNIQUE,
 request_digest TEXT NOT NULL CHECK(length(request_digest)=64),
 semantic_digest TEXT NOT NULL CHECK(length(semantic_digest)=64),
 sender_credential_hash TEXT NOT NULL,
 key_version INTEGER NOT NULL,
 payload_hmac TEXT NOT NULL DEFAULT '',
 bot_channel TEXT NOT NULL DEFAULT '',
 app_id TEXT NOT NULL DEFAULT '',
 tenant_domain TEXT NOT NULL DEFAULT '',
 domain_epoch TEXT NOT NULL DEFAULT '',
 recipient TEXT NOT NULL DEFAULT '',
 chat_type TEXT NOT NULL DEFAULT '',
 fr1_intent_id TEXT NOT NULL DEFAULT '',
 state TEXT NOT NULL CHECK(state IN ('preparing','queued','sending','external_sent','rejected','unknown')),
 attempt_token TEXT NOT NULL DEFAULT '',
 external_message_id TEXT NOT NULL DEFAULT '',
 reason TEXT NOT NULL DEFAULT '',
 created_ms INTEGER NOT NULL,
 updated_ms INTEGER NOT NULL,
 send_started_ms INTEGER NOT NULL DEFAULT 0,
 api_returned_ms INTEGER NOT NULL DEFAULT 0,
 result_committed_ms INTEGER NOT NULL DEFAULT 0,
 UNIQUE(sender_agent_id,owner_domain,source_message_id),
 CHECK(state<>'sending' OR length(attempt_token)>0),
 CHECK(state<>'external_sent' OR length(external_message_id)>0)
);
CREATE INDEX external_send_result_state_time ON external_send_result(state,updated_ms);
CREATE INDEX external_send_result_actor ON external_send_result(sender_agent_id,owner_domain,state);
-- Permanent anti-replay evidence contains exactly a key digest and final state.
CREATE TABLE external_send_tombstone (
 key_hash BLOB NOT NULL PRIMARY KEY CHECK(length(key_hash)=32),
 state TEXT NOT NULL CHECK(state IN ('external_sent','rejected','unknown'))
) WITHOUT ROWID;
