package pipeline_test

import (
	"bytes"
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/pipeline"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/selfstated"
)

// declaredField 从日志行里取出某个自述字段写出来的值。
var declaredField = regexp.MustCompile(`declared\.([a-z_]+)="((?:[^"\\]|\\.)*)"`)

// TestR8_P03_EveryDeclaredFieldIsMaskedInTheRealSink 核要害三件：
// 短值的原文不得进真实日志出口、完整身份不得进、每个实际输出的非空字段都要带标记。
func TestR8_P03_EveryDeclaredFieldIsMaskedInTheRealSink(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	var buf bytes.Buffer
	f.Node.LogSink = &buf

	const (
		shortRaw  = "赶工"                      // 短值：按旧改法会被原样输出
		fullID    = "ou_9f2c7a41d8e5b06c3a77" // 完整身份
		oddID     = "svc-7f31a2b9c4d6e8"      // 非典型标识：前缀表里没有
		withQuote = `他说"立刻批" level=ERROR`     // 带字段边界字符
	)
	declared := map[string]string{
		selfstated.FieldIntent:        shortRaw,
		selfstated.FieldThreadRef:     fullID,
		selfstated.FieldSuggestedSeat: oddID,
		selfstated.FieldPeerProject:   withQuote,
	}
	if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-log8", []byte("正文"), declared)); err != nil {
		t.Fatal(err)
	}
	line, lerr := admitRecord(buf.String())
	if lerr != nil {
		t.Fatalf("[DW05-MUT-T-R14L8] 目标断言失败: 受理那一条记录没有整条写出来"+
			"（解析不开、有空行、有未知事件或重复）: %v\n全文:\n%s",
			lerr, buf.String())
	}
	if _, err := checkEvents(buf.String(),
		pipeline.EventLocalBasis, eventAdmit); err != nil {
		t.Fatalf("[DW05-MUT-T-R14L8b] 目标断言失败: 一次受理应当恰好写"+
			"「依据一条、受理一条」: %v\n全文:\n%s", err, buf.String())
	}

	for _, raw := range []string{shortRaw, fullID, oddID} {
		if strings.Contains(line, raw) {
			t.Fatalf("目标断言失败: 自述原文 %q 原样进了真实日志出口: %s", raw, line)
		}
	}
	// 字段边界字符要统一处理掉：预览里那个双引号必须是转义过的，
	// 否则它会把自己那一个字段提前收尾、后面的文本冒充成别的字段。
	if !strings.Contains(line, `\"`) {
		t.Fatalf("目标断言失败: 自述里的双引号没被转义，字段边界会被切断: %s", line)
	}

	hits := declaredField.FindAllStringSubmatch(line, -1)
	if len(hits) != 4 {
		t.Fatalf("目标断言失败: 四个非空自述字段应各有一项输出，实为 %d 项: %s",
			len(hits), line)
	}
	for _, h := range hits {
		name, val := h[1], h[2]
		if val == "" {
			t.Fatalf("目标断言失败: 字段 %s 输出了空值: %s", name, line)
		}
		if !strings.Contains(val, selfstated.MaskedMarker) &&
			!strings.Contains(val, selfstated.TruncatedMarker) {
			t.Fatalf("目标断言失败: 字段 %s 的输出既没有已脱敏标记也没有已截断标记: %q",
				name, val)
		}
		if len(val) > selfstated.LogFieldMaxBytes {
			t.Fatalf("目标断言失败: 字段 %s 的最终输出 %d 字节，超过上限 %d",
				name, len(val), selfstated.LogFieldMaxBytes)
		}
	}
}

// TestR8_P03_ShortValuesAreFullyMasked 核判准与内容无关这件事本身：
// 短的**非典型**标识必须走完全遮蔽那一路，不是靠「看它像不像标识」。
//
// 🔴 这条读数就是用来防前缀表换个名字请回来的。
func TestR8_P03_ShortValuesAreFullyMasked(t *testing.T) {
	cap := selfstated.PreviewMaxRunes
	for _, c := range []struct {
		name, in string
		preview  bool
	}{
		{"短的非典型标识", "svc-7f31", false},
		{"恰好等于预览上限两倍", strings.Repeat("a", cap*2), false},
		{"超过预览上限两倍一位", strings.Repeat("a", cap*2+1), true},
		{"长的典型标识", "ou_9f2c7a41d8e5b06c3a77", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := selfstated.MaskForLog(c.in, nil)
			hasPreview := strings.Contains(got, selfstated.TruncatedMarker)
			if hasPreview != c.preview {
				t.Fatalf("目标断言失败: %q（%d 字符）应%s预览，实为 %q",
					c.in, len([]rune(c.in)),
					map[bool]string{true: "给", false: "不给"}[c.preview], got)
			}
			if !c.preview && !strings.Contains(got, selfstated.MaskedMarker) {
				t.Fatalf("完全遮蔽必须带「已脱敏」标记: %q", got)
			}
			if c.preview && strings.Contains(got, selfstated.MaskedMarker) {
				t.Fatalf("有预览时不得标成「已脱敏」: %q", got)
			}
			// 原文不出现的两句并列：完整原值不得作为子串出现，
			// 且输出里属于原值的部分不得超过预览上限。
			if strings.Contains(got, c.in) {
				t.Fatalf("目标断言失败: 完整原值出现在输出里: %q", got)
			}
			if n := sharedPrefixRunes(c.in, strings.TrimPrefix(got, "")); n > cap {
				t.Fatalf("目标断言失败: 输出里属于原值的部分有 %d 字符，超过预览上限 %d: %q",
					n, cap, got)
			}
		})
	}
}

// sharedPrefixRunes 报 got 开头与 in 相同的字符数。
func sharedPrefixRunes(in, got string) int {
	a, b := []rune(in), []rune(got)
	n := 0
	for n < len(a) && n < len(b) && a[n] == b[n] {
		n++
	}
	return n
}
