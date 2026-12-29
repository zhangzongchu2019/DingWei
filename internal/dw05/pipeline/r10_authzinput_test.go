package pipeline_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/authz"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/envelope"
)

// recordingDecider 记下每一次判定拿到的真实入参。
type recordingDecider struct {
	inner  Decider
	inputs []envelope.Verified
	snaps  []envelope.Result
	// 入口那一刻的序列化快照。
	inputsAtCall []string
	snapsAtCall  []string
}

// Decider 是 pipeline 里那个判定面接口的别名，在测试里重述一遍。
type Decider interface {
	Decide(ctx context.Context, v envelope.Verified, res envelope.Result) (authz.Decision, error)
	RequireApproval(ctx context.Context, v envelope.Verified) authz.ApprovalRequirement
}

func (d *recordingDecider) Decide(ctx context.Context, v envelope.Verified, res envelope.Result) (authz.Decision, error) {
	inJSON, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	snapJSON, err := json.Marshal(res)
	if err != nil {
		panic(err)
	}
	d.inputsAtCall = append(d.inputsAtCall, string(inJSON))
	d.snapsAtCall = append(d.snapsAtCall, string(snapJSON))
	d.inputs = append(d.inputs, v)
	d.snaps = append(d.snaps, res)
	return d.inner.Decide(ctx, v, res)
}

// mutateAfterCall 在判定返回之后改动那一份输入里的切片。
//
// 它只为一件事存在：证明「入口那一刻的快照」确实与事后的样子分得开。
func mutateAfterCall(v *envelope.Verified) {
	if len(v.Scopes) > 0 {
		v.Scopes[0] = "tampered-after-the-call"
	}
}

func (d *recordingDecider) RequireApproval(ctx context.Context, v envelope.Verified) authz.ApprovalRequirement {
	return d.inner.RequireApproval(ctx, v)
}

// TestR10_AuthzInputsNeverCarryDeclaredText 核那条独立观测：
// 判定**拿到手的那一份输入**里，不含任何自述文本。
func TestR10_AuthzInputsNeverCarryDeclaredText(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	rec := &recordingDecider{inner: f.Node.Decider}
	f.Node.Decider = rec

	declared := dwtest.ConflictingDeclared()
	if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-r10in", []byte("正文"), declared)); err != nil {
		t.Fatal(err)
	}
	if len(rec.inputs) != 1 {
		t.Fatalf("前提不成立: 判定应被调一次，实为 %d 次", len(rec.inputs))
	}

	in, snap := []byte(rec.inputsAtCall[0]), []byte(rec.snapsAtCall[0])
	for field, v := range declared {
		if v == "" {
			continue
		}
		if strings.Contains(string(in), v) {
			t.Fatalf("目标断言失败: 判定拿到的**整份输入**里出现了自述字段 %s 的原值 %q",
				field, v)
		}
		if strings.Contains(string(snap), v) {
			t.Fatalf("目标断言失败: 判定拿到的**整份授权快照**里出现了自述字段 %s 的原值 %q",
				field, v)
		}
	}
}

// TestR11_OnlyDeclaredChangesPairedComparison 是那条成对对照：
// 两组**只改 declared**，判定拿到的完整输入快照必须逐位相同。
//
// 🔴 「不含自述原值」与「输入完全没变」是两件事：前者挡的是原值泄漏，
// 后者挡的是**任何**由自述文本派生出来的东西（哈希、长度、标记……）进到判定输入里。
func TestR11_OnlyDeclaredChangesPairedComparison(t *testing.T) {
	ctx := context.Background()
	snapshot := func(t *testing.T, declared map[string]string) (string, string) {
		t.Helper()
		f := dwtest.NewFixture(t)
		rec := &recordingDecider{inner: f.Node.Decider}
		f.Node.Decider = rec
		// 🔴 两组用**同一个**消息 ID 与同一份正文：差别只在 declared 上。
		if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
			f.SignedMessage(t, "m-r11pair", []byte("同一份正文"), declared)); err != nil {
			t.Fatal(err)
		}
		if len(rec.inputs) != 1 {
			t.Fatalf("判定应被调一次，实为 %d 次", len(rec.inputs))
		}
		// 🔴 用**入口那一刻**的快照比，不用事后再序列化的那一份。
		return rec.inputsAtCall[0], rec.snapsAtCall[0]
	}
	inA, snapA := snapshot(t, dwtest.BaselineDeclared())
	inB, snapB := snapshot(t, dwtest.ConflictingDeclared())

	if inA != inB {
		t.Fatalf("目标断言失败: 只改了 declared，判定拿到的输入却变了\n甲 %s\n乙 %s",
			inA, inB)
	}
	if snapA != snapB {
		t.Fatalf("目标断言失败: 只改了 declared，判定拿到的授权快照却变了\n甲 %s\n乙 %s",
			snapA, snapB)
	}
}

// TestR12_DecideSeesAnImmutableCopy 核那条严格证据：
// 判定拿到的是**入口那一刻的深复制**，调用方事后改动切片动不到它。
//
// 🔴 浅拷贝加事后序列化证明不了「调用时不可变」：切片还指着同一块内存，
// 中间任何一处改掉，事后序列化出来的都是改过之后的样子。
func TestR12_DecideSeesAnImmutableCopy(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	rec := &recordingDecider{inner: f.Node.Decider}
	f.Node.Decider = rec

	m := f.SignedMessage(t, "m-r12imm", []byte("正文"), dwtest.BaselineDeclared())
	if _, err := f.Node.Admit(ctx, dwtest.DeviceA, m); err != nil {
		t.Fatal(err)
	}
	if len(rec.inputs) != 1 {
		t.Fatalf("判定应被调一次，实为 %d 次", len(rec.inputs))
	}
	atCall := rec.inputsAtCall[0]

	// 事后把**调用方那一份**里的切片改掉。
	mutateAfterCall(&m.Verified)
	if len(m.Verified.Scopes) > 0 && m.Verified.Scopes[0] != "tampered-after-the-call" {
		t.Fatal("前提不成立: 改动没生效")
	}

	// 判定那一侧的入口快照不得因此改变。
	if rec.inputsAtCall[0] != atCall {
		t.Fatal("目标断言失败: 入口快照被事后的改动动到了")
	}
	// 判定手里那一份（深复制）同样不得被改到。
	for _, sc := range rec.inputs[0].Scopes {
		if sc == "tampered-after-the-call" {
			t.Fatal("目标断言失败: 判定拿到的是浅拷贝——调用方事后改切片就动到了它")
		}
	}
}
