-- Phase 1 A: private reply routing. No identity/account observations or bodies.
CREATE TABLE np_fr1_guard_state (
 id integer PRIMARY KEY CHECK(id=1), ever_enabled boolean NOT NULL DEFAULT false,
 fence_count bigint NOT NULL DEFAULT 0 CHECK(fence_count>=0), last_observed_at timestamptz
);
INSERT INTO np_fr1_guard_state(id) VALUES(1);
CREATE TABLE np_fr1_send_fence (
 source_digest text PRIMARY KEY CHECK(length(source_digest)=64),
 intent_id text NOT NULL UNIQUE, state text NOT NULL CHECK(state IN('prepared','spent','sent','unknown','expired')),
 created_at timestamptz NOT NULL
);
CREATE TABLE np_fr1_outbound_intent (
 id text PRIMARY KEY, source_envelope_id text NOT NULL UNIQUE,
 sender_agent_id text NOT NULL, sender_owner_lc text NOT NULL, sender_credential_hash text NOT NULL,
 bot text NOT NULL, app text NOT NULL, tenant text NOT NULL, domain_epoch text NOT NULL,
 recipient_subject text NOT NULL, recipient_user_lc text NOT NULL, personal_chat_entity_id text NOT NULL,
 request_hmac text NOT NULL, key_version text NOT NULL,
 state text NOT NULL CHECK(state IN('prepared','sending','sent','unknown','failed','cancelled','expired')),
 attempt_id text NOT NULL DEFAULT '', admitted_at timestamptz, deadline timestamptz,
 created_at timestamptz NOT NULL, expires_at timestamptz NOT NULL, error_type text NOT NULL DEFAULT ''
);
CREATE INDEX np_fr1_intent_expiry ON np_fr1_outbound_intent(expires_at,id);
CREATE TABLE np_fr1_sent_map (
 intent_id text PRIMARY KEY REFERENCES np_fr1_outbound_intent(id),
 bot text NOT NULL, app text NOT NULL, tenant text NOT NULL, domain_epoch text NOT NULL,
 feishu_message_id text NOT NULL CHECK(length(feishu_message_id)>0),
 sent_at timestamptz NOT NULL, expires_at timestamptz NOT NULL,
 UNIQUE(bot,app,tenant,domain_epoch,feishu_message_id)
);
CREATE INDEX np_fr1_map_expiry ON np_fr1_sent_map(expires_at,intent_id);
CREATE TABLE np_fr1_reply_operation (
 operation_id text PRIMARY KEY, bot text NOT NULL, app text NOT NULL, tenant text NOT NULL,
 inbound_message_id text NOT NULL, domain_epoch text NOT NULL,
 mapped_intent_id text NOT NULL DEFAULT '', principal_lc text NOT NULL,
 target_agent_id text NOT NULL DEFAULT '', request_hmac text NOT NULL,
 decision text NOT NULL CHECK(decision IN('hit','miss','deny')),
 state text NOT NULL CHECK(state IN('pending','accepted','unconfirmed','rejected')),
 delivery_id text NOT NULL DEFAULT '', created_at timestamptz NOT NULL, expires_at timestamptz NOT NULL,
 UNIQUE(bot,app,tenant,inbound_message_id)
);
CREATE INDEX np_fr1_operation_expiry ON np_fr1_reply_operation(expires_at,operation_id);
