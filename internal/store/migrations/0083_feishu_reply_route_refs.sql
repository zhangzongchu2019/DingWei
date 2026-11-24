-- Internal references only. Authority and frozen decisions live in identity PG.
ALTER TABLE message ADD COLUMN fr1_intent_id TEXT NOT NULL DEFAULT '';
ALTER TABLE session_delivery ADD COLUMN fr1_operation_id TEXT NOT NULL DEFAULT '';
CREATE UNIQUE INDEX session_delivery_fr1_operation ON session_delivery(fr1_operation_id) WHERE fr1_operation_id<>'';
-- app_config also has generic Console upsert/CAS/delete entrypoints. They must
-- not turn the irreversible enable latch back into an apparent legacy state.
CREATE TRIGGER fr1_guard_no_reset BEFORE UPDATE ON app_config
WHEN OLD.key='fr1_guard_required' AND OLD.value_json='true'
 AND (NEW.key<>OLD.key OR NEW.value_json IS NOT 'true')
BEGIN SELECT RAISE(ABORT,'fr1_guard_latch_irreversible'); END;
CREATE TRIGGER fr1_guard_no_delete BEFORE DELETE ON app_config
WHEN OLD.key='fr1_guard_required' AND OLD.value_json='true'
BEGIN SELECT RAISE(ABORT,'fr1_guard_latch_irreversible'); END;
