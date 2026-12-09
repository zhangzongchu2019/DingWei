package inboundimage

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
)

// Canonical serialization is a security surface: the helper re-hashes the
// exact bytes, so field order, HTML escaping and the trailing newline are
// pinned here (knife 14 anchor).
func TestManifestV2CanonicalBytesPinned(t *testing.T) {
	m := ManifestV2{
		V: ManifestVersionV2, BotChannelID: "bc1", AppID: "app1", Tenant: "t1",
		SenderOpenID: "ou_1", MessageID: "om_1", EventID: "",
		ContentSHA: strings.Repeat("a", 64), TextSHA: TextSHA("hi <&>"),
		Source: "content_v2", Locale: "zh_cn",
		Parts: []ManifestPart{
			{Position: 1, ImageKey: "img_k1", Status: PartStored, AssetSHA: strings.Repeat("b", 64),
				FileID: "f1", Media: "image/png", Width: 16, Height: 16, Size: 100},
			{Position: 2, ImageKey: "img_k2", Status: PartFailed, Reason: ReasonForbidden},
		},
	}
	want := `{"v":2,"bot_channel_id":"bc1","app_id":"app1","tenant":"t1","sender_open_id":"ou_1","message_id":"om_1","event_id":"","content_sha":"` + strings.Repeat("a", 64) + `","text_sha":"` + TextSHA("hi <&>") + `","source":"content_v2","locale":"zh_cn","parts":[{"position":1,"image_key":"img_k1","status":"stored","reason":"","asset_sha":"` + strings.Repeat("b", 64) + `","file_id":"f1","media_type":"image/png","width":16,"height":16,"size":100},{"position":2,"image_key":"img_k2","status":"failed","reason":"forbidden","asset_sha":"","file_id":"","media_type":"","width":0,"height":0,"size":0}]}`
	got := string(m.CanonicalJSON())
	if got != want {
		t.Fatalf("canonical bytes mismatch\n got=%s\nwant=%s", got, want)
	}
	if strings.HasSuffix(got, "\n") {
		t.Fatal("canonical JSON must trim the trailing newline")
	}
	if strings.Contains(got, `\u003c`) || strings.Contains(got, `\u0026`) {
		t.Fatal("HTML escaping must stay disabled")
	}
	sum := sha256.Sum256([]byte(want))
	if m.SHA() != hex.EncodeToString(sum[:]) {
		t.Fatal("SHA must hash the exact canonical bytes")
	}
	if string(m.CanonicalJSON()) != got {
		t.Fatal("serialization must be deterministic")
	}
}

func TestTextSHAHex(t *testing.T) {
	sum := sha256.Sum256([]byte("纯文字 <&>"))
	if TextSHA("纯文字 <&>") != hex.EncodeToString(sum[:]) {
		t.Fatal("text_sha must be the hex sha256 of the pure extracted text")
	}
}

func TestPartsJSONRoundTrip(t *testing.T) {
	pp := PostParts{Source: "content_v2", Locale: "zh_cn", Parts: []ManifestPart{
		{Position: 1, ImageKey: "k1", Status: PartStored, AssetSHA: strings.Repeat("c", 64),
			FileID: "f1", Media: "image/jpeg", Width: 20, Height: 30, Size: 200},
		{Position: 2, ImageKey: "k2", Status: PartFailed, Reason: ReasonOverCap},
	}}
	raw := PartsJSON(pp)
	if strings.HasSuffix(raw, "\n") {
		t.Fatal("parts_json must trim the trailing newline")
	}
	back, err := ParseParts(raw)
	if err != nil {
		t.Fatalf("ParseParts: %v", err)
	}
	if back.Source != pp.Source || back.Locale != pp.Locale || len(back.Parts) != 2 {
		t.Fatalf("round trip lost payload: %+v", back)
	}
	if back.Parts[0] != pp.Parts[0] || back.Parts[1] != pp.Parts[1] {
		t.Fatal("round trip changed part records")
	}
	if PartsJSON(back) != raw {
		t.Fatal("re-serialization must be byte-identical")
	}
	if _, err := ParseParts("{bad"); err == nil {
		t.Fatal("malformed parts_json must be rejected")
	}
}
