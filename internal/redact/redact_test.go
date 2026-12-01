package redact

import (
	"strings"
	"testing"
)

func TestContentRedactsSecretsAndPhone(t *testing.T) {
	in := `{"token":"abc123","password":"pw","api_key":"sk-1234567890abcd","text":"Bearer abc.def.ghi phone 17607679850"}`
	out := Content(in)
	for _, forbidden := range []string{"abc123", `"pw"`, "sk-1234567890abcd", "abc.def.ghi", "17607679850"} {
		if strings.Contains(out, forbidden) {
			t.Fatalf("redaction leaked %q in %s", forbidden, out)
		}
	}
	for _, want := range []string{"token", "***", "Bearer ***", "1**********"} {
		if !strings.Contains(out, want) {
			t.Fatalf("redaction missing %q in %s", want, out)
		}
	}
}

func TestFPMContactCodeJSONEscapes(t *testing.T) {
	code := strings.Repeat("a", 32)
	for name, input := range map[string]string{"literal": `{"text":"#联系绑定 ` + code + `"}`, "escaped-command": `{"text":"\u0023\u8054\u7cfb\u7ed1\u5b9a ` + code + `"}`, "fullwidth": `{"text":"＃联系绑定 ` + code + `"}`, "line-gap": `{"text":"#联系绑定\n` + code + `"}`, "unicode-gap": `{"text":"#联系绑定\u3000` + code + `"}`} {
		t.Run(name, func(t *testing.T) {
			if strings.Contains(Content(input), code) {
				t.Fatal("FPM_ESCAPED_CODE_DURABLE_LEAK")
			}
			if !ContactCodeContent(input) {
				t.Fatal("FPM_ESCAPED_BINDING_DISCOVERY")
			}
		})
	}
	quoted := `{"text":"这是引用 #联系绑定 ` + code + ` ，不是绑定命令"}`
	if ContactCodeContent(quoted) {
		t.Fatal("FPM_QUOTED_CODE_MUST_NOT_RESTORE_SECRET")
	}
	if strings.Contains(Content(quoted), code) {
		t.Fatal("FPM_QUOTED_CODE_DURABLE_LEAK")
	}
	normal := `{ "text": "普通消息", "count": 9007199254740993 }`
	if Content(normal) != normal {
		t.Fatal("FPM_NON_CODE_JSON_CHANGED")
	}
}
