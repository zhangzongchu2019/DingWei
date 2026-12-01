-- PM contacts are separate from member identity and the ordinary outbound queue.
CREATE TABLE IF NOT EXISTS np_feishu_contact_invite(id text PRIMARY KEY,owner_lc text NOT NULL,digest text UNIQUE NOT NULL,expires_at timestamptz NOT NULL,body jsonb NOT NULL);
CREATE TABLE IF NOT EXISTS np_feishu_contact_grant(id text PRIMARY KEY,principal_id text NOT NULL,agent_id text NOT NULL,owner_lc text NOT NULL,body jsonb NOT NULL);
CREATE INDEX IF NOT EXISTS np_feishu_contact_principal ON np_feishu_contact_grant(principal_id,agent_id);
CREATE TABLE IF NOT EXISTS np_feishu_contact_selection(principal_id text PRIMARY KEY,grant_id text NOT NULL);
CREATE TABLE IF NOT EXISTS np_feishu_contact_outbox(id text PRIMARY KEY,state text NOT NULL CHECK(state IN ('queued','admitted','sent','unknown','denied')),created_at timestamptz NOT NULL,body jsonb NOT NULL);
CREATE INDEX IF NOT EXISTS np_feishu_contact_queued ON np_feishu_contact_outbox(state,created_at,id);
CREATE TABLE IF NOT EXISTS np_feishu_contact_audit(id bigserial PRIMARY KEY,action text NOT NULL,actor_hash text NOT NULL,target_id text NOT NULL,at timestamptz NOT NULL);
CREATE TABLE IF NOT EXISTS np_feishu_contact_inbound(id text PRIMARY KEY,grant_id text NOT NULL,digest text NOT NULL);
CREATE INDEX IF NOT EXISTS np_feishu_contact_subject ON np_feishu_contact_grant((body->'Principal'->>'Bot'),(body->'Principal'->>'OpenID'));
CREATE INDEX IF NOT EXISTS np_feishu_contact_audit_subject ON np_feishu_contact_audit(action,actor_hash,at);
