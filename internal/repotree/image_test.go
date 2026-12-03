package repotree

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"testing"
)

func testPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := png.Encode(&out, image.NewRGBA(image.Rect(0, 0, width, height))); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func testWebPVP8L(width, height int) []byte {
	bits := uint32(width-1) | uint32(height-1)<<14
	payload := []byte{0x2f, byte(bits), byte(bits >> 8), byte(bits >> 16), byte(bits >> 24)}
	raw := make([]byte, 12+8+len(payload)+(len(payload)&1))
	copy(raw, "RIFF")
	binary.LittleEndian.PutUint32(raw[4:8], uint32(len(raw)-8))
	copy(raw[8:12], "WEBP")
	copy(raw[12:16], "VP8L")
	binary.LittleEndian.PutUint32(raw[16:20], uint32(len(payload)))
	copy(raw[20:], payload)
	return raw
}

func TestInspectJPEGAndGIFWithoutPixelDecode(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 3))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var jpegRaw bytes.Buffer
	if err := jpeg.Encode(&jpegRaw, img, nil); err != nil {
		t.Fatal(err)
	}
	info, err := InspectImage(jpegRaw.Bytes())
	if err != nil || info.MIME != "image/jpeg" || info.Width != 2 || info.Height != 3 || info.Animated {
		t.Fatalf("JPEG: %+v %v", info, err)
	}
	var gifRaw bytes.Buffer
	if err := gif.Encode(&gifRaw, image.NewPaletted(image.Rect(0, 0, 1, 1), color.Palette{color.Black, color.White}), nil); err != nil {
		t.Fatal(err)
	}
	info, err = InspectImage(gifRaw.Bytes())
	if err != nil || info.MIME != "image/gif" || info.Animated {
		t.Fatalf("static GIF: %+v %v", info, err)
	}
	var animated bytes.Buffer
	paletted := image.NewPaletted(image.Rect(0, 0, 1, 1), color.Palette{color.Black, color.White})
	if err := gif.EncodeAll(&animated, &gif.GIF{Image: []*image.Paletted{paletted, paletted}, Delay: []int{1, 1}}); err != nil {
		t.Fatal(err)
	}
	info, err = InspectImage(animated.Bytes())
	if err != nil || !info.Animated {
		t.Fatalf("animated GIF not marked for download-only placeholder: %+v %v", info, err)
	}
}
