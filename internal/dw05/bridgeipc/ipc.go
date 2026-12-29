// Package bridgeipc 是 bridge 与 Orca 插件之间那条**仅属主可访问**的本地 IPC。
//
// 两条硬判据（DW05-AD-001-S06、DW05-IN-001-S10）：
//
//   - bridge MUST NOT 监听任何 TCP 端口，**含回环**。回环 127.0.0.1:<port>
//     同样是一个 LISTEN 项，同一台机器上任何本地用户都能连，只凭端口号不构成
//     访问控制。所以这里只有 unix socket／命名管道，没有任何 net.Listen("tcp")。
//   - 属主校验 MUST 在两头都做：POSIX 用 SO_PEERCRED／LOCAL_PEERCRED，
//     Windows 用管道的客户端模拟。属主不符即断。
package bridgeipc

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
)

// 目录与 socket 的权限位。
const (
	// DirMode 是状态目录的权限：0700，只有属主能进。
	DirMode os.FileMode = 0o700
	// SocketMode 是 socket 本身的权限：0600。
	SocketMode os.FileMode = 0o600
)

// 可区分的拒启原因。拒启时 MUST 点明失败的是哪一件，给出可操作的修法。
var (
	// ErrDirPerm 是状态目录权限位不对。
	ErrDirPerm = errors.New("dw05/bridgeipc: 状态目录权限位不是 0700")
	// ErrDirOwner 是状态目录属主不是当前用户。
	ErrDirOwner = errors.New("dw05/bridgeipc: 状态目录属主不是当前用户")
	// ErrSocketPerm 是 socket 权限位不对。
	ErrSocketPerm = errors.New("dw05/bridgeipc: socket 权限位不是 0600")
	// ErrPeerOwner 是对端进程属主与本进程不符。
	ErrPeerOwner             = errors.New("dw05/bridgeipc: 对端进程属主不符")
	ErrPlatformReadingNeeded = errors.New("dw05/bridgeipc: 该判据需要本平台目标机读数")
)

// SocketPath 返回状态目录下 socket 的路径。
func SocketPath(stateDir string) string {
	return filepath.Join(stateDir, "bridge.sock")
}

// PrepareStateDir 建好（或校验）状态目录。
//
// 已存在时**只校验不修**：权限位或属主不对即返回错误。
func PrepareStateDir(stateDir string) error {
	info, err := os.Stat(stateDir)
	switch {
	case errors.Is(err, os.ErrNotExist):
		if err := os.MkdirAll(stateDir, DirMode); err != nil {
			return err
		}
		// MkdirAll 受 umask 影响，显式再钉一次。
		if err := os.Chmod(stateDir, DirMode); err != nil {
			return err
		}
		return nil
	case err != nil:
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("dw05/bridgeipc: %s 不是目录", stateDir)
	}
	if perm := info.Mode().Perm(); perm != DirMode {
		return fmt.Errorf("%w: 实为 %#o", ErrDirPerm, perm)
	}
	return checkOwner(stateDir)
}

// Listen 在状态目录下监听一条仅属主可访问的本地 IPC。
//
// 🔴 本函数**没有** network 参数：调用方选不了 "tcp"。这是「无任何 TCP
// LISTEN」这条判据在接口形状上的落点，不是靠调用方自觉。
func Listen(stateDir string) (net.Listener, error) {
	if err := PrepareStateDir(stateDir); err != nil {
		return nil, err
	}
	return listenLocal(SocketPath(stateDir))
}

// Dial 连上状态目录下那条本地 IPC。
func Dial(stateDir string) (net.Conn, error) {
	return dialLocal(SocketPath(stateDir))
}

// CheckPeerOwner 核对端进程的属主与本进程是否一致，不符即应断开。
func CheckPeerOwner(conn net.Conn) error { return checkPeerOwner(conn) }

// PeerOwnerVerdict 是属主比对那一步本身。
func PeerOwnerVerdict(peerUID, selfUID int) error {
	if peerUID != selfUID {
		return fmt.Errorf("%w: 对端 uid=%d，本进程 uid=%d",
			ErrPeerOwner, peerUID, selfUID)
	}
	return nil
}

// SelfCheckNoTCPListen 取一次「本进程没有任何 TCP LISTEN」的读数。
func SelfCheckNoTCPListen() ([]string, error) { return selfCheckNoTCPListen() }
