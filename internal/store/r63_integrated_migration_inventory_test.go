package store

import (
	"strings"
	"testing"
)

// 固定 r64a 基线清单不从待测账本反推期望；本分支另有组长分配的
// 0084。0083 属飞书 A，尚未并入本地基线，不能挪号或虚构该迁移。
func TestR63IntegratedMigrationInventory(t *testing.T) {
	entries, err := migrationFS.ReadDir("migrations")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 83 {
		t.Fatalf("r63 application migrations=%d want83 (r63 81 + FR1 0083 + unknown 0084)", len(entries))
	}
	tail := []string{"0078_hub_failure_notice_outbox.sql", "0079_hub_failure_notice_view_projection.sql", "0080_hub_failure_notice_sender_route.sql", "0081_n6_sender_identity.sql", "0082_c5_delivery_archive.sql", "0083_feishu_reply_route_refs.sql", "0084_unknown_delivery_operations.sql"}
	var got []string
	for _, e := range entries {
		if strings.Compare(e.Name(), "0078_") >= 0 {
			got = append(got, e.Name())
		}
	}
	if strings.Join(got, ",") != strings.Join(tail, ",") {
		t.Fatalf("r63 app migration tail=%v want=%v", got, tail)
	}
}
