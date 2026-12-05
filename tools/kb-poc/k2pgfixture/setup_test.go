package k2pgfixture

// This test-only preparer never runs without an explicit private DSN file. It
// creates roles only inside the separately owned, loopback ephemeral cluster.
import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"github.com/zhangzongchu2019/dingwei/internal/datad"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSetupDedicatedDatad(t *testing.T) {
	file := os.Getenv("KB_POC_PG_SETUP_FILE")
	if file == "" {
		t.Skip("explicit private ephemeral setup file required")
	}
	st, e := os.Lstat(file)
	if e != nil || !st.Mode().IsRegular() || st.Mode().Perm() != 0600 {
		t.Fatal("unsafe private setup file")
	}
	raw, e := os.ReadFile(file)
	if e != nil {
		t.Fatal("setup read failed")
	}
	var in struct {
		DSN string `json:"dsn"`
	}
	if json.Unmarshal(raw, &in) != nil {
		t.Fatal("setup shape")
	}
	u, e := url.Parse(in.DSN)
	if e != nil || u.Hostname() != "127.0.0.1" || strings.TrimPrefix(u.Path, "/") != "dingwei_test_kb_k2" {
		t.Fatal("not dedicated loopback test database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	// This trusted test preparer owns only the explicitly named fixture cluster.
	// A fixture org/actor is explicit; this does not authorize any real user query.
	access, e := repo.NewAccessCtx("kb-poc-fixture", "kb-k2-preparer")
	if e != nil {
		t.Fatal("fixture identity")
	}
	db, e := repo.OpenPG(ctx, in.DSN)
	if e != nil {
		t.Fatal("admin connection failed")
	}
	defer db.Close()
	var name string
	row, e := db.QueryRow(ctx, access, "SELECT current_database()")
	if e != nil || row.Scan(&name) != nil || name != "dingwei_test_kb_k2" {
		t.Fatal("wrong database")
	}
	dsns := map[string]string{}
	for _, role := range []string{"datad_user", "datad_assign", "datad_assign_gc"} {
		b := make([]byte, 24)
		if _, e = rand.Read(b); e != nil {
			t.Fatal("random failed")
		}
		pw := hex.EncodeToString(b)
		if _, e = db.Exec(ctx, access, "CREATE ROLE "+role+" LOGIN PASSWORD '"+pw+"'"); e != nil {
			t.Fatal("role preparation failed")
		}
		copyURL := *u
		copyURL.User = url.UserPassword(role, pw)
		dsns[role] = copyURL.String()
	}
	if _, e = db.Exec(ctx, access, "ALTER DATABASE dingwei_test_kb_k2 OWNER TO datad_user; GRANT ALL ON SCHEMA public TO datad_user"); e != nil {
		t.Fatal("schema ownership failed")
	}
	app, e := repo.OpenPG(ctx, dsns["datad_user"])
	if e != nil {
		t.Fatal("application connection failed")
	}
	defer app.Close()
	if _, e = app.Exec(ctx, access, datad.SchemaDDL); e != nil {
		t.Fatal("application schema migration failed")
	}
	grants, e := os.ReadFile("../../../deploy/datad-grants.sql")
	if e != nil {
		t.Fatal("grant source missing")
	}
	if _, e = db.Exec(ctx, access, string(grants)); e != nil {
		t.Fatal("grant application failed")
	}
	dsns["setup"] = in.DSN
	out, e := json.Marshal(dsns)
	if e != nil {
		t.Fatal("serialization failed")
	}
	if os.WriteFile(filepath.Join(filepath.Dir(file), "roles-private.json"), out, 0600) != nil {
		t.Fatal("private role output failed")
	}
	t.Log("DEDICATED_DATAD_SCHEMA_AND_ACL_PREPARED; credential values not logged")
}
