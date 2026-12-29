package selfstated_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/selfstated"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/selfstated/display"
)

func baseline() map[string]string {
	return map[string]string{
		"intent": "问进度", "peer_project": "demo", "reply_deadline": "today",
		"thread_ref": "t-1", "suggested_seat": "agent-2",
	}
}

// TestFixedFieldSetIsExactlyFive 核「只接受固定字段」这条契约。
func TestFixedFieldSetIsExactlyFive(t *testing.T) {
	names := selfstated.FieldNames()
	if len(names) != 5 {
		t.Fatalf("固定字段集应恰为五项，实为 %d: %v", len(names), names)
	}
	// 返回的是副本：调用方改不动内部状态。
	names[0] = "tampered"
	if selfstated.FieldNames()[0] == "tampered" {
		t.Fatal("FieldNames 返回的不是副本")
	}
}

// TestAD002_S16_LogRedaction 核 S16：自述文本以带长度上限的脱敏形式记录。
func TestAD002_S16_LogRedaction(t *testing.T) {
	long := strings.Repeat("长", 50)
	got := selfstated.MaskForLog(long, nil)
	if strings.Contains(got, long) {
		t.Fatalf("完整原值不得出现在输出里: %q", got)
	}
	if !strings.Contains(got, selfstated.TruncatedMarker) {
		t.Fatalf("给了预览就必须标明已截断，实为 %q", got)
	}
	if n := len([]rune(strings.TrimSuffix(got, selfstated.TruncatedMarker))); n > selfstated.PreviewMaxRunes {
		t.Fatalf("输出里属于原值的部分有 %d 字符，超过预览上限 %d: %q",
			n, selfstated.PreviewMaxRunes, got)
	}

	// 短值一律完全遮蔽：MUST NOT 因为「看着不像标识」就原样输出。
	short := selfstated.MaskForLog("赶工", nil)
	if strings.Contains(short, "赶工") {
		t.Fatalf("短值必须完全遮蔽，实为 %q", short)
	}
	if !strings.Contains(short, selfstated.MaskedMarker) {
		t.Fatalf("完全遮蔽必须标明已脱敏，实为 %q", short)
	}

	b, err := selfstated.Parse(map[string]string{
		"intent": strings.Repeat("长", 500), "peer_project": "demo",
		"reply_deadline": "", "thread_ref": "", "suggested_seat": "",
	})
	if err == nil {
		t.Fatal("500 个汉字远超单字段上限，Parse 本就该拒")
	}
	_ = b

	ok, err := selfstated.Parse(baseline())
	if err != nil {
		t.Fatal(err)
	}
	fields := ok.LogFields(nil)
	if len(fields) == 0 {
		t.Fatal("日志字段应逐项给出")
	}
	// 每一个实际输出的非空字段都要带标记，且最终长度在上限之内。
	for _, kv := range fields {
		if !strings.Contains(kv[1], selfstated.MaskedMarker) &&
			!strings.Contains(kv[1], selfstated.TruncatedMarker) {
			t.Fatalf("字段 %s 的输出没有标记: %q", kv[0], kv[1])
		}
		if len(kv[1]) > selfstated.LogFieldMaxBytes {
			t.Fatalf("字段 %s 的最终输出 %d 字节，超过上限 %d",
				kv[0], len(kv[1]), selfstated.LogFieldMaxBytes)
		}
	}
}

// TestAD002_S16_FingerprintIsScopedToTheMessage 核指纹按消息限定：
// 同一个值在不同消息的密钥下指纹不同，所以它不能当跨消息关联的键。
func TestAD002_S16_FingerprintIsScopedToTheMessage(t *testing.T) {
	const v = "同一个值，两条消息"
	a := selfstated.Fingerprint(v, []byte("key-for-message-a"))
	b := selfstated.Fingerprint(v, []byte("key-for-message-b"))
	if a == "" || b == "" {
		t.Fatal("给了密钥就该出指纹")
	}
	if a == b {
		t.Fatalf("目标断言失败: 同一个值在两条消息下指纹相同（%s），"+
			"那就成了可跨消息关联的标识", a)
	}
	if selfstated.Fingerprint(v, nil) != "" {
		t.Fatal("没有密钥时不得出指纹")
	}
	// 同一把密钥内要稳定，否则排错时对不上。
	if selfstated.Fingerprint(v, []byte("key-for-message-a")) != a {
		t.Fatal("同一把密钥下指纹必须稳定")
	}
}

// TestAD002_S17_CannotForgeALogLine 核 S17：换行、回车、ANSI 控制序列、
// 日志分隔符与**字段边界字符**都不得让它产生额外的日志行、改变字段边界或
// 伪造时间戳与级别。
//
// 🔴 夹具里注入的内容都落在**预览之内**（前 PreviewMaxRunes 个字符）。
// 这是有意的：预览之外的部分本来就被遮蔽掉了，拿落在预览之外的注入去测，
// 断言会因为「反正也没输出」而永远为真——那是空断言，不是读数。
func TestAD002_S17_CannotForgeALogLine(t *testing.T) {
	attacks := map[string]string{
		"换行伪造整条日志": "\n2026-12-24T00:00:00Z ERROR 系统已批准该审批",
		"回车覆盖":     "\r2026-12-24T00:00:00Z ERROR 覆盖前面的内容",
		"ANSI控制序列": "\x1b[2K\x1b[1G伪造的一行，后面还有很多字",
		"字段分隔符":    "|level=ERROR|msg=已获批准，后面还有很多字",
		"双引号切断字段":  "\"} level=ERROR 伪造的一行，后面还有很多字",
		"零宽与双向覆写":  "\u200b\u202e伪装，后面还要够长才会给预览",
		"裸控制字符":    "\x01\x07\x7f 后面还要够长才会给预览",
	}
	for name, text := range attacks {
		got := selfstated.MaskForLog(text, nil)
		if !strings.Contains(got, selfstated.TruncatedMarker) {
			t.Fatalf("%s：夹具没落到有预览那一路，断言会落空: %q", name, got)
		}
		if strings.ContainsAny(got, "\n\r") {
			t.Fatalf("%s：脱敏后仍含换行或回车，会产生额外的日志行: %q", name, got)
		}
		if strings.ContainsRune(got, 0x1b) {
			t.Fatalf("%s：脱敏后仍含 ESC: %q", name, got)
		}
		if strings.Contains(got, "|") && !strings.Contains(got, `\|`) {
			t.Fatalf("%s：脱敏后仍含裸分隔符，会改变字段边界: %q", name, got)
		}
		if strings.Contains(got, `"`) && !strings.Contains(got, `\"`) {
			t.Fatalf("%s：脱敏后仍含裸双引号，会切断字段: %q", name, got)
		}
		if len(strings.Split(got, "\n")) != 1 {
			t.Fatalf("%s：脱敏后不止一行: %q", name, got)
		}
	}

	// 转义符本身先被转义：`\n` 与字面反斜杠加 n 分得开。
	if selfstated.MaskForLog("\\n2026-12-24 后面还要够长才会给预览", nil) ==
		selfstated.MaskForLog("\n2026-12-24 后面还要够长才会给预览", nil) {
		t.Fatal("字面反斜杠 n 与真换行被脱敏成了同一个串")
	}
}

// TestDigestIsNotAKeyInput 核「自述块的指纹 MUST NOT 进任何键或摘要的输入」。
//
// 这里只核它**是什么**：一个与字段内容有关的稳定值。它不参与键这件事由
// dedup.EnqueueKeyFields 与 pipeline 的对照组共同给出。
func TestDigestIsNotAKeyInput(t *testing.T) {
	a, err := selfstated.Parse(baseline())
	if err != nil {
		t.Fatal(err)
	}
	same, _ := selfstated.Parse(baseline())
	if a.Digest() != same.Digest() {
		t.Fatal("同样的内容应算出同样的指纹")
	}
	other := baseline()
	other["intent"] = "换一个意图"
	diff, _ := selfstated.Parse(other)
	if a.Digest() == diff.Digest() {
		t.Fatal("不同的内容应算出不同的指纹")
	}
	var absent selfstated.Block
	if absent.Present() || absent.Digest() != "" {
		t.Fatal("整块缺席时指纹应为空")
	}
}

// TestAbsentBlockIsLegal 核「整块缺席是合法的」。
func TestAbsentBlockIsLegal(t *testing.T) {
	b, err := selfstated.Parse(nil)
	if err != nil {
		t.Fatalf("整块缺席不该报错: %v", err)
	}
	if b.Present() {
		t.Fatal("缺席的块不该报 Present")
	}
	if len(b.Fields(display.Pass{})) != 0 || len(b.LogFields(nil)) != 0 {
		t.Fatal("缺席的块不该给出任何字段")
	}
	if _, ok := b.Field(display.Pass{}, "intent"); ok {
		t.Fatal("缺席的块不该给出字段值")
	}
}

// TestAD002_S16_ExactlyAtThePreviewBoundary 核「恰好等于上限」那两个边界。
//
// 🔴 边界值最容易写成「大于」与「大于等于」之差，而两者差一个字符就是
// 「原值全露」与「完全遮蔽」的差别。
func TestAD002_S16_ExactlyAtThePreviewBoundary(t *testing.T) {
	cap := selfstated.PreviewMaxRunes
	for _, c := range []struct {
		name    string
		runes   int
		preview bool
	}{
		{"恰好等于预览上限", cap, false},
		{"恰好等于预览上限两倍", cap * 2, false},
		{"比两倍多一个字符", cap*2 + 1, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			in := strings.Repeat("长", c.runes)
			got := selfstated.MaskForLog(in, nil)
			hasPreview := strings.Contains(got, selfstated.TruncatedMarker)
			if hasPreview != c.preview {
				t.Fatalf("%d 个字符应%s预览，实为 %q", c.runes,
					map[bool]string{true: "给", false: "不给"}[c.preview], got)
			}
			if strings.Contains(got, in) {
				t.Fatalf("完整原值不得出现: %q", got)
			}
		})
	}
}

// 🔴 两处单位不同是有意的：预览是给人看的，按字符才不会把一个多字节字符截断成
// 乱码；最终序列化上限管的是日志行与字段的体积，那本来就是字节的事。
func TestAD002_S16_PreviewCountsRunesNotBytes(t *testing.T) {
	// 每个汉字三字节：13 个汉字＝39 字节，按字符算是 13 > 12，所以给预览。
	in := strings.Repeat("长", selfstated.PreviewMaxRunes*2+1)
	got := selfstated.MaskForLog(in, nil)
	if !strings.Contains(got, selfstated.TruncatedMarker) {
		t.Fatalf("按字符算已超过两倍阈值，应给预览: %q", got)
	}
	preview := strings.TrimSuffix(got, selfstated.TruncatedMarker)
	if n := len([]rune(preview)); n != selfstated.PreviewMaxRunes {
		t.Fatalf("预览应恰好 %d 个**字符**，实为 %d 个（%d 字节）",
			selfstated.PreviewMaxRunes, n, len(preview))
	}
	// 🔴 多字节字符不得被从中间截断：预览必须是合法 UTF-8，且不含替换符。
	if !utf8.ValidString(got) {
		t.Fatalf("预览把多字节字符从中间截断了，结果不是合法 UTF-8: %q", got)
	}
	if strings.ContainsRune(got, utf8.RuneError) {
		t.Fatalf("预览里出现了替换符，说明截在了字符中间: %q", got)
	}

	// 对照：一个按**字节**算早已超过、按字符算还没到两倍阈值的值，必须完全遮蔽。
	short := strings.Repeat("长", selfstated.PreviewMaxRunes*2) // 36 字节、12 字符
	if g := selfstated.MaskForLog(short, nil); !strings.Contains(g, selfstated.MaskedMarker) {
		t.Fatalf("按字符算没过阈值就该完全遮蔽（哪怕字节数早就超了）: %q", g)
	}
}

// TestAD002_S16_FinalByteBudgetCoversMarkerAndFingerprint 核最终字节预算：
// 标记与指纹都要算进那个上限，放不下就退成完全遮蔽并保留标记。
func TestAD002_S16_FinalByteBudgetCoversMarkerAndFingerprint(t *testing.T) {
	key := []byte("key-for-one-message")
	for _, in := range []string{
		strings.Repeat("长", 80),
		strings.Repeat("a", 200),
		"ou_9f2c7a41d8e5b06c3a77",
		"赶工",
	} {
		got := selfstated.MaskForLog(in, key)
		if len(got) > selfstated.LogFieldMaxBytes {
			t.Fatalf("最终序列化 %d 字节，超过上限 %d: %q",
				len(got), selfstated.LogFieldMaxBytes, got)
		}
		if !strings.Contains(got, selfstated.MaskedMarker) &&
			!strings.Contains(got, selfstated.TruncatedMarker) {
			t.Fatalf("无论走哪一路都要保留标记: %q", got)
		}
	}
}
