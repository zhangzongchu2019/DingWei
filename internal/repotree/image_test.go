package repotree

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"errors"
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

func TestInspectAPNGIsDownloadOnly(t *testing.T) {
	raw, err := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAACGFjVEwAAAACAAAAAPONk3AAAAAaZmNUTAAAAAAAAAABAAAAAQAAAAAAAAAAAAIACgAAHd9KAAAAAA1JREFUeJxj+M/A8B8ABQAB/4mZPR0AAAAaZmNUTAAAAAEAAAABAAAAAQAAAAAAAAAAAAIACgAAhqyg1AAAABFmZEFUAAAAAnicY2Bg+P8fAAMCAf/1e6XXAAAAAElFTkSuQmCC")
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) != 195 {
		t.Fatalf("review APNG fixture length=%d", len(raw))
	}
	info, err := InspectImage(raw)
	if err != nil || !info.Animated || info.MIME != "image/png" || info.Pixels != 1 {
		t.Fatalf("P2_ANIMATION_DOWNLOAD_ONLY: two-frame APNG: %+v %v", info, err)
	}
}

func TestInspectGIFFrameBoundsAndDimensions(t *testing.T) {
	var out bytes.Buffer
	if err := gif.Encode(&out, image.NewPaletted(image.Rect(0, 0, 9000, 1), color.Palette{color.Black, color.White}), nil); err != nil {
		t.Fatal(err)
	}
	raw := out.Bytes()
	binary.LittleEndian.PutUint16(raw[6:8], 1)
	binary.LittleEndian.PutUint16(raw[8:10], 1)
	if info, err := InspectImage(raw); !errors.Is(err, ErrLimit) {
		t.Fatalf("P2_REAL_FRAME_DIMENSION_BUDGET: 1x1 canvas with 9000x1 frame: %+v %v", info, err)
	}

	out.Reset()
	if err := gif.Encode(&out, image.NewPaletted(image.Rect(0, 0, 1, 1), color.Palette{color.Black, color.White}), nil); err != nil {
		t.Fatal(err)
	}
	raw = out.Bytes()
	descriptor := 13 + 3*(1<<((raw[10]&7)+1))
	raw[descriptor+1] = 1 // The sole frame starts at x=1 and therefore ends outside the 1x1 canvas.
	if info, err := InspectImage(raw); !errors.Is(err, ErrLimit) {
		t.Fatalf("P2_REAL_FRAME_CANVAS_BOUNDS: out-of-canvas frame: %+v %v", info, err)
	}

	frame := image.NewPaletted(image.Rect(0, 0, 1, 1), color.Palette{color.Black, color.White})
	out.Reset()
	if err := gif.EncodeAll(&out, &gif.GIF{Image: []*image.Paletted{frame, frame}, Delay: []int{0, 0}}); err != nil {
		t.Fatal(err)
	}
	raw = out.Bytes()
	descriptorPattern := []byte{0x2c, 0, 0, 0, 0, 1, 0, 1, 0, 0x80}
	second := bytes.LastIndex(raw, descriptorPattern)
	if second < 0 {
		t.Fatal("second GIF image descriptor not found in deterministic fixture")
	}
	binary.LittleEndian.PutUint16(raw[second+5:second+7], 9000)
	if info, err := InspectImage(raw); !errors.Is(err, ErrLimit) {
		t.Fatalf("P2_REAL_FRAME_DIMENSION_BUDGET_ALL_FRAMES: oversized second frame: %+v %v", info, err)
	}
}
