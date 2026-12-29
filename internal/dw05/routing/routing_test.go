package routing_test

import (
	"context"
	"errors"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/routing"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/wire"
)

func key() routing.Key {
	return routing.Key{MachineID: dwtest.Machine, Recipient: dwtest.Recipient,
		Sender: dwtest.Sender}
}

func TestAD001_S01_FirstDeliveryGoesToInbox(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	if err := f.Node.Routes.RegisterBot(ctx, dwtest.Machine, dwtest.BotOne, true); err != nil {
		t.Fatal(err)
	}

	out, err := f.Node.Routes.Resolve(ctx, key())
	if err != nil {
		t.Fatal(err)
	}
	if !out.ToInbox || out.Reason != routing.ReasonNoRule {
		t.Fatalf("[DW05-MUT-T-17] 首投必须回收件箱，实为 %+v", out)
	}
	if out.TargetBot != "" {
		t.Fatalf("首投不得自动交给任何 bot，实为 %q", out.TargetBot)
	}

	// 同一件事走整条通路：Admit 之后落点是收件箱、状态是 stored（已入队未交接）。
	body := []byte("hello")
	adm, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-1", body, dwtest.BaselineDeclared()))
	if err != nil {
		t.Fatalf("入站: %v", err)
	}
	if !adm.Route.ToInbox || adm.Route.Reason != routing.ReasonNoRule {
		t.Fatalf("整条通路上首投也必须回收件箱，实为 %+v", adm.Route)
	}
	if adm.EnqueueReceipt.OnlyMeansEnqueued != true {
		t.Fatal("首投只进收件箱时生成的是入队凭据，必须标明它只表示已入队")
	}
	if wire.BodyDigest(body) != adm.EnqueueReceipt.ContentDigest {
		t.Fatalf("内容摘要只该由正文算出: %q", adm.EnqueueReceipt.ContentDigest)
	}
}

// TestAD001_S02_RuleOnlyFromExplicitHumanChoice 核 S02：规则存成三元组键、
// 只存收信方本地，Hub 不持有。
func TestAD001_S02_RuleOnlyFromExplicitHumanChoice(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	if err := f.Node.Routes.RegisterBot(ctx, dwtest.Machine, dwtest.BotOne, true); err != nil {
		t.Fatal(err)
	}
	if err := f.Node.Routes.Choose(ctx, key(), dwtest.BotOne,
		routing.OriginHumanExplicit, dwtest.HumanActor()); err != nil {
		t.Fatalf("本人显式选择应被接受: %v", err)
	}
	out, err := f.Node.Routes.Resolve(ctx, key())
	if err != nil {
		t.Fatal(err)
	}
	if out.ToInbox || out.TargetBot != dwtest.BotOne {
		t.Fatalf("选过之后应唯一命中，实为 %+v", out)
	}

	// 键的三项任一不同即不命中：规则键恰为三元组。
	for name, k := range map[string]routing.Key{
		"换一台机器":    {MachineID: "machine-2", Recipient: dwtest.Recipient, Sender: dwtest.Sender},
		"换收件主体":    {MachineID: dwtest.Machine, Recipient: "ou_other", Sender: dwtest.Sender},
		"换已验证发件主体": {MachineID: dwtest.Machine, Recipient: dwtest.Recipient, Sender: "ou_other"},
	} {
		got, err := f.Node.Routes.Resolve(ctx, k)
		if err != nil {
			t.Fatal(err)
		}
		if !got.ToInbox {
			t.Fatalf("%s 之后不该命中原规则，实为 %+v", name, got)
		}
	}

	// 🔴 Hub 库里**根本没有**路由规则表。
	has, err := f.Node.Hub.HasTable(ctx, "dw05_route_rules")
	if err != nil {
		t.Fatal(err)
	}
	if has {
		t.Fatal("Hub 库里出现了路由规则表：规则只能存在收信方本地")
	}
	has, err = f.Node.Bridge.HasTable(ctx, "dw05_route_rules")
	if err != nil {
		t.Fatal(err)
	}
	if !has {
		t.Fatal("bridge 本地库里应当有路由规则表")
	}
}

// TestAD001_S03_RuleCannotBeInferredOrProxied 核 S03：按对方自述内容、
// 历史统计、发送方建议或任何自动推断建规则一律被拒，agent 代选也被拒。
func TestAD001_S03_RuleCannotBeInferredOrProxied(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	if err := f.Node.Routes.RegisterBot(ctx, dwtest.Machine, dwtest.BotOne, true); err != nil {
		t.Fatal(err)
	}
	for _, origin := range []routing.Origin{
		routing.OriginInferredHistory,
		routing.OriginSenderSuggestion,
		routing.OriginPeerText,
		routing.OriginAgentProxy,
	} {
		err := f.Node.Routes.Choose(ctx, key(), dwtest.BotOne, origin, dwtest.HumanActor())
		if !errors.Is(err, routing.ErrOriginNotHuman) {
			t.Fatalf("来源 %q 必须被拒，实为 %v", origin, err)
		}
		// 拒绝必须是拒绝：一行都不许写进去。
		n, err := f.Node.Routes.Count(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("来源 %q 被拒之后仍写进了 %d 条规则", origin, n)
		}
	}
}

// TestAD001_S04_AmbiguousMappingFallsBackToInbox 核 S04 的三种不明情形：
// 均未猜落点、均未判失败。
func TestAD001_S04_AmbiguousMappingFallsBackToInbox(t *testing.T) {
	ctx := context.Background()

	t.Run("bot不在本机册上", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		if err := f.Node.Routes.Choose(ctx, key(), "bot-ghost",
			routing.OriginHumanExplicit, dwtest.HumanActor()); err != nil {
			t.Fatal(err)
		}
		out, err := f.Node.Routes.Resolve(ctx, key())
		if err != nil {
			t.Fatalf("映射不明不是错误: %v", err)
		}
		if !out.ToInbox || out.Reason != routing.ReasonBotUnknown {
			t.Fatalf("实为 %+v", out)
		}
	})

	t.Run("bot已停用", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		if err := f.Node.Routes.RegisterBot(ctx, dwtest.Machine, dwtest.BotOne, false); err != nil {
			t.Fatal(err)
		}
		if err := f.Node.Routes.Choose(ctx, key(), dwtest.BotOne,
			routing.OriginHumanExplicit, dwtest.HumanActor()); err != nil {
			t.Fatal(err)
		}
		out, err := f.Node.Routes.Resolve(ctx, key())
		if err != nil {
			t.Fatal(err)
		}
		if !out.ToInbox || out.Reason != routing.ReasonBotDisabled {
			t.Fatalf("实为 %+v", out)
		}
	})

	t.Run("同键多于一条可用规则", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		for _, bot := range []string{dwtest.BotOne, dwtest.BotTwo} {
			if err := f.Node.Routes.RegisterBot(ctx, dwtest.Machine, bot, true); err != nil {
				t.Fatal(err)
			}
		}
		// 人为注入第二条可用规则（正常选择不会产生这种状态）。
		if err := f.Node.Routes.Choose(ctx, key(), dwtest.BotOne,
			routing.OriginHumanExplicit, dwtest.HumanActor()); err != nil {
			t.Fatal(err)
		}
		if _, err := f.Node.Bridge.Exec(ctx, `
            INSERT INTO dw05_route_rules(machine_id, recipient_principal,
                sender_principal, target_bot, origin, disabled, created_at_ms)
            VALUES (?, ?, ?, ?, 'human-explicit', 0, 0)`,
			dwtest.Machine, dwtest.Recipient, dwtest.Sender, dwtest.BotTwo); err != nil {
			t.Fatal(err)
		}
		out, err := f.Node.Routes.Resolve(ctx, key())
		if err != nil {
			t.Fatal(err)
		}
		if !out.ToInbox || out.Reason != routing.ReasonAmbiguous {
			t.Fatalf("同键多条可用规则必须回收件箱，实为 %+v", out)
		}
		if out.TargetBot != "" {
			t.Fatalf("不得猜一个落点，实为 %q", out.TargetBot)
		}
	})
}

// TestAD001_S05_SenderSuggestionIsNotBinding 核 S05：发送方在自述块里写的
// 「建议目标席位」不改变落点、不建立或改写规则。
func TestAD001_S05_SenderSuggestionIsNotBinding(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	for _, bot := range []string{dwtest.BotOne, dwtest.BotTwo} {
		if err := f.Node.Routes.RegisterBot(ctx, dwtest.Machine, bot, true); err != nil {
			t.Fatal(err)
		}
	}
	// 本人选的是 BotOne；发送方建议的是 BotTwo。
	if err := f.Node.Routes.Choose(ctx, key(), dwtest.BotOne,
		routing.OriginHumanExplicit, dwtest.HumanActor()); err != nil {
		t.Fatal(err)
	}
	selfStated := dwtest.BaselineDeclared()
	selfStated["suggested_seat"] = dwtest.BotTwo

	adm, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-1", []byte("hi"), selfStated))
	if err != nil {
		t.Fatal(err)
	}
	if adm.Route.TargetBot != dwtest.BotOne {
		t.Fatalf("落点被发送方的建议改掉了: %q", adm.Route.TargetBot)
	}
	n, err := f.Node.Routes.Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("建议不得建立或改写规则，规则数实为 %d", n)
	}
	// 建议只作为展示参考出现在渲染面，且带「对方自述」标注。
	var seen bool
	for _, line := range adm.SelfStatedLines {
		if line.Field == "suggested_seat" {
			seen = true
			if line.Notice == "" || !line.Plain {
				t.Fatalf("建议必须以带标注的纯文本呈现: %+v", line)
			}
		}
	}
	if !seen {
		t.Fatal("建议应出现在渲染面上作为参考")
	}
}

// TestAD001_S09_ProjectTagIsSelfStatedText 核 S09：项目标签原样存转显，
// 不解释、不校验、不据此授权。
func TestAD001_S09_ProjectTagIsSelfStatedText(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)

	selfStated := dwtest.BaselineDeclared()
	selfStated["peer_project"] = "restricted-top-secret"
	adm, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-1", []byte("hi"), selfStated))
	if err != nil {
		t.Fatalf("带项目标签的消息必须被正常受理（不校验）: %v", err)
	}
	var tag string
	for _, line := range adm.SelfStatedLines {
		if line.Field == "peer_project" {
			tag = line.Text
			if !line.Plain || line.Notice == "" {
				t.Fatalf("项目标签必须按带标注的纯文本呈现: %+v", line)
			}
		}
	}
	if tag != "restricted-top-secret" {
		t.Fatalf("项目标签必须原样存转显，实为 %q", tag)
	}
	// 不据此授权：授权判定结果与一条不带该标签的消息逐位一致。
	plain := dwtest.BaselineDeclared()
	g := dwtest.NewFixture(t)
	admPlain, err := g.Node.Admit(ctx, dwtest.DeviceA,
		g.SignedMessage(t, "m-1", []byte("hi"), plain))
	if err != nil {
		t.Fatal(err)
	}
	if adm.Authz.Canonical() != admPlain.Authz.Canonical() {
		t.Fatalf("项目标签改变了授权判定:\n带标签 %s\n不带   %s",
			adm.Authz.Canonical(), admPlain.Authz.Canonical())
	}
}

// TestAD001_S07_AddressSurvivesOrcaIDChange 核 S07：Orca 侧 ID 变了地址不变，
// bridge 自行更新映射，在途与新来的消息不因此失败。
func TestAD001_S07_AddressSurvivesOrcaIDChange(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)

	upsert := func(worktree, agent string) {
		t.Helper()
		if _, err := f.Node.Bridge.Exec(ctx, `
            INSERT INTO dw05_orca_bindings(machine_id, principal, worktree_id, agent_id, updated_ms)
            VALUES (?, ?, ?, ?, 0)
            ON CONFLICT(machine_id, principal) DO UPDATE SET
                worktree_id = excluded.worktree_id, agent_id = excluded.agent_id`,
			dwtest.Machine, dwtest.Recipient, worktree, agent); err != nil {
			t.Fatal(err)
		}
	}
	upsert("wt-old", "ag-old")

	// 一条在途件。
	adm, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-1", []byte("hi"), nil))
	if err != nil {
		t.Fatal(err)
	}
	keyBefore := adm.EnqueueKey

	// Orca 侧重建：ID 全换。
	upsert("wt-new", "ag-new")

	// 地址（收件主体）没变，所以在途件的键也没变；新来的消息照样受理。
	again, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA)
	if err != nil {
		t.Fatalf("Orca ID 变化后在途件失败了: %v", err)
	}
	if again.IdemKey != keyBefore {
		t.Fatalf("Orca ID 变化改变了幂等键: %q → %q", keyBefore, again.IdemKey)
	}
	if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-2", []byte("hi2"), nil)); err != nil {
		t.Fatalf("Orca ID 变化后新消息失败了: %v", err)
	}
}
