package repotree

import (
	"errors"
	"strings"
	"testing"
)

func TestBuildPreviewClosureAndLimits(t *testing.T) {
	text := "# T\n![a](../img/a.png)\n![again](../img/a.png)\n![net](https://evil.invalid/x.png)\n![bad](../../secret)\n```md\n![fenced](not-an-image.png)\n```\n"
	blob := Blob{OID: strings.Repeat("a", 40), Size: int64(len(text)), Data: []byte(text)}
	preview := BuildPreview("dingwei", strings.Repeat("b", 40), "docs/README.md", blob)
	if preview.Kind != "markdown" || len(preview.Images) != 1 || preview.Images[0].Path != "img/a.png" || len(preview.Snippets) != 1 {
		t.Fatalf("unexpected closure: %+v", preview)
	}
	if preview.Images[0].ID != digestParts("image", "dingwei", strings.Repeat("b", 40), "docs/README.md", "img/a.png") {
		t.Fatal("image ID is not bound to immutable context")
	}
	if _, ok := preview.Image(strings.Repeat("f", 64)); ok {
		t.Fatal("outside ID entered closure")
	}
	if _, ok := preview.Image(preview.Images[0].ID); !ok {
		t.Fatal("registered ID missing")
	}
	large := BuildPreview("dingwei", strings.Repeat("b", 40), "large.md", Blob{Size: PreviewSoftMaxBytes + 1, Data: []byte(strings.Repeat("a", int(PreviewSoftMaxBytes+1)))})
	if large.Kind != "large" || large.Text != "" || len(large.Images) != 0 {
		t.Fatal("soft-large file exposed preview body")
	}
	binary := BuildPreview("dingwei", strings.Repeat("b", 40), "x.bin", Blob{Size: 1, Data: []byte{0}})
	if binary.Kind != "binary" || binary.Text != "" {
		t.Fatal("binary file exposed as text")
	}
}

func TestResolveImageSourceFailsClosed(t *testing.T) {
	for _, source := range []string{"https://evil.invalid/x.png", "data:image/png;base64,AA", "/../secret", "../../secret", `..\\secret`, "x.png?raw=1", "x.png#fragment"} {
		if _, ok := resolveImageSource("docs/README.md", source); ok {
			t.Errorf("unsafe source accepted: %q", source)
		}
	}
	if got, ok := resolveImageSource("docs/README.md", "/img/a.png"); !ok || got != "img/a.png" {
		t.Fatalf("root-relative repository image rejected: %q %v", got, ok)
	}
}

func TestImageHeaderBudgetAndAnimation(t *testing.T) {
	png := testPNG(t, 1, 1)
	info, err := InspectImage(png)
	if err != nil || info.MIME != "image/png" || info.Pixels != 1 || info.Animated {
		t.Fatalf("valid PNG rejected: %+v %v", info, err)
	}
	large := testPNG(t, 9000, 1)
	if _, err := InspectImage(large); !errors.Is(err, ErrLimit) {
		t.Fatalf("large real IHDR reached decoder: %v", err)
	}
	if _, err := InspectImage(append(png, 0)); !errors.Is(err, ErrInvalid) {
		t.Fatalf("trailing garbage accepted: %v", err)
	}
	webp := testWebPVP8L(16, 16)
	info, err = InspectImage(webp)
	if err != nil || info.MIME != "image/webp" || info.Width != 16 || info.Height != 16 || info.Animated {
		t.Fatalf("valid WebP header rejected: %+v %v", info, err)
	}
}

func TestImageRejectsUnknownAndEmpty(t *testing.T) {
	for _, raw := range [][]byte{nil, []byte("not an image"), make([]byte, ImageMaxBytes+1)} {
		if _, err := InspectImage(raw); err == nil {
			t.Fatalf("invalid image accepted: %d bytes", len(raw))
		}
	}
}
