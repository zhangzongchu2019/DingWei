package repotree

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"path"
	"regexp"
	"strings"
	"unicode/utf8"
)

const PreviewSoftMaxBytes int64 = 1 << 20

type PreviewSnippet struct {
	ID   string `json:"id"`
	Hash string `json:"hash"`
	Lang string `json:"lang,omitempty"`
	Text string `json:"text"`
}

type PreviewImage struct {
	ID     string `json:"id"`
	Alt    string `json:"alt"`
	Source string `json:"source"`
	Path   string `json:"path"`
}

type Preview struct {
	Kind     string           `json:"kind"`
	Repo     string           `json:"repo"`
	Commit   string           `json:"commit"`
	Path     string           `json:"path"`
	OID      string           `json:"oid"`
	Size     int64            `json:"size"`
	SHA256   string           `json:"sha256"`
	Text     string           `json:"text,omitempty"`
	Snippets []PreviewSnippet `json:"snippets"`
	Images   []PreviewImage   `json:"images"`
}

var (
	fenceRE  = regexp.MustCompile(`(?m)^` + "```" + `([A-Za-z0-9_-]*)[\t ]*\n([\s\S]*?)^` + "```" + `[\t ]*$`)
	imageRE  = regexp.MustCompile(`!\[([^\]]*)\]\(([^)\s]+)\)`)
	digestRE = regexp.MustCompile(`^[a-f0-9]{64}$`)
)

func digestParts(parts ...string) string {
	h := sha256.New()
	for _, part := range parts {
		h.Write([]byte(part))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// resolveImageSource accepts only repository-relative Git paths. Network URLs,
// queries, fragments, absolute paths and traversal never enter the image closure.
func resolveImageSource(previewPath, source string) (string, bool) {
	if source == "" || strings.ContainsAny(source, "\\\x00\r\n?#") || strings.Contains(source, "://") || strings.HasPrefix(source, "data:") || strings.HasPrefix(source, "mailto:") {
		return "", false
	}
	var resolved string
	if strings.HasPrefix(source, "/") {
		resolved = strings.TrimPrefix(source, "/")
	} else {
		resolved = path.Join(path.Dir(previewPath), source)
	}
	if validRelativePath(resolved, false) != nil {
		return "", false
	}
	return resolved, true
}

// BuildPreview keeps the authorized original text separate from the immutable
// snippet/image closure. IDs are stable for duplicate references to the same Git
// object path, allowing the parent to deduplicate fetches without trusting input.
func BuildPreview(repoID, commit, filePath string, blob Blob) Preview {
	sum := sha256.Sum256(blob.Data)
	kind := "code"
	lower := strings.ToLower(filePath)
	if strings.HasSuffix(lower, ".md") || strings.HasSuffix(lower, ".markdown") {
		kind = "markdown"
	}
	if blob.Binary || !utf8.Valid(blob.Data) || bytes.IndexByte(blob.Data, 0) >= 0 {
		kind = "binary"
	} else if blob.Size > PreviewSoftMaxBytes {
		kind = "large"
	}
	out := Preview{Kind: kind, Repo: repoID, Commit: commit, Path: filePath, OID: blob.OID, Size: blob.Size,
		SHA256: hex.EncodeToString(sum[:]), Snippets: []PreviewSnippet{}, Images: []PreviewImage{}}
	if kind == "binary" || kind == "large" {
		return out
	}
	out.Text = string(blob.Data)
	if kind != "markdown" {
		return out
	}
	matches := fenceRE.FindAllStringSubmatchIndex(out.Text, -1)
	masked := []byte(out.Text)
	for _, match := range matches {
		code := out.Text[match[4]:match[5]]
		lang := out.Text[match[2]:match[3]]
		id := digestParts("snippet", repoID, commit, filePath, code)
		out.Snippets = append(out.Snippets, PreviewSnippet{ID: id, Hash: digestParts(code), Lang: lang, Text: code})
		for j := match[0]; j < match[1]; j++ {
			masked[j] = ' '
		}
	}
	seen := make(map[string]bool)
	for _, match := range imageRE.FindAllStringSubmatch(string(masked), -1) {
		resolved, ok := resolveImageSource(filePath, match[2])
		if !ok {
			continue
		}
		id := digestParts("image", repoID, commit, filePath, resolved)
		if seen[id] {
			continue
		}
		seen[id] = true
		out.Images = append(out.Images, PreviewImage{ID: id, Alt: match[1], Source: match[2], Path: resolved})
	}
	return out
}

func (p Preview) Image(id string) (PreviewImage, bool) {
	if !digestRE.MatchString(id) {
		return PreviewImage{}, false
	}
	for _, image := range p.Images {
		if image.ID == id {
			return image, true
		}
	}
	return PreviewImage{}, false
}
