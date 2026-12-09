package inboundpost

import (
	"strings"
	"testing"
)

func TestParseFlatContentV2Preferred(t *testing.T) {
	content := `{"title":"T","content":[[{"tag":"text","text":"old"}]],"content_v2":[[{"tag":"md","text":"**new**"}]]}`
	p, err := Parse(content, "")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if p.Source != "content_v2" || p.Locale != "" || p.Title != "T" {
		t.Fatalf("meta = %+v", p)
	}
	if got := p.PureText(); got != "T\n**new**" {
		t.Fatalf("pure = %q", got)
	}
}

func TestParseFlatContentFallback(t *testing.T) {
	content := `{"content":[[{"tag":"text","text":"hello"}]]}`
	p, err := Parse(content, "")
	if err != nil || p.Source != "content" {
		t.Fatalf("p=%+v err=%v", p, err)
	}
	if p.PureText() != "hello" {
		t.Fatalf("pure=%q", p.PureText())
	}
}

func TestParseLocaleWrapper(t *testing.T) {
	content := `{"en_us":{"title":"E","content":[[{"tag":"text","text":"en"}]]},"zh_cn":{"title":"Z","content":[[{"tag":"text","text":"zh"}]]}}`
	p, err := Parse(content, "")
	if err != nil || p.Locale != "zh_cn" || p.PureText() != "Z\nzh" {
		t.Fatalf("p=%+v err=%v", p, err)
	}
	// preferred locale when zh_cn absent
	content2 := `{"en_us":{"content":[[{"tag":"text","text":"en"}]]},"ja_jp":{"content":[[{"tag":"text","text":"ja"}]]}}`
	p2, err := Parse(content2, "ja_jp")
	if err != nil || p2.Locale != "ja_jp" {
		t.Fatalf("p2=%+v err=%v", p2, err)
	}
	// sorted-first fallback
	p3, err := Parse(content2, "")
	if err != nil || p3.Locale != "en_us" {
		t.Fatalf("p3=%+v err=%v", p3, err)
	}
}

func TestParseOrderAndImages(t *testing.T) {
	content := `{"content":[[{"tag":"text","text":"a"},{"tag":"img","image_key":"img_1"},{"tag":"text","text":"b"}],[{"tag":"img","image_key":"img_2"}]]}`
	p, err := Parse(content, "")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(p.Images) != 2 || p.Images[0].ImageKey != "img_1" || p.Images[1].Position != 2 {
		t.Fatalf("images=%+v", p.Images)
	}
	if p.PureText() != "ab\n" {
		t.Fatalf("pure=%q", p.PureText())
	}
	body := p.RenderBody(map[int]string{1: "[P1]", 2: "[P2]"})
	if body != "a[P1]b\n[P2]" {
		t.Fatalf("body=%q", body)
	}
}

func TestParseSameKeyMultiplePositions(t *testing.T) {
	content := `{"content":[[{"tag":"img","image_key":"dup"},{"tag":"img","image_key":"dup"}]]}`
	p, err := Parse(content, "")
	if err != nil || len(p.Images) != 2 {
		t.Fatalf("p=%+v err=%v", p, err)
	}
	if p.Images[0].Position != 1 || p.Images[1].Position != 2 {
		t.Fatalf("positions=%+v", p.Images)
	}
}

func TestParseTagWhitelist(t *testing.T) {
	content := `{"content":[[
		{"tag":"a","text":"link","href":"https://x"},
		{"tag":"a","text":"same","href":"same"},
		{"tag":"at","user_id":"@_user_1","user_name":"Bob"},
		{"tag":"at","user_name":"Alice"},
		{"tag":"emotion","emoji_type":"SMILE"},
		{"tag":"code_block","language":"go","text":"x:=1"},
		{"tag":"hr"},
		{"tag":"media","file_key":"v"},
		{"tag":"unknown_xyz"}
	]]}`
	p, err := Parse(content, "")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	got := p.PureText()
	for _, want := range []string{"link(https://x)", "same", "@_user_1", "@Alice", "[emotion:SMILE]", "```go\nx:=1\n```", "[不支持的内容]"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %q", want, got)
		}
	}
	if len(p.Images) != 0 {
		t.Fatalf("media must not download: %+v", p.Images)
	}
}

func TestParseCaps(t *testing.T) {
	if _, err := Parse(strings.Repeat("x", MaxRawBytes+1), ""); err != ErrTooLarge {
		t.Fatalf("raw cap err=%v", err)
	}
	big := `{"content":[[{"tag":"text","text":"` + strings.Repeat("a", MaxTextBytes+1) + `"}]]}`
	if _, err := Parse(big, ""); err != ErrTextTooLarge {
		t.Fatalf("text cap err=%v", err)
	}
	// >8 images refused
	var nodes []string
	for i := 0; i < MaxImagePositions+1; i++ {
		nodes = append(nodes, `{"tag":"img","image_key":"k"}`)
	}
	many := `{"content":[[` + strings.Join(nodes, ",") + `]]}`
	if _, err := Parse(many, ""); err != ErrTooManyImages {
		t.Fatalf("image cap err=%v", err)
	}
	// exactly 8 ok
	eight := `{"content":[[` + strings.Join(nodes[:MaxImagePositions], ",") + `]]}`
	if _, err := Parse(eight, ""); err != nil {
		t.Fatalf("eight err=%v", err)
	}
}

func TestParseErrors(t *testing.T) {
	cases := map[string]error{
		``:                                  ErrNotPost,
		`{"text":"hi"}`:                     ErrNotPost,
		`{"image_key":"k"}`:                 ErrNotPost,
		`{"content":"notarray"}`:            ErrNotPost,
		`{"content":[["notobject"]]}`:       ErrMalformed,
		`{"content":[[{"tag":"img"}]]}`:     ErrImageKeyInvalid,
		`{"content":[[{"tag":"img","image_key":"bad key!"}]]}`: ErrImageKeyInvalid,
		`{"content":[[{"tag":"media","file_key":"v"}]]}`:       ErrEmpty,
	}
	for content, want := range cases {
		if _, err := Parse(content, ""); err != want {
			t.Fatalf("content=%q err=%v want=%v", content, err, want)
		}
	}
}

func TestLooksLikePost(t *testing.T) {
	yes := []string{
		`{"content":[[]]}`,
		`{"content_v2":[[]]}`,
		`{"zh_cn":{"content":[[]]}}`,
	}
	no := []string{`{"text":"x"}`, `{"image_key":"k"}`, ``, `{"content":"str"}`}
	for _, c := range yes {
		if !LooksLikePost(c) {
			t.Fatalf("should look like post: %q", c)
		}
	}
	for _, c := range no {
		if LooksLikePost(c) {
			t.Fatalf("should not look like post: %q", c)
		}
	}
}

func TestParseTitleSelectorHead(t *testing.T) {
	content := `{"title":"#Agent","content":[[{"tag":"text","text":"look"},{"tag":"img","image_key":"k"}]]}`
	p, err := Parse(content, "")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	body := p.RenderBody(map[int]string{1: "[飞书图片1，PNG，10×10，随本条输入提供]"})
	if !strings.HasPrefix(body, "#Agent\n") {
		t.Fatalf("title must lead body: %q", body)
	}
}
