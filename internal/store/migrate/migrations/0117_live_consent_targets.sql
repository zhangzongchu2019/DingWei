-- Stable target identities only; presence, display names and OAuth payloads
-- never become policy keys. Missing rows mean the legacy manual flow.
CREATE TABLE np_consent_target_policy (
  tenant_key text PRIMARY KEY CHECK (octet_length(tenant_key) BETWEEN 1 AND 256),
  revision bigint NOT NULL CHECK (revision > 0),
  source text NOT NULL CHECK (source IN ('seed','admin')),
  updated_at timestamptz NOT NULL
);
CREATE TABLE np_consent_target_member (
  tenant_key text NOT NULL REFERENCES np_consent_target_policy(tenant_key),
  -- No FK to Agent: revocation/deletion must not silently replace a policy ID.
  agent_id text NOT NULL CHECK (octet_length(agent_id) BETWEEN 1 AND 128),
  position smallint NOT NULL CHECK (position BETWEEN 1 AND 64),
  PRIMARY KEY (tenant_key,agent_id),
  UNIQUE (tenant_key,position)
);
CREATE TABLE np_consent_target_audit (
  id bigserial PRIMARY KEY,
  actor_id text NOT NULL CHECK (octet_length(actor_id) BETWEEN 1 AND 128),
  tenant_key text NOT NULL CHECK (octet_length(tenant_key) BETWEEN 1 AND 256),
  operation text NOT NULL CHECK (operation IN ('replace','seed','add','remove','denied')),
  target_agent_id text NOT NULL DEFAULT '' CHECK (octet_length(target_agent_id)<=128),
  old_revision bigint NOT NULL CHECK (old_revision>=0),
  new_revision bigint NOT NULL CHECK (new_revision>=old_revision),
  reason text NOT NULL CHECK (octet_length(reason)<=256),
  created_at timestamptz NOT NULL
);
CREATE INDEX np_consent_target_audit_tenant ON np_consent_target_audit(tenant_key,id);
CREATE FUNCTION np_consent_target_audit_append_only() RETURNS trigger
LANGUAGE plpgsql AS $$ BEGIN
  RAISE EXCEPTION 'consent target audit is append only';
END $$;
CREATE TRIGGER np_consent_target_audit_no_change BEFORE UPDATE OR DELETE
  ON np_consent_target_audit FOR EACH ROW EXECUTE FUNCTION np_consent_target_audit_append_only();
CREATE TRIGGER np_consent_target_audit_no_truncate BEFORE TRUNCATE
  ON np_consent_target_audit FOR EACH STATEMENT EXECUTE FUNCTION np_consent_target_audit_append_only();
