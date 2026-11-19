-- S-EXTSEAT-DEDUP-A: paired reuse candidate lookup by principal (ph).
-- Index only: no backfill, no new columns, no new states. 0115 is reserved for
-- DCR (not in this segment); the unpaired path keeps the 0113 unique index.
CREATE INDEX IF NOT EXISTS np_extseat_paired_principal
  ON np_extseat(principal_id)
  WHERE ag_code IS NOT NULL AND revoked_at IS NULL;
