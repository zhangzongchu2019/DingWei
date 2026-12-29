package pipeline_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/pipeline"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/selfstated"
)

// —— 日志：先脱敏、再结构化转义；标注占的位算进上限 ——

// TestR7_P15_DeclaredIdentitiesAreRedactedBeforeEscaping 核要害：
// 自述字段里写进来的**完整主体 ID** 不得原样进日志。
//
// 🔴 而且脱敏必须在转义**之前**：控制字符转义会把一个字符撑成两到六个，
// 先转义就可能把那个 ID 顶过上限、在中途被截断，于是「完整 ID 不进日志」这件
// 事变成靠截断位置碰运气。
func TestR7_P15_DeclaredIdentitiesAreRedactedBeforeEscaping(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	var buf bytes.Buffer
	f.Node.LogSink = &buf

	const full = "ou_9f2c7a41d8e5b06c3a77"
	declared := map[string]string{
		// 前面垫一段会被转义撑大的控制字符，后面跟一个完整 ID。
		selfstated.FieldIntent: strings.Repeat("\x01", 20) + " 联系 " + full,
		// 短字段里的完整 ID：压根到不了上限，纯粹靠脱敏才挡得住。
		selfstated.FieldThreadRef: full,
	}
	if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-log", []byte("正文"), declared)); err != nil {
		t.Fatal(err)
	}
	line, lerr := admitRecord(buf.String())
	if lerr != nil {
		t.Fatalf("[DW05-MUT-T-R14L7] 目标断言失败: 受理那一条记录没有整条写出来"+
			"（解析不开、有空行、有未知事件或重复）: %v\n全文:\n%s",
			lerr, buf.String())
	}
	if strings.Contains(line, full) {
		t.Fatalf("目标断言失败: 完整主体 ID 原样进了日志: %s", line)
	}
	// 脱敏之后前六位还在，排错仍能对上。
	if !strings.Contains(line, "ou_9f2") {
		t.Fatalf("脱敏不该把排错线索也抹掉: %s", line)
	}
	if _, err := checkEvents(buf.String(),
		pipeline.EventLocalBasis, eventAdmit); err != nil {
		t.Fatalf("[DW05-MUT-T-R14L7b] 目标断言失败: 一次受理应当恰好写"+
			"「依据一条、受理一条」: %v\n全文:\n%s", err, buf.String())
	}
}
