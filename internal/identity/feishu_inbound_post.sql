-- Feishu inbound post (S-FEISHU-IMAGE-SLICE2) extends the binding table additively.
-- kind distinguishes single-image ('image', default) from post ('post') rows.
-- post rows carry the extracted text and ordered part records. image_key is ''
-- so the existing (bot_channel_id,message_id,image_key) unique index yields one
-- post row per message. Existing rows keep byte-identical semantics (defaults).
-- No new table, no index change. fileservice and SQLite are untouched.
ALTER TABLE np_feishu_media_binding ADD COLUMN IF NOT EXISTS kind text NOT NULL DEFAULT 'image';
ALTER TABLE np_feishu_media_binding ADD COLUMN IF NOT EXISTS text_content text NOT NULL DEFAULT '';
ALTER TABLE np_feishu_media_binding ADD COLUMN IF NOT EXISTS parts_json text NOT NULL DEFAULT '';
