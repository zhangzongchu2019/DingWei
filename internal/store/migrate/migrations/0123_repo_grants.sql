-- View 文件树 B：独立仓内容授权。全部仓默认零授权；通讯/终端/specread 权限不推导 repo_read。
-- subject_generation：principal 固定 0；AG 记录授予时 generation（㊿-补250 C-02）。
CREATE TABLE IF NOT EXISTS repo_grants (
    repo_id text NOT NULL,
    subject_kind text NOT NULL CHECK(subject_kind IN ('principal','group')),
    subject_id text NOT NULL,
    subject_generation bigint NOT NULL CHECK(subject_generation >= 0),
    permission text NOT NULL CHECK(permission='read'),
    granted_by text NOT NULL,
    granted_at timestamptz NOT NULL,
    revoked_by text NOT NULL DEFAULT '',
    revoked_at timestamptz,
    request_id text NOT NULL,
    PRIMARY KEY(repo_id,subject_kind,subject_id,subject_generation,permission),
    CHECK((subject_kind='principal' AND subject_generation=0) OR
          (subject_kind='group' AND subject_generation>0)),
    CHECK((revoked_at IS NULL AND revoked_by='') OR
          (revoked_at IS NOT NULL AND revoked_by<>''))
);
CREATE INDEX IF NOT EXISTS repo_grants_subject_active
    ON repo_grants(subject_kind,subject_id,subject_generation,repo_id)
    WHERE revoked_at IS NULL;

-- 授予与撤销均追加审计；审计不接受更新或删除。
CREATE TABLE IF NOT EXISTS repo_grant_audit (
    audit_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    operation text NOT NULL CHECK(operation IN ('grant','revoke')),
    repo_id text NOT NULL,
    subject_kind text NOT NULL,
    subject_id text NOT NULL,
    subject_generation bigint NOT NULL,
    permission text NOT NULL,
    actor_id text NOT NULL,
    request_id text NOT NULL,
    occurred_at timestamptz NOT NULL
);
CREATE INDEX IF NOT EXISTS repo_grant_audit_subject
    ON repo_grant_audit(repo_id,subject_kind,subject_id,subject_generation,occurred_at,audit_id);

CREATE OR REPLACE FUNCTION repo_grant_audit_immutable() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'repo_grant_audit is append-only';
END;
$$;
DROP TRIGGER IF EXISTS repo_grant_audit_immutable ON repo_grant_audit;
CREATE TRIGGER repo_grant_audit_immutable
BEFORE UPDATE OR DELETE ON repo_grant_audit
FOR EACH ROW EXECUTE FUNCTION repo_grant_audit_immutable();
