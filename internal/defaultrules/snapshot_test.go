package defaultrules

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func sample(t *testing.T) Release {
	t.Helper()
	r, err := Build("rules-test.1", strings.Repeat("1", 40), map[string][]byte{"TEAM_COLLABORATION.md": []byte("Summary\n"), "DINGWEI-COLLABORATION-RULES.md": []byte("Full rules\n")})
	if err != nil {
		t.Fatal(err)
	}
	return r
}
func TestManifestPythonCanonicalVector(t *testing.T) {
	r := sample(t)
	if r.Manifest.SHA256 != "92fecd48d1dbe64b42cfbd695b6fcc2603c5fbd11fa1f6cff6ec3ffcddda7633" {
		t.Fatal("cross-language canonical hash mismatch", r.Manifest.SHA256)
	}
	if err := r.Validate(); err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(r)
	var copy Release
	if err := Decode(raw, &copy, ResponseMax); err != nil {
		t.Fatal(err)
	}
	if err := copy.Validate(); err != nil {
		t.Fatal(err)
	}
}
func TestSnapshotTamperedBodyAndManifestRejected(t *testing.T) {
	for _, name := range []string{"body", "hash", "length", "source", "order", "schema"} {
		t.Run(name, func(t *testing.T) {
			r := sample(t)
			switch name {
			case "body":
				r.Documents["TEAM_COLLABORATION.md"][0] = 'X'
			case "hash":
				r.Manifest.SHA256 = strings.Repeat("0", 64)
			case "length":
				r.Manifest.Files[0].Bytes++
			case "source":
				r.Manifest.SourceCommit = strings.Repeat("2", 40)
			case "order":
				r.Manifest.Files[0], r.Manifest.Files[1] = r.Manifest.Files[1], r.Manifest.Files[0]
			case "schema":
				r.Manifest.Schema = "default-rules/v999"
			}
			if r.Validate() == nil {
				t.Fatal("tampered snapshot accepted", name)
			}
		})
	}
}
func TestSnapshotFixedPathsUTF8AndLimits(t *testing.T) {
	for _, name := range []string{"extra", "missing", "path", "utf8", "oversize", "empty"} {
		t.Run(name, func(t *testing.T) {
			docs := sample(t).Documents
			switch name {
			case "extra":
				docs["extra.md"] = []byte("not approved")
			case "missing":
				delete(docs, "TEAM_COLLABORATION.md")
			case "path":
				docs["../TEAM_COLLABORATION.md"] = docs["TEAM_COLLABORATION.md"]
				delete(docs, "TEAM_COLLABORATION.md")
			case "utf8":
				docs["TEAM_COLLABORATION.md"] = []byte{255}
			case "oversize":
				docs["TEAM_COLLABORATION.md"] = bytes.Repeat([]byte{'x'}, FileMax+1)
			case "empty":
				docs["TEAM_COLLABORATION.md"] = nil
			}
			if _, err := Build("v1", strings.Repeat("1", 40), docs); err == nil {
				t.Fatal("bad document set accepted", name)
			}
		})
	}
}
func TestStrictJSONDuplicateNestedUnknownAndTrailingRejected(t *testing.T) {
	for _, raw := range []string{`null`, `{"Manifest":{}}`, `{"manifest":{"SCHEMA":"default-rules/v1"}}`, `{"manifest":{},"manifest":{}}`, `{"documents":{"TEAM_COLLABORATION.md":"eA==","TEAM_COLLABORATION.md":"eQ=="}}`, `{"unapproved":1}`, `{} {}`, `{"manifest":{"files":[{"name":"x","name":"y"}]}}`} {
		var r Release
		if Decode([]byte(raw), &r, ResponseMax) == nil {
			t.Fatal("non-strict JSON accepted", raw)
		}
	}
}
func TestNamesAndDocumentsDoNotAliasCaller(t *testing.T) {
	names := Names()
	names[0] = "../private"
	if Names()[0] == names[0] {
		t.Fatal("fixed names mutable by caller")
	}
	docs := sample(t).Documents
	r, err := Build("v1", strings.Repeat("1", 40), docs)
	if err != nil {
		t.Fatal(err)
	}
	docs["TEAM_COLLABORATION.md"][0] = 'X'
	if err := r.Validate(); err != nil {
		t.Fatal("snapshot aliases caller memory")
	}
}
