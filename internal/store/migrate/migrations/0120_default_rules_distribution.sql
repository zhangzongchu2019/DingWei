-- DRD: immutable approved snapshots and append-only activation/revocation audit.
CREATE TABLE np_rules_release (
 tenant_key text NOT NULL,
 scope text NOT NULL CHECK (octet_length(scope) BETWEEN 1 AND 256),
 version text NOT NULL CHECK (octet_length(version) BETWEEN 1 AND 64),
 manifest_sha256 text NOT NULL CHECK (manifest_sha256 ~ '^[0-9a-f]{64}$'),
 source_commit text NOT NULL CHECK (source_commit ~ '^[0-9a-f]{40}$'),
 snapshot bytea NOT NULL CHECK (octet_length(snapshot)<=262144),
 approved_by text NOT NULL,
 approval_ref text NOT NULL CHECK (octet_length(approval_ref) BETWEEN 1 AND 256),
 created_at timestamptz NOT NULL,
 PRIMARY KEY(tenant_key,scope,version)
);
CREATE TABLE np_rules_activation (
 tenant_key text NOT NULL,
 scope text NOT NULL,
 seq bigint NOT NULL CHECK (seq>0),
 version text NOT NULL,
 actor_id text NOT NULL,
 approval_ref text NOT NULL CHECK (octet_length(approval_ref) BETWEEN 1 AND 256),
 created_at timestamptz NOT NULL,
 PRIMARY KEY(tenant_key,scope,seq),
 FOREIGN KEY(tenant_key,scope,version) REFERENCES np_rules_release(tenant_key,scope,version)
);
CREATE TABLE np_rules_current (
 tenant_key text NOT NULL,
 scope text NOT NULL,
 seq bigint NOT NULL CHECK(seq>=0),
 PRIMARY KEY(tenant_key,scope)
);
CREATE TABLE np_rules_revocation (
 tenant_key text NOT NULL,
 scope text NOT NULL,
 version text NOT NULL,
 actor_id text NOT NULL,
 approval_ref text NOT NULL CHECK(octet_length(approval_ref) BETWEEN 1 AND 256),
 created_at timestamptz NOT NULL,
 PRIMARY KEY(tenant_key,scope,version),
 FOREIGN KEY(tenant_key,scope,version) REFERENCES np_rules_release(tenant_key,scope,version)
);
CREATE TABLE np_rules_publisher (
 tenant_key text NOT NULL,
 scope text NOT NULL,
 user_id_lc text NOT NULL,
 granted_by text NOT NULL,
 created_at timestamptz NOT NULL,
 PRIMARY KEY(tenant_key,scope,user_id_lc)
);
-- A project rule reference never invents project/business authority: management
-- binds it to an existing authenticated group, whose live membership is checked.
CREATE TABLE np_rules_project_binding (
 tenant_key text NOT NULL,
 project_scope text NOT NULL CHECK (project_scope LIKE 'project:%'),
 group_code text NOT NULL REFERENCES np_group(code),
 revision bigint NOT NULL CHECK(revision>0),
 updated_by text NOT NULL,
 updated_at timestamptz NOT NULL,
 PRIMARY KEY(tenant_key,project_scope)
);
CREATE FUNCTION np_rules_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN RAISE EXCEPTION 'default rules records are append only'; END $$;
CREATE TRIGGER np_rules_release_immutable BEFORE UPDATE OR DELETE ON np_rules_release FOR EACH ROW EXECUTE FUNCTION np_rules_append_only();
CREATE TRIGGER np_rules_release_no_truncate BEFORE TRUNCATE ON np_rules_release FOR EACH STATEMENT EXECUTE FUNCTION np_rules_append_only();
CREATE TRIGGER np_rules_activation_immutable BEFORE UPDATE OR DELETE ON np_rules_activation FOR EACH ROW EXECUTE FUNCTION np_rules_append_only();
CREATE TRIGGER np_rules_activation_no_truncate BEFORE TRUNCATE ON np_rules_activation FOR EACH STATEMENT EXECUTE FUNCTION np_rules_append_only();
CREATE TRIGGER np_rules_revocation_immutable BEFORE UPDATE OR DELETE ON np_rules_revocation FOR EACH ROW EXECUTE FUNCTION np_rules_append_only();
CREATE TRIGGER np_rules_revocation_no_truncate BEFORE TRUNCATE ON np_rules_revocation FOR EACH STATEMENT EXECUTE FUNCTION np_rules_append_only();
