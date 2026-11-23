-- B: identity PG only; no credential/token/profile/body columns.
CREATE TABLE np_feishu_account_observation (
 source_kind text NOT NULL CHECK(source_kind IN ('bot','oauth')),
 source_issuer text NOT NULL,
 authority_ref text NOT NULL,
 owner_lc text NOT NULL REFERENCES np_user(user_id_lc),
 app_id text NOT NULL,
 tenant_key text NOT NULL,
 subject text NOT NULL,
 domain_epoch text NOT NULL DEFAULT '',
 union_id text NOT NULL DEFAULT '',
 verified_at timestamptz NOT NULL,
 last_seen_at timestamptz NOT NULL,
 PRIMARY KEY(source_kind,source_issuer,authority_ref,owner_lc,app_id,tenant_key,subject)
);
CREATE INDEX np_feishu_account_owner_seen ON np_feishu_account_observation(owner_lc,last_seen_at);
CREATE TABLE np_feishu_account_audit (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 owner_lc text NOT NULL,
 source_kind text NOT NULL CHECK(source_kind IN ('bot','oauth')),
 result_type text NOT NULL CHECK(result_type IN ('observed','conflict','denied')),
 observed_at timestamptz NOT NULL
);
CREATE INDEX np_feishu_account_audit_expiry ON np_feishu_account_audit(observed_at);
