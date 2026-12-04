-- Feishu inbound media binding routes one validated private asset to one delivery.
-- Idempotent per native message+image_key. Terminal rows are tombstones kept
-- through the dedup window so a replayed event never re-downloads or re-dispatches.
-- State machine: pending (accepted, not yet downloaded) -> stored (validated and
-- saved) -> dispatched (bound to one delivery). pending/stored may also become
-- failed/expired tombstones. Asset columns are empty until completion.
-- app_id/content_sha bind the adapter-verified native identity at acceptance.
-- manifest_json holds the exact canonical manifest bytes serialized once at
-- completion (design 4.1: the helper recomputes SHA over these shipped bytes).
CREATE TABLE IF NOT EXISTS np_feishu_media_binding(id text PRIMARY KEY,bot_channel_id text NOT NULL,message_id text NOT NULL,image_key text NOT NULL,manifest_sha text NOT NULL,asset_sha text NOT NULL,file_id text NOT NULL,media_type text NOT NULL,width integer NOT NULL,height integer NOT NULL,size_bytes bigint NOT NULL,tenant text NOT NULL,sender_open_id text NOT NULL,app_id text NOT NULL DEFAULT '',content_sha text NOT NULL DEFAULT '',manifest_json text NOT NULL DEFAULT '',state text NOT NULL CHECK(state IN ('pending','stored','dispatched','failed','expired')),delivery_id text NOT NULL DEFAULT '',created_at timestamptz NOT NULL,expires_at timestamptz NOT NULL);
CREATE UNIQUE INDEX IF NOT EXISTS np_feishu_media_binding_msg ON np_feishu_media_binding(bot_channel_id,message_id,image_key);
CREATE INDEX IF NOT EXISTS np_feishu_media_binding_expiry ON np_feishu_media_binding(expires_at);
