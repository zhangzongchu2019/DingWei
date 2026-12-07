package inboundimage

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"hash/crc32"
	"image"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"
)

func solidPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func solidJPEG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 80}); err != nil {
		t.Fatalf("encode jpeg: %v", err)
	}
	return buf.Bytes()
}

// pngWithHeader crafts a PNG whose IHDR declares w x h. It is used to exercise
// the dimension/pixel guard via DecodeConfig without encoding a huge raster.
func pngWithHeader(w, h uint32) []byte {
	var buf bytes.Buffer
	buf.Write([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
	writeChunk := func(tag string, data []byte) {
		var lenb [4]byte
		binary.BigEndian.PutUint32(lenb[:], uint32(len(data)))
		buf.Write(lenb[:])
		buf.WriteString(tag)
		buf.Write(data)
		crc := crc32.NewIEEE()
		crc.Write([]byte(tag))
		crc.Write(data)
		var crcb [4]byte
		binary.BigEndian.PutUint32(crcb[:], crc.Sum32())
		buf.Write(crcb[:])
	}
	var ihdr [13]byte
	binary.BigEndian.PutUint32(ihdr[0:4], w)
	binary.BigEndian.PutUint32(ihdr[4:8], h)
	ihdr[8] = 8 // bit depth
	ihdr[9] = 6 // color type RGBA
	writeChunk("IHDR", ihdr[:])
	writeChunk("IDAT", []byte{0x78, 0x9c, 0x62, 0x00, 0x00, 0x00, 0x02, 0x00, 0x01})
	writeChunk("IEND", nil)
	return buf.Bytes()
}

func webpHeader() []byte {
	b := make([]byte, 30)
	copy(b, "RIFF")
	copy(b[8:], "WEBP")
	copy(b[12:], "VP8 ")
	b[16], b[17], b[18] = 0x9d, 0x01, 0x2a
	return b
}

func TestParseImageContentValid(t *testing.T) {
	key, err := ParseImageContent(`{"image_key":"img_v2_abc123_DEF-456"}`)
	if err != nil || key != "img_v2_abc123_DEF-456" {
		t.Fatalf("got key=%q err=%v", key, err)
	}
}

func TestParseImageContentRefusals(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    error
	}{
		{"empty", "", ErrNotImageObject},
		{"text", "hello", ErrNotImageObject},
		{"array", `[{"image_key":"x"}]`, ErrNotImageObject},
		{"text object", `{"text":"hi"}`, ErrImageKeyInvalid},
		{"extra field", `{"image_key":"img_x","text":"hi"}`, ErrExtraFields},
		{"post shape", `{"title":"t","content":[[{"tag":"img","image_key":"img_x"}]]}`, ErrExtraFields},
		{"numeric key", `{"image_key":123}`, ErrImageKeyInvalid},
		{"empty key", `{"image_key":""}`, ErrImageKeyInvalid},
		{"space key", `{"image_key":"img x"}`, ErrImageKeyInvalid},
		{"slash key", `{"image_key":"img/x"}`, ErrImageKeyInvalid},
		{"url key", `{"image_key":"https://x/y.png"}`, ErrImageKeyInvalid},
		{"long key", `{"image_key":"` + strings.Repeat("a", MaxImageKeyLen+1) + `"}`, ErrImageKeyInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseImageContent(tc.content)
			if err != tc.want {
				t.Fatalf("got err=%v want=%v", err, tc.want)
			}
		})
	}
}

func TestValidateAccepts(t *testing.T) {
	for _, tc := range []struct {
		name  string
		b     []byte
		media string
		w, h  int
	}{
		{"png10x10", solidPNG(t, 10, 10), "image/png", 10, 10},
		{"png640x200", solidPNG(t, 640, 200), "image/png", 640, 200},
		{"jpeg10x10", solidJPEG(t, 10, 10), "image/jpeg", 10, 10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			media, w, h, err := Validate(tc.b)
			if err != nil || media != tc.media || w != tc.w || h != tc.h {
				t.Fatalf("got media=%q w=%d h=%d err=%v", media, w, h, err)
			}
		})
	}
}

func TestValidateDimensionFloor(t *testing.T) {
	for _, tc := range []struct{ w, h int }{{9, 9}, {9, 10}, {10, 9}, {1, 1}, {8193, 10}, {10, 8193}} {
		b := solidPNG(t, tc.w, tc.h)
		if _, _, _, err := Validate(b); err != ErrDimensions {
			t.Fatalf("%dx%d: got err=%v want ErrDimensions", tc.w, tc.h, err)
		}
	}
}

func TestValidatePixelBudget(t *testing.T) {
	// 5000x5000 = 25M pixels > 16Mi budget; rejected at DecodeConfig guard.
	b := pngWithHeader(5000, 5000)
	if _, _, _, err := Validate(b); err != ErrDimensions {
		t.Fatalf("pixel bomb: got err=%v want ErrDimensions", err)
	}
}

func TestValidateSize(t *testing.T) {
	if _, _, _, err := Validate(nil); err != ErrSize {
		t.Fatalf("empty: got %v", err)
	}
	big := make([]byte, MaxBytes+1)
	copy(big, []byte{0x89, 'P', 'N', 'G'})
	if _, _, _, err := Validate(big); err != ErrSize {
		t.Fatalf("oversize: got %v", err)
	}
}

func TestValidateFormatRefusals(t *testing.T) {
	cases := [][]byte{
		[]byte("<svg xmlns='http://www.w3.org/2000/svg'></svg>"),
		[]byte("<html><body>hi</body></html>"),
		[]byte("just plain text"),
		[]byte("GIF89a"),
		webpHeader(), // genuinely detected as image/webp; allowing WebP must turn this red
	}
	for i, b := range cases {
		if _, _, _, err := Validate(b); err != ErrFormat {
			t.Fatalf("case %d: got err=%v want ErrFormat", i, err)
		}
	}
}

func TestValidateTruncated(t *testing.T) {
	pngB := solidPNG(t, 20, 20)
	// strip the IEND chunk (last 12 bytes) -> missing end marker
	if _, _, _, err := Validate(pngB[:len(pngB)-12]); err != ErrTruncated {
		t.Fatalf("png truncated: got %v", err)
	}
	jpgB := solidJPEG(t, 20, 20)
	if _, _, _, err := Validate(jpgB[:len(jpgB)-2]); err != ErrTruncated {
		t.Fatalf("jpeg truncated: got %v", err)
	}
}

func TestValidateCorruptDecode(t *testing.T) {
	// Valid PNG signature + IHDR + IEND but corrupt IDAT payload: passes the
	// end-marker and DecodeConfig checks, fails full Decode.
	b := pngWithHeader(20, 20)
	// corrupt the IDAT zlib bytes by flipping a byte inside the IDAT payload
	idx := bytes.Index(b, []byte("IDAT"))
	b[idx+5] ^= 0xff
	if _, _, _, err := Validate(b); err != ErrDecode {
		t.Fatalf("corrupt: got %v want ErrDecode", err)
	}
}

func TestManifestSHABinding(t *testing.T) {
	base := Manifest{
		V: ManifestVersion, BotChannelID: "bot1", AppID: "cli_FAKE_TEST_172dd4a036", Tenant: "FEISHU_ID_FAKE_TEST_628b49d96d", SenderOpenID: "ou_E",
		MessageID: "om_L", EventID: "ev_1", ContentSHA: strings.Repeat("a", 64),
		ImageKey: "img_v2_x", AssetSHA: strings.Repeat("b", 64), Media: "image/png",
		Width: 640, Height: 200, Size: 1234,
	}
	s0 := base.SHA()
	if base.SHA() != s0 {
		t.Fatal("SHA not deterministic")
	}
	mutations := []func(m *Manifest){
		func(m *Manifest) { m.AssetSHA = strings.Repeat("c", 64) },
		func(m *Manifest) { m.ImageKey = "img_v2_y" },
		func(m *Manifest) { m.MessageID = "om_I" },
		func(m *Manifest) { m.ContentSHA = strings.Repeat("d", 64) },
		func(m *Manifest) { m.Width = 641 },
		func(m *Manifest) { m.SenderOpenID = "ou_Y" },
	}
	for i, mut := range mutations {
		m := base
		mut(&m)
		if m.SHA() == s0 {
			t.Fatalf("mutation %d did not change SHA", i)
		}
	}
	m := base
	m.V = ManifestVersion + 1
	if m.SHA() == s0 {
		t.Fatal("version mutation did not change SHA")
	}
}

func TestManifestCanonicalJSONBytes(t *testing.T) {
	m := Manifest{
		V: ManifestVersion, BotChannelID: "bot1", AppID: "cli_FAKE_TEST_172dd4a036", Tenant: "FEISHU_ID_FAKE_TEST_628b49d96d", SenderOpenID: "ou_E",
		MessageID: "om_L", EventID: "", ContentSHA: strings.Repeat("a", 64),
		ImageKey: "img_v2_x", AssetSHA: strings.Repeat("b", 64), Media: "image/png",
		Width: 640, Height: 200, Size: 1234,
	}
	raw := m.CanonicalJSON()
	want := `{"v":1,"bot_channel_id":"bot1","app_id":"cli_FAKE_TEST_172dd4a036","tenant":"FEISHU_ID_FAKE_TEST_628b49d96d","sender_open_id":"ou_E","message_id":"om_L","event_id":"","content_sha":"` + strings.Repeat("a", 64) + `","image_key":"img_v2_x","asset_sha":"` + strings.Repeat("b", 64) + `","media":"image/png","width":640,"height":200,"size":1234}`
	if string(raw) != want {
		t.Fatalf("MANIFEST_CANONICAL_BYTES_DRIFT\n got %s\nwant %s", raw, want)
	}
	sum := sha256.Sum256(raw)
	if m.SHA() != hex.EncodeToString(sum[:]) {
		t.Fatal("MANIFEST_SHA_NOT_OVER_EXACT_JSON_BYTES")
	}
	if bytes.Contains(raw, []byte("\\u")) {
		t.Fatal("MANIFEST_UNNECESSARY_UNICODE_ESCAPING")
	}
	// UTF-8 passes through without normalization or HTML escaping.
	m.Tenant = "FEISHU_ID_FAKE_TEST_5f35ca7f12"
	raw = m.CanonicalJSON()
	if !bytes.Contains(raw, []byte("租户<&>")) {
		t.Fatalf("MANIFEST_UTF8_OR_HTML_ESCAPING_DRIFT %s", raw)
	}
}

func TestAssetSHA(t *testing.T) {
	b := solidPNG(t, 10, 10)
	if AssetSHA(b) != AssetSHA(b) {
		t.Fatal("AssetSHA not deterministic")
	}
	if AssetSHA(b) == AssetSHA(solidPNG(t, 11, 10)) {
		t.Fatal("different bytes same SHA")
	}
}
