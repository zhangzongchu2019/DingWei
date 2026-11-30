// Package defaultrules defines immutable, authenticated default-rule snapshots.
// Rule text is data; it never confers business or deployment authorization.
package defaultrules

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

const Schema = "default-rules/v1"
const FileMax = 64 << 10
const ResponseMax = 256 << 10

var fileNames = [2]string{"DINGWEI-COLLABORATION-RULES.md", "TEAM_COLLABORATION.md"}

func Names() []string { return append([]string(nil), fileNames[:]...) }

var (
	ErrIntegrity   = errors.New("integrity_failed")
	ErrForbidden   = errors.New("auth_failed")
	ErrUnavailable = errors.New("unavailable")
	ErrConflict    = errors.New("publish_conflict")
	ErrUnknown     = errors.New("version_unknown")
	ErrRevoked     = errors.New("revoked")
	ErrScope       = errors.New("scope_changed")
	versionRE      = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)
	hashRE         = regexp.MustCompile(`^[0-9a-f]{64}$`)
	commitRE       = regexp.MustCompile(`^[0-9a-f]{40}$`)
)

type File struct {
	Name   string `json:"name"`
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
}
type Manifest struct {
	Schema       string `json:"schema"`
	Version      string `json:"version"`
	SourceCommit string `json:"source_commit"`
	Files        []File `json:"files"`
	SHA256       string `json:"manifest_sha256"`
}
type Release struct {
	Manifest  Manifest          `json:"manifest"`
	Documents map[string][]byte `json:"documents"`
}

func Digest(raw []byte) string { h := sha256.Sum256(raw); return hex.EncodeToString(h[:]) }

// Canonical bytes deliberately use maps: encoding/json sorts the ASCII keys.
// All manifest values are ASCII strings or non-negative integers, never floats.
func (m Manifest) Canonical() ([]byte, error) {
	files := make([]map[string]any, len(m.Files))
	for i, f := range m.Files {
		files[i] = map[string]any{"name": f.Name, "bytes": f.Bytes, "sha256": f.SHA256}
	}
	return json.Marshal(map[string]any{"schema": m.Schema, "version": m.Version, "source_commit": m.SourceCommit, "files": files})
}
func Build(version, commit string, documents map[string][]byte) (Release, error) {
	if !versionRE.MatchString(version) || !commitRE.MatchString(commit) || len(documents) != len(fileNames) {
		return Release{}, ErrIntegrity
	}
	r := Release{Manifest: Manifest{Schema: Schema, Version: version, SourceCommit: commit}, Documents: map[string][]byte{}}
	for _, name := range fileNames {
		raw, ok := documents[name]
		if !ok || len(raw) == 0 || len(raw) > FileMax || !utf8.Valid(raw) {
			return Release{}, ErrIntegrity
		}
		r.Documents[name] = append([]byte(nil), raw...)
		r.Manifest.Files = append(r.Manifest.Files, File{Name: name, Bytes: int64(len(raw)), SHA256: Digest(raw)})
	}
	sort.Slice(r.Manifest.Files, func(i, j int) bool { return r.Manifest.Files[i].Name < r.Manifest.Files[j].Name })
	canonical, _ := r.Manifest.Canonical()
	r.Manifest.SHA256 = Digest(canonical)
	return r, nil
}
func (r Release) Validate() error {
	if r.Manifest.Schema != Schema || !hashRE.MatchString(r.Manifest.SHA256) {
		return ErrIntegrity
	}
	expected, err := Build(r.Manifest.Version, r.Manifest.SourceCommit, r.Documents)
	if err != nil {
		return err
	}
	a, _ := json.Marshal(expected.Manifest)
	b, _ := json.Marshal(r.Manifest)
	if !bytes.Equal(a, b) {
		return ErrIntegrity
	}
	return nil
}

// Decode rejects duplicate keys before typed decoding, including nested objects.
// A second JSON document or an unknown field must never silently alter a pin.
func Decode(raw []byte, dst any, limit int) error {
	if len(raw) == 0 || len(raw) > limit || !utf8.Valid(raw) {
		return ErrIntegrity
	}
	if trimmed := bytes.TrimSpace(raw); len(trimmed) == 0 || trimmed[0] != '{' {
		return ErrIntegrity
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if err := checkValue(d, 0); err != nil {
		return ErrIntegrity
	}
	if _, err := d.Token(); err != io.EOF {
		return ErrIntegrity
	}
	var value any
	if json.Unmarshal(raw, &value) != nil || checkFields(value, reflect.TypeOf(dst)) != nil {
		return ErrIntegrity
	}
	typed := json.NewDecoder(bytes.NewReader(raw))
	typed.DisallowUnknownFields()
	if err := typed.Decode(dst); err != nil {
		return ErrIntegrity
	}
	return nil
}

// encoding/json alone accepts case-insensitive struct keys. Control-plane
// closed keys must match their JSON spelling exactly, including nested fields.
func checkFields(v any, t reflect.Type) error {
	if t == nil {
		return ErrIntegrity
	}
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if v == nil {
		return nil
	}
	switch t.Kind() {
	case reflect.Struct:
		object, ok := v.(map[string]any)
		if !ok {
			return ErrIntegrity
		}
		fields := map[string]reflect.Type{}
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if !f.IsExported() {
				continue
			}
			name := strings.Split(f.Tag.Get("json"), ",")[0]
			if name == "-" {
				continue
			}
			if name == "" {
				name = f.Name
			}
			fields[name] = f.Type
		}
		for key, value := range object {
			ft, ok := fields[key]
			if !ok {
				return ErrIntegrity
			}
			if err := checkFields(value, ft); err != nil {
				return err
			}
		}
	case reflect.Map:
		object, ok := v.(map[string]any)
		if !ok {
			return ErrIntegrity
		}
		for _, value := range object {
			if err := checkFields(value, t.Elem()); err != nil {
				return err
			}
		}
	case reflect.Slice, reflect.Array:
		if t.Elem().Kind() == reflect.Uint8 {
			if _, ok := v.(string); !ok {
				return ErrIntegrity
			}
			return nil
		}
		array, ok := v.([]any)
		if !ok {
			return ErrIntegrity
		}
		for _, value := range array {
			if err := checkFields(value, t.Elem()); err != nil {
				return err
			}
		}
	}
	return nil
}
func checkValue(d *json.Decoder, depth int) error {
	if depth > 24 {
		return ErrIntegrity
	}
	token, err := d.Token()
	if err != nil {
		return err
	}
	delim, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	switch delim {
	case '{':
		seen := map[string]bool{}
		for d.More() {
			t, err := d.Token()
			if err != nil {
				return err
			}
			key, ok := t.(string)
			if !ok || seen[key] {
				return ErrIntegrity
			}
			seen[key] = true
			if err := checkValue(d, depth+1); err != nil {
				return err
			}
		}
	case '[':
		for d.More() {
			if err := checkValue(d, depth+1); err != nil {
				return err
			}
		}
	default:
		return ErrIntegrity
	}
	close, err := d.Token()
	if err != nil {
		return err
	}
	if (delim == '{' && close != json.Delim('}')) || (delim == '[' && close != json.Delim(']')) {
		return ErrIntegrity
	}
	return nil
}
