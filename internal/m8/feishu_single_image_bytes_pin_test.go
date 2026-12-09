package m8

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/inboundimage"
	"github.com/zhangzongchu2019/dingwei/internal/model"
)

// SINGLE_IMAGE_BYTES_CHANGED (R2 F-FIS2-03 row 8, k26): the first-slice
// single-image manifest, binding shape and dispatch placeholder are pinned to
// the frozen slice-1 canonical bytes. The expected manifest is reconstructed
// from the documented v1 field order (not read back from the product serializer)
// so a serialization or dispatch-byte mutation reds here.
func TestSlice1SingleImageBytesUnchanged(t *testing.T) {
	r := imgFixture(t)
	msg := r.imageMsg("om_pin1", "img_pin")
	res := r.dispatch(msg)
	if !res.Matched || res.Reply != feishuImageAcceptAck {
		t.Fatalf("PIN_ACCEPT %+v", res)
	}
	b := r.waitState("om_pin1", "img_pin", "dispatched")
	png := imgPNG(t, 64, 48)
	contentSHA := sha256.Sum256([]byte(`{"image_key":"img_pin"}`))
	assetSHA := sha256.Sum256(png)
	wantManifest := `{"v":1,"bot_channel_id":"devplatform","app_id":"app","tenant":"tenant","sender_open_id":"ou_alice","message_id":"om_pin1","event_id":"","content_sha":"` + hex.EncodeToString(contentSHA[:]) + `","image_key":"img_pin","asset_sha":"` + hex.EncodeToString(assetSHA[:]) + `","media":"image/png","width":64,"height":48,"size":` + strconv.Itoa(len(png)) + `}`
	if b.ManifestJSON != wantManifest {
		t.Fatalf("SINGLE_IMAGE_BYTES_CHANGED manifest\n got %s\nwant %s", b.ManifestJSON, wantManifest)
	}
	msha := sha256.Sum256([]byte(wantManifest))
	if b.ManifestSHA != hex.EncodeToString(msha[:]) {
		t.Fatalf("SINGLE_IMAGE_BYTES_CHANGED manifest_sha %s", b.ManifestSHA)
	}
	if b.Kind != "image" || b.TextContent != "" || b.PartsJSON != "" {
		t.Fatalf("SINGLE_IMAGE_BYTES_CHANGED binding shape kind=%q text=%q parts=%q", b.Kind, b.TextContent, b.PartsJSON)
	}
	if b.AssetSHA != inboundimage.AssetSHA(png) {
		t.Fatalf("SINGLE_IMAGE_BYTES_CHANGED asset_sha %s", b.AssetSHA)
	}
	ds := r.deliveriesFor("om_pin1")
	if len(ds) != 1 {
		t.Fatalf("SINGLE_IMAGE_BYTES_CHANGED deliveries %d", len(ds))
	}
	var env model.Envelope
	if err := json.Unmarshal([]byte(ds[0].Envelope), &env); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(env.Body, "[飞书图片1，PNG，64×48，随本条输入提供]") {
		t.Fatalf("SINGLE_IMAGE_BYTES_CHANGED placeholder %q", env.Body)
	}
}
