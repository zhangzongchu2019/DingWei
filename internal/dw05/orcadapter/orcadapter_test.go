package orcadapter_test

import (
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/orcadapter"
)

// contextFixture 造一份 agent-context 夹具：schemaVersion 加命令册。
func contextFixture(version int, commands []string) string {
	type cmd struct {
		Command string `json:"command"`
	}
	doc := struct {
		SchemaVersion int   `json:"schemaVersion"`
		Commands      []cmd `json:"commands"`
	}{SchemaVersion: version}
	for _, c := range commands {
		doc.Commands = append(doc.Commands, cmd{Command: c})
	}
	b, _ := json.Marshal(doc)
	return string(b)
}

func okEnvelope(result string) string {
	return `{"id":"x","ok":true,"result":` + result + `}`
}

// TestAD001_S10_SchemaDriftTurnsRed 核 S10：schemaVersion 与 adapter 钉的版本
// 不符时契约测试必须失败。
func TestAD001_S10_SchemaDriftTurnsRed(t *testing.T) {
	ctx := context.Background()
	all := orcadapter.RequiredCommands()

	// 对齐时通过。
	good := orcadapter.New(orcadapter.MapRunner{
		"agent-context --json": contextFixture(orcadapter.PinnedSchemaVersion, all),
	})
	if err := good.CheckContract(ctx); err != nil {
		t.Fatalf("版本对齐时不该失败: %v", err)
	}

	// 把 schemaVersion 改一位：必须转红。
	drifted := orcadapter.New(orcadapter.MapRunner{
		"agent-context --json": contextFixture(orcadapter.PinnedSchemaVersion+1, all),
	})
	if err := drifted.CheckContract(ctx); !errors.Is(err, orcadapter.ErrSchemaDrift) {
		t.Fatalf("schemaVersion 改一位之后必须转红，实为 %v", err)
	}

	// 少一条依赖的只读命令：也必须转红。
	missing := orcadapter.New(orcadapter.MapRunner{
		"agent-context --json": contextFixture(orcadapter.PinnedSchemaVersion, all[1:]),
	})
	err := missing.CheckContract(ctx)
	if !errors.Is(err, orcadapter.ErrCommandMissing) {
		t.Fatalf("依赖命令不在册必须转红，实为 %v", err)
	}
	if !strings.Contains(err.Error(), all[0]) {
		t.Fatalf("错误里应点明缺的是哪一条: %v", err)
	}
}

// TestAD001_S08_TwoHopResolutionAndNoProject 核 S08：
// agent list 不含 projectId 时经 worktreeId 二跳；projectId 为 null 时按 repoId
// 补齐；folder 形状的工作区返回「无项目」而不是报错。
func TestAD001_S08_TwoHopResolutionAndNoProject(t *testing.T) {
	ctx := context.Background()

	runner := orcadapter.MapRunner{
		"agent list --json": okEnvelope(`{"agents":[
            {"orcaSessionId":null,"kind":"terminal","agent":"agent-a","state":"done",
             "worktreeId":"folder:00000001","workspace":"workspace-a","hostId":"local"},
            {"orcaSessionId":"s1","kind":"agent","agent":"agent-a","state":"running",
             "worktreeId":"wt-null-project","workspace":"workspace-b","hostId":"local"},
            {"orcaSessionId":"s2","kind":"agent","agent":"agent-a","state":"running",
             "worktreeId":"wt-with-project","workspace":"workspace-b","hostId":"local"}]}`),
		"worktree show --worktree id:wt-null-project --json": okEnvelope(
			`{"worktree":{"id":"wt-null-project","repoId":"repo-1","projectId":null,
               "hostId":"local","path":"/tmp/a"}}`),
		"worktree show --worktree id:wt-with-project --json": okEnvelope(
			`{"worktree":{"id":"wt-with-project","repoId":"repo-1",
               "projectId":"github:example/repo","hostId":"local","path":"/tmp/b"}}`),
		"project list --json": okEnvelope(
			`{"projects":[{"id":"github:example/repo","kind":"git",
               "gitRemoteIdentity":{"canonicalKey":"github.com/zhangzongchu2019/dingwei"},
               "sourceRepoIds":["repo-1"]}]}`),
	}
	a := orcadapter.New(runner)

	agents, err := a.Agents(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(agents) != 3 {
		t.Fatalf("应读到 3 个 agent，实为 %d", len(agents))
	}

	// folder 形状 → 无项目，不报错。
	got, err := a.ProjectOfAgent(ctx, agents[0])
	if err != nil {
		t.Fatalf("folder 形状的工作区不该报错: %v", err)
	}
	if got != orcadapter.NoProject {
		t.Fatalf("folder 形状应返回「无项目」，实为 %q", got)
	}
	if !orcadapter.IsFolderWorkspace(agents[0].WorktreeID) {
		t.Fatal("folder:* 应被识别为 folder 形状")
	}

	// projectId 为 null → 按 repoId 二跳补齐。
	got, err = a.ProjectOfAgent(ctx, agents[1])
	if err != nil {
		t.Fatal(err)
	}
	if got != "github:example/repo" {
		t.Fatalf("projectId 为 null 时应由 repoId 补齐，实为 %q", got)
	}

	// projectId 非空 → 直接用。
	got, err = a.ProjectOfAgent(ctx, agents[2])
	if err != nil {
		t.Fatal(err)
	}
	if got != "github:example/repo" {
		t.Fatalf("实为 %q", got)
	}
}

// TestAD001_S10_UnknownRuntimeRejectedNotEmptyList 核 S10 的另一半：
// 未知 runtime 环境标识必须被拒，而不是回空列表。
func TestAD001_S10_UnknownRuntimeRejectedNotEmptyList(t *testing.T) {
	ctx := context.Background()
	a := orcadapter.New(orcadapter.MapRunner{
		"environment list --json": okEnvelope(`{"environments":[{"id":"local"}]}`),
	})
	if _, err := a.ResolveRuntime(ctx, "runtime:nope"); !errors.Is(err, orcadapter.ErrUnknownRuntime) {
		t.Fatalf("未知 runtime 必须被拒，实为 %v", err)
	}
	if _, err := a.ResolveRuntime(ctx, "local"); !errors.Is(err, orcadapter.ErrUnknownRuntime) {
		t.Fatalf("不是 runtime 形状的标识也该被拒，实为 %v", err)
	}
	if got, err := a.ResolveRuntime(ctx, "runtime:local"); err != nil || got != "local" {
		t.Fatalf("在册的 runtime 应解析得出: %q %v", got, err)
	}
}

// TestAD001_S10_AgentShapeHasNoProjectID 核「adapter 的投影里压根没有
// projectId 字段」——它没有，不是它是空的。
func TestAD001_S10_AgentShapeHasNoProjectID(t *testing.T) {
	b, err := json.Marshal(orcadapter.Agent{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "projectId") {
		t.Fatalf("Agent 投影里不该有 projectId: %s", b)
	}
}

// TestAD001_S08_S10_AgainstRealOrcaCLI 对**真实** Orca CLI 跑同一套判据。
//
// 跳过条件：PATH 里没有 orca 可执行文件。两套用的是同一份解析代码，
// 这是「同一判据、只换输入源」。
func TestAD001_S08_S10_AgainstRealOrcaCLI(t *testing.T) {
	if _, err := exec.LookPath("orca"); err != nil {
		t.Skip("跳过：PATH 里没有 orca（用例名 TestAD001_S08_S10_AgainstRealOrcaCLI）")
	}
	ctx := context.Background()
	a := orcadapter.New(orcadapter.CLIRunner{})

	if err := a.CheckContract(ctx); err != nil {
		t.Fatalf("[DW05-MUT-T-24] 对真实 CLI 的契约核对失败（接口漂移即红）: %v", err)
	}

	agents, err := a.Agents(ctx)
	if err != nil {
		t.Fatalf("agent list: %v", err)
	}
	for _, ag := range agents {
		// 🔴 真实 agent list 不给 projectId：必须经 worktreeId 二跳，
		// 且 folder 形状与无项目身份都不得报错。
		if _, err := a.ProjectOfAgent(ctx, ag); err != nil {
			t.Fatalf("解析 agent %q 的项目身份报错了（应返回「无项目」而不是报错）: %v",
				ag.WorktreeID, err)
		}
	}
	if _, err := a.ResolveRuntime(ctx, "runtime:definitely-not-a-real-env"); !errors.Is(
		err, orcadapter.ErrUnknownRuntime) {
		t.Fatalf("真实 CLI 上未知 runtime 也必须被拒，实为 %v", err)
	}
}
