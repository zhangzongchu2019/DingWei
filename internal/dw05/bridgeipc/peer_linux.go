//go:build linux

package bridgeipc

import "syscall"

// peerUIDOf 用 SO_PEERCRED 取对端进程的 uid。
func peerUIDOf(fd uintptr) (int, error) {
	cred, err := syscall.GetsockoptUcred(int(fd), syscall.SOL_SOCKET, syscall.SO_PEERCRED)
	if err != nil {
		return 0, err
	}
	return int(cred.Uid), nil
}
