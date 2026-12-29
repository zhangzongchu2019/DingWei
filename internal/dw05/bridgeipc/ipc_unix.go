//go:build unix

package bridgeipc

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

func checkOwner(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return fmt.Errorf("%w: 取不到 %s 的属主", ErrPlatformReadingNeeded, path)
	}
	if int(st.Uid) != os.Getuid() {
		return fmt.Errorf("%w: 属主 uid=%d，当前 uid=%d", ErrDirOwner, st.Uid, os.Getuid())
	}
	return nil
}

func listenLocal(sockPath string) (net.Listener, error) {
	// 残留的 socket 文件会让 Listen 直接失败；先清掉**我们自己那一个**。
	if info, err := os.Lstat(sockPath); err == nil {
		if info.Mode()&os.ModeSocket == 0 {
			return nil, fmt.Errorf("dw05/bridgeipc: %s 存在但不是 socket，拒绝监听", sockPath)
		}
		if err := os.Remove(sockPath); err != nil {
			return nil, err
		}
	}
	ln, err := net.Listen("unix", sockPath)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(sockPath, SocketMode); err != nil {
		_ = ln.Close()
		return nil, err
	}
	// 钉完权限再回头核一次：核的是**落盘后的实际权限位**，不是我们刚才请求的
	// 那个值。只核自己写的意图，等于没核。
	info, err := os.Stat(sockPath)
	if err != nil {
		_ = ln.Close()
		return nil, err
	}
	if perm := info.Mode().Perm(); perm != SocketMode {
		_ = ln.Close()
		return nil, fmt.Errorf("%w: 实为 %#o", ErrSocketPerm, perm)
	}
	if err := checkOwner(filepath.Dir(sockPath)); err != nil {
		_ = ln.Close()
		return nil, err
	}
	return ln, nil
}

func dialLocal(sockPath string) (net.Conn, error) {
	return net.Dial("unix", sockPath)
}

func checkPeerOwner(conn net.Conn) error {
	uc, ok := conn.(*net.UnixConn)
	if !ok {
		return fmt.Errorf("dw05/bridgeipc: 连接不是 unix socket，拒绝继续")
	}
	raw, err := uc.SyscallConn()
	if err != nil {
		return err
	}
	var (
		peerUID int
		credErr error
	)
	ctrlErr := raw.Control(func(fd uintptr) {
		peerUID, credErr = peerUIDOf(fd)
	})
	if ctrlErr != nil {
		return ctrlErr
	}
	if credErr != nil {
		return credErr
	}
	return PeerOwnerVerdict(peerUID, os.Getuid())
}

// 做法：把本进程 /proc/self/fd 下的 socket inode 收齐，再去
// /proc/net/tcp 与 /proc/net/tcp6 里挑状态为 0A（LISTEN）的行，取交集。
// 🔴 取交集而不是「看看端口有没有被占」——后者会把别的进程的监听算到自己头上。
func selfCheckNoTCPListen() ([]string, error) {
	inodes, err := socketInodes()
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%w: 本机没有 /proc，取不到监听面", ErrPlatformReadingNeeded)
		}
		return nil, err
	}
	var found []string
	for _, f := range []string{"/proc/net/tcp", "/proc/net/tcp6"} {
		rows, err := listenRows(f)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return nil, err
		}
		for _, r := range rows {
			if _, ok := inodes[r.inode]; ok {
				found = append(found, fmt.Sprintf("%s local=%s inode=%s", f, r.local, r.inode))
			}
		}
	}
	return found, nil
}

func socketInodes() (map[string]struct{}, error) {
	entries, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		return nil, err
	}
	out := map[string]struct{}{}
	for _, e := range entries {
		target, err := os.Readlink(filepath.Join("/proc/self/fd", e.Name()))
		if err != nil {
			continue // fd 可能在我们读它的时候已经关了，这不是错误
		}
		if !strings.HasPrefix(target, "socket:[") || !strings.HasSuffix(target, "]") {
			continue
		}
		out[strings.TrimSuffix(strings.TrimPrefix(target, "socket:["), "]")] = struct{}{}
	}
	return out, nil
}

type netRow struct {
	local string
	inode string
}

func listenRows(path string) ([]netRow, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	first := true
	var out []netRow
	for sc.Scan() {
		if first { // 表头
			first = false
			continue
		}
		fields := strings.Fields(sc.Text())
		if len(fields) < 10 {
			continue
		}
		if fields[3] != "0A" { // 0A == TCP_LISTEN
			continue
		}
		out = append(out, netRow{local: fields[1], inode: fields[9]})
	}
	return out, sc.Err()
}
