package pipeline_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/store"
)

// TestR11_AdmitWorksOnAMigratedOldDatabase 核那条回归：
// 旧库升上来之后，整条受理通路（含写 submission 流水）必须照常走完。
func TestR11_AdmitWorksOnAMigratedOldDatabase(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()

	// 一、先造一对「旧版」库文件：表在、新列不在。
	for name, schema := range map[string]string{
		"hub.db":    oldHubSchemaForPipeline,
		"bridge.db": oldBridgeSchemaForPipeline,
	} {
		db, err := store.OpenRaw(ctx, filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, schema); err != nil {
			t.Fatal(err)
		}
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
	}

	// 二、按当前这一版在**同一个目录**上开机器：迁移要自动跑。
	f := dwtest.NewFixtureAt(t, dir)

	// 三、整条受理通路跑一遍。
	adm, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-r11old", []byte("正文"), nil))
	if err != nil {
		t.Fatalf("目标断言失败: 旧库迁移之后受理仍然失败: %v", err)
	}
	if !adm.Accepted || !adm.Enqueued {
		t.Fatalf("目标断言失败: 旧库上的受理没走完: %+v", adm)
	}
	st, err := f.Node.Ledger.State(ctx, dwtest.Recipient, "m-r11old")
	if err != nil {
		t.Fatal(err)
	}
	if st != ledger.Stored {
		t.Fatalf("应为 stored，实为 %s", st)
	}
	// 四、流水上那条 submission 要带得上 attempt 相关的新列（写得进去即可）。
	events, err := f.Node.Ledger.Events(ctx, dwtest.Recipient, "m-r11old")
	if err != nil {
		t.Fatalf("目标断言失败: 旧库上读流水失败: %v", err)
	}
	if len(events) == 0 {
		t.Fatal("目标断言失败: 旧库上一条流水都没写出来")
	}
}

const oldHubSchemaForPipeline = `
CREATE TABLE IF NOT EXISTS dw05_ledger_events (
    recipient_principal TEXT NOT NULL,
    msg_id              TEXT NOT NULL,
    seq                 INTEGER NOT NULL,
    kind                TEXT NOT NULL,
    device_id           TEXT NOT NULL DEFAULT '',
    agent_id            TEXT NOT NULL DEFAULT '',
    outcome             TEXT NOT NULL DEFAULT '',
    detail              TEXT NOT NULL DEFAULT '',
    at_ms               INTEGER NOT NULL,
    PRIMARY KEY (recipient_principal, msg_id, seq)
);
CREATE TABLE IF NOT EXISTS dw05_handoff_claims (
    recipient_principal TEXT NOT NULL,
    msg_id              TEXT NOT NULL,
    device_id           TEXT NOT NULL,
    claimed_ms          INTEGER NOT NULL,
    PRIMARY KEY (recipient_principal, msg_id)
);
`

const oldBridgeSchemaForPipeline = `
CREATE TABLE IF NOT EXISTS dw05_inbox (
    recipient_principal TEXT NOT NULL,
    msg_id              TEXT NOT NULL,
    sender_principal    TEXT NOT NULL,
    content_digest      TEXT NOT NULL,
    idem_key            TEXT NOT NULL,
    enqueued_at_ms      INTEGER NOT NULL,
    handed_to_agent     TEXT NOT NULL DEFAULT '',
    body                BLOB NOT NULL DEFAULT x'',
    PRIMARY KEY (recipient_principal, msg_id)
);
`
