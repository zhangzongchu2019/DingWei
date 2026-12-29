//go:build windows

package bridgeipc

import (
	"fmt"
	"net"
)

// Windows 侧按设计 D1 走**命名管道**：ACL 收到仅当前用户（去掉继承），
// 并显式拒绝 NETWORK SID；握手时用管道的客户端模拟核对端属主。
//
// 🔴 本文件现在只给出明确的「未实现」，不给任何降级路径：
//   - 回落到回环 TCP 会直接违反「无任何 TCP LISTEN」；
//   - 回落到「不校验属主」会让属主校验恒过。
func checkOwner(path string) error {
	return fmt.Errorf("%w: Windows 上的目录 ACL 校验待目标机实现（%s）",
		ErrPlatformReadingNeeded, path)
}

func listenLocal(sockPath string) (net.Listener, error) {
	return nil, fmt.Errorf("%w: Windows 命名管道待实现（%s）",
		ErrPlatformReadingNeeded, sockPath)
}

func dialLocal(sockPath string) (net.Conn, error) {
	return nil, fmt.Errorf("%w: Windows 命名管道待实现（%s）",
		ErrPlatformReadingNeeded, sockPath)
}

func checkPeerOwner(net.Conn) error {
	return fmt.Errorf("%w: Windows 客户端模拟待实现", ErrPlatformReadingNeeded)
}

func selfCheckNoTCPListen() ([]string, error) {
	return nil, fmt.Errorf("%w: Windows 监听面读数取自 netstat，须目标机取证",
		ErrPlatformReadingNeeded)
}
