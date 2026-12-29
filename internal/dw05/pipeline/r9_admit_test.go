package pipeline_test

import (
	"bytes"
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/pipeline"
)

// TestR9_P01_CommittedAcceptanceIsNeverReportedAsNotAccepted 核要害：
// 受理事务已经提交之后，**任何后置错误都不得把「已受理」这个事实抹掉**。
//
// 构造：把流水表改名，让提交事件那一句必失败，而受理那一笔照常提交。
func TestR9_P01_CommittedAcceptanceIsNeverReportedAsNotAccepted(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	if _, err := f.Node.Hub.Exec(ctx,
		`ALTER TABLE dw05_ledger_events RENAME TO dw05_ledger_events_hidden`); err != nil {
		t.Fatal(err)
	}

	m := f.SignedMessage(t, "m-r9acc", []byte("正文"), nil)
	out, err := f.Node.Admit(ctx, dwtest.DeviceA, m)

	// 事实一：库里到底有没有受理。把表改回去再查。
	if _, e := f.Node.Hub.Exec(ctx,
		`ALTER TABLE dw05_ledger_events_hidden RENAME TO dw05_ledger_events`); e != nil {
		t.Fatal(e)
	}
	_, _, getErr := f.Node.Ledger.Get(ctx, "m-r9acc")
	committed := getErr == nil

	if committed {
		// 受理留下了：那「已受理」就必须报成真。
		if !out.Accepted {
			t.Fatalf("目标断言失败: 受理已提交（库里查得到 m-r9acc），"+
				"报上来的却是 Accepted=false（err=%v）", err)
		}
		return
	}
	// 整笔回滚那一路：错误要回出来，四个事实位都该是假，
	// 而且这条签名必须还能再用（去重记录不得留下）。
	if err == nil {
		t.Fatal("目标断言失败: 受理整笔回滚了，却报成了成功")
	}
	if out.Accepted || out.MayEnqueue || out.Enqueued || out.MayHandoff {
		t.Fatalf("目标断言失败: 整笔回滚之后四个事实位不该为真: %+v", out)
	}
	seen, seenErr := f.Node.Seen.Seen(ctx, dedupKeyOf(t, m))
	if seenErr != nil {
		t.Fatal(seenErr)
	}
	if seen {
		t.Fatal("目标断言失败: 受理回滚了，去重记录却留下了——这条签名再也进不来")
	}
	if _, retryErr := f.Node.Admit(ctx, dwtest.DeviceA, m); retryErr != nil {
		t.Fatalf("目标断言失败: 回滚之后同一条签名应当可以重试，实为 %v", retryErr)
	}
}

// TestR9_P01_SubmissionEventSharesTheAcceptanceTransaction 核改法本身：
// 提交事件与受理在**同一个事务**里，要么都在、要么都不在。
func TestR9_P01_SubmissionEventSharesTheAcceptanceTransaction(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-r9ev", []byte("正文"), nil)); err != nil {
		t.Fatal(err)
	}
	events, err := f.Node.Ledger.Events(ctx, dwtest.Recipient, "m-r9ev")
	if err != nil {
		t.Fatal(err)
	}
	// 受理那一笔记 pending（与受理同一个事务），bridge 回执之后才记 accepted：
	// 两条各记一次，pending 不得多也不得少。
	var pending, accepted int
	for _, ev := range events {
		if ev.Kind != ledger.EventSubmission {
			continue
		}
		switch ev.Outcome {
		case ledger.SubmissionPending:
			pending++
		case ledger.SubmissionAccepted:
			accepted++
		}
	}
	if pending != 1 {
		t.Fatalf("目标断言失败: 受理应恰好留下一条 pending 流水，实为 %d 条", pending)
	}
	if accepted != 1 {
		t.Fatalf("入队确认应恰好留下一条 accepted 流水，实为 %d 条", accepted)
	}
}

// TestR9_P01_FourFactsHaveANonTestConsumer 核那四个事实位有真实消费者：
// 它们进了**真实的日志出口**，不是只有测试在读。
//
// 🔴 没有非测试消费者的返回值，等于没有人会发现它报错了——运维看不到
// 「这条消息为什么没入队」，就只能去翻库。
func TestR9_P01_FourFactsHaveANonTestConsumer(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	var buf bytes.Buffer
	f.Node.LogSink = &buf
	if err := f.Node.Ledger.OnLogout(ctx, dwtest.Recipient, dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-r9facts", []byte("正文"), nil)); err != nil {
		t.Fatal(err)
	}
	line, lerr := admitRecord(buf.String())
	if lerr != nil {
		t.Fatalf("[DW05-MUT-T-R14L9c] 目标断言失败: 受理那一条记录没有整条写出来: %v"+
			"\n全文:\n%s", lerr, buf.String())
	}
	for _, want := range []string{
		"accepted=true", "may_enqueue=false", "enqueued=false", "may_handoff=false",
	} {
		if !strings.Contains(line, want) {
			t.Fatalf("目标断言失败: 四个事实位没有进真实日志出口，缺 %q: %s", want, line)
		}
	}
	if _, err := checkEvents(buf.String(), eventAdmit); err != nil {
		t.Fatalf("[DW05-MUT-T-R14L9d] 目标断言失败: 这一路应当只写受理一条记录: %v"+
			"\n全文:\n%s", err, buf.String())
	}
}

// TestR9_P01_IdentityFieldsAreStructurallyEncoded 核那两件小的之一：
// 设备与消息 ID 不再直拼进日志行。
//
// 🔴 直拼意味着一个带引号或分隔符的 ID 能把字段边界切开。这些值虽然都来自
// 已验证块、不是对方随便写的，但「它现在不会带分隔符」是一个会变的前提。
func TestR9_P01_IdentityFieldsAreStructurallyEncoded(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	var buf bytes.Buffer
	f.Node.LogSink = &buf
	if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, `m-r9"enc|x`, []byte("正文"), nil)); err != nil {
		t.Fatal(err)
	}
	line, lerr := admitRecord(buf.String())
	if lerr != nil {
		t.Fatalf("[DW05-MUT-T-R14L9] 目标断言失败: 受理那一条记录没有整条写出来"+
			"（解析不开、有空行、有未知事件或重复）: %v\n全文:\n%s",
			lerr, buf.String())
	}
	if strings.Contains(line, `msg_id="m-r9"enc|x"`) {
		t.Fatalf("目标断言失败: 消息 ID 直拼进了日志行，字段边界被切开: %s", line)
	}
	if !strings.Contains(line, `\"`) || !strings.Contains(line, `\|`) {
		t.Fatalf("目标断言失败: 消息 ID 里的引号与分隔符没被转义: %s", line)
	}
	// 空断言换成真断言：事件类型、顺序与次数一并核。
	if _, err := checkEvents(buf.String(),
		pipeline.EventLocalBasis, eventAdmit); err != nil {
		t.Fatalf("[DW05-MUT-T-R14L9b] 目标断言失败: 一次受理应当恰好写"+
			"「依据一条、受理一条」: %v\n全文:\n%s", err, buf.String())
	}
}

// TestR10_P05_PostCommitErrorExitStillLogs 核那条缺口：
// 受理提交之后的错误退出也要留一行日志。
//
// 🔴 日志既然承担那四个事实位的证据，缺了这一次，1100（已受理、可新入队、
// 未入队、不可交接）这种局面在日志上就是空白——运维看不到「受理成了、入箱没成」。
func TestR10_P05_PostCommitErrorExitStillLogs(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	var buf bytes.Buffer
	f.Node.LogSink = &buf
	// 关掉 bridge：受理会提交，写收件箱必失败。
	if err := f.Node.Bridge.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-r10log", []byte("正文"), nil)); err == nil {
		t.Fatal("前提不成立: 写收件箱应当失败")
	}
	out := strings.TrimRight(buf.String(), "\n")
	if out == "" {
		t.Fatal("目标断言失败: 受理提交之后出错退出，日志出口上一个字都没有")
	}
	// 🔴 一次受理可能写出**好几条**记录（例如归属校验被跳过那一条留痕，
	// 再加上出错退出那一条）。判据是「**每一条**记录各占一行」，
	// 不是「一次受理只写一条」。
	lines := strings.Split(out, "\n")
	for _, l := range lines {
		if !strings.HasPrefix(l, "level=info event=dw05.admit") {
			t.Fatalf("目标断言失败: 有一行不是一条完整记录: %q", l)
		}
	}
	// 最后那一条是出错退出时记的那一条：1100 四位都要在。
	last := lines[len(lines)-1]
	for _, want := range []string{
		"accepted=true", "may_enqueue=true", "enqueued=false", "may_handoff=false",
	} {
		if !strings.Contains(last, want) {
			t.Fatalf("目标断言失败: 1100 这一局的日志缺 %q: %s", want, last)
		}
	}
	if !strings.Contains(last, "reason=") {
		t.Fatalf("目标断言失败: 出错退出那一行没带原因: %s", last)
	}
}

// TestR10_P05_FieldEncodingRoundTrips 核字段编码与往返断言统一：
// 写出去的每个字段值都能原样取回来，且取回来的不含裸分隔符。
func TestR10_P05_FieldEncodingRoundTrips(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	var buf bytes.Buffer
	f.Node.LogSink = &buf
	if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, `m-r10"rt|x=y`, []byte("正文"),
			dwtest.BaselineDeclared())); err != nil {
		t.Fatal(err)
	}
	line := strings.TrimRight(buf.String(), "\n")
	fields := regexp.MustCompile(`([a-z_.]+)="((?:[^"\\]|\\.)*)"`).FindAllStringSubmatch(line, -1)
	if len(fields) < 5 {
		t.Fatalf("目标断言失败: 只解出 %d 个带引号字段，编码没统一: %s", len(fields), line)
	}
	for _, kv := range fields {
		val := kv[2]
		// 取回来的值里不得有**裸**的引号、分隔符或等号。
		for _, bad := range []string{`"`, "|"} {
			idx := strings.Index(val, bad)
			for idx >= 0 {
				if idx == 0 || val[idx-1] != '\\' {
					t.Fatalf("目标断言失败: 字段 %s 的值里有裸 %q: %q", kv[1], bad, val)
				}
				next := strings.Index(val[idx+1:], bad)
				if next < 0 {
					break
				}
				idx = idx + 1 + next
			}
		}
	}
	if !strings.Contains(line, `msg_id="m-r10\"rt\|x\=y"`) {
		t.Fatalf("目标断言失败: 消息 ID 没有按统一编码写出来: %s", line)
	}
}

// TestR11_P05_EveryPostCommitExitPathLogsTheFacts 核那条缺口的另外三处：
// 命中 bot 但没有 sink、闸门出错、交接失败——提交之后的**每一条**退出路径
// 都要记一次事实位。
//
// 🔴 实测「命中 bot 但无 sink」返回 1110 和错误，日志却是零。四个事实位既然
// 由日志承担证据，任何一条提交之后的退出路径都不能是空白。
func TestR11_P05_EveryPostCommitExitPathLogsTheFacts(t *testing.T) {
	ctx := context.Background()

	t.Run("命中 bot 但没有 sink", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		var buf bytes.Buffer
		f.Node.LogSink = &buf
		botRoute(t, f)
		f.Node.AgentSink = nil // 故意不配
		if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
			f.SignedMessage(t, "m-r11nosink", []byte("正文"), nil)); err == nil {
			t.Fatal("前提不成立: 没有 sink 时应当回错")
		}
		line := strings.TrimRight(buf.String(), "\n")
		if line == "" {
			t.Fatal("目标断言失败: 命中 bot 但没有 sink，日志出口上一个字都没有")
		}
		for _, want := range []string{
			"accepted=true", "may_enqueue=true", "enqueued=true", "may_handoff=false",
		} {
			if !strings.Contains(line, want) {
				t.Fatalf("目标断言失败: 1110 这一局的日志缺 %q: %s", want, line)
			}
		}
		if !strings.Contains(line, "reason=") {
			t.Fatalf("目标断言失败: 这一行没带原因: %s", line)
		}
	})

	t.Run("交接失败", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		var buf bytes.Buffer
		f.Node.LogSink = &buf
		botRoute(t, f)
		f.Node.AgentSink = failingSinkForLog{}
		if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
			f.SignedMessage(t, "m-r11hoff", []byte("正文"), nil)); err == nil {
			t.Fatal("前提不成立: 下游失败时应当回错")
		}
		line := strings.TrimRight(buf.String(), "\n")
		if line == "" {
			t.Fatal("目标断言失败: 交接失败这一路，日志出口上一个字都没有")
		}
		if !strings.Contains(line, "may_handoff=true") {
			t.Fatalf("闸门放行过，may_handoff 该为真: %s", line)
		}
		if !strings.Contains(line, "reason=") {
			t.Fatalf("目标断言失败: 这一行没带原因: %s", line)
		}
	})
}

// failingSinkForLog 的投递必失败。
type failingSinkForLog struct{}

func (failingSinkForLog) DeliverToAgent(context.Context, ledger.AgentDelivery) (string, error) {
	return "", errRRR
}

func (failingSinkForLog) LookupDelivery(context.Context, string, string) (string, bool, error) {
	return "", false, nil
}

var errRRR = errors.New("下游拒收")

// TestR11_LogFailureDoesNotMaskTheOriginalError 核那条：
// 落账失败不得盖掉原错误。
//
// 🔴 原先这些出错路径写成「写日志失败就返回写日志的错误」，于是调用方看到的是
// 「写日志失败」，真正出事的那一件反而没了。日志是证据面，证据写不下来是另一件
// 事，不能顶替原因。
func TestR11_LogFailureDoesNotMaskTheOriginalError(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	// 日志出口必失败。
	f.Node.LogSink = failingWriter{}
	// 同时让收件箱也写不成：那才是**原**错误。
	if err := f.Node.Bridge.Close(); err != nil {
		t.Fatal(err)
	}
	_, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-r11mask", []byte("正文"), nil))
	if err == nil {
		t.Fatal("前提不成立: 应当回错")
	}
	if strings.Contains(err.Error(), "写日志") {
		t.Fatalf("目标断言失败: 原错误被写日志的错误盖掉了: %v", err)
	}
	if !strings.Contains(err.Error(), "收件箱") {
		t.Fatalf("目标断言失败: 回出来的不是原错误: %v", err)
	}
}

// failingWriter 的写必失败。
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errRRR }
