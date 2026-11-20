-- 应用库（internal/store/migrations/，schema_migrations 账本）。
-- 🔴 辨库：history 库系列 internal/store/history_migrations/ 另有 0078_history_provenance.sql，
-- 不同库、不同账本，勿混淆。编号 0082 按组长 45873c54 令（0078～0081 归 r63 N-6 等片）。
-- S-C5-ARCHIVE：五个可空标记列＋归档部分索引；本迁移不回填、不修改任何数据行
-- （归档只由运维 workpulse delivery-archive CLI 执行）。
ALTER TABLE session_delivery ADD COLUMN archived_at TEXT;
ALTER TABLE session_delivery ADD COLUMN archived_from TEXT;
ALTER TABLE session_delivery ADD COLUMN archive_cutoff TEXT;
ALTER TABLE session_delivery ADD COLUMN archive_batch TEXT;
ALTER TABLE session_delivery ADD COLUMN archive_operator TEXT;
CREATE INDEX IF NOT EXISTS idx_session_delivery_archived
  ON session_delivery(key_id, session_name, archived_at) WHERE archived_at IS NOT NULL;
