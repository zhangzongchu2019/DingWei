// Package inboundpost parses Feishu post (rich-text) inbound content into an
// ordered sequence of text runs and image positions (S-FEISHU-IMAGE-SLICE2).
//
// It deliberately extracts only; download caps, part outcomes and dispatch are
// orchestration concerns. content_v2 is preferred (md tags survive verbatim
// only there); the flat receive shape and the historical locale-wrapped shape
// are both supported and the selection enters the manifest digest. Rendering
// follows the frozen first-slice design §7 whitelist: md is kept as text and
// never derives a download, links are text-only, at keeps the @_user_N token so
// the existing mention stripping applies, and unknown/media nodes become an
// explicit unsupported placeholder (never downloaded, never executed).
package inboundpost

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
)

const (
	// MaxRawBytes bounds the raw content string before parsing (design D-10).
	MaxRawBytes = 128 << 10
	// MaxTextBytes bounds the extracted text; over-limit refuses, never truncates.
	MaxTextBytes = 32 << 10
	// Node guardrails bound parse work against hostile nesting.
	MaxParagraphs    = 256
	MaxNodesPerPara  = 256
	MaxTotalNodes    = 4096
	// MaxImagePositions is the hard parse cap on image occurrences. The policy
	// processes the first 4 (orchestration); positions 5..8 are recorded as
	// over_cap failed parts. Beyond 8 the whole post is refused so parts_json
	// and the manifest stay bounded (<8192 bytes).
	MaxImagePositions = 8
	// ProcessPositions is the per-message policy cap on stored image positions.
	ProcessPositions = 4
	// MaxImageKeyLen mirrors the single-image resource-key bound.
	MaxImageKeyLen = 256
)

// Refusal reasons are a closed set so callers map them to stable sender notices.
var (
	ErrNotPost        = errors.New("inboundpost: content is not a post shape")
	ErrTooLarge       = errors.New("inboundpost: raw content over bound")
	ErrTextTooLarge   = errors.New("inboundpost: extracted text over bound")
	ErrMalformed      = errors.New("inboundpost: post structure invalid")
	ErrTooManyNodes   = errors.New("inboundpost: post node count over bound")
	ErrTooManyImages  = errors.New("inboundpost: image positions over bound")
	ErrImageKeyInvalid = errors.New("inboundpost: image_key missing or invalid")
	ErrEmpty          = errors.New("inboundpost: no renderable content")
)

// Segment is one ordered run: either text (Text non-empty, ImagePos 0) or an
// image occurrence (ImagePos 1-based, referencing Post.Images[ImagePos-1]).
type Segment struct {
	Text     string
	ImagePos int
}

// ImageRef is one image occurrence in original order. The same image_key may
// appear at several positions; positions and byte budget count each occurrence.
type ImageRef struct {
	Position int
	ImageKey string
}

// Post is the parsed, ordered content. Source records content_v2 vs content;
// Locale is "" for the flat shape or the selected locale for the wrapped shape.
type Post struct {
	Title    string
	Source   string
	Locale   string
	Segments []Segment
	Images   []ImageRef
}

// PureText renders title plus text runs with image occurrences omitted. It is
// the manifest text_sha input and the control-command probe input; placeholders
// are rebuilt deterministically from parts, so this text never carries them.
func (p Post) PureText() string {
	var b strings.Builder
	if p.Title != "" {
		b.WriteString(p.Title)
		b.WriteByte('\n')
	}
	for _, seg := range p.Segments {
		if seg.ImagePos == 0 {
			b.WriteString(seg.Text)
		}
	}
	return b.String()
}

// RenderBody renders title plus runs, replacing each image occurrence with the
// supplied per-position placeholder. This is the dispatch body the routing
// chain (parseSelector) sees, so selector detection and routing agree exactly.
func (p Post) RenderBody(placeholders map[int]string) string {
	var b strings.Builder
	if p.Title != "" {
		b.WriteString(p.Title)
		b.WriteByte('\n')
	}
	for _, seg := range p.Segments {
		if seg.ImagePos > 0 {
			b.WriteString(placeholders[seg.ImagePos])
		} else {
			b.WriteString(seg.Text)
		}
	}
	return b.String()
}

// ImageMarker is the neutral position marker stored in the binding text_content
// template. It is replaced by the terminal outcome placeholder at dispatch; the
// pure text (text_sha input) omits it. Full-width brackets keep it distinct from
// ordinary user text.
func ImageMarker(pos int) string { return fmt.Sprintf("〔img:%d〕", pos) }

// Template renders title plus runs with a neutral ImageMarker at each image
// position. The binding persists this so crash recovery can rebuild the dispatch
// body deterministically from terminal parts without the original content.
func (p Post) Template() string {
	var b strings.Builder
	if p.Title != "" {
		b.WriteString(p.Title)
		b.WriteByte('\n')
	}
	for _, seg := range p.Segments {
		if seg.ImagePos > 0 {
			b.WriteString(ImageMarker(seg.ImagePos))
		} else {
			b.WriteString(seg.Text)
		}
	}
	return b.String()
}

// RenderTemplate replaces each neutral marker in a persisted template with the
// supplied per-position terminal placeholder (the dispatch body).
func RenderTemplate(template string, placeholders map[int]string) string {
	for pos, ph := range placeholders {
		template = strings.ReplaceAll(template, ImageMarker(pos), ph)
	}
	return template
}

// StripMarkers removes every neutral image marker, yielding the pure extracted
// text (the manifest text_sha input and the control-command probe input).
func StripMarkers(template string) string {
	for pos := 1; pos <= MaxImagePositions; pos++ {
		template = strings.ReplaceAll(template, ImageMarker(pos), "")
	}
	return template
}

// LooksLikePost reports whether content has a post shape (flat content array or
// locale-wrapped object). It is a cheap branch test; Parse remains authoritative.
func LooksLikePost(content string) bool {
	trimmed := strings.TrimSpace(content)
	if trimmed == "" || trimmed[0] != '{' {
		return false
	}
	var obj map[string]json.RawMessage
	if json.Unmarshal([]byte(trimmed), &obj) != nil {
		return false
	}
	if _, ok := obj["content_v2"]; ok {
		return true
	}
	if raw, ok := obj["content"]; ok {
		return isArray(raw)
	}
	for _, raw := range obj {
		var inner map[string]json.RawMessage
		if json.Unmarshal(raw, &inner) == nil {
			if _, ok := inner["content_v2"]; ok {
				return true
			}
			if c, ok := inner["content"]; ok && isArray(c) {
				return true
			}
		}
	}
	return false
}

func isArray(raw json.RawMessage) bool {
	t := strings.TrimSpace(string(raw))
	return len(t) > 0 && t[0] == '['
}

// Parse extracts the ordered post content. preferredLocale selects a locale in
// the wrapped shape when zh_cn is absent ("" falls back to sorted-first).
func Parse(content, preferredLocale string) (Post, error) {
	if len(content) > MaxRawBytes {
		return Post{}, ErrTooLarge
	}
	trimmed := strings.TrimSpace(content)
	if trimmed == "" || trimmed[0] != '{' {
		return Post{}, ErrNotPost
	}
	var obj map[string]json.RawMessage
	if json.Unmarshal([]byte(trimmed), &obj) != nil {
		return Post{}, ErrNotPost
	}
	body, locale, err := selectBody(obj, preferredLocale)
	if err != nil {
		return Post{}, err
	}
	var title string
	if raw, ok := body["title"]; ok {
		_ = json.Unmarshal(raw, &title)
	}
	source := "content"
	raw, ok := body["content_v2"]
	if ok && isArray(raw) {
		source = "content_v2"
	} else {
		raw, ok = body["content"]
		if !ok || !isArray(raw) {
			return Post{}, ErrNotPost
		}
	}
	var paragraphs []json.RawMessage
	if json.Unmarshal(raw, &paragraphs) != nil {
		return Post{}, ErrMalformed
	}
	if len(paragraphs) > MaxParagraphs {
		return Post{}, ErrTooManyNodes
	}
	p := Post{Title: title, Source: source, Locale: locale}
	total := 0
	hasSupported := false
	var text strings.Builder
	for pi, paraRaw := range paragraphs {
		if !isArray(paraRaw) {
			return Post{}, ErrMalformed
		}
		var nodes []json.RawMessage
		if json.Unmarshal(paraRaw, &nodes) != nil {
			return Post{}, ErrMalformed
		}
		if len(nodes) > MaxNodesPerPara {
			return Post{}, ErrTooManyNodes
		}
		if pi > 0 {
			p.Segments = append(p.Segments, Segment{Text: "\n"})
			text.WriteByte('\n')
		}
		for _, nodeRaw := range nodes {
			total++
			if total > MaxTotalNodes {
				return Post{}, ErrTooManyNodes
			}
			seg, imgKey, isImg, e := renderNode(nodeRaw)
			if e != nil {
				return Post{}, e
			}
			if isImg {
				if len(p.Images) >= MaxImagePositions {
					return Post{}, ErrTooManyImages
				}
				pos := len(p.Images) + 1
				p.Images = append(p.Images, ImageRef{Position: pos, ImageKey: imgKey})
				p.Segments = append(p.Segments, Segment{ImagePos: pos})
				hasSupported = true
			} else if seg != "" {
				p.Segments = append(p.Segments, Segment{Text: seg})
				text.WriteString(seg)
				if seg != UnsupportedPlaceholder {
					hasSupported = true
				}
			}
		}
	}
	if text.Len() > MaxTextBytes {
		return Post{}, ErrTextTooLarge
	}
	if len(p.Template()) > MaxTextBytes {
		return Post{}, ErrTextTooLarge
	}
	if len(p.Images) == 0 && (!hasSupported || strings.TrimSpace(p.PureText()) == "") {
		return Post{}, ErrEmpty
	}
	return p, nil
}

func selectBody(obj map[string]json.RawMessage, preferredLocale string) (map[string]json.RawMessage, string, error) {
	if _, ok := obj["content_v2"]; ok {
		return obj, "", nil
	}
	if raw, ok := obj["content"]; ok && isArray(raw) {
		return obj, "", nil
	}
	// Locale-wrapped shape: values are objects carrying content/content_v2.
	locales := make([]string, 0, len(obj))
	bodies := make(map[string]map[string]json.RawMessage, len(obj))
	for key, raw := range obj {
		var inner map[string]json.RawMessage
		if json.Unmarshal(raw, &inner) != nil {
			continue
		}
		if _, ok := inner["content_v2"]; ok {
			locales = append(locales, key)
			bodies[key] = inner
			continue
		}
		if c, ok := inner["content"]; ok && isArray(c) {
			locales = append(locales, key)
			bodies[key] = inner
		}
	}
	if len(locales) == 0 {
		return nil, "", ErrNotPost
	}
	sort.Strings(locales)
	pick := locales[0]
	if _, ok := bodies["zh_cn"]; ok {
		pick = "zh_cn"
	} else if preferredLocale != "" {
		if _, ok := bodies[preferredLocale]; ok {
			pick = preferredLocale
		}
	}
	return bodies[pick], pick, nil
}

// renderNode renders one whitelist tag. Returns (text, imageKey, isImage, err).
func renderNode(raw json.RawMessage) (string, string, bool, error) {
	var node map[string]json.RawMessage
	if json.Unmarshal(raw, &node) != nil {
		return "", "", false, ErrMalformed
	}
	var tag string
	if rawTag, ok := node["tag"]; ok {
		_ = json.Unmarshal(rawTag, &tag)
	}
	str := func(key string) string {
		var s string
		if r, ok := node[key]; ok {
			_ = json.Unmarshal(r, &s)
		}
		return s
	}
	switch tag {
	case "text", "md":
		return str("text"), "", false, nil
	case "a":
		text, href := str("text"), str("href")
		if href != "" && href != text {
			return text + "(" + href + ")", "", false, nil
		}
		return text, "", false, nil
	case "at":
		if uid := str("user_id"); uid != "" {
			return uid, "", false, nil
		}
		if name := str("user_name"); name != "" {
			return "@" + name, "", false, nil
		}
		return "", "", false, nil
	case "img":
		key := str("image_key")
		if !validImageKey(key) {
			return "", "", false, ErrImageKeyInvalid
		}
		return "", key, true, nil
	case "emotion":
		if et := str("emoji_type"); et != "" {
			return "[emotion:" + et + "]", "", false, nil
		}
		return "[不支持的内容]", "", false, nil
	case "code_block":
		lang, code := str("language"), str("text")
		return "```" + lang + "\n" + code + "\n```", "", false, nil
	case "hr":
		return "\n", "", false, nil
	case "media":
		return "[不支持的内容]", "", false, nil
	default:
		return "[不支持的内容]", "", false, nil
	}
}

func validImageKey(key string) bool {
	if key == "" || len(key) > MaxImageKeyLen {
		return false
	}
	for _, r := range key {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-') {
			return false
		}
	}
	return true
}

// UnsupportedPlaceholder is the closed-set text for media/unknown nodes.
const UnsupportedPlaceholder = "[不支持的内容]"
