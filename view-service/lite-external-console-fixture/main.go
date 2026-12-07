// Command lite-external-console-fixture is a loopback-only browser harness with
// actual PG sessions, production login/guards and a local fake identity provider.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/extconsole"
	"github.com/zhangzongchu2019/dingwei/internal/extconsole/testkit"
	"github.com/zhangzongchu2019/dingwei/internal/feishulogin"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/m8"
	"github.com/zhangzongchu2019/dingwei/internal/store"
)

type fakeOAuth struct {
	origin          string
	authorizeOrigin string
	badTenant       atomic.Bool
	exchanges       atomic.Int32
}

func (f *fakeOAuth) AuthorizationURL(state, redirect string) (string, error) {
	if redirect != f.origin+"/console/ext/login/callback" {
		return "", errors.New("redirect rejected")
	}
	return f.authorizeOrigin + "/_fake/authorize?" + url.Values{"state": {state}}.Encode(), nil
}
func (f *fakeOAuth) ExchangeCode(_ context.Context, code, redirect string) (feishulogin.UserAccessToken, error) {
	if code != "synthetic-code" || redirect != f.origin+"/console/ext/login/callback" {
		return "", errors.New("code rejected")
	}
	f.exchanges.Add(1)
	return "synthetic-only", nil
}
func (f *fakeOAuth) UserInfo(context.Context, feishulogin.UserAccessToken) (feishulogin.UserInfo, error) {
	tenant := "team"
	if f.badTenant.Load() {
		tenant = "other"
	}
	return feishulogin.UserInfo{Name: "Test a", OpenID: "subject-a", TenantKey: tenant}, nil
}

func startPG(binary string) (string, func(), error) {
	var command *exec.Cmd
	if binary != "" {
		command = exec.Command(binary)
	} else {
		command = exec.Command("go", "run", ".")
		command.Dir = filepath.Join("tools", "pgtest")
	}
	input, err := command.StdinPipe()
	if err != nil {
		return "", nil, err
	}
	output, err := command.StdoutPipe()
	if err != nil {
		return "", nil, err
	}
	command.Stderr = io.Discard
	if err = command.Start(); err != nil {
		return "", nil, err
	}
	ready := make(chan string, 1)
	drained := make(chan struct{})
	go func() {
		defer close(drained)
		scanner := bufio.NewScanner(output)
		dsn := ""
		for scanner.Scan() {
			key, value, ok := strings.Cut(scanner.Text(), "=")
			if !ok {
				continue
			}
			if key == "DSN" {
				dsn = value
			}
			if key == "READY" && value == "1" {
				ready <- dsn
			}
		}
	}()
	stop := func() {
		input.Close()
		select {
		case <-drained:
		case <-time.After(30 * time.Second):
			command.Process.Kill()
			<-drained
		}
		command.Wait()
	}
	select {
	case dsn := <-ready:
		if dsn != "" {
			return dsn, stop, nil
		}
	case <-drained:
	case <-time.After(2 * time.Minute):
	}
	stop()
	return "", nil, errors.New("local PG startup failed")
}

func run() error {
	n3 := flag.Bool("n3", false, "N3 login entry")
	pgBinary := flag.String("pgtest-bin", "", "existing PG harness binary")
	flag.Parse()
	dsn, stop, err := startPG(*pgBinary)
	if err != nil {
		return err
	}
	defer stop()
	ctx := context.Background()
	at := time.Now().UTC().Truncate(time.Microsecond)
	f, err := testkit.New(ctx, dsn, func() time.Time { return at })
	if err != nil {
		return err
	}
	defer f.Close()
	directory, err := os.MkdirTemp("", "lite-console-browser-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(directory)
	os.Setenv("HOME", directory)
	db, err := store.OpenSQLite(filepath.Join(directory, "console.db"))
	if err != nil {
		return err
	}
	defer db.Close()
	if err = db.Migrate(ctx); err != nil {
		return err
	}
	mode, _ := m8.ParseConsoleAuthEnabled("1")
	hub := m8.New(db, mode)
	defer hub.Close()
	hub.Identity = identity.NewService(identity.NewPGStore(f.Pool), func() time.Time { return at }, nil)
	if *n3 {
		hub.Onboarding = identity.NewOnboarding(hub.Identity)
	}
	mux := http.NewServeMux()
	server := httptest.NewTLSServer(mux)
	defer server.Close()
	f.PG.Resource = server.URL + "/mcp"
	if _, err = f.Pool.Exec(ctx, f.Access, `UPDATE np_extseat_token SET audience=$1`, f.PG.Resource); err != nil {
		return err
	}
	providerMux := http.NewServeMux()
	provider := httptest.NewTLSServer(providerMux)
	defer provider.Close()
	oauth := &fakeOAuth{origin: server.URL, authorizeOrigin: provider.URL}
	login, err := extconsole.NewLogin(f.Service, oauth, server.URL)
	if err != nil {
		return err
	}
	hub.ExternalConsole = f.Service
	hub.ExternalConsoleLogin = login
	hub.RegisterExternalConsoleRoutes(mux)
	if *n3 {
		mux.HandleFunc("GET /console/login", hub.HandleNewPlatformLoginPage)
	} else {
		mux.HandleFunc("GET /console/login", hub.HandleConsoleLoginPage)
	}
	// These represent existing internal surfaces and use their production principal guard.
	for _, path := range []string{"/api/console/agents", "/api/console/agent-groups", "/api/console/specs", "/api/console/helper-updates", "/api/console/platform"} {
		mux.HandleFunc("GET "+path, hub.RequireConsolePrincipal(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "INTERNAL_PRIVATE_SENTINEL") }))
	}
	providerMux.HandleFunc("GET /_fake/authorize", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		state := r.URL.Query().Get("state")
		fmt.Fprint(w, `<!doctype html><title>Local fake identity</title><a id=approve href="`+server.URL+`/console/ext/login/callback?state=`+html.EscapeString(state)+`&amp;code=synthetic-code">Approve local test</a>`)
	})
	emit := func(value any) { json.NewEncoder(os.Stdout).Encode(value) }
	emit(map[string]any{"url": server.URL, "identity_url": provider.URL, "n3": *n3})
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		var command struct {
			Command string `json:"command"`
		}
		if err = json.Unmarshal(scanner.Bytes(), &command); err != nil {
			return err
		}
		switch command.Command {
		case "stop":
			return nil
		case "revoke":
			_, err = f.Pool.Exec(ctx, f.Access, `UPDATE np_extseat SET revoked_at=$1 WHERE agent_id='seat-a'`, at)
		case "add-own-seat":
			_, err = f.Pool.Exec(ctx, f.Access, `UPDATE np_extseat SET principal_id='principal-a' WHERE agent_id='seat-b'`)
		case "bad-tenant":
			oauth.badTenant.Store(true)
		case "reset":
			oauth.badTenant.Store(false)
			_, err = f.Pool.Exec(ctx, f.Access, `UPDATE np_extseat SET revoked_at=NULL WHERE agent_id='seat-a'`)
		case "counts":
			var users, agents, sessions int
			row, e := f.Pool.QueryRow(ctx, f.Access, `SELECT (SELECT count(*) FROM np_user),(SELECT count(*) FROM np_agent),(SELECT count(*) FROM np_extconsole_session)`)
			if e != nil {
				return e
			}
			if e = row.Scan(&users, &agents, &sessions); e != nil {
				return e
			}
			emit(map[string]any{"users": users, "agents": agents, "sessions": sessions, "exchanges": oauth.exchanges.Load()})
			continue
		default:
			return errors.New("unknown test command")
		}
		if err != nil {
			return err
		}
		emit(map[string]bool{"ok": true})
	}
	return scanner.Err()
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "local external Console fixture failed")
		os.Exit(1)
	}
}
