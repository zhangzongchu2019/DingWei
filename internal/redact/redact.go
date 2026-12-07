// Package redact removes secrets and simple PII before durable message storage.
package redact

import (
	"encoding/json"
	"regexp"
	"strings"
)

var secretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)bearer\s+[A-Za-z0-9._~+/=-]+`),
	regexp.MustCompile(`sk-[A-Za-z0-9_-]{12,}`),
}

var keyValueSecretPattern = regexp.MustCompile(`(?i)((password|token|secret|authorization|api[_-]?key)"?\s*[:=]\s*)"?[^"\s,}]+\"?`)
var phonePattern = regexp.MustCompile(`(?m)(^|[^0-9])1[3-9][0-9]{9}([^0-9]|$)`)

var contactCodePattern = regexp.MustCompile(`([#＃]联系绑定[[:space:]\p{Z}\x{0085}]+)[A-Fa-f0-9]{32}`)

// ContactCodeContent reports a short-lived binding command before durable storage.
func ContactCodeContent(s string) bool {
	text := s
	var content struct {
		Text string `json:"text"`
	}
	if json.Unmarshal([]byte(s), &content) == nil {
		text = content.Text
	}
	fields := strings.Fields(strings.TrimSpace(text))
	if len(fields) != 2 || (fields[0] != "#联系绑定" && fields[0] != "＃联系绑定") || len(fields[1]) != 32 {
		return false
	}
	for _, c := range fields[1] {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return false
		}
	}
	return true
}

// Decode JSON leaves before redacting control secrets. Otherwise escaped
// command prefixes can hide a valid code from a raw-string regular expression.
func redactContactCodes(s string) (string, bool) {
	var value any
	if json.Unmarshal([]byte(s), &value) == nil {
		changed := false
		var visit func(any) any
		visit = func(v any) any {
			switch x := v.(type) {
			case string:
				out := contactCodePattern.ReplaceAllString(x, `${1}***`)
				if out != x {
					changed = true
				}
				return out
			case map[string]any:
				for k, v := range x {
					x[k] = visit(v)
				}
			case []any:
				for i, v := range x {
					x[i] = visit(v)
				}
			}
			return v
		}
		value = visit(value)
		if changed {
			out, e := json.Marshal(value)
			if e == nil {
				return string(out), true
			}
		}
		return s, false
	}
	out := contactCodePattern.ReplaceAllString(s, `${1}***`)
	return out, out != s
}

// Content redacts sensitive values while keeping enough context for audit/debug.
func Content(s string) string {
	out, _ := redactContactCodes(s)
	out = keyValueSecretPattern.ReplaceAllString(out, `${1}"***"`)
	for _, re := range secretPatterns {
		out = re.ReplaceAllStringFunc(out, func(match string) string {
			fields := strings.Fields(match)
			if len(fields) > 0 && strings.EqualFold(fields[0], "bearer") {
				return fields[0] + " ***"
			}
			return "***"
		})
	}
	out = phonePattern.ReplaceAllString(out, `${1}1**********${2}`)
	return out
}
