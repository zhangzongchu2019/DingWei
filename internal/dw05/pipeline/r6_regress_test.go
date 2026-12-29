package pipeline_test

import (
	"context"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/wire"
)

func TestR6RegressP02BodyDigestNotChecked(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	// 签名覆盖的是 ContentDigest，这里让它与**实际正文**对不上：
	// 信封声称的是 "宣称的正文" 的摘要，实际带的正文却是另一段。
	m := f.SignedMessage(t, "m-1", []byte("宣称的正文"), nil)
	m.Body = []byte("实际带来的另一段正文")

	adm, err := f.Node.Admit(ctx, dwtest.DeviceA, m)
	if err == nil {
		t.Fatalf("目标断言失败: 正文与信封摘要对不上，仍被受理（账本新增 %d 行，状态 %s）",
			adm.LedgerRowsAdded, adm.Segment.State)
	}
}

func TestR6RegressP16LedgerLinkNotPersisted(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	body := []byte("正文")
	if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-1", body, dwtest.BaselineDeclared())); err != nil {
		t.Fatal(err)
	}
	var (
		dev, kind, ref string
		gen            int64
	)
	row, err := f.Node.Hub.QueryRow(ctx,
		`SELECT link_device, auth_kind, auth_ref, auth_generation
           FROM dw05_messages WHERE msg_id = ?`, "m-1")
	if err != nil {
		t.Fatalf("目标断言失败: 账本行上查不到关联字段: %v", err)
	}
	if err := row.Scan(&dev, &kind, &ref, &gen); err != nil {
		t.Fatalf("目标断言失败: 账本行上查不到关联字段: %v", err)
	}
	if dev == "" || kind == "" || ref == "" || gen == 0 {
		t.Fatalf("目标断言失败: 关联字段没真实落账: dev=%q kind=%q ref=%q gen=%d",
			dev, kind, ref, gen)
	}
	_ = wire.BodyDigest(body)
}
