// Package grant 是跨区唯一授予：同一任务只在一处被授予。
//
// 权威放**主 Git 托管**，不放 Hub。理由很直接：Hub 在集群之前
// 就是单点，让它在主托管不可达时代授，等于把「唯一授予」这条保证压在那个单点
// 上，分区恢复后必然出现两个持有者。
//
// 四条判据的落点：
//
//	S13 以「稳定仓库标识 + 变更标识 + 任务标识」为键，一次引用的比较并置换完成
//	S14 重新授予递增代际，旧持有者后续提交或续约因代际不符被拒
//	S15 主端不可达时明确回「暂不可授予」，不在镜像侧授、不在 Hub 侧代授
//	S23 提交后回执未知时按**原键**回主托管读权威结果，MUST NOT 重试原子写
package grant

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Key 是授予键。
//
// 🔴 **稳定**指不随仓库改名或转移而漂：RepoID 取托管侧的不可变标识，
// canonicalKey 一类会变的属性只能当带历史的可变属性维护，MUST NOT 当键。
type Key struct {
	RepoID   string
	ChangeID string
	TaskID   string
}

// Ref 返回这个键对应的 Git 引用名。
func (k Key) Ref() string {
	return fmt.Sprintf("refs/dingwei/grants/%s/%s/%s",
		sanitize(k.RepoID), sanitize(k.ChangeID), sanitize(k.TaskID))
}

// Valid 报键三项是否齐备。
func (k Key) Valid() bool {
	return k.RepoID != "" && k.ChangeID != "" && k.TaskID != ""
}

func sanitize(s string) string {
	r := strings.NewReplacer("/", "_", " ", "_", "~", "_", "^", "_",
		":", "_", "?", "_", "*", "_", "[", "_", "\\", "_")
	return r.Replace(s)
}

// Record 是一条授予记录。
type Record struct {
	Holder     string
	Generation int64
}

// Encode／Decode 是记录在 Git 对象里的形态。
func (r Record) Encode() string {
	return fmt.Sprintf("dw05-grant\nholder %s\ngeneration %d\n", r.Holder, r.Generation)
}

// Decode 解析一条授予记录。
func Decode(blob string) (Record, error) {
	var rec Record
	seen := 0
	for _, line := range strings.Split(strings.TrimSpace(blob), "\n") {
		switch {
		case line == "dw05-grant":
			seen |= 1
		case strings.HasPrefix(line, "holder "):
			rec.Holder = strings.TrimPrefix(line, "holder ")
			seen |= 2
		case strings.HasPrefix(line, "generation "):
			n, err := strconv.ParseInt(strings.TrimPrefix(line, "generation "), 10, 64)
			if err != nil {
				return Record{}, err
			}
			rec.Generation = n
			seen |= 4
		}
	}
	if seen != 7 {
		return Record{}, fmt.Errorf("dw05/grant: 授予记录不完整: %q", blob)
	}
	return rec, nil
}

// 可区分的结果。🔴 三者 MUST NOT 互相冒充。
var (
	// ErrAlreadyGranted 是「已被授予」：比较并置换时发现当前值不是我们以为的
	// 那个。失败方得到的是这个明确结论，MUST NOT 重试到两边都成功。
	ErrAlreadyGranted = errors.New("dw05/grant: 已被授予")
	ErrNotGrantable   = errors.New("dw05/grant: 暂不可授予")
	// ErrGenerationMismatch 是旧持有者按过期代际来提交或续约。
	ErrGenerationMismatch = errors.New("dw05/grant: 代际不符")
	// ErrNoGrant 是这个键上还没有任何授予。
	ErrNoGrant = errors.New("dw05/grant: 该键尚无授予")
	// ErrReadOnlyRemote 是向只读侧写入被拒。
	ErrReadOnlyRemote = errors.New("dw05/grant: 该远端只读，拒绝写入")
)

// RefCAS 是主 Git 托管上「引用的比较并置换」这一个原子操作的抽象。
//
// 实现 MUST 把三件事分清楚：
//   - 置换成功           → nil
//   - 当前值与 old 不符   → ErrAlreadyGranted
//   - 托管侧够不着        → 其他错误（调用方据此回「暂不可授予」）
type RefCAS interface {
	// Read 读 ref 当前指向的记录，并一并交出**这一次读到的版本**。
	// ref 不存在返回 ErrNoGrant。
	Read(ctx context.Context, ref string) (Record, Version, error)
	// ReadAt 读**某个版本**所指的那条记录。
	ReadAt(ctx context.Context, version Version) (Record, error)
	// CompareAndSwap 要求 ref 当前**恰为 expected 这个版本**，成功则置换为 next。
	CompareAndSwap(ctx context.Context, ref string, expected Version, next Record) error
}

// Version 是一次读取所对应的引用版本（Git 侧就是那个 OID）。
type Version string

// NoVersion 表示「要求该引用此刻不存在」。
const NoVersion Version = ""

// ErrStaleVersion 是「你拿的那个版本已经不是当前版本了」。
//
// 它与 ErrAlreadyGranted 的区别是语义上的：前者说「你的依据过期了」，
// 后者说「这个任务已经有主了」。两者都必须让这次写失败。
var ErrStaleVersion = errors.New("dw05/grant: 版本条件已过期")

// Broker 在一个 RefCAS 上做授予。
type Broker struct{ cas RefCAS }

// NewBroker 包一个 CAS。
func NewBroker(cas RefCAS) *Broker { return &Broker{cas: cas} }

// Acquire 去领一个任务。
//
// 恰好一方成功：CAS 要求「ref 当前不存在」，所以两个区域同时来，只有一个能
// 建成，另一个拿到 ErrAlreadyGranted。
//
// 🔴 回执未知（CAS 提交了但结果没回来）时 MUST NOT 在这里重试——
// 重试本身就是第二次竞争，在比较并置换语义下可能把别人刚拿到的授予覆盖掉。
// 那条路径走 ResolveUnknownReceipt。
func (b *Broker) Acquire(ctx context.Context, k Key, holder string) (Record, error) {
	if !k.Valid() {
		return Record{}, fmt.Errorf("dw05/grant: 授予键三项必须齐备")
	}
	next := Record{Holder: holder, Generation: 1}
	err := b.cas.CompareAndSwap(ctx, k.Ref(), NoVersion, next)
	switch {
	case err == nil:
		return next, nil
	case errors.Is(err, ErrAlreadyGranted), errors.Is(err, ErrStaleVersion):
		return Record{}, ErrAlreadyGranted
	default:
		return Record{}, fmt.Errorf("%w: %v", ErrNotGrantable, err)
	}
}

// Regrant 把任务重新授予给新持有者，代际递增。
//
// 代际递增就是「隔离旧持有者」：旧持有者后续按旧代际来提交或续约，
// CheckGeneration 一律拒（S14）。
func (b *Broker) Regrant(ctx context.Context, k Key, newHolder string) (Record, error) {
	cur, ver, err := b.cas.Read(ctx, k.Ref())
	if err != nil {
		if errors.Is(err, ErrNoGrant) {
			return Record{}, ErrNoGrant
		}
		return Record{}, fmt.Errorf("%w: %v", ErrNotGrantable, err)
	}
	next := Record{Holder: newHolder, Generation: cur.Generation + 1}
	// 🔴 条件是**读到旧值时那个版本**，连同代际一起钉死：
	// 版本过期或代际对不上，这次写必须失败，而不是覆盖掉别人刚拿到的授予。
	if err := b.CompareAndSwapGeneration(ctx, k, ver, cur.Generation, next); err != nil {
		return Record{}, err
	}
	return next, nil
}

// CompareAndSwapGeneration 是带代际条件的原子写。
func (b *Broker) CompareAndSwapGeneration(ctx context.Context, k Key, expectedVersion Version, expectedGeneration int64, next Record) error {
	if expectedVersion == NoVersion {
		// 从无到有那一路没有「原记录」可读：代际必须是 1。
		if next.Generation != 1 {
			return fmt.Errorf("%w: 首次授予的代际必须是 1，提交的是 %d",
				ErrGenerationMismatch, next.Generation)
		}
	} else {
		at, err := b.cas.ReadAt(ctx, expectedVersion)
		if err != nil {
			if errors.Is(err, ErrNoGrant) {
				return ErrAlreadyGranted
			}
			return fmt.Errorf("%w: 读原版本 %s: %v", ErrNotGrantable, expectedVersion, err)
		}
		if at.Generation != expectedGeneration {
			return fmt.Errorf("%w: 原版本 %s 上写着代际 %d，调用方自报 %d",
				ErrGenerationMismatch, expectedVersion, at.Generation, expectedGeneration)
		}
		if next.Generation != at.Generation+1 {
			return fmt.Errorf("%w: 原版本上代际为 %d，下一代应为 %d，提交的是 %d",
				ErrGenerationMismatch, at.Generation, at.Generation+1, next.Generation)
		}
	}
	if err := b.cas.CompareAndSwap(ctx, k.Ref(), expectedVersion, next); err != nil {
		if errors.Is(err, ErrAlreadyGranted) || errors.Is(err, ErrStaleVersion) {
			return ErrAlreadyGranted
		}
		return fmt.Errorf("%w: %v", ErrNotGrantable, err)
	}
	return nil
}

// CheckGeneration 核一次提交或续约的代际。
func (b *Broker) CheckGeneration(ctx context.Context, k Key, holder string, generation int64) error {
	cur, _, err := b.cas.Read(ctx, k.Ref())
	if err != nil {
		if errors.Is(err, ErrNoGrant) {
			return ErrNoGrant
		}
		return fmt.Errorf("%w: %v", ErrNotGrantable, err)
	}
	if cur.Holder != holder || cur.Generation != generation {
		return fmt.Errorf("%w: 当前持有者 %s 代际 %d，来者 %s 代际 %d",
			ErrGenerationMismatch, cur.Holder, cur.Generation, holder, generation)
	}
	return nil
}

// Read 读当前授予与版本。调用方要做原子写时必须用这里拿到的版本当条件。
func (b *Broker) Read(ctx context.Context, k Key) (Record, Version, error) {
	return b.cas.Read(ctx, k.Ref())
}

// UnknownReceipt 是「原子写提交了但回执丢失或超时」时的查证结果。
type UnknownReceipt struct {
	// Granted 为真表示读到的持有者就是自己。
	Granted bool
	// Record 是读到的当前记录（读不到时为零值）。
	Record Record
	// Version 是这一次读到的版本。
	//
	// 🔴 回出它是为了让后续操作**绑定这一次查证的结果**：回执未知之后要做的
	// 任何原子写，条件都必须是这个版本与 Record.Generation，而不是再去读一次
	// 「现在最新是多少」。
	Version Version
	// NotGrantable 为真表示连权威都读不到，停在「暂不可授予」。
	NotGrantable bool
}

// ResolveUnknownReceipt 按**原来那次操作的键**回主托管读权威结果。
//
// 🔴 三条 MUST NOT 全部落在这个函数的形状上：
//   - 它只调 Read，没有任何 CompareAndSwap——结构上不可能重试第二次原子写；
//   - 它不接受任何「本地推测」参数；
//   - 它只认传进来的那个 cas（主托管）。镜像侧与 Hub 侧都不是权威，
//     调用方想求证也没有第二个入口可走。
func (b *Broker) ResolveUnknownReceipt(ctx context.Context, k Key, self string) (UnknownReceipt, error) {
	cur, ver, err := b.cas.Read(ctx, k.Ref())
	switch {
	case err == nil:
		return UnknownReceipt{Granted: cur.Holder == self, Record: cur, Version: ver}, nil
	case errors.Is(err, ErrNoGrant):
		// 读到「没有」就是确认没抢到：停在「暂不可授予」，不重试。
		return UnknownReceipt{NotGrantable: true}, nil
	default:
		return UnknownReceipt{NotGrantable: true}, fmt.Errorf("%w: %v", ErrNotGrantable, err)
	}
}
