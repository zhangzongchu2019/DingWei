package ledger

import (
	"context"
	"fmt"
)

// —— 只在测试构建里存在的薄口子 ——
//
// 它只做「抢」这一件事，不投递、不写凭据——用来把夹具搭成「认领在手、holder
// 死了、凭据没写出来」那个局面。
func (l *Ledger) ClaimForTest(ctx context.Context, recipient, msgID, device string) (string, error) {
	token, err := l.newClaimToken()
	if err != nil {
		return "", err
	}
	won, _, err := l.claimHandoff(ctx, recipient, msgID, device, token)
	if err != nil {
		return "", err
	}
	if !won {
		return "", fmt.Errorf("dw05/ledger: 认领已在别人手里")
	}
	return token, nil
}

// NewClaimTokenForTest 回出一枚新的认领令牌（读数用）。
func (l *Ledger) NewClaimTokenForTest() (string, error) { return l.newClaimToken() }

// SwapRandReadForTest 把取随机数那一处换成给定实现，并回出复原函数（读数用）。
func SwapRandReadForTest(fn func([]byte) (int, error)) func() {
	prev := randRead
	randRead = fn
	return func() { randRead = prev }
}
