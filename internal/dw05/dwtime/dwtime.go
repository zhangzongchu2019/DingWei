// Package dwtime 只给 0.5 一个「服务端时刻」的来源。
//
// 🔴 为什么要单独一个包：规格里有三处判据把「以服务端时刻为准」写成了硬条件
// （DW05-AD-002-S04 验签新鲜度、DW05-DL-002 两条时限、DW05-DL-003-S10 时钟
// 跳变不影响只交一次）。客户端自报的时刻 MUST NOT 延长任何有效期，也
// MUST NOT 参与任何判定；把服务端时刻收在一个可替换的接口上，
// 测试才能在不改产品分支的前提下把时钟回拨或快进。
package dwtime

import (
	"sync"
	"time"
)

// Clock 是服务端时刻来源。
type Clock interface {
	// Now 返回当前服务端时刻。
	Now() time.Time
}

// System 是真实时钟。
type System struct{}

// Now 实现 Clock。
func (System) Now() time.Time { return time.Now().UTC() }

// Fixed 是可被测试任意设定的时钟，用于造回拨与快进。
type Fixed struct {
	mu  sync.Mutex
	now time.Time
}

// NewFixed 造一个停在 t 的时钟。
func NewFixed(t time.Time) *Fixed { return &Fixed{now: t.UTC()} }

// Now 实现 Clock。
func (f *Fixed) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

// Set 把时钟拨到 t（可以往回拨）。
func (f *Fixed) Set(t time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = t.UTC()
}

// Advance 把时钟往前推 d（d 为负即回拨）。
func (f *Fixed) Advance(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = f.now.Add(d)
}

// Millis 把时刻折成毫秒整数，库里一律存这个形状。
func Millis(t time.Time) int64 { return t.UTC().UnixMilli() }

// FromMillis 把库里的毫秒整数还原成时刻。
func FromMillis(ms int64) time.Time { return time.UnixMilli(ms).UTC() }
