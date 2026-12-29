package pipeline_test

import (
	"bytes"
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtime"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/pipeline"
)

// breakAcceptedAtAfterInsert 装一个 AFTER INSERT 触发器：消息一落账，就把它的
// accepted_at_ms 改成一个**非数**。于是后面读受理时刻时 Scan 失败——
// 这是一次**可恢复**的取数故障（库还在、行还在，只是这一次读不出来）。
func breakAcceptedAtAfterInsert(t *testing.T, f *dwtest.Fixture) {
	t.Helper()
	if _, err := f.Node.Hub.Exec(context.Background(), `
        CREATE TRIGGER dw05_probe_break_accepted
        AFTER INSERT ON dw05_messages
        BEGIN
            UPDATE dw05_messages SET accepted_at_ms = 'not-a-number'
             WHERE msg_id = NEW.msg_id;
        END`); err != nil {
		t.Fatal(err)
	}
}

// TestR18_CutoffQueryFailureKeepsPendingAndLeavesNoSideEffect 核三件：
// 原错误、待投仍在、零副作用。
func TestR18_CutoffQueryFailureKeepsPendingAndLeavesNoSideEffect(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	breakAcceptedAtAfterInsert(t, f)

	var buf bytes.Buffer
	f.Node.LogSink = &buf
	msg := f.SignedMessage(t, "m-r18cut", []byte("正文"), nil)
	out, err := f.Node.Admit(ctx, dwtest.DeviceA, msg)

	// 一、回**原错误本身**：既不是「册丢了」，也不许被折成「没有证据」继续往下走，
	// **更不许换成一个无关错误**。
	if err == nil {
		t.Fatal("[DW05-MUT-T-R18F] 目标断言失败: 读受理时刻失败，这一笔却照常走完了——" +
			"把取数故障折成「未知」等于拿「不知道」当「确定没有」")
	}
	if errors.Is(err, pipeline.ErrLocalRegistryLost) {
		t.Fatalf("目标断言失败: 取数故障被当成了「册丢了」: %v", err)
	}
	// 二、Hub 侧的受理**没有回滚**：待投意图仍在、且是未确认的那一条。
	pend, perr := f.Node.Ledger.PendingBacklog(ctx, dwtest.Recipient)
	if perr != nil {
		t.Fatal(perr)
	}
	var mine int
	for _, p := range pend {
		if p.MessageID == "m-r18cut" && !p.Confirmed {
			mine++
		}
	}
	if mine != 1 {
		t.Fatalf("[DW05-MUT-T-R18Fp] 目标断言失败: 应当保留**一条未确认的待投意图**，"+
			"实为 %d 条（全部待投 %+v）", mine, pend)
	}

	if n := receiptRows(t, f, "m-r18cut"); n != 0 {
		t.Fatalf("[DW05-MUT-T-R18Fr] 目标断言失败: 取数故障之后仍写了 %d 条本机凭据", n)
	}
	if terr := noLocalTrace(buf.String()); terr != nil {
		t.Fatalf("目标断言失败: 取数故障之后留下了放行痕迹: %v", terr)
	}
	if !out.Accepted || !out.MayEnqueue || out.Enqueued || out.MayHandoff {
		t.Fatalf("目标断言失败: 四个事实位应为 1100（accepted、may_enqueue 为真，"+
			"enqueued、may_handoff 为假），实为 %t%t%t%t",
			out.Accepted, out.MayEnqueue, out.Enqueued, out.MayHandoff)
	}

	// 四、**原错误本身**的特征：放在副作用那几条之后核。
	if !strings.Contains(err.Error(), "取受理时刻") {
		t.Fatalf("[DW05-MUT-T-R19Ew] 目标断言失败: 回出来的不是取受理时刻那一处的错误: %v",
			err)
	}
	if !strings.Contains(err.Error(), "not-a-number") {
		t.Fatalf("[DW05-MUT-T-R19E] 目标断言失败: 回出来的不是**原 Scan 错误**"+
			"（错误里看不到出错的那个值 not-a-number，换成别的错误也会长这样）: %v", err)
	}

	if _, rerr := f.Node.Admit(ctx, dwtest.DeviceA, msg); rerr == nil {
		t.Fatal("目标断言失败: 同一条签名应当仍判重放（去重记录不该被回滚）")
	}
	// · 合法的**新**签名照样进得来（故障不是把整条路堵死）。
	//   新消息同样会撞上这个触发器，所以这里核的是「它走到了同一处故障」，
	//   而不是「它被更早的某个门拦住了」。
	fresh := f.SignedMessage(t, "m-r18cut-2", []byte("另一条"), nil)
	out2, err2 := f.Node.Admit(ctx, dwtest.DeviceA, fresh)
	if err2 == nil {
		t.Fatal("前提不成立: 触发器还在，这一条也应当停在同一处")
	}
	if !out2.Accepted || !out2.MayEnqueue {
		t.Fatalf("目标断言失败: 合法新签名应当照常受理并判可入队，实为 %t/%t",
			out2.Accepted, out2.MayEnqueue)
	}

	if _, rerr := f.Node.Hub.Exec(ctx, `DROP TRIGGER dw05_probe_break_accepted`); rerr != nil {
		t.Fatal(rerr)
	}
	if _, rerr := f.Node.Hub.Exec(ctx, `
        UPDATE dw05_messages SET accepted_at_ms = ? WHERE msg_id = 'm-r18cut'`,
		dwtime.Millis(f.Clock.Now())); rerr != nil {
		t.Fatal(rerr)
	}
	if _, rerr := f.Node.Admit(ctx, dwtest.DeviceA, msg); rerr == nil {
		t.Fatal("[DW05-MUT-T-R19Rd] 目标断言失败: 字段修好之后，同一条签名仍必须判重放")
	}
	// 其二：**同 ID 同正文的新签名**可以入队——那条待投接得上，故障不是把它堵死。
	f.Clock.Advance(time.Millisecond)
	again := f.SignedMessage(t, "m-r18cut", []byte("正文"), nil)
	out3, rerr := f.Node.Admit(ctx, dwtest.DeviceA, again)
	if rerr != nil {
		t.Fatalf("[DW05-MUT-T-R19Rn] 目标断言失败: 字段修好之后，同 ID 同正文的新签名"+
			"应当可入队，实为: %v", rerr)
	}
	if !out3.Accepted || !out3.MayEnqueue || !out3.Enqueued {
		t.Fatalf("[DW05-MUT-T-R19R] 目标断言失败: 修好之后这一次应当真的入队，"+
			"事实位实为 accepted=%t may_enqueue=%t enqueued=%t",
			out3.Accepted, out3.MayEnqueue, out3.Enqueued)
	}

}

// TestR18_BothSidesShareOneCutoffAndKeepFailures 核「两侧共用一套截止逻辑、
// 错误语义一致」：同一个取数故障下，写入侧与闸门侧**都回错**，谁也不把它
// 当成「没有证据」。
func TestR18_BothSidesShareOneCutoffAndKeepFailures(t *testing.T) {
	ctx := context.Background()

	t.Run("写入侧回错", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		breakAcceptedAtAfterInsert(t, f)
		_, err := f.Node.Admit(ctx, dwtest.DeviceA,
			f.SignedMessage(t, "m-r18par-w", []byte("正文"), nil))
		if err == nil {
			t.Fatal("[DW05-MUT-T-R18Pw] 目标断言失败: 写入侧把取数故障吞掉了")
		}
		if errors.Is(err, pipeline.ErrLocalRegistryLost) {
			t.Fatalf("目标断言失败: 写入侧把取数故障当成了「册丢了」: %v", err)
		}
	})

	// 🔴 闸门侧的**行为**读数这里取不到，照实说明：把 `accepted_at_ms` 弄坏之后，
	// 对账路径上还有别的 `Ledger.Get`（取发送方、解路由）也会在同一处 Scan 失败，
	// 于是「这次报错是不是截止那一问报的」分辨不出来。所以闸门侧改核**结构**：
	// 两侧必须共用同一套截止逻辑——`acceptedAt` 这个取数结果在 pipeline.go 里
	// 只许出现在 `acceptCutoffMS` 一个函数里，谁都不许另写一遍。
	t.Run("两侧共用同一套截止逻辑（结构）", func(t *testing.T) {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, "pipeline.go", nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		var owners []string
		var cutoffUsers []string
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok && id.Name == "acceptedAt" {
					if len(owners) == 0 || owners[len(owners)-1] != fn.Name.Name {
						owners = append(owners, fn.Name.Name)
					}
				}
				if call, ok := n.(*ast.CallExpr); ok {
					if sel, ok := call.Fun.(*ast.SelectorExpr); ok &&
						sel.Sel.Name == "acceptCutoffMS" {
						cutoffUsers = append(cutoffUsers, fn.Name.Name)
					}
				}
				return true
			})
		}
		if len(owners) != 1 || owners[0] != "acceptCutoffMS" {
			t.Fatalf("[DW05-MUT-T-R18P] 目标断言失败: 取受理时刻这件事应当只在 "+
				"acceptCutoffMS 里做一次，实际出现在 %v——两侧各写一遍就会出现"+
				"「写入侧折成 0、闸门侧传播」那种口径不一致", owners)
		}
		// 两个用家都在：写入侧与闸门侧。
		want := map[string]bool{"writeInboxFrom": false, "servedDeviceBefore": false}
		for _, u := range cutoffUsers {
			if _, ok := want[u]; ok {
				want[u] = true
			}
		}
		for fnName, ok := range want {
			if !ok {
				t.Fatalf("目标断言失败: %s 没有走共用的那套截止逻辑", fnName)
			}
		}
	})
}

// TestR19_GateReturnsTheScanErrorDirectly 核闸门那一侧的**行为**读数。
func TestR19_GateReturnsTheScanErrorDirectly(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	// 留一条历史凭据（否则闸门在「没有证据」那一步就回绝了，走不到取数那一问）。
	if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-r19gate-a", []byte("更早的一条"), nil)); err != nil {
		t.Fatal(err)
	}
	f.Clock.Advance(time.Millisecond)
	accept8(t, f, "m-r19gate-b")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-r19gate-b",
		dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	// 缺册行 ＋ 该受理时刻不可扫描。
	dropLocalRow(t, f)
	if _, err := f.Node.Hub.Exec(ctx, `
        UPDATE dw05_messages SET accepted_at_ms = 'not-a-number'
         WHERE msg_id = 'm-r19gate-b'`); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	f.Node.LogSink = &buf
	agent, ok, reason, err := f.Node.Gate().MayHandoff(ctx, dwtest.Recipient,
		"m-r19gate-b", dwtest.DeviceA)
	if err == nil {
		t.Fatalf("[DW05-MUT-T-R19G] 目标断言失败: 受理时刻扫不出来，闸门却没有回错"+
			"（agent=%q ok=%t reason=%q）——吞掉取数故障就是拿「不知道」当「确定没有」",
			agent, ok, reason)
	}
	if !strings.Contains(err.Error(), "not-a-number") {
		t.Fatalf("[DW05-MUT-T-R19Gs] 目标断言失败: 闸门回的不是**原 Scan 错误**: %v", err)
	}
	if ok {
		t.Fatalf("目标断言失败: 回错的同时却放行了（agent=%q）", agent)
	}
	// 无登记、无日志。
	if n := localRows(t, f); n != 0 {
		t.Fatalf("目标断言失败: 闸门回错了，册上却多出了 %d 行", n)
	}
	if terr := noLocalTrace(buf.String()); terr != nil {
		t.Fatalf("目标断言失败: 闸门回错了却留下放行痕迹: %v", terr)
	}
}
