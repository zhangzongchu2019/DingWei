package ledger_test

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
)

// TestR11_ClaimTimingsAreValidatedNotSilentlyIgnored 核三件：
// 负数要拒、上溢要拒、而且**不许静默回落默认值**。
func TestR11_ClaimTimingsAreValidatedNotSilentlyIgnored(t *testing.T) {
	f := dwtest.NewFixture(t)
	l := f.Node.Ledger

	t.Run("负数要拒", func(t *testing.T) {
		if err := l.SetClaimTimings(-time.Second, 0); !errors.Is(err, ledger.ErrBadClaimTimings) {
			t.Fatalf("目标断言失败: 负的 expiry 被静默接受了（err=%v）", err)
		}
		if err := l.SetClaimTimings(0, -time.Second); !errors.Is(err, ledger.ErrBadClaimTimings) {
			t.Fatalf("目标断言失败: 负的 backoff 被静默接受了（err=%v）", err)
		}
		// 配错之后生效的仍是默认值——但调用方**被告知**了。
		if l.ClaimExpiry() != ledger.DefaultClaimExpiry {
			t.Fatalf("被拒之后不该改动生效值，实为 %s", l.ClaimExpiry())
		}
	})

	t.Run("上溢要拒", func(t *testing.T) {
		if err := l.SetClaimTimings(time.Duration(math.MaxInt64), 0); !errors.Is(
			err, ledger.ErrBadClaimTimings) {
			t.Fatalf("目标断言失败: MaxInt64 的 expiry 被接受了（err=%v）", err)
		}
	})

	t.Run("合法值要生效", func(t *testing.T) {
		if err := l.SetClaimTimings(5*time.Minute, time.Minute); err != nil {
			t.Fatal(err)
		}
		if l.ClaimExpiry() != 5*time.Minute || l.LookupBackoff() != time.Minute {
			t.Fatalf("配过的值没生效: %s／%s", l.ClaimExpiry(), l.LookupBackoff())
		}
	})
}

// TestR11_StuckClaimsStayVisibleUnderExtremeTimings 核那条要害：
// 配一个很大的 expiry 之后，卡住的认领**仍然看得见**。
//
// 🔴 原先 MaxInt64 会让 now+expiry 溢出成负数，那条认领的过期时刻落到过去，
// StuckClaims 从 1 变 0——只读口子正是用来看卡住认领的，溢出之后卡住的反而
// 看不见了。现在上溢被拒，所以生效值永远在可加范围内。
func TestR11_StuckClaimsStayVisibleUnderExtremeTimings(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	l := f.Node.Ledger
	// 尽量大但仍合法。
	if err := l.SetClaimTimings(365*24*time.Hour, time.Minute); err != nil {
		t.Fatal(err)
	}
	accept(t, f, "m-r11tim", "d-r11tim", "")
	if _, err := l.Enqueue(ctx, dwtest.Recipient, "m-r11tim", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	if _, err := l.ClaimForTest(ctx, dwtest.Recipient, "m-r11tim", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	// 推过那个很大的有效期。
	f.Clock.Advance(366 * 24 * time.Hour)
	stuck, err := l.StuckClaims(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(stuck) != 1 {
		t.Fatalf("目标断言失败: 超期的认领应当看得见，实为 %d 条——"+
			"过期时刻若溢出成负数，这个只读口子就瞎了", len(stuck))
	}
}
