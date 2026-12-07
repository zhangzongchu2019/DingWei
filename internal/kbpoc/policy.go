package kbpoc

import (
	"path"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	PolicyVersion         = "kb-poc-path-v3"
	RefMain               = "main"
	RefPreprod            = "preprod"
	RefRulings            = "INTERNAL_REVIEW_REFERENCE_REMOVED"
	RefTasks              = "tasks/v0.1-B"
	PathOpenSpec          = "openspec/"
	PathRunbooks          = "runbooks/"
	PathDocsRunbooks      = "docs/runbooks/"
	PathEvidence          = "docs/reviews/"
	PathRulings           = "docs/rulings/"
	EvidenceReport        = "REPORT.md"
	EvidenceREADME        = "README.md"
	EvidenceManifest      = "MANIFEST.json"
	ExcludedRawDirectory  = "raw"
	ForbiddenRecoveryFile = "SESSION_RECOVERY_CURRENT.md"
	ModeFile              = "100644"
	ModeExecutable        = "100755"
	FullRefRebuildPolicy  = "full-ref-on-tip-change"
)

// Rejection intentionally carries no input path, content, hash or match offsets.
// Values are closed policy labels; callers must not populate them with raw input.
type Rejection struct {
	RuleID        string `json:"rule_id"`
	Category      string `json:"category"`
	PolicyVersion string `json:"policy_version"`
}

func denied(rule, category string) (bool, Rejection) {
	return false, Rejection{rule, category, PolicyVersion}
}

// CheckPath never performs I/O. true permits a bounded blob read only; a later
// content/metadata gate and independent subject authorization are still required.
func CheckPath(ref, p, mode string) (bool, Rejection) {
	if !approvedRef(ref) {
		return denied("KBK_REF", "ref")
	}
	if !canonicalGitPath(p) {
		return denied("KBK_PATH", "path")
	}
	if mode != ModeFile && mode != ModeExecutable {
		return denied("KBK_MODE", "object_type")
	}
	parts := strings.Split(p, "/")
	for _, segment := range parts {
		if strings.EqualFold(segment, ExcludedRawDirectory) {
			return denied("KBK_RAW", "excluded")
		}
		if forbiddenSegment(segment) {
			return denied("KBK_SENSITIVE", "excluded")
		}
	}
	base := path.Base(p)
	if ref == RefTasks {
		if strings.HasPrefix(p, PathRunbooks) && strings.HasSuffix(base, ".md") {
			return true, Rejection{}
		}
		return denied("KBK_TASKS_SCOPE", "scope")
	}
	if strings.HasPrefix(p, PathEvidence) {
		if !approvedEvidenceName(base) {
			return denied("KBK_EVIDENCE", "evidence")
		}
		return true, Rejection{}
	}
	if !strings.HasSuffix(base, ".md") {
		return denied("KBK_FORMAT", "format")
	}
	if ((ref == RefMain || ref == RefPreprod || ref == RefRulings) && strings.HasPrefix(p, PathDocsRunbooks)) ||
		strings.HasPrefix(p, PathOpenSpec) || strings.HasPrefix(p, PathRunbooks) ||
		(len(parts) == 2 && parts[0] == "docs") ||
		(len(parts) >= 3 && parts[0] == "docs" && strings.HasPrefix(parts[1], "design")) ||
		(ref == RefRulings && strings.HasPrefix(p, PathRulings)) {
		return true, Rejection{}
	}
	return denied("KBK_SCOPE", "scope")
}

func approvedRef(ref string) bool {
	switch ref {
	case RefMain, RefPreprod, RefRulings, RefTasks:
		return true
	}
	return false
}
func approvedEvidenceName(name string) bool {
	return name == EvidenceReport || name == EvidenceREADME || name == EvidenceManifest
}
func canonicalGitPath(p string) bool {
	return p != "" && len(p) <= 4096 && utf8.ValidString(p) && !strings.HasPrefix(p, "/") &&
		!strings.Contains(p, "\\") && strings.TrimSpace(p) == p && path.Clean(p) == p && p != "." &&
		!strings.HasPrefix(p, "../") && !strings.ContainsFunc(p, unicode.IsControl)
}
func forbiddenSegment(s string) bool {
	s = strings.ToLower(s)
	if strings.HasPrefix(s, ".") || strings.EqualFold(s, ForbiddenRecoveryFile) {
		return true
	}
	switch s {
	case ".git", ".ssh", ".dingwei", "secrets", "credentials", "tokens", "cookies", "login-state", "session-context",
		"node_modules", "vendor", "__pycache__", "cache", "build", "dist",
		"secret.md", "credentials.md", "token.md", "cookies.md", "login-state.md", "id_rsa", "id_ed25519":
		return true
	}
	return false
}
