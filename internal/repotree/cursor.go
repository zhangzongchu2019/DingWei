package repotree

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	cursorTTL        = 1800 * time.Second
	cursorFutureSkew = 60 * time.Second
)

var (
	ErrCursorMalformed = errors.New("ERR_CURSOR_MALFORMED")
	ErrCursorIntegrity = errors.New("ERR_CURSOR_INTEGRITY")
	ErrCursorContext   = errors.New("ERR_CURSOR_CONTEXT")
	ErrCursorExpired   = errors.New("ERR_CURSOR_EXPIRED")
)

type CursorCodec struct{ key [32]byte }

type cursorPayload struct {
	V        int    `json:"v"`
	RepoID   string `json:"repo_id"`
	Commit   string `json:"commit"`
	Dir      string `json:"dir"`
	LastName string `json:"last_name"`
	Iat      int64  `json:"iat"`
}

func NewCursorCodec(key []byte) (*CursorCodec, error) {
	if len(key) != 32 {
		return nil, ErrInvalid
	}
	var c CursorCodec
	copy(c.key[:], key)
	return &c, nil
}

// LoadCursorKey loads exactly one persistent private key. Creation uses O_EXCL
// and mode 0600; no key bytes enter manifests, responses or logs.
func LoadCursorKey(path string) (*CursorCodec, error) {
	if path == "" || !filepath.IsAbs(path) {
		return nil, ErrInvalid
	}
	info, err := os.Lstat(path)
	if err == nil {
		if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() != 32 {
			return nil, ErrInvalid
		}
		key, err := os.ReadFile(path)
		if err != nil || len(key) != 32 {
			return nil, ErrInvalid
		}
		return NewCursorCodec(key)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return nil, err
	}
	key := make([]byte, 32)
	if _, err = rand.Read(key); err == nil {
		_, err = f.Write(key)
	}
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(path)
		return nil, err
	}
	return NewCursorCodec(key)
}

func (c *CursorCodec) Encode(repoID, commit, dir, lastName string, now time.Time) (string, error) {
	if c == nil || !validRepoID(repoID) || !commitRE.MatchString(commit) || validRelativePath(dir, true) != nil || lastName == "" || now.IsZero() {
		return "", ErrInvalid
	}
	p := cursorPayload{V: 1, RepoID: repoID, Commit: commit, Dir: dir, LastName: lastName, Iat: now.Unix()}
	raw, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	sig := hmac.New(sha256.New, c.key[:])
	_, _ = sig.Write(raw)
	return base64.RawURLEncoding.EncodeToString(raw) + "." + base64.RawURLEncoding.EncodeToString(sig.Sum(nil)), nil
}

func (c *CursorCodec) Decode(token, repoID, commit, dir string, now time.Time) (string, error) {
	if c == nil || len(token) == 0 || len(token) > 8192 || now.IsZero() {
		return "", ErrCursorMalformed
	}
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return "", ErrCursorMalformed
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(parts[0])
	if err != nil || len(raw) > 4096 {
		return "", ErrCursorMalformed
	}
	given, err := base64.RawURLEncoding.Strict().DecodeString(parts[1])
	if err != nil || len(given) != sha256.Size {
		return "", ErrCursorMalformed
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var p cursorPayload
	if dec.Decode(&p) != nil || !jsonEOF(dec) || p.V != 1 || p.RepoID == "" || p.Commit == "" || p.LastName == "" || p.Iat <= 0 {
		return "", ErrCursorMalformed
	}
	mac := hmac.New(sha256.New, c.key[:])
	_, _ = mac.Write(raw)
	if !hmac.Equal(given, mac.Sum(nil)) {
		return "", ErrCursorIntegrity
	}
	if p.RepoID != repoID || p.Commit != commit || p.Dir != dir {
		return "", fmt.Errorf("%w: repo_id/commit/dir", ErrCursorContext)
	}
	if p.Iat > now.Unix()+int64(cursorFutureSkew/time.Second) {
		return "", ErrCursorMalformed
	}
	if now.Unix()-p.Iat > int64(cursorTTL/time.Second) {
		return "", ErrCursorExpired
	}
	return p.LastName, nil
}
