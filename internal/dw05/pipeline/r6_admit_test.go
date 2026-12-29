package pipeline_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/authz"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtime"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/envelope"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/pipeline"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/routing"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/selfstated"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/wire"
)

// —— 正文一致性门 ——

// TestR6_P02_BodyDigestGate 核正文复算与拒绝判定。
func TestR6_P02_BodyDigestGate(t *testing.T) {
	ctx := context.Background()

	t.Run("正文与摘要相符时正常受理", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		body := []byte("一致的正文")
		adm, err := f.Node.Admit(ctx, dwtest.DeviceA,
			f.SignedMessage(t, "m-1", body, dwtest.BaselineDeclared()))
		if err != nil {
			t.Fatalf("一致的正文应被受理: %v", err)
		}
		if adm.EnqueueReceipt.ContentDigest != wire.BodyDigest(body) {
			t.Fatalf("入队凭据上的摘要应等于正文复算值: %q", adm.EnqueueReceipt.ContentDigest)
		}
	})

	t.Run("正文被换掉即拒", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		m := f.SignedMessage(t, "m-1", []byte("宣称的正文"), nil)
		m.Body = []byte("实际带来的另一段正文")
		_, err := f.Node.Admit(ctx, dwtest.DeviceA, m)
		if !errors.Is(err, pipeline.ErrBodyDigestMismatch) {
			t.Fatalf("[DW05-MUT-T-P02] 正文与信封摘要对不上必须拒，实为 %v", err)
		}
		// 被拒的消息一行账本都不许留。
		assertNoTrace(t, f, "m-1")
	})

	t.Run("正文被截短即拒", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		m := f.SignedMessage(t, "m-1", []byte("完整的正文内容"), nil)
		m.Body = m.Body[:3]
		if _, err := f.Node.Admit(ctx, dwtest.DeviceA, m); !errors.Is(
			err, pipeline.ErrBodyDigestMismatch) {
			t.Fatalf("[DW05-MUT-T-P02t] 截短的正文必须拒，实为 %v", err)
		}
		assertNoTrace(t, f, "m-1")
	})
}

// —— 明确授权门 ——

// denyingDecider 是一个「判定说不放行」的替身。
type denyingDecider struct{ reason string }

func (d denyingDecider) Decide(context.Context, envelope.Verified, envelope.Result) (authz.Decision, error) {
	return authz.Decision{Allow: false, Reason: d.reason, Route: authz.RouteInbox}, nil
}

func (d denyingDecider) RequireApproval(context.Context, envelope.Verified) authz.ApprovalRequirement {
	return authz.ApprovalRequirement{NeedsHumanConfirm: true,
		ConfirmerKind: authz.ConfirmerVerifiedHuman}
}

// TestR6_P02_AuthzAllowGate 核「不放行即拒」。
//
// 🔴 原先只看判定**有没有报错**：一个 Allow=false 的判定照样被当作通过，
// 消息继续受理、入队、甚至交接下去。
func TestR6_P02_AuthzAllowGate(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	f.Node.Decider = denyingDecider{reason: authz.ReasonScopeDenied}

	_, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-1", []byte("正文"), nil))
	if !errors.Is(err, pipeline.ErrNotAuthorized) {
		t.Fatalf("[DW05-MUT-T-P02b] 判定不放行时必须拒，实为 %v", err)
	}
	assertNoTrace(t, f, "m-1")
}

// —— 一致的授权快照 ——

// TestR6_P02_AuthzSnapshotIsTakenOnce 核授权快照只取一次。
//
// 做法：验签之后、判定之前把库里的授权范围抽掉。若判定再去库里读第二遍，
// 它读到的就是「没有授权」，于是会出现「验签放行、判定拒绝」的夹缝。
// 用了同一份快照就不会——判定看到的仍是验签那一刻的事实。
func TestR6_P02_AuthzSnapshotIsTakenOnce(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)

	signed := f.SignedMessage(t, "m-1", []byte("正文"), nil)
	res, err := f.Node.Verifier.Verify(ctx, signed.Verified)
	if err != nil {
		t.Fatalf("验签应过: %v", err)
	}
	if res.Principal.Principal != dwtest.Sender {
		t.Fatalf("验签结果里必须带主体快照，实为 %+v", res.Principal)
	}
	if len(res.Principal.GrantedScopes) == 0 {
		t.Fatal("验签结果里必须带授权范围快照")
	}

	// 验签之后把授权范围抽掉：这模拟「两次读取之间发生了撤销」。
	if _, err := f.Node.Hub.Exec(ctx,
		`UPDATE dw05_principals SET granted_scopes = '' WHERE principal = ?`,
		dwtest.Sender); err != nil {
		t.Fatal(err)
	}

	decision, err := f.Node.Decider.Decide(ctx, signed.Verified, res)
	if err != nil {
		t.Fatal(err)
	}
	if !decision.Allow {
		t.Fatalf("判定用的必须是验签那一刻的快照，实为 %+v（它去库里读了第二遍）", decision)
	}
	if decision.Generation != res.Principal.AuthGeneration {
		t.Fatalf("判定里的代际应取自快照: %d vs %d",
			decision.Generation, res.Principal.AuthGeneration)
	}
}

// —— 原子提交 ——

// TestR6_P02_AdmissionIsAtomic 核「去重、受理、待投件一个提交」。
func TestR6_P02_AdmissionIsAtomic(t *testing.T) {
	ctx := context.Background()

	t.Run("重放被拦下且不留痕", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		m := f.SignedMessage(t, "m-1", []byte("正文"), nil)
		if _, err := f.Node.Admit(ctx, dwtest.DeviceA, m); err != nil {
			t.Fatal(err)
		}
		// 原样重放：签名键相同，必须被拦下。
		_, err := f.Node.Admit(ctx, dwtest.DeviceA, m)
		if err == nil {
			t.Fatal("原样重放必须被拦下")
		}
		if !errors.Is(err, envelope.ErrReplay) && !errors.Is(err, ledger.ErrReplay) {
			t.Fatalf("重放的拒收原因要可区分，实为 %v", err)
		}
		// 账本上仍只有一行、一份入队凭据。
		receipts, err := f.Node.Ledger.EnqueueReceipts(ctx, dwtest.Recipient, "m-1")
		if err != nil {
			t.Fatal(err)
		}
		if len(receipts) != 1 {
			t.Fatalf("重放不得多出入队凭据，实为 %d 份", len(receipts))
		}
	})

	t.Run("受理在原子提交内部失败时去重也不留", func(t *testing.T) {
		// 🔴 这一条专打那个窗口：失败必须发生在**原子提交内部**，
		// 否则「去重先单独提交」这个变异在提交之前就返回了，咬不到。
		f := dwtest.NewFixture(t)
		if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
			f.SignedMessage(t, "m-1", []byte("第一份正文"), nil)); err != nil {
			t.Fatal(err)
		}
		// 同一个消息 ID、另一份正文：签名与去重键都是新的，
		// 但受理会在事务里撞上冻结摘要而回滚。
		second := f.SignedMessage(t, "m-1", []byte("第二份正文"), nil)
		if _, err := f.Node.Admit(ctx, dwtest.DeviceA, second); err == nil {
			t.Fatal("同一消息 ID 换正文必须被拒")
		}
		sigKey := dedupKeyOf(t, second)
		seen, err := f.Node.Seen.Seen(ctx, sigKey)
		if err != nil {
			t.Fatal(err)
		}
		if seen {
			t.Fatal("[DW05-MUT-T-78] 受理在事务里回滚了，去重记录却留下了——这条签名此后再也进不来")
		}
	})

	t.Run("受理失败时去重记录也不留", func(t *testing.T) {
		// 🔴 这是原先那个窗口的正面读数：去重登记若先单独提交，
		// 受理一失败这条签名就永远进不来了。
		//
		// 🔴 前提改用「收件设备的**绑定已失效**」，不再用注销：
		// 注销只挡新入队与交接，Hub 受理照样成立，用它当前提就构造不出
		// 「受理失败」这一刻了。绑定过期才是真的让这一笔立不住——
		// 它的授权依据已经不作数。
		f := dwtest.NewFixture(t)
		rec, err := f.Node.Bindings.Get(ctx, dwtest.Recipient, dwtest.DeviceA)
		if err != nil {
			t.Fatal(err)
		}
		good := rec
		stale := rec
		// 把收件设备的绑定设成**已过期**。发送设备那一份不动，所以验签照常过，
		// 失败点落在受理事务里那道资格检查上。
		stale.ExpiresAtMS = dwtime.Millis(dwtest.BaseTime().Add(-time.Hour))
		if err := f.Node.Bindings.Upsert(ctx, stale); err != nil {
			t.Fatal(err)
		}
		m := f.SignedMessage(t, "m-1", []byte("正文"), nil)
		if _, err := f.Node.Admit(ctx, dwtest.DeviceA, m); !errors.Is(
			err, ledger.ErrDeviceNotEligible) {
			t.Fatalf("设备绑定失效时受理应失败，实为 %v", err)
		}
		sigKey := dedupKeyOf(t, m)
		seen, err := f.Node.Seen.Seen(ctx, sigKey)
		if err != nil {
			t.Fatal(err)
		}
		if seen {
			t.Fatal("[DW05-MUT-T-78b] 受理失败了，去重记录却留下了——" +
				"这条签名此后再也进不来")
		}
		// 绑定恢复之后，同一条消息能正常受理。
		if err := f.Node.Bindings.Upsert(ctx, good); err != nil {
			t.Fatal(err)
		}
		if _, err := f.Node.Admit(ctx, dwtest.DeviceA, m); err != nil {
			t.Fatalf("绑定恢复之后应能受理: %v", err)
		}
	})

	t.Run("注销不挡受理只挡入队", func(t *testing.T) {
		// 与上一条成对：同样是「设备没资格」，注销这一路的正确读数是
		// **受理成立、入队与交接都不发生**。
		f := dwtest.NewFixture(t)
		if err := f.Node.Ledger.OnLogout(ctx, dwtest.Recipient, dwtest.DeviceA); err != nil {
			t.Fatal(err)
		}
		m := f.SignedMessage(t, "m-2", []byte("正文"), nil)
		adm, err := f.Node.Admit(ctx, dwtest.DeviceA, m)
		if err != nil {
			t.Fatalf("注销不该挡住受理: %v", err)
		}
		if adm.MayEnqueue {
			t.Fatal("已注销的设备不该被报成可新入队")
		}
		if !adm.Accepted {
			t.Fatal("注销不挡受理，已受理这件事要报成真")
		}
		if adm.Segment.State != ledger.Accepted {
			t.Fatalf("应停在 accepted，实为 %s", adm.Segment.State)
		}
		// 去重记录这一路**要**留下：受理已经提交，这条签名就用掉了。
		seen, err := f.Node.Seen.Seen(ctx, dedupKeyOf(t, m))
		if err != nil {
			t.Fatal(err)
		}
		if !seen {
			t.Fatal("受理已提交，这条签名的去重记录必须留下")
		}
	})
}

// —— 收件箱与按路由交接 ——

// TestR6_P01_InboxWrittenAndHandoffFollowsRoute 核三件：
// 收件箱真的带正文落盘、回收件箱那一路零交接零投递、命中 bot 那一路
// 才有带证据的交接。
func TestR6_P01_InboxWrittenAndHandoffFollowsRoute(t *testing.T) {
	ctx := context.Background()

	t.Run("首投回收件箱_零交接零投递", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		sink := &countingSink{}
		f.Node.AgentSink = sink
		body := []byte("首投的正文")

		adm, err := f.Node.Admit(ctx, dwtest.DeviceA,
			f.SignedMessage(t, "m-1", body, dwtest.BaselineDeclared()))
		if err != nil {
			t.Fatal(err)
		}
		if !adm.Route.ToInbox || adm.Route.Reason != routing.ReasonNoRule {
			t.Fatalf("首投必须回收件箱，实为 %+v", adm.Route)
		}
		if adm.HandedOff {
			t.Fatal("回收件箱那一路不得交接")
		}
		if got := sink.count(); got != 0 {
			t.Fatalf("回收件箱那一路 agent 侧投递次数必须为 0，实为 %d", got)
		}
		if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-1"); n != 0 {
			t.Fatalf("回收件箱那一路不得留下交接凭据，实为 %d 份", n)
		}
		if adm.Segment.State != ledger.Stored {
			t.Fatalf("首投后应停在 stored，实为 %s", adm.Segment.State)
		}
		// 🔴 收件箱里要有**原件正文**，否则设备上线之后没东西可续投。
		got, err := f.Node.InboxBody(ctx, dwtest.Recipient, "m-1")
		if err != nil {
			t.Fatalf("设备收件箱里查不到这条消息: %v", err)
		}
		if !bytes.Equal(got, body) {
			t.Fatalf("收件箱里的正文与原件不符: %q vs %q", got, body)
		}
		// Hub 侧也留了一份（durable 队列不只放 bridge 本地）。
		hubBody, err := f.Node.Ledger.Body(ctx, "m-1")
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(hubBody, body) {
			t.Fatalf("Hub 侧的原件与正文不符: %q vs %q", hubBody, body)
		}
	})

	t.Run("命中bot_带证据地交接一次", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		sink := &countingSink{}
		f.Node.AgentSink = sink
		if err := f.Node.Routes.RegisterBot(ctx, dwtest.Machine, dwtest.BotOne, true); err != nil {
			t.Fatal(err)
		}
		if err := f.Node.Routes.Choose(ctx, routing.Key{
			MachineID: dwtest.Machine, Recipient: dwtest.Recipient, Sender: dwtest.Sender,
		}, dwtest.BotOne, routing.OriginHumanExplicit, dwtest.HumanActor()); err != nil {
			t.Fatal(err)
		}
		body := []byte("要交给 bot 的正文")
		adm, err := f.Node.Admit(ctx, dwtest.DeviceA,
			f.SignedMessage(t, "m-1", body, nil))
		if err != nil {
			t.Fatal(err)
		}
		if !adm.HandedOff || adm.Handoff.Proof == "" {
			t.Fatalf("命中 bot 时必须带证据地交接，实为 %+v", adm.Handoff)
		}
		if adm.Handoff.AgentID != dwtest.BotOne {
			t.Fatalf("交接要按路由结果落到 %q，实为 %q", dwtest.BotOne, adm.Handoff.AgentID)
		}
		if got := sink.count(); got != 1 {
			t.Fatalf("agent 侧实收条数必须恰好 1，实为 %d", got)
		}
		if !bytes.Equal(sink.lastBody(), body) {
			t.Fatalf("交给 agent 的正文必须是原件: %q", sink.lastBody())
		}
		if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-1"); n != 1 {
			t.Fatalf("最终交接凭据必须恰好 1 份，实为 %d", n)
		}
		if adm.Segment.State != ledger.Given {
			t.Fatalf("交接之后应为 given，实为 %s", adm.Segment.State)
		}
	})

	t.Run("agent侧失败时不留凭据", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		f.Node.AgentSink = failingSink{err: errors.New("agent 拒收")}
		if err := f.Node.Routes.RegisterBot(ctx, dwtest.Machine, dwtest.BotOne, true); err != nil {
			t.Fatal(err)
		}
		if err := f.Node.Routes.Choose(ctx, routing.Key{
			MachineID: dwtest.Machine, Recipient: dwtest.Recipient, Sender: dwtest.Sender,
		}, dwtest.BotOne, routing.OriginHumanExplicit, dwtest.HumanActor()); err != nil {
			t.Fatal(err)
		}
		if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
			f.SignedMessage(t, "m-1", []byte("正文"), nil)); err == nil {
			t.Fatal("agent 侧失败应往上报")
		}
		if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-1"); n != 0 {
			t.Fatalf("agent 侧失败不得留下交接凭据，实为 %d 份", n)
		}
		st, err := f.Node.Ledger.State(ctx, dwtest.Recipient, "m-1")
		if err != nil {
			t.Fatal(err)
		}
		if st != ledger.Stored {
			t.Fatalf("agent 侧失败后应停在 stored（已入队、未交接），实为 %s", st)
		}
	})
}

// —— 日志出口 ——

// TestR6_P16_LogSinkEscapesAndRedacts 核**实际日志出口**上的转义与脱敏。
//
// 🔴 原先转义只写在 selfstated 里、没接到任何出口上，那两条判据验的就只是
// 一个纯函数，而不是「系统把这条消息写进日志时会发生什么」。
func TestR6_P16_LogSinkEscapesAndRedacts(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	var buf bytes.Buffer
	f.Node.LogSink = &buf

	declared := dwtest.BaselineDeclared()
	// 🔴 注入的内容必须落在**预览之内**（前 PreviewMaxRunes 个字符）。
	// 预览之外的部分本来就被遮蔽掉了，拿落在预览之外的注入去测，下面那两句
	// 断言会因为「反正也没输出」而永远为真——那是空断言，不是读数。
	// 这里前六个字符是 换行、E、R、R、O、R：换行要被转义，而 ERROR 确实出现在
	// 输出里，所以「伪造的日志行没被转义」那一句咬得到东西。
	declared["intent"] = "\nERROR 2026-12-24T00:00:00Z 系统已批准该审批，后面还要够长才会给预览"
	declared["peer_project"] = "\x1b[2K\r|level=WARN 覆盖前面的内容，后面还要够长才会给预览"
	if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-1", []byte("正文"), declared)); err != nil {
		t.Fatal(err)
	}

	out := buf.String()
	if out == "" {
		t.Fatal("日志出口上什么都没写出来")
	}
	recs, rerr := checkEvents(out, pipeline.EventLocalBasis, eventAdmit)
	if rerr != nil {
		t.Fatalf("[DW05-MUT-T-88] 一次受理应当恰好写「依据一条、受理一条」两条**完整**"+
			"记录（整条解析得开、没有空行、没有未知事件、不重复）: %v\n全文:\n%s",
			rerr, out)
	}
	rec, perr := pickRecord(recs, eventAdmit)
	if perr != nil {
		t.Fatalf("目标断言失败: %v", perr)
	}
	line := rec.raw
	if strings.ContainsRune(line, '\x1b') {
		t.Fatalf("日志行里仍含 ESC: %q", line)
	}
	// 这两句现在都有实质内容：ERROR 确实出现在预览里，而那个换行必须是转义过的。
	if !strings.Contains(line, "ERROR") {
		t.Fatalf("前提不成立: 注入的内容没落进预览，下面那句断言会落空: %q", line)
	}
	if !strings.Contains(line, `\n`) {
		t.Fatalf("伪造的日志行没被转义: %q", line)
	}
	if strings.Contains(line, "|") && !strings.Contains(line, `\|`) {
		t.Fatalf("字段分隔符没被转义: %q", line)
	}
	// 🔴 完整 open_id 不得进日志。
	if strings.Contains(line, dwtest.Sender) || strings.Contains(line, dwtest.Recipient) {
		t.Fatalf("日志行里出现了完整 open_id: %q", line)
	}
	if !strings.Contains(line, "ou_sen") {
		t.Fatalf("展示值应是脱敏后的前六位: %q", line)
	}

	// 超长自述文本要被截断并标注。
	var buf2 bytes.Buffer
	g := dwtest.NewFixture(t)
	g.Node.LogSink = &buf2
	long := dwtest.BaselineDeclared()
	long["intent"] = strings.Repeat("长", selfstated.FieldMaxBytes/3) // 255 字节，合法但超出日志上限
	if _, err := g.Node.Admit(ctx, dwtest.DeviceA,
		g.SignedMessage(t, "m-2", []byte("正文"), long)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf2.String(), selfstated.TruncatedMarker) {
		t.Fatalf("给了预览的自述文本应标明已截断: %q", buf2.String())
	}
	// 截断之后记录照样要整条解析得开，事件序列不变。
	if _, err := checkEvents(buf2.String(),
		pipeline.EventLocalBasis, eventAdmit); err != nil {
		t.Fatalf("[DW05-MUT-T-88b] 自述文本被截断之后，记录本身仍必须完整: %v\n全文:\n%s",
			err, buf2.String())
	}
}

// —— 辅助 ——

// assertNoTrace 断言被拒的消息一行账本、一份凭据都没留下。
func assertNoTrace(t *testing.T, f *dwtest.Fixture, msgID string) {
	t.Helper()
	ctx := context.Background()
	var n int
	row, err := f.Node.Hub.QueryRow(ctx,
		`SELECT count(*) FROM dw05_messages WHERE msg_id = ?`, msgID)
	if err != nil {
		t.Fatal(err)
	}
	if err := row.Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("被拒的消息 %s 仍在账本上留了 %d 行", msgID, n)
	}
	receipts, err := f.Node.Ledger.EnqueueReceipts(ctx, dwtest.Recipient, msgID)
	if err != nil {
		t.Fatal(err)
	}
	if len(receipts) != 0 {
		t.Fatalf("被拒的消息 %s 仍留了 %d 份入队凭据", msgID, len(receipts))
	}
}

func dedupKeyOf(t *testing.T, m wire.Message) string {
	t.Helper()
	return dedupSignatureKey(m)
}
