package pipeline_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/binding"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtime"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/envelope"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/wire"
)

func TestR7_P02_StoredNeedsTheBridgeReceipt(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)

	if err := f.Node.Bridge.Close(); err != nil {
		t.Fatal(err)
	}

	m := f.SignedMessage(t, "m-nobridge", []byte("正文"), nil)
	_, err := f.Node.Admit(ctx, dwtest.DeviceA, m)
	if err == nil {
		t.Fatal("本机写不了收件箱时，这一次受理不该报成功")
	}

	// 🔴 受理本身要留下来（Hub 待投不能丢），但状态**不得**是 stored。
	st, err := f.Node.Ledger.State(ctx, dwtest.Recipient, "m-nobridge")
	if err != nil {
		t.Fatalf("Hub 侧应当留下了受理: %v", err)
	}
	if st != ledger.Accepted {
		t.Fatalf("目标断言失败: 本机没有收件箱，状态却是 %s（应为 accepted）", st)
	}
	receipts, err := f.Node.Ledger.EnqueueReceipts(ctx, dwtest.Recipient, "m-nobridge")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range receipts {
		if !r.Invalidated {
			t.Fatalf("目标断言失败: 本机没有收件箱，Hub 却记了一份可用入队凭据: %+v", r)
		}
	}
	// 待投意图留着，等得到 bridge 的凭据再认。
	pending, err := f.Node.Ledger.PendingDeliveries(ctx, dwtest.Recipient, "m-nobridge")
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) == 0 {
		t.Fatal("目标断言失败: 待投意图没有落盘，这条消息此后没人接得上")
	}
	for _, p := range pending {
		if p.Confirmed {
			t.Fatalf("目标断言失败: bridge 没写成，待投意图却已标为已确认: %+v", p)
		}
	}
}

// TestR7_P02_SameSignatureCannotBeReadmittedAfterAcceptance 核：
// 受理已经提交之后，同一条签名 MUST NOT 被再受理一次。
func TestR7_P02_SameSignatureCannotBeReadmittedAfterAcceptance(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	if err := f.Node.Bridge.Close(); err != nil {
		t.Fatal(err)
	}
	m := f.SignedMessage(t, "m-sig", []byte("正文"), nil)
	if _, err := f.Node.Admit(ctx, dwtest.DeviceA, m); err == nil {
		t.Fatal("bridge 写不了时这一次应当报失败")
	}
	// 受理已提交 → 同签名重试必须被判重放。
	_, err := f.Node.Admit(ctx, dwtest.DeviceA, m)
	if !errors.Is(err, envelope.ErrReplay) && !errors.Is(err, ledger.ErrReplay) {
		t.Fatalf("目标断言失败: 受理已提交，同一条签名却还能再受理一次（err=%v）", err)
	}
}

// 🔴 放在提交之外就留了一个窗口：读完资格、还没提交的那段时间里绑定被撤销或
// 代际被推进，这一笔照样提交得下去。
func TestR7_P02_EligibilityAndBindingCheckedInsideTheTransaction(t *testing.T) {
	ctx := context.Background()

	t.Run("代际在受理前被推进即拒", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		m := f.SignedMessage(t, "m-gen", []byte("正文"), nil)
		res, err := f.Node.Verifier.Verify(ctx, m.Verified)
		if err != nil {
			t.Fatal(err)
		}
		// 验签之后把收件设备的绑定代际推进一格。
		devices, err := f.Node.Bindings.Devices(ctx, dwtest.Recipient)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range devices {
			if d.DeviceID != dwtest.DeviceA {
				continue
			}
			d.AuthGeneration = 9
			if err := f.Node.Bindings.Upsert(ctx, d); err != nil {
				t.Fatal(err)
			}
		}
		_, err = f.Node.Ledger.AdmitAtomic(ctx, ledger.AdmitParams{
			SignatureKey: res.SignatureKey,
			Device:       dwtest.DeviceA,
			// 按验签那一刻读到的代际（1）去提交。
			DeviceGeneration: 1,
			Message: ledger.Message{
				MessageID: "m-gen", Sender: dwtest.Sender, Recipient: dwtest.Recipient,
				ContentDigest: m.Verified.ContentDigest, Body: m.Body,
			},
		})
		if !errors.Is(err, ledger.ErrBindingVersionChanged) {
			t.Fatalf("目标断言失败: 绑定代际已变，受理却照样提交（err=%v）", err)
		}
	})

	t.Run("绑定在受理前被撤销即拒", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		m := f.SignedMessage(t, "m-rev", []byte("正文"), nil)
		res, err := f.Node.Verifier.Verify(ctx, m.Verified)
		if err != nil {
			t.Fatal(err)
		}
		if err := f.Node.Bindings.Revoke(ctx, dwtest.Recipient, dwtest.DeviceA); err != nil {
			t.Fatal(err)
		}
		_, err = f.Node.Ledger.AdmitAtomic(ctx, ledger.AdmitParams{
			SignatureKey: res.SignatureKey, Device: dwtest.DeviceA,
			DeviceGeneration: 1,
			Message: ledger.Message{
				MessageID: "m-rev", Sender: dwtest.Sender, Recipient: dwtest.Recipient,
				ContentDigest: m.Verified.ContentDigest, Body: m.Body,
			},
		})
		if !errors.Is(err, ledger.ErrDeviceNotEligible) &&
			!errors.Is(err, ledger.ErrBindingVersionChanged) {
			t.Fatalf("目标断言失败: 绑定已撤销，受理却照样提交（err=%v）", err)
		}
	})
}

// TestR7_P02_ReadmitWithInvalidatedHistoryGoesThroughSameKeyRequeue 核：
// 失效历史的同 ID 受理走**同键续投**，并核冻结的收发主体、摘要与回复关联。
func TestR7_P02_ReadmitWithInvalidatedHistoryGoesThroughSameKeyRequeue(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	body := []byte("原件正文")

	first, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-again", body, nil))
	if err != nil {
		t.Fatal(err)
	}
	// 把那条记录失效掉（队列丢失）。
	if _, err := f.Node.Ledger.InvalidateEnqueue(ctx, dwtest.Recipient, "m-again",
		dwtest.DeviceA, ledger.ReasonQueueLost); err != nil {
		t.Fatal(err)
	}

	// 同一条消息 ID 再来一次（新签名、同正文）：必须走同键续投，键不变。
	// 推进时钟让它是一条**新签名**，否则先撞上签名重放、测不到续投。
	f.Clock.Advance(time.Second)
	again, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-again", body, nil))
	if err != nil {
		t.Fatalf("失效历史之后的同 ID 受理应走同键续投: %v", err)
	}
	if again.EnqueueReceipt.IdemKey != first.EnqueueReceipt.IdemKey {
		t.Fatalf("目标断言失败: 续投换了幂等键: %q → %q",
			first.EnqueueReceipt.IdemKey, again.EnqueueReceipt.IdemKey)
	}
	if again.EnqueueReceipt.Attempt != first.EnqueueReceipt.Attempt+1 {
		t.Fatalf("续投应另起一次 attempt: %d → %d",
			first.EnqueueReceipt.Attempt, again.EnqueueReceipt.Attempt)
	}

	// 冻结的收发主体、摘要与回复关联都要核。
	for name, broken := range map[string]func(wire.Message) wire.Message{
		"换了发件主体": func(m wire.Message) wire.Message {
			m.Verified.Sender = "ou_someone_else"
			return m
		},
		"换了回复关联": func(m wire.Message) wire.Message {
			m.Verified.InReplyTo = "m-other"
			return m
		},
	} {
		t.Run(name, func(t *testing.T) {
			g := dwtest.NewFixture(t)
			if _, err := g.Node.Admit(ctx, dwtest.DeviceA,
				g.SignedMessage(t, "m-frozen", body, nil)); err != nil {
				t.Fatal(err)
			}
			if _, err := g.Node.Ledger.InvalidateEnqueue(ctx, dwtest.Recipient,
				"m-frozen", dwtest.DeviceA, ledger.ReasonQueueLost); err != nil {
				t.Fatal(err)
			}
			// 重新签一条：同 ID、同正文，但改掉一个冻结项。
			g.Clock.Advance(time.Second)
			m := broken(g.SignedMessage(t, "m-frozen", body, nil))
			// 改完要重新签名，否则会先被验签挡掉（那样测的就不是冻结项了）。
			signed, err := envelope.Sign(g.Keys.Priv, m.Verified)
			if err != nil {
				t.Fatal(err)
			}
			m.Verified = signed
			if _, err := g.Node.Admit(ctx, dwtest.DeviceA, m); err == nil {
				t.Fatalf("目标断言失败: %s 的同 ID 受理竟被接受", name)
			}
		})
	}
}

// TestR7_P14_LogoutKeepsHubAcceptance 核：
// 设备注销只该挡住**新入队与交接**，MUST NOT 连 Hub 受理一起挡掉。
func TestR7_P14_LogoutKeepsHubAcceptance(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	if err := f.Node.Ledger.OnLogout(ctx, dwtest.Recipient, dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	m := f.SignedMessage(t, "m-loggedout", []byte("正文"), nil)
	out, err := f.Node.Admit(ctx, dwtest.DeviceA, m)
	if err != nil {
		t.Fatalf("目标断言失败: 设备注销把 Hub 受理一起拒掉了: %v", err)
	}
	if out.MayEnqueue {
		t.Fatal("目标断言失败: 已注销的设备被报成可新入队")
	}
	if !out.Accepted {
		t.Fatal("目标断言失败: 受理已提交，却没报成已受理")
	}
	if out.Reason == "" {
		t.Fatal("不可投必须给出原因")
	}
	// Hub 受理与待投意图都要在。
	st, err := f.Node.Ledger.State(ctx, dwtest.Recipient, "m-loggedout")
	if err != nil {
		t.Fatalf("目标断言失败: Hub 侧没有留下受理: %v", err)
	}
	if st != ledger.Accepted {
		t.Fatalf("应停在 accepted，实为 %s", st)
	}
	pending, err := f.Node.Ledger.PendingDeliveries(ctx, dwtest.Recipient, "m-loggedout")
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) == 0 {
		t.Fatal("目标断言失败: 待投意图没有落盘")
	}
	for _, p := range pending {
		if p.Confirmed {
			t.Fatalf("注销期间不得确认待投: %+v", p)
		}
	}
	// 入队与交接都不得发生。
	receipts, err := f.Node.Ledger.EnqueueReceipts(ctx, dwtest.Recipient, "m-loggedout")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range receipts {
		if !r.Invalidated {
			t.Fatalf("目标断言失败: 已注销的设备上记了一份可用入队凭据: %+v", r)
		}
	}
	if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-loggedout"); n != 0 {
		t.Fatalf("目标断言失败: 留下了 %d 份交接凭据", n)
	}
	if _, err := f.Node.InboxBody(ctx, dwtest.Recipient, "m-loggedout"); err == nil {
		t.Fatal("目标断言失败: 已注销的设备上写了收件箱")
	}
}

func TestR7_P14_NodeGateRequiresEligibilityAndTrustedRoute(t *testing.T) {
	ctx := context.Background()

	t.Run("路由回收件箱就不放行", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		// 夹具默认没有指向 bot 的路由规则：解析结果是回收件箱。
		if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
			f.SignedMessage(t, "m-inbox", []byte("正文"), nil)); err != nil {
			t.Fatal(err)
		}
		_, ok, reason, err := f.Node.Gate().MayHandoff(ctx, dwtest.Recipient,
			"m-inbox", dwtest.DeviceA)
		if err != nil {
			t.Fatal(err)
		}
		if ok {
			t.Fatal("目标断言失败: 路由回收件箱，闸门却放行了交接")
		}
		if reason == "" {
			t.Fatal("不放行必须给出原因")
		}
	})

	t.Run("设备没资格就不放行", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
			f.SignedMessage(t, "m-off", []byte("正文"), nil)); err != nil {
			t.Fatal(err)
		}
		if err := f.Node.Ledger.OnLogout(ctx, dwtest.Recipient, dwtest.DeviceA); err != nil {
			t.Fatal(err)
		}
		_, ok, _, err := f.Node.Gate().MayHandoff(ctx, dwtest.Recipient, "m-off",
			dwtest.DeviceA)
		if err != nil {
			t.Fatal(err)
		}
		if ok {
			t.Fatal("目标断言失败: 设备已注销，闸门却放行了交接")
		}
	})
}

var _ = binding.Record{}
var _ = dwtime.Millis
