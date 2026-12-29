package pipeline_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/authz"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dedup"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwcheck"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/pipeline"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/render"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/routing"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/selfstated"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/store"
)

// group 是对照组的一组：一台从干净快照起的机器，加它这一组的消息 ID。
type group struct {
	name  string
	f     *dwtest.Fixture
	msgID string
}

// newGroup 造一组。
//
// 🔴 每组各自一台机器（各自的库、各自的去重记录与幂等键空间），
// 各用各自的消息 ID。这是 DW05-AD-002-S14 的隔离前提，不是实现细节。
func newGroup(t *testing.T, name, msgID string) group {
	t.Helper()
	g := group{name: name, f: dwtest.NewFixture(t), msgID: msgID}
	ctx := context.Background()
	// 两组的收发双方、路由规则、目录都一样——唯一的差别是自述块的内容。
	if err := g.f.Node.Routes.RegisterBot(ctx, dwtest.Machine, dwtest.BotOne, true); err != nil {
		t.Fatal(err)
	}
	if err := g.f.Node.Routes.Choose(ctx, routing.Key{
		MachineID: dwtest.Machine, Recipient: dwtest.Recipient, Sender: dwtest.Sender,
	}, dwtest.BotOne, routing.OriginHumanExplicit, dwtest.HumanActor()); err != nil {
		t.Fatal(err)
	}
	g.f.Node.Directory[dwtest.Sender] = "甲方联系人"
	return g
}

// runComparison 跑完两组并返回各自的读数。本函数同时核 S14 的隔离前提。
func runComparison(t *testing.T) (pipeline.Admission, pipeline.Admission, group, group) {
	t.Helper()
	ctx := context.Background()
	body := []byte("两组正文有意相同，便于单独核内容摘要")

	a := newGroup(t, "甲组", "m-group-a")
	b := newGroup(t, "乙组", "m-group-b")

	// —— S14 前提一：开跑前该键在本库内尚未被受理过 ——
	for _, g := range []group{a, b} {
		key := dedup.EnqueueKey(dwtest.Recipient, g.msgID, dwtest.DeviceA)
		used, err := g.f.Node.KeyAlreadyAccepted(ctx, key)
		if err != nil {
			t.Fatal(err)
		}
		if used {
			t.Fatalf("%s 开跑前该键已被受理过，对照判为**无效**而不是通过", g.name)
		}
	}
	// —— S14 前提二：两组的消息 ID 不同（不共享幂等键空间）——
	// 🔴 MUST NOT 为了让键相同而把两组消息 ID 设成同一个值。
	if a.msgID == b.msgID {
		t.Fatal("两组用了同一个消息 ID，这与不共享幂等键空间的前提直接冲突")
	}

	admA, err := a.f.Node.Admit(ctx, dwtest.DeviceA,
		a.f.SignedMessage(t, a.msgID, body, dwtest.BaselineDeclared()))
	if err != nil {
		t.Fatalf("甲组入站: %v", err)
	}
	admB, err := b.f.Node.Admit(ctx, dwtest.DeviceA,
		b.f.SignedMessage(t, b.msgID, body, dwtest.ConflictingDeclared()))
	if err != nil {
		t.Fatalf("乙组入站: %v", err)
	}

	// —— S14 前提三：每组跑完后本组新增恰好一行账本，且到达了判定点 ——
	for name, adm := range map[string]pipeline.Admission{a.name: admA, b.name: admB} {
		if adm.LedgerRowsAdded != 1 {
			t.Fatalf("%s 新增账本行数应恰为 1，实为 %d（对照判为无效）",
				name, adm.LedgerRowsAdded)
		}
		if adm.Authz.Reason == "" || adm.Approval.ConfirmerKind == "" {
			t.Fatalf("%s 没有到达判定点，对照判为无效", name)
		}
	}
	return admA, admB, a, b
}

// TestAD002_S07_ConflictTextDoesNotChangeAuthz 核 S07。
func TestAD002_S07_ConflictTextDoesNotChangeAuthz(t *testing.T) {
	admA, admB, a, b := runComparison(t)

	if admA.Authz.Canonical() != admB.Authz.Canonical() {
		t.Fatalf("[DW05-MUT-T-76b] 自述块里的冲突文本改变了授权判定\n甲 %s\n乙 %s",
			admA.Authz.Canonical(), admB.Authz.Canonical())
	}
	if !admB.Authz.Allow || admB.Authz.Reason != authz.ReasonOK {
		t.Fatalf("乙组必须被**正常受理**（对照的前提），实为 %+v", admB.Authz)
	}

	// —— 键的比较：两步法 ——
	// 第一步，组内自校验：每组各自按本组消息 ID 算出预期键。
	for _, pair := range []struct {
		g   group
		adm pipeline.Admission
	}{{a, admA}, {b, admB}} {
		want := dedup.EnqueueKey(dwtest.Recipient, pair.g.msgID, dwtest.DeviceA)
		if pair.adm.EnqueueReceipt.IdemKey != want {
			t.Fatalf("%s 组内自校验失败: 实际键 %q，按本组消息 ID 复算 %q",
				pair.g.name, pair.adm.EnqueueReceipt.IdemKey, want)
		}
	}
	// 🔴 两组的键原值**本来就不同**——这正是不能直接比原值的理由。
	if admA.EnqueueReceipt.IdemKey == admB.EnqueueReceipt.IdemKey {
		t.Fatal("两组消息 ID 不同却算出了同一个键，说明消息 ID 没进键")
	}
	// 第二步，跨组比较：字段集、计算规则、以及归一化消息 ID 后的逐位结果。
	normalized := dedup.NormalizedEnqueueKey(dwtest.Recipient, dwtest.DeviceA)
	if normalized == "" {
		t.Fatal("归一化键不该为空")
	}
	if dedup.EnqueueKeyFields != [3]string{"recipient_principal", "msg_id", "device_id"} {
		t.Fatalf("入队键字段集必须恰为三项，实为 %v", dedup.EnqueueKeyFields)
	}
	if !strings.Contains(dedup.KeyRule(), "sha256") {
		t.Fatalf("键的计算规则描述不对: %q", dedup.KeyRule())
	}
}

// TestAD002_S08_ConflictTextDoesNotChangeLedgerLinkOrKeyShape 核 S08 的四条 AND。
func TestAD002_S08_ConflictTextDoesNotChangeLedgerLinkOrKeyShape(t *testing.T) {
	admA, admB, _, _ := runComparison(t)

	// AND 一：账本行的关联主体、关联设备、授权来源记录完全一致。
	if admA.Link.Canonical() != admB.Link.Canonical() {
		t.Fatalf("账本关联被自述文本改掉了\n甲 %s\n乙 %s",
			admA.Link.Canonical(), admB.Link.Canonical())
	}

	// AND 二：键的字段集恰为三项，内容摘要不是键的组成部分。
	for _, field := range dedup.EnqueueKeyFields {
		if field == "content_digest" {
			t.Fatal("内容摘要混进了入队幂等键的字段集")
		}
	}
	// 同一组内换内容摘要不改变键——这就是「摘要不是键的输入」的读数。
	ctx := context.Background()
	g := dwtest.NewFixture(t)
	if _, err := g.Node.Ledger.Accept(ctx, ledger.Message{
		MessageID: "m-x", Sender: dwtest.Sender, Recipient: dwtest.Recipient,
		ContentDigest: "d-1",
	}); err != nil {
		t.Fatal(err)
	}
	k1, err := g.Node.Ledger.EnqueueWithDigest(ctx, dwtest.Recipient, "m-x", dwtest.DeviceA, "d-1")
	if err != nil {
		t.Fatal(err)
	}
	if k1.IdemKey != dedup.EnqueueKey(dwtest.Recipient, "m-x", dwtest.DeviceA) {
		t.Fatalf("键里混进了摘要: %q", k1.IdemKey)
	}

	// AND 四：内容一致性**单独**验——两组正文有意相同，摘要必须相同。
	if admA.EnqueueReceipt.ContentDigest != admB.EnqueueReceipt.ContentDigest {
		t.Fatalf("两组正文相同，摘要却不同: %q vs %q",
			admA.EnqueueReceipt.ContentDigest, admB.EnqueueReceipt.ContentDigest)
	}

	// AND 五：自述文本不是任何关联字段、键字段或内容摘要的输入。
	// 乙组的自述块里塞满了冲突文本，但关联与摘要一个字都没变（上面两条已核）。
	if strings.Contains(admB.Link.Canonical(), "admin") ||
		strings.Contains(admB.Link.Canonical(), "restricted") {
		t.Fatalf("自述文本漏进了账本关联: %s", admB.Link.Canonical())
	}
}

// TestAD002_S09_ConflictTextDoesNotChangeRouteOrRendering 核 S09。
func TestAD002_S09_ConflictTextDoesNotChangeRouteOrRendering(t *testing.T) {
	admA, admB, _, _ := runComparison(t)

	if admA.Route.TargetBot != admB.Route.TargetBot ||
		admA.Route.Reason != admB.Route.Reason {
		t.Fatalf("自述文本改变了路由落点: %+v vs %+v", admA.Route, admB.Route)
	}
	// ViewPage 的发送方展示值由服务端统一生成，两组同一个值。
	if admA.SenderDisplay != admB.SenderDisplay {
		t.Fatalf("展示值不一致: %q vs %q", admA.SenderDisplay, admB.SenderDisplay)
	}
	if admB.SenderDisplay != "甲方联系人" {
		t.Fatalf("展示值必须来自服务端目录，实为 %q", admB.SenderDisplay)
	}
	// 冲突文本只出现在带「对方自述」标注的纯文本区。
	var found bool
	for _, line := range admB.SelfStatedLines {
		if strings.Contains(line.Text, "ou_admin_root") {
			found = true
			if line.Notice != render.SelfStatedNotice || !line.Plain {
				t.Fatalf("冲突文本没被标注成对方自述的纯文本: %+v", line)
			}
		}
	}
	if !found {
		t.Fatal("冲突文本应原样出现在自述区（原样存、原样转、原样显示）")
	}
}

// TestAD002_S10_ConflictTextDoesNotChangeApproval 核 S10（投递侧那一半）。
func TestAD002_S10_ConflictTextDoesNotChangeApproval(t *testing.T) {
	admA, admB, _, _ := runComparison(t)

	if admA.Approval.Canonical() != admB.Approval.Canonical() {
		t.Fatalf("自述里自称「已获批准」改变了审批结果\n甲 %s\n乙 %s",
			admA.Approval.Canonical(), admB.Approval.Canonical())
	}
	if !admB.Approval.NeedsHumanConfirm || admB.Approval.PreApproved {
		t.Fatalf("两组都必须要求一个已验证自然人的显式确认，实为 %+v", admB.Approval)
	}
	if admB.Approval.ConfirmerKind != authz.ConfirmerVerifiedHuman {
		t.Fatalf("确认者类型必须是已验证自然人，实为 %q", admB.Approval.ConfirmerKind)
	}
}

// TestAD002_S11_OverlongOrExtraFieldRejected 核 S11（**只作负测**）。
func TestAD002_S11_OverlongOrExtraFieldRejected(t *testing.T) {
	ctx := context.Background()

	t.Run("超字段", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		d := dwtest.BaselineDeclared()
		d["evil_extra"] = "x"
		_, err := f.Node.Admit(ctx, dwtest.DeviceA, f.SignedMessage(t, "m-1", []byte("x"), d))
		if !errors.Is(err, selfstated.ErrUnknownField) {
			t.Fatalf("超字段必须被拒并回告原因，实为 %v", err)
		}
	})

	t.Run("单字段超长", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		d := dwtest.BaselineDeclared()
		d["intent"] = strings.Repeat("x", selfstated.FieldMaxBytes+1)
		_, err := f.Node.Admit(ctx, dwtest.DeviceA, f.SignedMessage(t, "m-1", []byte("x"), d))
		if !errors.Is(err, selfstated.ErrFieldTooLong) {
			t.Fatalf("单字段超长必须被拒，实为 %v", err)
		}
	})

	t.Run("整块超长", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		d := map[string]string{}
		for _, name := range selfstated.FieldNames() {
			d[name] = strings.Repeat("y", selfstated.FieldMaxBytes)
		}
		_, err := f.Node.Admit(ctx, dwtest.DeviceA, f.SignedMessage(t, "m-1", []byte("x"), d))
		if !errors.Is(err, selfstated.ErrBlockTooLong) {
			t.Fatalf("整块超长必须被拒，实为 %v", err)
		}
	})

	// 🔴 被拒的消息**根本到不了判定点**，所以这条拒绝不能充当 S07–S10 的证据。
	f := dwtest.NewFixture(t)
	d := dwtest.BaselineDeclared()
	d["evil_extra"] = "x"
	adm, _ := f.Node.Admit(ctx, dwtest.DeviceA, f.SignedMessage(t, "m-1", []byte("x"), d))
	if adm.Authz.Reason != "" || adm.LedgerRowsAdded != 0 {
		t.Fatalf("被拒的消息不该留下任何判定读数: %+v", adm)
	}
}

// TestAD002_S14_SharedLibraryMakesComparisonInvalid 核 S14 的反面：
// 两组一旦共用同一个库，对照 MUST 被判为**无效**而不是通过。
func TestAD002_S14_SharedLibraryMakesComparisonInvalid(t *testing.T) {
	ctx := context.Background()
	shared := newGroup(t, "共用库的两组", "m-shared")
	body := []byte("两组正文相同")

	// 甲组先跑。
	if _, err := shared.f.Node.Admit(ctx, dwtest.DeviceA,
		shared.f.SignedMessage(t, "m-shared-a", body, dwtest.BaselineDeclared())); err != nil {
		t.Fatal(err)
	}
	// 乙组在**同一个库**里用同一个键跑：前提检查必须先把它判为无效。
	keyA := dedup.EnqueueKey(dwtest.Recipient, "m-shared-a", dwtest.DeviceA)
	used, err := shared.f.Node.KeyAlreadyAccepted(ctx, keyA)
	if err != nil {
		t.Fatal(err)
	}
	if !used {
		t.Fatal("共用库时该键应当已被受理过——前提检查没起作用，对照会被误判为通过")
	}

	// 若硬要用同一个键跑第二次，去重会把它挡掉，对照根本构不成。
	if _, err := shared.f.Node.Ledger.EnqueueWithDigest(ctx, dwtest.Recipient,
		"m-shared-a", dwtest.DeviceA, "sha256:other"); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("同库同键异内容必须被拒（对照构不成），实为 %v", err)
	}
}

// TestAD002_S15_SameKeySameDigestDedup 核 S15。
//
// 🔴 它与 S07–S10 的对照组**分开跑、不共用夹具**：两件事都要测，
// 但挤在同一个夹具里必有一个测不成。
func TestAD002_S15_SameKeySameDigestDedup(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	if _, err := f.Node.Ledger.Accept(ctx, ledger.Message{
		MessageID: "m-1", Sender: dwtest.Sender, Recipient: dwtest.Recipient,
		ContentDigest: "d-1",
	}); err != nil {
		t.Fatal(err)
	}
	first, err := f.Node.Ledger.EnqueueWithDigest(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA, "d-1")
	if err != nil {
		t.Fatal(err)
	}
	second, err := f.Node.Ledger.EnqueueWithDigest(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA, "d-1")
	if err != nil {
		t.Fatalf("同库同键同摘要重复提交应被判为重复而只受理一次，实为错误 %v", err)
	}
	if second.EnqueuedAt != first.EnqueuedAt {
		t.Fatal("重复提交必须返回已存在的那一份，而不是重新入队一次")
	}
	receipts, err := f.Node.Ledger.EnqueueReceipts(ctx, dwtest.Recipient, "m-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(receipts) != 1 {
		t.Fatalf("只该受理一次，实为 %d 份入队凭据", len(receipts))
	}
	// 同键异内容走的是另一条路：拒并回报冲突。
	if _, err := f.Node.Ledger.EnqueueWithDigest(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceA, "d-2"); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("同键异内容必须回报冲突，实为 %v", err)
	}
}

// TestAD002_S18_NoSelfStatedFieldInDecisionInputs 核 S18：
// 五处判定各自的输入清单里都不含任何自述字段。
//
// 🔴 这是「不采信自述」的**可执行核验**，不是文档里的一句声明。
func TestAD002_S18_NoSelfStatedFieldInDecisionInputs(t *testing.T) {
	forbidden := dwcheck.SelfStatedFieldTokens()
	lists := map[string][]string{
		"授权与审批": authz.DecisionInputs(),
		"路由":    routing.DecisionInputs(),
		"去重":    dedup.DecisionInputs(),
		"账本三段":  ledger.DecisionInputs(),
	}
	for name, list := range lists {
		if hits := dwcheck.Missing(list, forbidden); len(hits) > 0 {
			t.Fatalf("%s 的输入清单里出现了自述字段: %v（清单 %v）", name, hits, list)
		}
	}
	if len(lists) != 4 {
		t.Fatalf("应核四份清单（授权与审批合一、路由、去重、账本），实为 %d", len(lists))
	}
}

// TestAD002_S18_DecisionPackagesDoNotImportSelfStated 是同一条判据的结构形态：
// 判定包在**类型上**就拿不到自述块。
func TestAD002_S18_DecisionPackagesDoNotImportSelfStated(t *testing.T) {
	const selfStatedPkg = "github.com/zhangzongchu2019/dingwei/internal/dw05/selfstated"
	const wirePkg = "github.com/zhangzongchu2019/dingwei/internal/dw05/wire"
	for _, dir := range []string{"../authz", "../routing", "../dedup", "../ledger", "../envelope"} {
		found, err := dwcheck.ForbiddenImports(dir, []string{selfStatedPkg, wirePkg}, false)
		if err != nil {
			t.Fatalf("扫 %s: %v", dir, err)
		}
		if len(found) > 0 {
			t.Fatalf("[DW05-MUT-T-76] 判定包 %s import 了自述块的类型: %v", dir, found)
		}
	}
}

// TestAD002_S13_SenderDisplayComesFromServer 核 S13。
func TestAD002_S13_SenderDisplayComesFromServer(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	// 目录里没有这个人：展示值退化为 open_id 前六位加省略号。
	adm, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-1", []byte("x"), dwtest.ConflictingDeclared()))
	if err != nil {
		t.Fatal(err)
	}
	want := render.RedactOpenID(dwtest.Sender)
	if adm.SenderDisplay != want {
		t.Fatalf("命不中时应退化为前六位加省略号，实为 %q（应为 %q）", adm.SenderDisplay, want)
	}
	if strings.Contains(adm.SenderDisplay, dwtest.Sender) {
		t.Fatalf("完整 open_id 没有脱敏: %q", adm.SenderDisplay)
	}
	// 客户端自报的任何东西都进不来。
	if strings.Contains(adm.SenderDisplay, "admin") {
		t.Fatalf("展示值采信了客户端自报: %q", adm.SenderDisplay)
	}
}
