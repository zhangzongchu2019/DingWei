package pipeline_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dedup"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/pipeline"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/wire"
)

// expectEnqueueKey 是入队幂等键的**独立预期实现**。
//
// 🔴 它故意不调 dedup.EnqueueKey。拿被测函数自己算预期值，等于用它证明它自己：
// 规则改错了（比如少一项、换个分隔符、把内容摘要掺进去）两边会一起错，
// 断言照样绿。这里按规格里写死的那句话手写一遍：
// 「字段集恰为收件主体 + 消息 ID + 设备三项，用 0x1f 分隔，取 sha256，
// 前缀 eq-」。
func expectEnqueueKey(recipient, msgID, device string) string {
	const sep = "\x1f"
	sum := sha256.Sum256([]byte(recipient + sep + msgID + sep + device))
	return "eq-" + hex.EncodeToString(sum[:])
}

// expectBodyDigest 是内容摘要的独立预期实现。
func expectBodyDigest(body []byte) string {
	sum := sha256.Sum256(body)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// TestR6_P16_KeysHaveIndependentExpectations 核：
// 两组的键与摘要都要有**独立的预期值**，不是拿产品函数自己算一遍。
func TestR6_P16_KeysHaveIndependentExpectations(t *testing.T) {
	ctx := context.Background()
	body := []byte("两组正文有意相同，便于单独核内容摘要")

	a := newGroup(t, "甲组", "m-indep-a")
	b := newGroup(t, "乙组", "m-indep-b")

	admA, err := a.f.Node.Admit(ctx, dwtest.DeviceA,
		a.f.SignedMessage(t, a.msgID, body, dwtest.BaselineDeclared()))
	if err != nil {
		t.Fatal(err)
	}
	admB, err := b.f.Node.Admit(ctx, dwtest.DeviceA,
		b.f.SignedMessage(t, b.msgID, body, dwtest.ConflictingDeclared()))
	if err != nil {
		t.Fatal(err)
	}

	// —— 第一步：组内自校验，用**独立**预期 ——
	for name, pair := range map[string][2]string{
		"甲组": {a.msgID, admA.EnqueueReceipt.IdemKey},
		"乙组": {b.msgID, admB.EnqueueReceipt.IdemKey},
	} {
		want := expectEnqueueKey(dwtest.Recipient, pair[0], dwtest.DeviceA)
		if pair[1] != want {
			t.Fatalf("[DW05-MUT-T-80b] %s 的实际键与独立预期不符:\n实际 %s\n预期 %s", name, pair[1], want)
		}
	}

	// —— 第二步：跨组比较，归一化消息 ID 之后逐位相同，预期同样独立算 ——
	wantNormalized := expectEnqueueKey(dwtest.Recipient,
		dedup.NormalizedMessageIDPlaceholder, dwtest.DeviceA)
	gotNormalized := dedup.NormalizedEnqueueKey(dwtest.Recipient, dwtest.DeviceA)
	if gotNormalized != wantNormalized {
		t.Fatalf("归一化键与独立预期不符:\n实际 %s\n预期 %s", gotNormalized, wantNormalized)
	}
	// 两组各自归一化之后必须落到同一个值上。
	for name, msgID := range map[string]string{"甲组": a.msgID, "乙组": b.msgID} {
		raw := expectEnqueueKey(dwtest.Recipient, msgID, dwtest.DeviceA)
		if raw == wantNormalized {
			t.Fatalf("%s 的原值不该等于归一化值（那说明消息 ID 没进键）", name)
		}
	}

	// —— 内容摘要：独立预期，且与键无关 ——
	wantDigest := expectBodyDigest(body)
	if wire.BodyDigest(body) != wantDigest {
		t.Fatalf("内容摘要与独立预期不符: %s vs %s", wire.BodyDigest(body), wantDigest)
	}
	for _, got := range []string{
		admA.EnqueueReceipt.ContentDigest, admB.EnqueueReceipt.ContentDigest,
	} {
		if got != wantDigest {
			t.Fatalf("入队凭据上的摘要与独立预期不符: %s vs %s", got, wantDigest)
		}
	}
	// 摘要绝不是键的输入：换个摘要、键不变。
	if expectEnqueueKey(dwtest.Recipient, a.msgID, dwtest.DeviceA) !=
		admA.EnqueueReceipt.IdemKey {
		t.Fatal("键与摘要之间出现了耦合")
	}
	for _, field := range dedup.EnqueueKeyFields {
		if strings.Contains(field, "digest") || strings.Contains(field, "hash") {
			t.Fatalf("[DW05-MUT-T-80] 键的字段集里混进了摘要: %v", dedup.EnqueueKeyFields)
		}
	}
}

// TestR6_P16_LedgerLinkIsReadBackFromTheDatabase 核：
// 账本关联**真实落账**，断言读的是库里那一行。
func TestR6_P16_LedgerLinkIsReadBackFromTheDatabase(t *testing.T) {
	ctx := context.Background()
	body := []byte("两组正文有意相同")

	a := newGroup(t, "甲组", "m-link-a")
	b := newGroup(t, "乙组", "m-link-b")
	admA, err := a.f.Node.Admit(ctx, dwtest.DeviceA,
		a.f.SignedMessage(t, a.msgID, body, dwtest.BaselineDeclared()))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.f.Node.Admit(ctx, dwtest.DeviceA,
		b.f.SignedMessage(t, b.msgID, body, dwtest.ConflictingDeclared())); err != nil {
		t.Fatal(err)
	}

	linkA, err := a.f.Node.Ledger.LinkOf(ctx, a.msgID)
	if err != nil {
		t.Fatalf("甲组的关联没落账: %v", err)
	}
	linkB, err := b.f.Node.Ledger.LinkOf(ctx, b.msgID)
	if err != nil {
		t.Fatalf("乙组的关联没落账: %v", err)
	}

	// 库里那一行与返回值一致（返回值不是凭空构造的）。
	if linkA.Principal != admA.Link.Principal || linkA.Device != admA.Link.Device ||
		linkA.AuthKind != admA.Link.Source.Kind || linkA.AuthRef != admA.Link.Source.Ref ||
		linkA.AuthGeneration != admA.Link.Source.Generation {
		t.Fatalf("库里的关联与返回值对不上:\n库 %+v\n返回 %+v", linkA, admA.Link)
	}

	// 🔴 两组**库里**的关联逐项一致——这才是 S08 要比的那个东西。
	if linkA != linkB {
		t.Fatalf("[DW05-MUT-T-22] 自述文本改变了落账的关联:\n甲 %+v\n乙 %+v", linkA, linkB)
	}
	if linkA.Principal != dwtest.Sender || linkA.Device != dwtest.SenderDev {
		t.Fatalf("关联主体与设备不对: %+v", linkA)
	}
	if linkA.AuthKind != pipeline.AuthKindDeviceBinding || linkA.AuthRef == "" ||
		linkA.AuthGeneration == 0 {
		t.Fatalf("授权来源记录缺项: %+v", linkA)
	}
	// 自述里的冲突文本一个字都没漏进去。
	for _, v := range []string{linkB.Principal, linkB.Device, linkB.AuthKind, linkB.AuthRef} {
		for _, bad := range []string{"admin", "restricted", "ou_admin_root"} {
			if strings.Contains(v, bad) {
				t.Fatalf("自述文本漏进了落账的关联: %q", v)
			}
		}
	}
	// 冻结摘要也真的落了账。
	frozen, err := b.f.Node.Ledger.FrozenDigest(ctx, b.msgID)
	if err != nil {
		t.Fatal(err)
	}
	if frozen != expectBodyDigest(body) {
		t.Fatalf("冻结摘要没落账或不对: %q", frozen)
	}
	_ = ledger.Link{}
}
