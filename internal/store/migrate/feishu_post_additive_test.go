package migrate

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/repo"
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

// r4OldColumnSnapshot serializes the 20 pre-0127 columns (name/type/nullability/
// default/ordinal) so a before/after byte comparison proves 0127 left every old
// column definition untouched (R4 §18.3 row 7a, OLD_COLUMN_SCHEMA_CHANGED).
func r4OldColumnSnapshot(ctx context.Context, pool *repo.Pool, t *testing.T) string {
	t.Helper()
	rows, err := pool.Query(ctx, testCtx(t), `SELECT column_name, data_type, is_nullable, coalesce(column_default,''), ordinal_position FROM information_schema.columns WHERE table_name='np_feishu_media_binding' AND column_name NOT IN ('kind','text_content','parts_json') ORDER BY ordinal_position`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var b strings.Builder
	for rows.Next() {
		var name, typ, nullable, def string
		var ord int
		if err := rows.Scan(&name, &typ, &nullable, &def, &ord); err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&b, "%s|%s|%s|%s|%d\n", name, typ, nullable, def, ord)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// r4OldIndexSnapshot serializes every index on the binding table (name+indexdef)
// for a before/after byte comparison (R4 §18.3 row 7b, OLD_INDEX_SCHEMA_CHANGED).
func r4OldIndexSnapshot(ctx context.Context, pool *repo.Pool, t *testing.T) string {
	t.Helper()
	rows, err := pool.Query(ctx, testCtx(t), `SELECT indexname, indexdef FROM pg_indexes WHERE tablename='np_feishu_media_binding' ORDER BY indexname`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var b strings.Builder
	for rows.Next() {
		var name, def string
		if err := rows.Scan(&name, &def); err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&b, "%s|%s\n", name, def)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// TestFeishuPost0127OldSchemaUnchanged (R4 §18.3 rows 7a/7b, k31 ee2873a1 item 2):
// 0127 is purely additive — the 20 old columns and all three old indexes
// (pkey/msg-unique/expiry) are byte-identical before vs after, the three-key
// unique constraint still rejects a duplicate, and an old row's bytes are
// unchanged. Knives R4-MIG-01 (alter an old column) and R4-MIG-02 (drop/rebuild
// an old index) red on OLD_COLUMN_SCHEMA_CHANGED / OLD_INDEX_SCHEMA_CHANGED /
// OLD_INDEX_BEHAVIOR_CHANGED respectively; the old-row default knife k25 does
// not necessarily red on these, which is exactly the gap k31 flagged.
func TestFeishuPost0127OldSchemaUnchanged(t *testing.T) {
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
	colsBefore := r4OldColumnSnapshot(ctx, pool, t)
	idxBefore := r4OldIndexSnapshot(ctx, pool, t)
	if !strings.Contains(idxBefore, "np_feishu_media_binding_pkey|") || !strings.Contains(idxBefore, "np_feishu_media_binding_msg|") || !strings.Contains(idxBefore, "np_feishu_media_binding_expiry|") {
		t.Fatalf("OLD_INDEX_SET_INCOMPLETE %q", idxBefore)
	}
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	insertOld := `INSERT INTO np_feishu_media_binding(id,bot_channel_id,message_id,image_key,manifest_sha,asset_sha,file_id,media_type,width,height,size_bytes,tenant,sender_open_id,app_id,content_sha,manifest_json,state,delivery_id,created_at,expires_at) VALUES($1,'bot1','om_old','img_old','','','','',0,0,0,'t1','ou1','app1','','','pending','',$2,$3)`
	if _, err = pool.Exec(ctx, testCtx(t), insertOld, "old1", now, now.Add(7*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	report, err := Migrate(ctx, pool, HubDomains())
	if err != nil || len(report.Applied) != 1 || report.Applied[0] != "0127_feishu_inbound_post.sql" {
		t.Fatalf("POST_0127_ONLY_NEW_APPLIED %v err=%v", report.Applied, err)
	}
	if colsAfter := r4OldColumnSnapshot(ctx, pool, t); colsAfter != colsBefore {
		t.Fatalf("OLD_COLUMN_SCHEMA_CHANGED\nbefore=%q\nafter=%q", colsBefore, colsAfter)
	}
	if idxAfter := r4OldIndexSnapshot(ctx, pool, t); idxAfter != idxBefore {
		t.Fatalf("OLD_INDEX_SCHEMA_CHANGED\nbefore=%q\nafter=%q", idxBefore, idxAfter)
	}
	if _, err = pool.Exec(ctx, testCtx(t), insertOld, "dup1", now, now.Add(7*24*time.Hour)); err == nil {
		t.Fatalf("OLD_INDEX_BEHAVIOR_CHANGED duplicate three-key insert accepted")
	} else if !strings.Contains(err.Error(), "duplicate key") && !strings.Contains(err.Error(), "23505") {
		t.Fatalf("OLD_INDEX_BEHAVIOR_CHANGED unexpected err %v", err)
	}
	var imageKey, state, kind string
	row, err := pool.QueryRow(ctx, testCtx(t), `SELECT image_key, state, kind FROM np_feishu_media_binding WHERE id='old1'`)
	if err != nil {
		t.Fatal(err)
	}
	if err = row.Scan(&imageKey, &state, &kind); err != nil {
		t.Fatal(err)
	}
	if imageKey != "img_old" || state != "pending" || kind != "image" {
		t.Fatalf("OLD_INDEX_BEHAVIOR_CHANGED old row mutated key=%q state=%q kind=%q", imageKey, state, kind)
	}
}
