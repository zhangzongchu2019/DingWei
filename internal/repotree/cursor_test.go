package repotree

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCursorKeyPersistsWithoutLeakingAndRejectsLooseMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "private", "cursor.key")
	first, err := LoadCursorKey(path)
	if err != nil {
		t.Fatal(err)
	}
	second, err := LoadCursorKey(path)
	if err != nil || first.key != second.key {
		t.Fatal("persistent cursor key changed", err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0600 || info.Size() != 32 {
		t.Fatal("cursor key file identity", info, err)
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadCursorKey(path); !errors.Is(err, ErrInvalid) {
		t.Fatal("group/world-readable cursor key accepted", err)
	}
}

func TestCursorMalformedFutureAndIntegrityClasses(t *testing.T) {
	codec, err := NewCursorCodec(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1800000000, 0)
	token, err := codec.Encode("dingwei", strings.Repeat("a", 40), "", "a.txt", now)
	if err != nil {
		t.Fatal(err)
	}
	for _, malformed := range []string{"", "one", "!!!.!!!", token + ".extra"} {
		if _, err := codec.Decode(malformed, "dingwei", strings.Repeat("a", 40), "", now); !errors.Is(err, ErrCursorMalformed) {
			t.Errorf("malformed %q: %v", malformed, err)
		}
	}
	future, err := codec.Encode("dingwei", strings.Repeat("a", 40), "", "a.txt", now.Add(cursorFutureSkew+time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := codec.Decode(future, "dingwei", strings.Repeat("a", 40), "", now); !errors.Is(err, ErrCursorMalformed) {
		t.Fatal("future cursor accepted", err)
	}
	other, _ := NewCursorCodec([]byte(strings.Repeat("x", 32)))
	if _, err := other.Decode(token, "dingwei", strings.Repeat("a", 40), "", now); !errors.Is(err, ErrCursorIntegrity) {
		t.Fatal("wrong-key cursor accepted", err)
	}
}
