package kbpocdemo

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/kbpoc"
)

type durableAudit struct {
	mu     sync.Mutex
	file   *os.File
	failed atomic.Bool
}

func openAudit(path string) (*durableAudit, error) {
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return nil, e
	}
	return &durableAudit{file: f}, nil
}
func (a *durableAudit) AppendKnowledgeAudit(_ context.Context, q kbpoc.QueryAudit) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.failed.Load() {
		return fmt.Errorf("audit unavailable")
	}
	raw, e := json.Marshal(q)
	if e == nil {
		_, e = a.file.Write(append(raw, '\n'))
	}
	if e == nil {
		e = a.file.Sync()
	}
	if e != nil {
		a.failed.Store(true)
	}
	return e
}
func (a *durableAudit) Close() error { a.mu.Lock(); defer a.mu.Unlock(); return a.file.Close() }

type session struct {
	name string
	ctx  context.Context
}
type Demo struct {
	providers map[string]*kbpoc.Provider
	sessions  map[string]session
	audit     *durableAudit
}

func randomToken() (string, error) {
	var b [24]byte
	_, e := rand.Read(b[:])
	return hex.EncodeToString(b[:]), e
}
func (d *Demo) Close() error { return d.audit.Close() }

// SessionPaths exposes only explicitly synthetic startup sessions, never real identities.
func (d *Demo) SessionPaths() map[string]string {
	m := map[string]string{}
	for token, s := range d.sessions {
		m[s.name] = "/s/" + token + "/"
	}
	return m
}

// Search uses K2 independently per fixed ref, then takes the global top five.
func (d *Demo) Search(ctx context.Context, q string) ([]kbpoc.SearchHit, error) {
	hits := []kbpoc.SearchHit{}
	for _, ref := range []string{kbpoc.RefMain, kbpoc.RefPreprod, kbpoc.RefRulings, kbpoc.RefTasks} {
		page, e := d.providers[ref].QueryPage(ctx, q, 5, "")
		if e != nil && e != kbpoc.ErrHidden {
			return nil, kbpoc.ErrHidden
		}
		hits = append(hits, page.Hits...)
	}
	if d.audit.failed.Load() {
		return nil, kbpoc.ErrHidden
	}
	sort.Slice(hits, func(i, j int) bool {
		a, b := hits[i], hits[j]
		if a.Score != b.Score {
			return a.Score > b.Score
		}
		return coordinate(a) < coordinate(b)
	})
	if len(hits) > 5 {
		hits = hits[:5]
	}
	return hits, nil
}
func coordinate(h kbpoc.SearchHit) string {
	a := h.Anchor
	return a.Ref + "@" + a.Commit + ":" + a.Path + "#" + a.Chunk
}

type viewHit struct{ Coordinate, Snippet, URL string }
type page struct {
	Identity, Query, Status, Detail, SearchPath string
	Sessions                                    map[string]string
	Hits                                        []viewHit
}

// Returning a string preserves html/template contextual escaping. Mutation tests
// remove precisely this protection and assert an injected DOM node is absent.
func escaped(value string) any { return value }

var view = template.Must(template.New("demo").Funcs(template.FuncMap{"escaped": escaped}).Parse(`<!doctype html><html lang="zh-CN"><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>K3 隔离只读演示</title>
<body><h1>K3 隔离只读演示</h1><p>仅合成测试身份；子串检索，不是语义检索。无生产 Console、PWA 或用户登录。</p><nav>{{range $name,$path := .Sessions}}<a data-identity="{{$name}}" href="{{$path}}">切换 {{$name}}</a> {{end}}</nav>
<p id="identity">{{.Identity}}</p><form method="get" action="{{.SearchPath}}"><label>查询 <input name="q" value="{{.Query}}" maxlength="256"></label><button>查询</button></form><p id="status">{{.Status}}</p>
<ol id="hits">{{range .Hits}}<li><a class="coordinate" href="{{.URL}}">{{.Coordinate}}</a><pre class="snippet">{{escaped .Snippet}}</pre></li>{{end}}</ol><pre id="detail">{{escaped .Detail}}</pre></body></html>`))

// ServeHTTP contains no write API. All responses, including errors and identity
// switches, are no-store; no JS, SW, local/sessionStorage or CacheStorage writes.
func (d *Demo) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "只读演示：方法被拒绝", http.StatusMethodNotAllowed)
		return
	}
	if len(r.URL.RawQuery) > 4096 {
		http.Error(w, "请求无效", 400)
		return
	}
	if d.audit.failed.Load() {
		http.Error(w, "NOT_FOUND_OR_HIDDEN", 404)
		return
	}
	if r.URL.Path == "/" {
		if r.Method == http.MethodHead {
			return
		}
		view.Execute(w, page{Sessions: d.SessionPaths(), Status: "请选择合成测试身份"})
		return
	}
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) != 4 || parts[1] != "s" || (parts[3] != "" && parts[3] != "fetch") {
		http.NotFound(w, r)
		return
	}
	s, ok := d.sessions[parts[2]]
	if !ok {
		http.NotFound(w, r)
		return
	}
	// HEAD is side-effect-free even with query parameters: no retrieval or audit.
	if r.Method == http.MethodHead {
		return
	}
	ctx, cancel := context.WithTimeout(s.ctx, 5*time.Second)
	defer cancel()
	v := page{Identity: s.name, SearchPath: "/s/" + parts[2] + "/", Query: r.URL.Query().Get("q"), Sessions: d.SessionPaths()}
	if parts[3] == "fetch" {
		p, ok := d.providers[r.URL.Query().Get("ref")]
		if !ok {
			http.Error(w, "NOT_FOUND_OR_HIDDEN", 404)
			return
		}
		body, e := p.Fetch(ctx, r.URL.Query().Get("source"))
		if e != nil || d.audit.failed.Load() {
			http.Error(w, "NOT_FOUND_OR_HIDDEN", 404)
			return
		}
		v.Detail = body.Text
	} else if v.Query != "" {
		if len(v.Query) > 256 {
			http.Error(w, "请求无效", 400)
			return
		}
		hits, e := d.Search(ctx, v.Query)
		if e != nil {
			http.Error(w, "NOT_FOUND_OR_HIDDEN", 404)
			return
		}
		for _, h := range hits {
			q := url.Values{"ref": {h.Anchor.Ref}, "source": {h.Reference}}
			v.Hits = append(v.Hits, viewHit{coordinate(h), h.Snippet, "/s/" + parts[2] + "/fetch?" + q.Encode()})
		}
		v.Status = fmt.Sprintf("Top5 命中 %d", len(hits))
	}
	if e := view.Execute(w, v); e != nil {
		return
	} // client disconnect; never log body/query
}
