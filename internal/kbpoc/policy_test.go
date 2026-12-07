package kbpoc

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestApprovedRefMatrix(t *testing.T) {
	for _, ref := range []string{RefMain, RefPreprod, RefRulings} {
		for _, p := range []string{"openspec/specs/a/spec.md", "openspec/changes/archive/2026/a/tasks.md", "docs/README.md", "docs/design/a.md", "docs/designs/a.md", "runbooks/a/x.md"} {
			if ok, _ := CheckPath(ref, p, ModeFile); !ok {
				t.Fatalf("approved ref/path rejected: %s %s", ref, p)
			}
		}
	}
	for _, ref := range []string{"INTERNAL_REVIEW_REFERENCE_REMOVED", "main-extra", "refs/heads/main", "", "../main", "preprod/other"} {
		if ok, _ := CheckPath(ref, "docs/README.md", ModeFile); ok {
			t.Fatalf("unapproved ref admitted: %s", ref)
		}
	}
	if ok, _ := CheckPath(RefRulings, "docs/rulings/rules.md", ModeFile); !ok {
		t.Fatal("rulings path denied")
	}
	if ok, _ := CheckPath(RefMain, "docs/rulings/rules.md", ModeFile); ok {
		t.Fatal("main rulings path widened")
	}
}
func TestTasksRunbooksOnly(t *testing.T) {
	if ok, _ := CheckPath(RefTasks, "runbooks/team/README.md", ModeFile); !ok {
		t.Fatal("tasks runbook denied")
	}
	for _, p := range []string{"docs/README.md", "openspec/spec.md", "docs/runbooks/x.md", "runbooks-x/x.md", "runbooks/data.json"} {
		if ok, _ := CheckPath(RefTasks, p, ModeFile); ok {
			t.Fatalf("tasks scope widened: %s", p)
		}
	}
}
func TestEvidenceNamesOnly(t *testing.T) {
	for _, p := range []string{EvidenceReport, EvidenceREADME, EvidenceManifest} {
		if ok, _ := CheckPath(RefMain, "INTERNAL_REVIEW_REFERENCE_REMOVED/"+p, ModeFile); !ok {
			t.Fatalf("approved evidence denied: %s", p)
		}
	}
	for _, p := range []string{"DESIGN.md", "REVIEW.md", "REPORT.txt", "REPORT.MD", "report.md", "report.json", "run.log", "raw.jsonl", "MANIFEST.json.gz", "photo.png"} {
		if ok, _ := CheckPath(RefMain, "INTERNAL_REVIEW_REFERENCE_REMOVED/"+p, ModeFile); ok {
			t.Fatalf("evidence scope widened: %s", p)
		}
	}
}
func TestRawAtEveryDepth(t *testing.T) {
	for _, p := range []string{"INTERNAL_REVIEW_REFERENCE_REMOVED", "INTERNAL_REVIEW_REFERENCE_REMOVED", "openspec/raw/spec.md", "docs/design/Raw/x.md", "runbooks/a/raw/x.md"} {
		if ok, _ := CheckPath(RefMain, p, ModeFile); ok {
			t.Fatalf("raw admitted: %s", p)
		}
	}
}
func TestGitModes(t *testing.T) {
	for _, mode := range []string{ModeFile, ModeExecutable} {
		if ok, _ := CheckPath(RefMain, "docs/README.md", mode); !ok {
			t.Fatal("regular file rejected")
		}
	}
	for _, mode := range []string{"120000", "160000", "040000", "", "blob"} {
		if ok, _ := CheckPath(RefMain, "docs/README.md", mode); ok {
			t.Fatalf("unsafe Git mode admitted: %s", mode)
		}
	}
}
func TestSensitivePathsBeforeEvidence(t *testing.T) {
	for _, p := range []string{"docs/.env.secret.md", "openspec/.aws/README.md", "openspec/.kube/README.md", "openspec/.config/README.md", "docs/design/.claude/README.md", "docs/design/.codex/README.md", "INTERNAL_REVIEW_REFERENCE_REMOVED", "openspec/.git/config.md", "INTERNAL_REVIEW_REFERENCE_REMOVED", "INTERNAL_REVIEW_REFERENCE_REMOVED", "docs/SESSION_RECOVERY_CURRENT.md", "docs/token.md", "openspec/cache/spec.md"} {
		if ok, _ := CheckPath(RefMain, p, ModeFile); ok {
			t.Fatalf("sensitive path admitted: %s", p)
		}
	}
}
func TestCanonicalGitPath(t *testing.T) {
	for _, p := range []string{"/openspec/x.md", "openspec/a\\b.md", "openspec/a/../b.md", "openspec//x.md", "../docs/README.md", "openspec/./x.md", "openspec/x.md\x00", "openspec/x\n.md", " openspec/x.md", "openspec/x.md/"} {
		if ok, _ := CheckPath(RefMain, p, ModeFile); ok {
			t.Fatalf("noncanonical Git path admitted: %q", p)
		}
	}
	for _, ref := range []string{RefMain, RefPreprod, RefRulings} {
		if ok, _ := CheckPath(ref, "docs/runbooks/RELEASE.md", ModeFile); !ok {
			t.Fatal("approved docs/runbooks denied")
		}
	}
	for _, ref := range []string{RefTasks} {
		if ok, _ := CheckPath(ref, "docs/runbooks/RELEASE.md", ModeFile); ok {
			t.Fatal("docs/runbooks expanded to unapproved ref")
		}
	}
}
func TestRulingsDocsRunbooksD3(t *testing.T) {
	for _, p := range []string{"docs/runbooks/RELEASE.md", "docs/runbooks/sql/rollback.md"} {
		if ok, _ := CheckPath(RefRulings, p, ModeFile); !ok {
			t.Fatalf("D-3 approved rulings docs/runbooks denied: %s", p)
		}
	}
	for _, p := range []string{"docs/runbooks/raw/RELEASE.md", "docs/runbooks/.env.md", "docs/runbooks/release.txt", "docs/runbooks/RELEASE.MD"} {
		if ok, _ := CheckPath(RefRulings, p, ModeFile); ok {
			t.Fatalf("rulings docs/runbooks guard bypassed: %s", p)
		}
	}
	if ok, _ := CheckPath(RefTasks, "docs/runbooks/RELEASE.md", ModeFile); ok {
		t.Fatal("tasks docs/runbooks widened")
	}
}
func TestRejectionHasOnlyClosedLabels(t *testing.T) {
	_, r := CheckPath(RefMain, "INTERNAL_REVIEW_REFERENCE_REMOVED", ModeFile)
	b, e := json.Marshal(r)
	if e != nil {
		t.Fatal(e)
	}
	var fields map[string]string
	if e = json.Unmarshal(b, &fields); e != nil {
		t.Fatal(e)
	}
	if len(fields) != 3 || fields["rule_id"] != "KBK_SENSITIVE" || fields["category"] != "excluded" || fields["policy_version"] != PolicyVersion {
		t.Fatalf("unsafe rejection fields: %s", b)
	}
	if strings.Contains(string(b), "REPORT") || strings.Contains(string(b), "secrets") {
		t.Fatal("rejection leaked input")
	}
}
