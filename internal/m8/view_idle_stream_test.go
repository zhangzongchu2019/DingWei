package m8

import (
	"bufio"
	"context"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestViewIdleStreamHeartbeatHasNoBusinessCursor(t *testing.T) {
	hub, srv, c := seqTestHub(t)
	publishN(hub, c, 1, 1)
	epoch := epochOf(t, readSSE(t, srv.URL+"/internal/view/s1/events", nil, 1)[0].ID)
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/internal/view/s1/events?after="+epoch+"-1", nil)
	started := time.Now()
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 || resp.Header.Get("X-Accel-Buffering") != "no" {
		t.Fatalf("SSE headers status=%d buffering=%q", resp.StatusCode, resp.Header.Get("X-Accel-Buffering"))
	}
	scan := bufio.NewScanner(resp.Body)
	var frame strings.Builder
	for scan.Scan() {
		frame.WriteString(scan.Text() + "\n")
		if scan.Text() == "" {
			break
		}
	}
	if got := frame.String(); got != ": ping\nevent: heartbeat\ndata: {}\n\n" {
		t.Fatalf("idle heartbeat must be observable, unsequenced and preserve ping comment; got %q err=%v", got, scan.Err())
	}
	t.Logf("actual periodic heartbeat after %s; no business id/cursor", time.Since(started))
}
