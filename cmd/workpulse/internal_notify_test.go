package main

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/model"
)

type fakeQueue struct {
	got  []model.Message
	fail error
}

func (f *fakeQueue) Enqueue(_ context.Context, m model.Message) error {
	if f.fail != nil {
		return f.fail
	}
	f.got = append(f.got, m)
	return nil
}
func (f *fakeQueue) Dequeue(context.Context) (*model.Message, error) { return nil, nil }
func (f *fakeQueue) Ack(context.Context, string) error               { return nil }
func (f *fakeQueue) Fail(context.Context, string, string) error      { return nil }

func notifyReq(body string) *http.Request {
	return httptest.NewRequest(http.MethodPost, "/internal/notify", strings.NewReader(body))
}

// 🔴 本测试的重点不是"它能不能发",是"它会不会在【发不出去时假装成功】" ——
// 那正是本项目当日最贵的一族错误(失败没有声音)。
func TestInternalNotify(t *testing.T) {
	t.Setenv("WP_ALERT_CHAT_ENTITY", "chat-x")
	t.Setenv("WP_ALERT_BOT_CHANNEL", "bot-y")

	t.Run("入队成功返回 202 且正文落到队列", func(t *testing.T) {
		q := &fakeQueue{}
		h := makeInternalNotifyHandler(q, nilLogger())
		rr := httptest.NewRecorder()
		h(rr, notifyReq(`{"text":"巡检失败:3 条断言不成立\n#T-188\n@owner"}`))
		if rr.Code != http.StatusAccepted {
			t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
		}
		if len(q.got) != 1 {
			t.Fatalf("入队条数=%d", len(q.got))
		}
		m := q.got[0]
		if m.ChatEntityID != "chat-x" || m.BotChannelID != "bot-y" {
			t.Fatalf("目标/渠道不对: %+v", m)
		}
		var c map[string]any
		if err := json.Unmarshal([]byte(m.Content), &c); err != nil || c["text"] == "" {
			t.Fatalf("正文未正确编码: %s", m.Content)
		}
		text, _ := c["text"].(string)
		if !strings.Contains(text, "【DingWei 巡检告警】") ||
			!strings.Contains(text, "回复说明：此消息为系统单向告警，不可直接回复。") {
			t.Fatalf("业主实际收到的告警正文缺少可辨来源/回复能力: %q", text)
		}
		for _, line := range strings.Split(text, "\n") {
			if strings.HasPrefix(line, "@") || strings.HasPrefix(line, "#") {
				t.Fatalf("告警正文含可触发路由的行首: %q", line)
			}
		}
		if !strings.Contains(text, "\n #T-188\n @owner") {
			t.Fatalf("告警正文未把潜在寻址行缩进: %q", text)
		}
		if !strings.HasPrefix(m.ID, "alert-") {
			t.Fatalf("ID 应可一眼辨识来源: %s", m.ID)
		}
	})

	// ---------- 🔴 fail-closed:下面几条才是本测试存在的理由 ----------
	t.Run("未配置目标 ⇒ 404 而非静默成功", func(t *testing.T) {
		t.Setenv("WP_ALERT_CHAT_ENTITY", "")
		q := &fakeQueue{}
		h := makeInternalNotifyHandler(q, nilLogger())
		rr := httptest.NewRecorder()
		h(rr, notifyReq(`{"text":"x"}`))
		if rr.Code != http.StatusNotFound {
			t.Fatalf("未配置时必须 404,得到 %d", rr.Code)
		}
		if len(q.got) != 0 {
			t.Fatal("未配置时不得入队")
		}
		if !strings.Contains(rr.Body.String(), "WP_ALERT_CHAT_ENTITY") {
			t.Fatal("必须说明缺了什么 —— 否则排查者只知道「不行」,不知道「为什么不行」")
		}
	})

	t.Run("队列为 nil ⇒ 404 而非 panic 或静默成功", func(t *testing.T) {
		h := makeInternalNotifyHandler(nil, nilLogger())
		rr := httptest.NewRecorder()
		h(rr, notifyReq(`{"text":"x"}`))
		if rr.Code != http.StatusNotFound {
			t.Fatalf("code=%d", rr.Code)
		}
	})

	t.Run("入队失败 ⇒ 503,不得回 202", func(t *testing.T) {
		q := &fakeQueue{fail: context.DeadlineExceeded}
		h := makeInternalNotifyHandler(q, nilLogger())
		rr := httptest.NewRecorder()
		h(rr, notifyReq(`{"text":"x"}`))
		if rr.Code != http.StatusServiceUnavailable {
			t.Fatalf("入队失败必须让调用方知道,得到 %d", rr.Code)
		}
	})

	t.Run("空正文与未知字段一律拒", func(t *testing.T) {
		for _, body := range []string{`{"text":""}`, `{"text":"  "}`, `{}`,
			`{"text":"x","extra":1}`, `not-json`} {
			q := &fakeQueue{}
			h := makeInternalNotifyHandler(q, nilLogger())
			rr := httptest.NewRecorder()
			h(rr, notifyReq(body))
			if rr.Code != http.StatusBadRequest {
				t.Fatalf("body=%s 应 400,得到 %d", body, rr.Code)
			}
			if len(q.got) != 0 {
				t.Fatalf("body=%s 不得入队", body)
			}
		}
	})
}

// TestNotifySocketOnly 锁死 2026-09-16 那次真实错误:
// 首版把告警出口挂在内网 TCP 口并声称「宿主不可达」,prodagent 实测从宿主得到 400 ⇒ 假设被证伪。
// 🔴 本用例断言的是**结构**:源码里不得再把 /internal/notify 挂到 TCP mux 上。
func TestNotifyMustNotBeOnTCPMux(t *testing.T) {
	src, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	text := string(src)
	if strings.Contains(text, `internalMux.HandleFunc("POST /internal/notify"`) {
		t.Fatal("告警出口不得挂在内网 TCP mux 上 —— 该端口实测宿主可达;请只挂 Unix socket")
	}
	if !strings.Contains(text, "WP_NOTIFY_SOCKET") {
		t.Fatal("告警出口必须由 WP_NOTIFY_SOCKET 控制;未配置即不存在该出口")
	}
}

// TestNotifySocketPermissions 验证 socket 的权限边界 —— 它是本出口**唯一**的边界。
func TestNotifySocketPermissions(t *testing.T) {
	dir := t.TempDir()
	sock := filepath.Join(dir, "notify.sock")
	stop, err := serveNotifySocket(sock, http.NotFoundHandler(), nilLogger())
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	fi, err := os.Stat(sock)
	if err != nil {
		t.Fatal(err)
	}
	if mode := fi.Mode().Perm(); mode != 0o600 {
		t.Fatalf("socket 权限必须 0600（这是唯一边界）,实得 %o", mode)
	}
	// 🔴 陈旧 socket 文件不得导致启动失败 —— 否则一次崩溃就再也起不来
	stop()
	if _, err := os.Create(sock); err != nil {
		t.Fatal(err)
	}
	stop2, err := serveNotifySocket(sock, http.NotFoundHandler(), nilLogger())
	if err != nil {
		t.Fatalf("陈旧 socket 应被清理后重建,实得错误: %v", err)
	}
	stop2()
}

func TestNotifySocketChmodENOENTExplainsLateUnlink(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "notify.sock")
	_, err := serveNotifySocketWith(sock, http.NotFoundHandler(), nilLogger(), net.Listen, func(path string, mode os.FileMode) error {
		if removeErr := os.Remove(path); removeErr != nil {
			return removeErr
		}
		return os.Chmod(path, mode)
	})
	if err == nil || !strings.Contains(err.Error(), "Listen 之后 socket 文件被删除（疑为上一个 listener 的 unlink 迟到）") {
		t.Fatalf("ENOENT diagnostic=%v", err)
	}
}

func TestNotifySocketStopCannotDeleteNewListenerAtSamePath(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "notify.sock")
	stop, err := serveNotifySocket(sock, http.NotFoundHandler(), nilLogger())
	if err != nil {
		t.Fatal(err)
	}
	stop()
	newListener, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	defer newListener.Close()
	stop() // a late duplicate cleanup from the old server must be a no-op
	if _, err := os.Stat(sock); err != nil {
		t.Fatalf("old stop removed newer listener socket: %v", err)
	}
}

func TestNotifySocketFirstStopPreservesNewListenerAtReboundPath(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "notify.sock")
	oldStop, err := serveNotifySocket(sock, http.NotFoundHandler(), nilLogger())
	if err != nil {
		t.Fatal(err)
	}
	// Keep the old listener open, but remove only its directory entry. A new
	// process/listener can now bind the same pathname while oldStop has never
	// run, so sync.Once cannot mask the SameFile ownership check.
	if err := os.Remove(sock); err != nil {
		t.Fatal(err)
	}
	newListener, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	defer newListener.Close()
	oldStop()
	if _, err := os.Stat(sock); err != nil {
		t.Fatalf("old listener first stop removed rebound socket owned by new listener: %v", err)
	}
}
