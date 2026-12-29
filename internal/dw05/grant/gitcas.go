package grant

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// GitRefCAS 用 `git update-ref` 的三参数形态做比较并置换。
//
// `git update-ref <ref> <new> <old>` 的语义正是 CAS：当前值不等于 <old> 即
// 失败并退非零；<old> 给 40 个零表示「要求该 ref 不存在」。授予记录本身存成
// 一个 blob，ref 指向它。
//
// 🔴 本实现对应的是「主托管就在本地可达」的形态（bare 仓、自建 Git）。
// 真实的 GitHub／镜像托管主托管走的是同一条语义，只是把 update-ref 换成带
// 期望旧值的 push；那一侧的读数必须在真实托管上取，源码读不出来。
type GitRefCAS struct {
	// Dir 是仓库目录（bare 或带工作树都行）。
	Dir string
	// ReadOnly 为真时任何写入都被拒。
	//
	// 🔴 「镜像只读」这条用**隔离替身**验证：起一个与镜像同配置的替身仓、
	// 对它发起写并取回拒绝读数；MUST NOT 向真实只读镜像实推——那本身就违反
	// DW05-DL-003-S15 的只读约束。
	ReadOnly bool
}

const zeroOID = "0000000000000000000000000000000000000000"

func (g GitRefCAS) git(ctx context.Context, stdin string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", g.Dir}, args...)...)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	// 不继承调用方的 Git 身份与钩子配置：授予是机器动作，不该被谁的本地配置影响。
	cmd.Env = append(cmd.Environ(), "GIT_CONFIG_NOSYSTEM=1", "GIT_TERMINAL_PROMPT=0")
	if err := cmd.Run(); err != nil {
		return out.String(), fmt.Errorf("git %s: %w: %s",
			strings.Join(args, " "), err, strings.TrimSpace(errb.String()))
	}
	return out.String(), nil
}

// Read 实现 RefCAS。返回的 Version 就是这一次读到的那个 OID。
func (g GitRefCAS) Read(ctx context.Context, ref string) (Record, Version, error) {
	oid, err := g.git(ctx, "", "rev-parse", "--verify", "--quiet", ref)
	oid = strings.TrimSpace(oid)
	if err != nil || oid == "" {
		// rev-parse --quiet 对「不存在」退 1 且无输出；仓库够不着则 stderr 有话说。
		if oid == "" && g.reachable(ctx) {
			return Record{}, NoVersion, ErrNoGrant
		}
		return Record{}, NoVersion, fmt.Errorf("读 %s: %w", ref, err)
	}
	blob, err := g.git(ctx, "", "cat-file", "blob", oid)
	if err != nil {
		return Record{}, NoVersion, err
	}
	rec, err := Decode(blob)
	if err != nil {
		return Record{}, NoVersion, err
	}
	return rec, Version(oid), nil
}

// ReadAt 实现 RefCAS：读某个 OID 所指的那条记录。
//
// 🔴 这是「下一代从原记录推导」的落点。Git 侧天生支持它——那个 OID 本来就是
// 一个不可变对象，读它读到的一定是当初写进去的那一份。
func (g GitRefCAS) ReadAt(ctx context.Context, version Version) (Record, error) {
	if version == NoVersion {
		return Record{}, ErrNoGrant
	}
	blob, err := g.git(ctx, "", "cat-file", "blob", string(version))
	if err != nil {
		if g.reachable(ctx) {
			return Record{}, ErrNoGrant
		}
		return Record{}, err
	}
	return Decode(blob)
}

func (g GitRefCAS) reachable(ctx context.Context) bool {
	_, err := g.git(ctx, "", "rev-parse", "--git-dir")
	return err == nil
}

// CompareAndSwap 实现 RefCAS。
//
// 🔴 条件用的是**调用方传进来的那个版本**，不是现在重新读一次的最新值。
// 原先的写法在提交前又 rev-parse 了一次并拿它当条件，于是 update-ref 的
// 「旧值必须等于」永远成立——比较并置换退化成无条件覆盖，陈旧写能把新持有者
// 抹掉。update-ref 的三参数形态本来就是为了这件事而存在的，条件必须是
// 调用方读到的那个 OID。
func (g GitRefCAS) CompareAndSwap(ctx context.Context, ref string, expected Version, next Record) error {
	if g.ReadOnly {
		// ⚠️ 这是**本地配置开关**，不是托管端拒写的证据。
		// 「镜像只读」那条读数必须来自真正会拒绝写入的一侧（见 grant_test.go
		// 里用真正不可写的替身仓取的那一份）。
		return fmt.Errorf("%w: %s", ErrReadOnlyRemote, g.Dir)
	}
	oldOID := zeroOID
	if expected != NoVersion {
		oldOID = string(expected)
	}
	newOID, err := g.git(ctx, next.Encode(), "hash-object", "-w", "--stdin")
	if err != nil {
		return err
	}
	newOID = strings.TrimSpace(newOID)
	if _, err := g.git(ctx, "", "update-ref", ref, newOID, oldOID); err != nil {
		// update-ref 在「当前值与 old 不符」时退非零。仓库够不着也退非零，
		// 所以这里要再分一次：够得着＝条件没对上，够不着＝暂不可授予。
		if g.reachable(ctx) {
			cur, _ := g.git(ctx, "", "rev-parse", "--verify", "--quiet", ref)
			cur = strings.TrimSpace(cur)
			if cur != "" && cur != oldOID {
				return fmt.Errorf("%w: 条件 %s，当前 %s", ErrStaleVersion, oldOID, cur)
			}
			return ErrAlreadyGranted
		}
		return err
	}
	return nil
}

// UnreachableCAS 是一个恒「主托管不可达」的 CAS，用来造分区。
type UnreachableCAS struct{ Err error }

// Read 实现 RefCAS。
func (u UnreachableCAS) Read(context.Context, string) (Record, Version, error) {
	return Record{}, NoVersion, u.err()
}

// ReadAt 实现 RefCAS。
func (u UnreachableCAS) ReadAt(context.Context, Version) (Record, error) {
	return Record{}, u.err()
}

// CompareAndSwap 实现 RefCAS。
func (u UnreachableCAS) CompareAndSwap(context.Context, string, Version, Record) error {
	return u.err()
}

func (u UnreachableCAS) err() error {
	if u.Err != nil {
		return u.Err
	}
	return errors.New("主 Git 托管不可达")
}
