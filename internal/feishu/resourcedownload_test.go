package feishu

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/inboundimage"
)

func dlPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestDownloadImageValid(t *testing.T) {
	body := dlPNG(t, 640, 200)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/open-apis/im/v1/messages/om_1/resources/img_v2_x" || r.URL.Query().Get("type") != "image" {
			t.Errorf("bad path %s", r.URL.String())
		}
		if r.Header.Get("Authorization") != "Bearer TOK" {
			t.Errorf("bad auth")
		}
		w.Header().Set("Content-Type", "image/png")
		w.Write(body)
	}))
	defer srv.Close()
	d := ResourceDownloader{BaseURL: srv.URL}
	b, media, w, h, err := d.DownloadImage(context.Background(), "om_1", "img_v2_x", "TOK")
	if err != nil || !bytes.Equal(b, body) || media != "image/png" || w != 640 || h != 200 {
		t.Fatalf("got media=%q w=%d h=%d err=%v", media, w, h, err)
	}
}

func TestDownloadImageBound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(bytes.Repeat([]byte{0x89}, 500))
	}))
	defer srv.Close()
	d := ResourceDownloader{BaseURL: srv.URL, MaxBytes: 100}
	if _, _, _, _, err := d.DownloadImage(context.Background(), "om_1", "img_x", "TOK"); !errors.Is(err, ErrResourceTooLarge) {
		t.Fatalf("got %v want ErrResourceTooLarge", err)
	}
}

func TestDownloadImageUnknownLengthBounded(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// no Content-Length; stream more than the bound
		flusher := w.(http.Flusher)
		w.Header().Set("Content-Type", "application/octet-stream")
		w.WriteHeader(200)
		flusher.Flush()
		w.Write(bytes.Repeat([]byte{0x41}, 1000))
		flusher.Flush()
	}))
	defer srv.Close()
	d := ResourceDownloader{BaseURL: srv.URL, MaxBytes: 100}
	if _, _, _, _, err := d.DownloadImage(context.Background(), "om_1", "img_x", "TOK"); !errors.Is(err, ErrResourceTooLarge) {
		t.Fatalf("unknown length: got %v want ErrResourceTooLarge", err)
	}
}

func TestDownloadImageRedirectRefused(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://169.254.169.254/latest/meta-data", http.StatusFound)
	}))
	defer srv.Close()
	d := ResourceDownloader{BaseURL: srv.URL} // default client refuses redirects
	_, _, _, _, err := d.DownloadImage(context.Background(), "om_1", "img_x", "TOK")
	if !errors.Is(err, ErrResourceRedirect) {
		t.Fatalf("redirect: got %v want ErrResourceRedirect", err)
	}
}

func TestDownloadImageNon200(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "denied", http.StatusForbidden)
	}))
	defer srv.Close()
	d := ResourceDownloader{BaseURL: srv.URL}
	if _, _, _, _, err := d.DownloadImage(context.Background(), "om_1", "img_x", "TOK"); !errors.Is(err, ErrResourceStatus) {
		t.Fatalf("status: got %v want ErrResourceStatus", err)
	}
}

func TestDownloadImageSmallImageRejected(t *testing.T) {
	body := dlPNG(t, 9, 9)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(body) }))
	defer srv.Close()
	d := ResourceDownloader{BaseURL: srv.URL}
	if _, _, _, _, err := d.DownloadImage(context.Background(), "om_1", "img_x", "TOK"); !errors.Is(err, inboundimage.ErrDimensions) {
		t.Fatalf("9x9: got %v want ErrDimensions", err)
	}
}

func TestDownloadImageIDInjection(t *testing.T) {
	d := ResourceDownloader{BaseURL: "http://127.0.0.1:1"} // unreachable; must reject before dialing
	for _, tc := range []struct{ msg, key string }{
		{"om_1", "../secret"},
		{"om_1", "img_x?y"},
		{"om_1", "img/x"},
		{"", "img_x"},
		{"om_1", ""},
		{"om_1", "img x"},
	} {
		if _, _, _, _, err := d.DownloadImage(context.Background(), tc.msg, tc.key, "TOK"); !errors.Is(err, ErrResourceIDInvalid) {
			t.Fatalf("%q/%q: got %v want ErrResourceIDInvalid", tc.msg, tc.key, err)
		}
	}
}

func TestDownloadImageMissingToken(t *testing.T) {
	d := ResourceDownloader{BaseURL: "http://127.0.0.1:1"}
	if _, _, _, _, err := d.DownloadImage(context.Background(), "om_1", "img_x", ""); !errors.Is(err, ErrResourceToken) {
		t.Fatalf("token: got %v want ErrResourceToken", err)
	}
}

func TestDownloadImageFixedOfficialPath(t *testing.T) {
	// default base is the official host; ensure path construction is exact
	d := ResourceDownloader{}
	if d.base() != DefaultFeishuOpenBase || !strings.HasPrefix(DefaultFeishuOpenBase, "https://open.feishu.cn") {
		t.Fatal("bad default base")
	}
}
