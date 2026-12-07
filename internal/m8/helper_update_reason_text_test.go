package m8

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"strconv"
	"testing"
)

// Read the authoritative switch rather than duplicating its vocabulary here:
// adding a persisted reason without Console text must fail this test.
func TestHelperUpdateReasonTextCoversKnownVocabulary(t *testing.T) {
	source, err := parser.ParseFile(token.NewFileSet(), "helper_update.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	for _, decl := range source.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "helperUpdateReasonKnown" {
			continue
		}
		ast.Inspect(fn.Body, func(node ast.Node) bool {
			clause, ok := node.(*ast.CaseClause)
			if !ok {
				return true
			}
			for _, expr := range clause.List {
				literal, ok := expr.(*ast.BasicLit)
				if !ok || literal.Kind != token.STRING {
					t.Fatalf("reason case is not a string literal: %T", expr)
				}
				reason, err := strconv.Unquote(literal.Value)
				if err != nil {
					t.Fatal(err)
				}
				if reason != "" { // Empty means no reason, and is never rendered.
					known[reason] = true
				}
			}
			return false
		})
	}
	if len(known) == 0 {
		t.Fatal("helperUpdateReasonKnown vocabulary not found")
	}
	js, err := os.ReadFile("console_helper_updates.js")
	if err != nil {
		t.Fatal(err)
	}
	object := regexp.MustCompile(`(?s)const reasons=\{(.*?)\};`).FindSubmatch(js)
	if len(object) != 2 {
		t.Fatal("Console reasons object not found")
	}
	texts := map[string]string{}
	for _, entry := range regexp.MustCompile(`(?:^|[,\n])\s*([a-z][a-z0-9_]*)\s*:\s*'([^']+)'`).FindAllSubmatch(object[1], -1) {
		key := string(entry[1])
		if _, duplicate := texts[key]; duplicate {
			t.Errorf("duplicate Console reason %q", key)
		}
		texts[key] = string(entry[2])
	}
	// Console also explains eligibility/API errors outside the persisted job
	// vocabulary. Those extra keys are valid; every nonempty known case is required.
	for reason := range known {
		text := texts[reason]
		if text == "" || text == texts["unknown"] || !regexp.MustCompile(`[\p{Han}]`).MatchString(text) {
			t.Errorf("missing Chinese Console reason text for %q", reason)
		}
	}
	t.Logf("covered %d nonempty helper reason cases with %d Console mappings", len(known), len(texts))
}
