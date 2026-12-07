package migrate

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/store/pgtest"
)

// OLD_ROW_DEFAULT_NOT_IMAGE (R2 F-FIS2-03 row 7, k25): 0127 is purely additive —
// a binding row written before 0127 keeps kind='image' and empty text/parts after
// the migration, and the original unique index semantics are unchanged.
func TestFeishuPost0127OldRowDefaults(t *testing.T) {
	ctx := context.Background()
	pool := testSchema(t, pgtest.DSN(t))
	entries, err := LedgerInDomains(HubDomains())
	if err != nil {
		t.Fatal(err)
	}
	var previous []Entry
	var ddl string
	for _, entry := range entries {
		if entry.Name == "0127_feishu_inbound_post.sql" {
			ddl = entry.Body
		} else {
			previous = append(previous, entry)
		}
	}
	if ddl == "" {
		t.Fatal("POST_0127_ENTRY_MISSING")
	}
	if _, err = MigrateEntries(ctx, pool, previous, nil); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	if _, err = pool.Exec(ctx, testCtx(t), `INSERT INTO np_feishu_media_binding(id,bot_channel_id,message_id,image_key,manifest_sha,asset_sha,file_id,media_type,width,height,size_bytes,tenant,sender_open_id,app_id,content_sha,manifest_json,state,delivery_id,created_at,expires_at) VALUES('old1','bot1','om_old','img_old','','','','',0,0,0,'t1','ou1','app1','','','pending','',$1,$2)`, now, now.Add(7*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	report, err := Migrate(ctx, pool, HubDomains())
	if err != nil || len(report.Applied) != 1 || report.Applied[0] != "0127_feishu_inbound_post.sql" {
		t.Fatalf("POST_0127_ONLY_NEW_APPLIED %v err=%v", report.Applied, err)
	}
	var kind, textContent, partsJSON, imageKey, state string
	row, err := pool.QueryRow(ctx, testCtx(t), `SELECT kind,text_content,parts_json,image_key,state FROM np_feishu_media_binding WHERE id='old1'`)
	if err != nil {
		t.Fatal(err)
	}
	if err = row.Scan(&kind, &textContent, &partsJSON, &imageKey, &state); err != nil {
		t.Fatal(err)
	}
	if kind != "image" {
		t.Fatalf("OLD_ROW_DEFAULT_NOT_IMAGE kind=%q", kind)
	}
	if textContent != "" || partsJSON != "" {
		t.Fatalf("OLD_ROW_NEW_COLS_NOT_EMPTY text=%q parts=%q", textContent, partsJSON)
	}
	if imageKey != "img_old" || state != "pending" {
		t.Fatalf("OLD_ROW_MUTATED key=%q state=%q", imageKey, state)
	}
	var indexDef string
	idxRow, err := pool.QueryRow(ctx, testCtx(t), `SELECT indexdef FROM pg_indexes WHERE indexname='np_feishu_media_binding_msg'`)
	if err != nil {
		t.Fatal(err)
	}
	if err = idxRow.Scan(&indexDef); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(indexDef, "CREATE UNIQUE INDEX np_feishu_media_binding_msg ON ") || !strings.HasSuffix(indexDef, "USING btree (bot_channel_id, message_id, image_key)") {
		t.Fatalf("OLD_INDEX_CHANGED %q", indexDef)
	}
}
