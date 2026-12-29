//go:build unix && !linux && !darwin

package bridgeipc

import "fmt"

// peerUIDOf 在未覆盖的 unix 变体上明确报「取不到」。
//
// 🔴 取不到就说取不到：返回一个零值 uid 会让属主校验恒过，
// 那是「安全属性互相冒充」。
func peerUIDOf(uintptr) (int, error) {
	return 0, fmt.Errorf("%w: 本 unix 变体未实现对端属主读取", ErrPlatformReadingNeeded)
}
