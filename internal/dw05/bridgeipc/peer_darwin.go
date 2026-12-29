//go:build darwin

package bridgeipc

import "golang.org/x/sys/unix"

// peerUIDOf 用 LOCAL_PEERCRED 取对端进程的 uid。
func peerUIDOf(fd uintptr) (int, error) {
	xu, err := unix.GetsockoptXucred(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERCRED)
	if err != nil {
		return 0, err
	}
	return int(xu.Uid), nil
}
