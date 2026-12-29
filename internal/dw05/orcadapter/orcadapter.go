// Package orcadapter 把**所有** Orca 调用收在一处。
//
// 两条判据（DW05-AD-001-S08、S10）：
//
//   - adapter MUST 经 worktreeId 二跳解析，并对无项目身份的工作区返回
//     「无项目」而不是报错；任何判定 MUST NOT 依赖 Orca 的 project 做校验。
//   - `agent-context` 的 schemaVersion 与 adapter 钉的版本不符、或 adapter
//     依赖的任一只读命令不在册时，契约测试 MUST 失败；系统 MUST NOT fork Orca。
//
// 🔴 为什么必须自己钉版本：Orca 的命令模式里 stability／deprecated／
// experimental 出现 0 次，稳定性无法从它自己的声明里读出来。
//
// 🔴 常态路径只用只读命令。写操作只在建站时用，不进本包。
package orcadapter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"sort"
	"strings"
)

// PinnedSchemaVersion 是 adapter 钉死的 agent-context schemaVersion。
const PinnedSchemaVersion = 1

// RequiredCommands 是 adapter 依赖的只读命令。少任何一条即判接口漂移。
func RequiredCommands() []string {
	return []string{
		"project list", "project setups",
		"repo list", "repo show",
		"worktree list", "worktree show", "worktree current",
		"agent list", "agent show",
		"host list", "environment list",
	}
}

// 可区分的错误。
var (
	// ErrSchemaDrift 是 schemaVersion 与钉的版本不符。
	ErrSchemaDrift = errors.New("dw05/orcadapter: agent-context schemaVersion 与钉死版本不符")
	// ErrCommandMissing 是依赖的只读命令不在册。
	ErrCommandMissing = errors.New("dw05/orcadapter: 依赖的只读命令不在册")
	// ErrUnknownRuntime 是未知的 runtime:<id>。
	//
	// 🔴 它 MUST 被拒而不是回空列表：回空列表会让「这个环境不存在」与
	// 「这个环境里什么都没有」互相冒充。
	ErrUnknownRuntime = errors.New("dw05/orcadapter: 未知的 runtime 环境标识")
	// ErrCallFailed 是命令本身跑失败。
	ErrCallFailed = errors.New("dw05/orcadapter: Orca 命令失败")
)

// Runner 是跑一条 Orca 命令并拿回 stdout 的口子。
//
// 抽成接口是为了让契约测试既能跑真实 CLI，也能用固定夹具跑形状断言——
// 两者用的是同一套解析代码，这是「同一判据、只换输入源」。
type Runner interface {
	Run(ctx context.Context, args ...string) ([]byte, error)
}

// CLIRunner 跑真实的 orca 可执行文件。
type CLIRunner struct{ Bin string }

// Run 实现 Runner。
//
// 🔴 退出码非零时若 stdout 仍是一份 JSON 外壳，就把它原样交上去而不是报
// 「命令失败」：Orca 把 invalid_argument 一类的拒绝写在 `ok:false` 的
// `error.code` 里，退出码只有 0 和 1 两个值。吞掉 stdout 等于把可区分的
// 拒绝原因降级成一句「失败」。
func (r CLIRunner) Run(ctx context.Context, args ...string) ([]byte, error) {
	bin := r.Bin
	if bin == "" {
		bin = "orca"
	}
	out, err := exec.CommandContext(ctx, bin, args...).Output()
	if err != nil {
		if json.Valid(out) {
			return out, nil
		}
		return out, fmt.Errorf("%w: orca %s: %v", ErrCallFailed, strings.Join(args, " "), err)
	}
	return out, nil
}

// MapRunner 按「命令行拼起来的字符串 → 输出」回放固定夹具。
type MapRunner map[string]string

// Run 实现 Runner。
func (m MapRunner) Run(_ context.Context, args ...string) ([]byte, error) {
	key := strings.Join(args, " ")
	v, ok := m[key]
	if !ok {
		return nil, fmt.Errorf("%w: 夹具里没有 %q", ErrCallFailed, key)
	}
	return []byte(v), nil
}

// envelope 是 Orca CLI 的统一外壳。
type envelope struct {
	OK     bool            `json:"ok"`
	Error  json.RawMessage `json:"error"`
	Result json.RawMessage `json:"result"`
}

// Adapter 是唯一的 Orca 调用面。
type Adapter struct{ run Runner }

// New 造一个 adapter。
func New(r Runner) *Adapter { return &Adapter{run: r} }

func (a *Adapter) call(ctx context.Context, out any, args ...string) error {
	raw, err := a.run.Run(ctx, append(args, "--json")...)
	if err != nil {
		return err
	}
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return fmt.Errorf("%w: 解析外壳: %v", ErrCallFailed, err)
	}
	if !env.OK {
		return fmt.Errorf("%w: orca %s 回 ok=false: %s",
			ErrCallFailed, strings.Join(args, " "), string(env.Error))
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(env.Result, out)
}

// SchemaVersion 读 agent-context 的 schemaVersion 与命令册。
func (a *Adapter) SchemaVersion(ctx context.Context) (int, []string, error) {
	// agent-context 不走统一外壳：它自己就是顶层对象。
	raw, err := a.run.Run(ctx, "agent-context", "--json")
	if err != nil {
		return 0, nil, err
	}
	var ctxDoc struct {
		SchemaVersion int `json:"schemaVersion"`
		Commands      []struct {
			Command string `json:"command"`
		} `json:"commands"`
	}
	if err := json.Unmarshal(raw, &ctxDoc); err != nil {
		return 0, nil, fmt.Errorf("%w: 解析 agent-context: %v", ErrCallFailed, err)
	}
	cmds := make([]string, 0, len(ctxDoc.Commands))
	for _, c := range ctxDoc.Commands {
		cmds = append(cmds, c.Command)
	}
	sort.Strings(cmds)
	return ctxDoc.SchemaVersion, cmds, nil
}

// CheckContract 跑一次接口契约核对。
//
// 🔴 schemaVersion 不符或任一依赖命令不在册即返回错误——契约测试据此转红。
func (a *Adapter) CheckContract(ctx context.Context) error {
	version, cmds, err := a.SchemaVersion(ctx)
	if err != nil {
		return err
	}
	if version != PinnedSchemaVersion {
		return fmt.Errorf("%w: 实为 %d，钉的是 %d",
			ErrSchemaDrift, version, PinnedSchemaVersion)
	}
	index := make(map[string]struct{}, len(cmds))
	for _, c := range cmds {
		index[c] = struct{}{}
	}
	var missing []string
	for _, need := range RequiredCommands() {
		if _, ok := index[need]; !ok {
			missing = append(missing, need)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("%w: %s", ErrCommandMissing, strings.Join(missing, ", "))
	}
	return nil
}

// Worktree 是 worktree show／current 的最小投影。
type Worktree struct {
	ID        string  `json:"id"`
	RepoID    string  `json:"repoId"`
	ProjectID *string `json:"projectId"` // 🔴 允许为 null
	HostID    string  `json:"hostId"`
	Path      string  `json:"path"`
}

// Agent 是 agent list 的最小投影。
//
// 🔴 这里**没有** ProjectID 字段，因为 Orca 的 agent list 不给它：
// 想知道项目归属必须经 worktreeId 二跳。把字段写进来再填空值，
// 等于让「它没有」与「它是空的」互相冒充。
type Agent struct {
	OrcaSessionID *string `json:"orcaSessionId"`
	Kind          string  `json:"kind"`
	Agent         string  `json:"agent"`
	State         string  `json:"state"`
	WorktreeID    string  `json:"worktreeId"`
	Workspace     string  `json:"workspace"`
	HostID        string  `json:"hostId"`
}

// Repo 是 repo list／show 的最小投影。
type Repo struct {
	ID                string `json:"id"`
	Path              string `json:"path"`
	GitRemoteIdentity struct {
		CanonicalKey string `json:"canonicalKey"`
	} `json:"gitRemoteIdentity"`
}

// Project 是 project list 的最小投影。
type Project struct {
	ID                string `json:"id"`
	Kind              string `json:"kind"`
	GitRemoteIdentity struct {
		CanonicalKey string `json:"canonicalKey"`
	} `json:"gitRemoteIdentity"`
	SourceRepoIDs []string `json:"sourceRepoIds"`
}

// Agents 列出 agent。
func (a *Adapter) Agents(ctx context.Context) ([]Agent, error) {
	var res struct {
		Agents []Agent `json:"agents"`
	}
	if err := a.call(ctx, &res, "agent", "list"); err != nil {
		return nil, err
	}
	return res.Agents, nil
}

// Repos 列出仓库。
func (a *Adapter) Repos(ctx context.Context) ([]Repo, error) {
	var res struct {
		Repos []Repo `json:"repos"`
	}
	if err := a.call(ctx, &res, "repo", "list"); err != nil {
		return nil, err
	}
	return res.Repos, nil
}

// Projects 列出项目。
func (a *Adapter) Projects(ctx context.Context) ([]Project, error) {
	var res struct {
		Projects []Project `json:"projects"`
	}
	if err := a.call(ctx, &res, "project", "list"); err != nil {
		return nil, err
	}
	return res.Projects, nil
}

// CurrentWorktree 取当前工作树。
func (a *Adapter) CurrentWorktree(ctx context.Context) (Worktree, error) {
	var res struct {
		Worktree Worktree `json:"worktree"`
	}
	if err := a.call(ctx, &res, "worktree", "current"); err != nil {
		return Worktree{}, err
	}
	return res.Worktree, nil
}

// WorktreeSelector 把一个 worktreeId 变成 `orca worktree show --worktree` 认的
// 选择器。
func WorktreeSelector(worktreeID string) string {
	if strings.Contains(worktreeID, ":") &&
		(IsFolderWorkspace(worktreeID) || strings.HasPrefix(worktreeID, "id:") ||
			strings.HasPrefix(worktreeID, "identity:") ||
			strings.HasPrefix(worktreeID, "path:") ||
			strings.HasPrefix(worktreeID, "name:") ||
			strings.HasPrefix(worktreeID, "branch:")) {
		return worktreeID
	}
	return "id:" + worktreeID
}

// ShowWorktree 取某个工作树。id 可以是裸 worktreeId，也可以是现成的选择器。
func (a *Adapter) ShowWorktree(ctx context.Context, id string) (Worktree, error) {
	var res struct {
		Worktree Worktree `json:"worktree"`
	}
	if err := a.call(ctx, &res, "worktree", "show", "--worktree", WorktreeSelector(id)); err != nil {
		return Worktree{}, err
	}
	return res.Worktree, nil
}

// NoProject 是「这个工作区没有项目身份」。它是一个**正常结果**，不是错误。
const NoProject = ""

// IsFolderWorkspace 报一个 worktreeId 是不是 folder 形状。
//
// folder:* 与 folder-workspace:* 的工作区压根不进 project list，
// 对它们问项目身份 MUST 返回「无项目」而不是报错。
func IsFolderWorkspace(worktreeID string) bool {
	return strings.HasPrefix(worktreeID, "folder:") ||
		strings.HasPrefix(worktreeID, "folder-workspace:")
}

// ProjectOfAgent 经 worktreeId 二跳解析一个 agent 的项目身份。
//
// 返回 NoProject（空串）表示「无项目」。三条路径都走到这个结果：
//   - worktreeId 是 folder 形状
//   - worktree 的 projectId 为 null 且 repoId 也推不出项目
//   - 该 repoId 不属于任何项目
//
// 🔴 任何判定 MUST NOT 依赖这个返回值做校验——它只是展示与排错用的标签。
func (a *Adapter) ProjectOfAgent(ctx context.Context, ag Agent) (string, error) {
	if ag.WorktreeID == "" || IsFolderWorkspace(ag.WorktreeID) {
		return NoProject, nil
	}
	wt, err := a.ShowWorktree(ctx, ag.WorktreeID)
	if err != nil {
		return NoProject, err
	}
	if wt.ProjectID != nil && *wt.ProjectID != "" {
		return *wt.ProjectID, nil
	}
	// projectId 为 null：按 repoId 补齐。
	if wt.RepoID == "" {
		return NoProject, nil
	}
	projects, err := a.Projects(ctx)
	if err != nil {
		return NoProject, err
	}
	for _, p := range projects {
		for _, rid := range p.SourceRepoIDs {
			if rid == wt.RepoID {
				return p.ID, nil
			}
		}
	}
	return NoProject, nil
}

// ResolveRuntime 解析一个 runtime:<id> 环境标识。
//
// 🔴 未知的标识 MUST 被拒（ErrUnknownRuntime），MUST NOT 回空列表。
func (a *Adapter) ResolveRuntime(ctx context.Context, runtimeID string) (string, error) {
	if !strings.HasPrefix(runtimeID, "runtime:") {
		return "", fmt.Errorf("%w: %q 不是 runtime 形状", ErrUnknownRuntime, runtimeID)
	}
	var res struct {
		Environments []struct {
			ID string `json:"id"`
		} `json:"environments"`
	}
	if err := a.call(ctx, &res, "environment", "list"); err != nil {
		return "", err
	}
	want := strings.TrimPrefix(runtimeID, "runtime:")
	for _, e := range res.Environments {
		if e.ID == want || e.ID == runtimeID {
			return e.ID, nil
		}
	}
	return "", fmt.Errorf("%w: %q", ErrUnknownRuntime, runtimeID)
}
