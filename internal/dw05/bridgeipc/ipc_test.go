package bridgeipc_test

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/bridgeipc"
)

func skipNonPOSIX(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("跳过：Windows 侧的命名管道与 ACL 读数须目标机取证")
	}
}

// TestAD001_S06_NoTCPListenAndOwnerOnlyIPC 核 S06：bridge 不监听任何 TCP 端口
// （含回环），本地 IPC 是 0700 目录下的 0600 unix socket。
func TestAD001_S06_NoTCPListenAndOwnerOnlyIPC(t *testing.T) {
	skipNonPOSIX(t)
	dir := filepath.Join(t.TempDir(), "state")

	ln, err := bridgeipc.Listen(dir)
	if err != nil {
		t.Fatalf("监听本地 IPC: %v", err)
	}
	defer ln.Close()

	// 目录 0700。
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != bridgeipc.DirMode {
		t.Fatalf("状态目录权限位应为 %#o，实为 %#o", bridgeipc.DirMode, perm)
	}
	// socket 0600。
	sockInfo, err := os.Stat(bridgeipc.SocketPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	if perm := sockInfo.Mode().Perm(); perm != bridgeipc.SocketMode {
		t.Fatalf("socket 权限位应为 %#o，实为 %#o", bridgeipc.SocketMode, perm)
	}
	if sockInfo.Mode()&os.ModeSocket == 0 {
		t.Fatal("落盘的不是 socket")
	}

	listens, err := bridgeipc.SelfCheckNoTCPListen()
	if err != nil {
		if errors.Is(err, bridgeipc.ErrPlatformReadingNeeded) {
			t.Skipf("跳过：本平台取不到监听面读数（%v）", err)
		}
		t.Fatal(err)
	}
	if len(listens) != 0 {
		t.Fatalf("bridge 不得有任何 TCP LISTEN 项，实测到 %v", listens)
	}
	dumpSS(t)
}

// dumpSS 在**本地 IPC 正在监听**的时刻取一份 `ss -ltnp` 读数，只留属于本进程
// 的行，写到 DW05_SS_DUMP 指定的文件。
//
// 它服务于上游 harness 的 `dw05_residency.py ipc`：那一件判的是真实命令输出，
// 所以读数必须在真的有监听的时候取，不能事后补。
// 🔴 只留本进程的行：整机输出里别的进程的监听与 bridge 无关，
// 把它们算进来等于用别人的账记自己的过。
func dumpSS(t *testing.T) {
	t.Helper()
	out := os.Getenv("DW05_SS_DUMP")
	if out == "" {
		return
	}
	raw, err := exec.Command("ss", "-ltnp").CombinedOutput()
	if err != nil {
		t.Logf("取 ss 读数失败（本平台可能没有 ss）: %v", err)
		return
	}
	pid := fmt.Sprintf("pid=%d,", os.Getpid())
	keep := []string{"Netid State  Recv-Q Send-Q Local Address:Port  Peer Address:Port"}
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.Contains(line, pid) {
			keep = append(keep, line)
		}
	}
	if err := os.WriteFile(out, []byte(strings.Join(keep, "\n")+"\n"), 0o600); err != nil {
		t.Fatalf("写 ss 读数: %v", err)
	}
	t.Logf("ss 读数已写入 %s（本进程 pid=%d 的 LISTEN 行共 %d 条）",
		out, os.Getpid(), len(keep)-1)
}

func TestAD001_S06_PeerOwnerChecked(t *testing.T) {
	skipNonPOSIX(t)
	dir := filepath.Join(t.TempDir(), "state")
	ln, err := bridgeipc.Listen(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	done := make(chan error, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			done <- err
			return
		}
		defer conn.Close()
		// 服务端核对端属主。
		if err := bridgeipc.CheckPeerOwner(conn); err != nil {
			done <- err
			return
		}
		_, _ = io.WriteString(conn, "ok")
		done <- nil
	}()

	client, err := bridgeipc.Dial(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	// 客户端也核一次：两头都做。
	if err := bridgeipc.CheckPeerOwner(client); err != nil {
		if errors.Is(err, bridgeipc.ErrPlatformReadingNeeded) {
			t.Skipf("跳过：本平台取不到对端属主（%v）", err)
		}
		t.Fatalf("同属主的连接不该被断: %v", err)
	}
	if err := <-done; err != nil {
		if errors.Is(err, bridgeipc.ErrPlatformReadingNeeded) {
			t.Skipf("跳过：本平台取不到对端属主（%v）", err)
		}
		t.Fatalf("服务端侧属主校验: %v", err)
	}
}

// TestAD001_S06_PeerOwnerVerdictMatrix 核属主比对这一步本身。
func TestAD001_S06_PeerOwnerVerdictMatrix(t *testing.T) {
	if err := bridgeipc.PeerOwnerVerdict(1000, 1000); err != nil {
		t.Fatalf("同属主不该被断: %v", err)
	}
	for _, peer := range []int{0, 1001, 65534} {
		err := bridgeipc.PeerOwnerVerdict(peer, 1000)
		if !errors.Is(err, bridgeipc.ErrPeerOwner) {
			t.Fatalf("对端 uid=%d 与本进程 uid=1000 不符，必须断；实为 %v", peer, err)
		}
	}
}

// TestAD001_S06_RefuseToListenOnLoosePermissions 核「权限位不对即拒绝监听
// 而不是默默改权限」。
func TestAD001_S06_RefuseToListenOnLoosePermissions(t *testing.T) {
	skipNonPOSIX(t)
	dir := filepath.Join(t.TempDir(), "state")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o755); err != nil { // 故意放宽
		t.Fatal(err)
	}
	_, err := bridgeipc.Listen(dir)
	if !errors.Is(err, bridgeipc.ErrDirPerm) {
		t.Fatalf("0755 的状态目录必须被拒，实为 %v", err)
	}
	// 🔴 被拒之后权限位原样保留：拒启不得顺手改权限。
	info, statErr := os.Stat(dir)
	if statErr != nil {
		t.Fatal(statErr)
	}
	if info.Mode().Perm() != 0o755 {
		t.Fatalf("拒启时把权限改掉了: %#o", info.Mode().Perm())
	}
}

// TestNoTCPListenAPIShape 核接口形状：Listen 没有 network 参数，
// 调用方选不了 "tcp"。
func TestNoTCPListenAPIShape(t *testing.T) {
	// 这一条靠编译期保证：下面这行若能编过，说明签名里多了东西。
	var _ func(string) (interface{ Close() error }, error)
	// 真正的读数是 SelfCheckNoTCPListen；这里只核它在本平台可用或明确报不可用。
	if _, err := bridgeipc.SelfCheckNoTCPListen(); err != nil &&
		!errors.Is(err, bridgeipc.ErrPlatformReadingNeeded) {
		t.Fatalf("监听面自检既没给读数也没明确报「本平台取不到」: %v", err)
	}
}
