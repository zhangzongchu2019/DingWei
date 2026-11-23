-- Internal references only. Authority and frozen decisions live in identity PG.
ALTER TABLE message ADD COLUMN fr1_intent_id TEXT NOT NULL DEFAULT '';
ALTER TABLE session_delivery ADD COLUMN fr1_operation_id TEXT NOT NULL DEFAULT '';
CREATE UNIQUE INDEX session_delivery_fr1_operation ON session_delivery(fr1_operation_id) WHERE fr1_operation_id<>'';
