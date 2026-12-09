package identity_test

import (
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
)

// identitytest.splitSQL splits on ";" before stripping comment lines, so an
// embedded schema comment containing ";" yields a bogus statement (observed:
// 0127 fragment comment "records; image_key" broke every PG contract fixture).
// This guard pins the convention: no semicolon inside any comment line.
func TestEmbeddedSchemaCommentsSemicolonFree(t *testing.T) {
	for _, line := range strings.Split(identity.PGSchemaSQL, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "--") && strings.Contains(trimmed, ";") {
			t.Fatalf("EMBEDDED_SCHEMA_COMMENT_SEMICOLON %q", trimmed)
		}
	}
}
