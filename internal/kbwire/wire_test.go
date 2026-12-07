package kbwire

// KB-011/落点甲装配缝测试：真实四 ref fixture 镜像上装配受权读者面，
// 钉住主体只来自受信传递、断言角色不被采信、ServiceAccount 拒、零授权统一拒绝、
// fetch 按 ref 路由＋跨主体引用拒、fail-closed 审计、换代刷新。

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/datad"
	"github.com/zhangzongchu2019/dingwei/internal/kbpoc"
)

type wireAudit struct {
	mu      sync.Mutex
	entries []kbpoc.QueryAudit
	fail    bool
}

func (a *wireAudit) AppendKnowledgeAudit(_ context.Context, e kbpoc.QueryAudit) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.fail {
		return errors.New("private-backend-detail-must-not-escape")
	}
	a.entries = append(a.entries, e)
	return nil
}

func gitc(t *testing.T, dir string, args ...string) string {
	t.Helper()
	c := exec.Command("/usr/bin/git", args...)
	c.Dir = dir
	c.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + dir, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_NO_REPLACE_OBJECTS=1", "GIT_TERMINAL_PROMPT=0", "GIT_AUTHOR_NAME=fixture", "GIT_AUTHOR_EMAIL=fixture@example.invalid", "GIT_COMMITTER_NAME=fixture", "GIT_COMMITTER_EMAIL=fixture@example.invalid", "GIT_AUTHOR_DATE=2026-01-01T00:00:00Z", "GIT_COMMITTER_DATE=2026-01-01T00:00:00Z", "TZ=UTC"}
	b, e := c.CombinedOutput()
	if e != nil {
		t.Fatalf("fixture git failed: %v: %s", e, b)
	}
	return strings.TrimSpace(string(b))
}

var fixtureRefs = []string{kbpoc.RefMain, kbpoc.RefPreprod, kbpoc.RefRulings, kbpoc.RefTasks}

type wireFixture struct {
	root       string
	index      string
	owners     string
	adapter    *ReadAdapter
	audit      *wireAudit
	builder    *kbpoc.Builder
	repository string
}

// buildWireFixture 制备私有 0700 sandbox＋四 ref bare 镜像＋已发布整代＋0600 owner 映射，
// 再经 NewReadAdapter 装配受权读者面（与生产 cmd 同一装配缝）。
func buildWireFixture(t *testing.T) *wireFixture {
	t.Helper()
	root := t.TempDir()
	if e := os.Chmod(root, 0700); e != nil {
		t.Fatal(e)
	}
	source := filepath.Join(root, "source")
	if e := os.Mkdir(source, 0700); e != nil {
		t.Fatal(e)
	}
	gitc(t, source, "init", "--template=", "-b", "main")
	if e := os.MkdirAll(filepath.Join(source, "runbooks"), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(source, "runbooks", "guide.md"), []byte("# Guide\nneedle public answer.\n"), 0600); e != nil {
		t.Fatal(e)
	}
	gitc(t, source, "add", ".")
	gitc(t, source, "commit", "-qm", "fixture")
	id := gitc(t, source, "rev-parse", "HEAD")
	bare := filepath.Join(root, "reader.git")
	gitc(t, root, "clone", "--bare", "--no-hardlinks", "--no-local", "--depth=1", "file://"+source, bare)
	if e := os.WriteFile(filepath.Join(bare, "config"), []byte("[core]\n\trepositoryformatversion = 0\n\tfilemode = true\n\tbare = true\n"), 0600); e != nil {
		t.Fatal(e)
	}
	pins := map[string]string{}
	for _, ref := range fixtureRefs {
		gitc(t, bare, "update-ref", "refs/heads/"+ref, id)
		pins[ref] = id
	}
	reader, e := kbpoc.NewGitReader(kbpoc.ReaderConfig{Sandbox: root, Bare: bare, RepositoryID: "fixture-repo", Pins: pins})
	if e != nil {
		t.Fatal(e)
	}
	index := filepath.Join(root, "index")
	if e := os.Mkdir(index, 0700); e != nil {
		t.Fatal(e)
	}
	now := func() time.Time { return time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC) }
	builder, e := kbpoc.NewBuilder(root, index, "fixture-enterprise", "fixture-repo", kbpoc.DefaultBudget(), now)
	if e != nil {
		t.Fatal(e)
	}
	for _, ref := range fixtureRefs {
		snap, e := reader.ResolveLocal(context.Background(), ref)
		if e != nil {
			t.Fatal(e)
		}
		entries, e := reader.ListTree(context.Background(), snap)
		if e != nil {
			t.Fatal(e)
		}
		trust := kbpoc.TrustedMetadata{Enterprise: "fixture-enterprise", Owners: map[string]string{"fixture-owner": "fixture-enterprise"}, OwnerDomains: map[string]string{"fixture-owner": "D1"}, Types: map[string]bool{"spec": true}, Documents: map[string]kbpoc.Meta{}}
		for _, entry := range entries {
			if ok, _ := kbpoc.CheckPath(ref, entry.Path, entry.Mode); !ok {
				continue
			}
			trust.Documents[kbpoc.MetadataKey(snap, entry.Path)] = kbpoc.Meta{DomainLevel: "D1", OwnerKey: "fixture-owner", Visibility: "restricted", Type: "spec", Version: snap.Commit, UpdatedAt: snap.UpdatedAt, State: "active", Anchors: []kbpoc.Anchor{{Type: "artifact", Ref: ref, Commit: snap.Commit, Path: entry.Path, BlobID: entry.BlobID}}}
		}
		gate, e := kbpoc.NewAdmissionGate(snap, entries, trust)
		if e != nil {
			t.Fatal(e)
		}
		if e := builder.RebuildLocal(context.Background(), snap, reader, gate); e != nil {
			t.Fatal(e)
		}
	}
	owners := filepath.Join(root, "owners.json")
	ownersBody := `{"revision":"r1","principals":{"zzc-pm-2642":{"revision":"r1","grants":[{"owner_key":"fixture-owner","domain":"D1","visibility":"restricted"}]}}}`
	if e := os.WriteFile(owners, []byte(ownersBody), 0600); e != nil {
		t.Fatal(e)
	}
	audit := &wireAudit{}
	adapter, e := NewReadAdapter(ReadConfig{Sandbox: root, IndexRoot: index, Enterprise: "fixture-enterprise", Repository: "fixture-repo", OwnersFile: owners, Audit: audit, Now: now, Budget: kbpoc.DefaultBudget()})
	if e != nil {
		t.Fatal(e)
	}
	return &wireFixture{root: root, index: index, owners: owners, adapter: adapter, audit: audit, builder: builder, repository: "fixture-repo"}
}

func conveyedCtx(principal string, serviceAccount bool, role string) context.Context {
	return datad.WithConveyedIdentity(context.Background(), datad.ConveyedIdentity{Principal: principal, ServiceAccount: serviceAccount, Role: role})
}

func asPage(t *testing.T, v any) kbpoc.SearchPage {
	t.Helper()
	p, ok := v.(kbpoc.SearchPage)
	if !ok {
		t.Fatalf("query 结果应为 SearchPage: %T", v)
	}
	return p
}

// 获权主体（owner 映射有授权）⇒ 命中，坐标含 ref@commit:path#chunk。
func TestReadAdapterAuthorizedQuery(t *testing.T) {
	f := buildWireFixture(t)
	v, err := f.adapter.QueryPage(conveyedCtx("zzc-pm-2642", false, ""), "needle", 5, "")
	if err != nil {
		t.Fatalf("获权主体检索应成功: %v", err)
	}
	page := asPage(t, v)
	if len(page.Hits) == 0 {
		t.Fatalf("获权主体应有命中")
	}
	for _, h := range page.Hits {
		a := h.Anchor
		if !strings.Contains(a.Ref+"@"+a.Commit+":"+a.Path+"#"+a.Chunk, "@") || len(a.Commit) != 40 {
			t.Fatalf("命中坐标须含完整 commit: %+v", a)
		}
		if !strings.Contains(h.Snippet, "needle") {
			t.Fatalf("命中 snippet 应含查询词: %q", h.Snippet)
		}
	}
	if len(f.audit.entries) == 0 {
		t.Fatalf("成功读取必须有审计（KB-008）")
	}
}

// 零授权主体 ⇒ 统一 NOT_FOUND_OR_HIDDEN，不泄露存在性。
func TestReadAdapterZeroGrantUnifiedDeny(t *testing.T) {
	f := buildWireFixture(t)
	_, err := f.adapter.QueryPage(conveyedCtx("zzc-nobody-2642", false, ""), "needle", 5, "")
	if !errors.Is(err, datad.ErrKBHidden) {
		t.Fatalf("零授权主体须统一拒绝: %v", err)
	}
}

// ServiceAccount 主体 ⇒ 统一拒绝（服务账号不得代用户）。
func TestReadAdapterServiceAccountDenied(t *testing.T) {
	f := buildWireFixture(t)
	_, err := f.adapter.QueryPage(conveyedCtx("zzc-pm-2642", true, ""), "needle", 5, "")
	if !errors.Is(err, datad.ErrKBHidden) {
		t.Fatalf("ServiceAccount 须统一拒绝: %v", err)
	}
}

// 无受信主体注入 ⇒ 统一拒绝（绝不从参数/正文取主体）。
func TestReadAdapterNoConveyedIdentityDenied(t *testing.T) {
	f := buildWireFixture(t)
	_, err := f.adapter.QueryPage(context.Background(), "needle", 5, "")
	if !errors.Is(err, datad.ErrKBHidden) {
		t.Fatalf("无受信主体须统一拒绝: %v", err)
	}
}

// 断言角色不被采信：零授权主体即使带 role=coordinator 仍统一拒绝（授权只取 owner 映射）。
func TestReadAdapterAssertionRoleNotTrusted(t *testing.T) {
	f := buildWireFixture(t)
	_, err := f.adapter.QueryPage(conveyedCtx("zzc-nobody-2642", false, "coordinator"), "needle", 5, "")
	if !errors.Is(err, datad.ErrKBHidden) {
		t.Fatalf("断言角色不得抬升授权: %v", err)
	}
	// ConveyedPrincipalSource 只取 Principal/ServiceAccount，NPIdentity 无角色字段。
	id, e := ConveyedPrincipalSource{}.AuthenticatedNPIdentity(conveyedCtx("zzc-pm-2642", false, "coordinator"))
	if e != nil || id.Principal != "zzc-pm-2642" || id.ServiceAccount {
		t.Fatalf("受信主体源只取 principal: %+v %v", id, e)
	}
}

// fetch 按 ref 路由；跨主体引用拒（source 封条绑定主体）。
func TestReadAdapterFetchAndCrossPrincipalDenied(t *testing.T) {
	f := buildWireFixture(t)
	v, err := f.adapter.QueryPage(conveyedCtx("zzc-pm-2642", false, ""), "needle", 5, "")
	if err != nil {
		t.Fatal(err)
	}
	page := asPage(t, v)
	hit := page.Hits[0]
	doc, err := f.adapter.Fetch(conveyedCtx("zzc-pm-2642", false, ""), hit.Anchor.Ref, hit.Reference)
	if err != nil {
		t.Fatalf("同主体 fetch 应成功: %v", err)
	}
	fr, ok := doc.(kbpoc.FetchResult)
	if !ok || !strings.Contains(fr.Text, "needle") {
		t.Fatalf("fetch 详情形状/正文: %T", doc)
	}
	// 另一主体（零授权）持同一引用 ⇒ 拒。
	if _, err := f.adapter.Fetch(conveyedCtx("zzc-nobody-2642", false, ""), hit.Anchor.Ref, hit.Reference); !errors.Is(err, datad.ErrKBHidden) {
		t.Fatalf("跨主体引用须拒: %v", err)
	}
	// 未知 ref ⇒ 统一拒绝。
	if _, err := f.adapter.Fetch(conveyedCtx("zzc-pm-2642", false, ""), "review/other/branch", hit.Reference); !errors.Is(err, datad.ErrKBHidden) {
		t.Fatalf("未知 ref 须统一拒绝: %v", err)
	}
}

// fail-closed 审计：审计不可用 ⇒ 不产生无审计成功读取（KB-008）。
func TestReadAdapterFailClosedAudit(t *testing.T) {
	f := buildWireFixture(t)
	f.audit.mu.Lock()
	f.audit.fail = true
	f.audit.mu.Unlock()
	_, err := f.adapter.QueryPage(conveyedCtx("zzc-pm-2642", false, ""), "needle", 5, "")
	if !errors.Is(err, datad.ErrKBHidden) {
		t.Fatalf("审计不可用须拒读: %v", err)
	}
}

// 装配缺审计/now ⇒ fail-closed 拒绝装配。
func TestNewReadAdapterRequiresAuditAndNow(t *testing.T) {
	if _, err := NewReadAdapter(ReadConfig{Sandbox: "/tmp/x", IndexRoot: "/tmp/x/index", Enterprise: "e", Repository: "r", OwnersFile: "/tmp/o.json", Now: time.Now}); err == nil {
		t.Fatalf("缺审计须装配失败")
	}
}
