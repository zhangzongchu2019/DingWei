package repo_test

import (
	"context"
	"errors"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/defaultrules"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

// The repository owns the privileged context type. Default-rule client access
// rejects it before touching any database; fixture setup uses scoped test users.
func TestDefaultRulesRejectsSystemContextBeforeDatabaseAccess(t *testing.T) {
	st := &defaultrules.Store{}
	if _, err := st.Read(context.Background(), repo.SystemCtx(), "platform", "", ""); !errors.Is(err, defaultrules.ErrForbidden) {
		t.Fatal("DRD_CLIENT_SYSTEM_CTX: privileged context accepted as a client or reached database access")
	}
}
