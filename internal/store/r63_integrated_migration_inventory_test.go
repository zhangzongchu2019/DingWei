package store

import (
	"strings"
	"testing"
)

// 固定 r64a 基线清单不从待测账本反推期望；本集成按组长分配
// 保留飞书 A 的 0083、未知投递的 0084，追加 B 的 0085 与 P2d 的 0086，不挪号、不漏项。
func TestR63IntegratedMigrationInventory(t *testing.T) {
	entries, err := migrationFS.ReadDir("migrations")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 85 {
		t.Fatalf("r63 application migrations=%d want85 (r63 81 + FR1 0083 + unknown 0084 + external result 0085 + P2d 0086)", len(entries))
	}
	tail := []string{"0078_hub_failure_notice_outbox.sql", "0079_hub_failure_notice_view_projection.sql", "0080_hub_failure_notice_sender_route.sql", "0081_n6_sender_identity.sql", "0082_c5_delivery_archive.sql", "0083_feishu_reply_route_refs.sql", "0084_unknown_delivery_operations.sql", "0085_external_send_result.sql", "0086_delivery_withdraw.sql"}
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
