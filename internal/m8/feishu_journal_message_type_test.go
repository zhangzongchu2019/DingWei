package m8

import (
	"bytes"
	"log"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/zhangzongchu2019/dingwei/internal/model"
)

type journalLogBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *journalLogBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *journalLogBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func captureJournalLog(t *testing.T) *journalLogBuffer {
	t.Helper()
	previous := log.Writer()
	buffer := &journalLogBuffer{}
	log.SetOutput(buffer)
	t.Cleanup(func() { log.SetOutput(previous) })
	return buffer
}

func journalRouteDecisionLine(t *testing.T, output, sourceMessageID string) string {
	t.Helper()
	found := ""
	waitFor(t, 5*time.Second, "route decision journal for "+sourceMessageID, func() bool {
		for _, line := range strings.Split(output, "\n") {
			if !strings.Contains(line, "session route decision=") {
				continue
			}
			for _, field := range strings.Fields(line) {
				if field == "source_message_id="+sourceMessageID {
					found = line
					return true
				}
			}
		}
		return false
	})
	return found
}

// Lead-approved additive journal logging (2026-12-07): the durable route
// decision records the inbound Feishu message_type; a non-Feishu envelope
// records "-". Log-only — envelope bytes and routing semantics unchanged.
func TestFeishuJournalRouteDecisionRecordsMessageType(t *testing.T) {
	e := newAgentEnv(t)
	bindFeishuForAgentEnv(t, e, "ou_alice")
	conn, status, body := e.dial(e.cred, "")
	if conn == nil {
		t.Fatalf("dial: %d %s", status, body)
	}
	defer conn.Close(websocket.StatusNormalClosure, "done")
	waitSessionOnline(t, e.hub, AgentKeyID("zzc"), "opus50ts")
	e.hub.mu.Lock()
	client := e.hub.sessionClients[AgentKeyID("zzc")]["opus50ts"]
	e.hub.mu.Unlock()
	client.stateMu.Lock()
	client.deliveryACKV1 = true
	client.helperReady = true
	client.stateMu.Unlock()
	output := captureJournalLog(t)

	text := "journal-text-probe"
	msg := feishuInboundMessage("om_journal_text", text)
	msg.FeishuReply = &model.FeishuReplyMetadata{MessageType: "text"}
	res, err := e.hub.Dispatch(e.ctx, msg, text)
	if err != nil || res.Reply != "" {
		t.Fatalf("journal text dispatch reply=%q err=%v", res.Reply, err)
	}
	if got := e.readEnvUntil(conn, 2*time.Second, func(env model.Envelope) bool {
		return env.Body == expectedFeishuReturnBody(env.From, text)
	}); got == nil {
		t.Fatal("JOURNAL_TEXT_NOT_DELIVERED")
	}
	line := journalRouteDecisionLine(t, output.String(), "om_journal_text")
	if !strings.Contains(line, "decision=durable_queued") || !strings.Contains(line, "message_type=text") {
		t.Fatalf("JOURNAL_MESSAGE_TYPE_MISSING %q", line)
	}

	plain := "journal-absent-probe"
	res, err = e.hub.Dispatch(e.ctx, feishuInboundMessage("om_journal_absent", plain), plain)
	if err != nil || res.Reply != "" {
		t.Fatalf("journal absent dispatch reply=%q err=%v", res.Reply, err)
	}
	if got := e.readEnvUntil(conn, 2*time.Second, func(env model.Envelope) bool {
		return env.Body == expectedFeishuReturnBody(env.From, plain)
	}); got == nil {
		t.Fatal("JOURNAL_ABSENT_NOT_DELIVERED")
	}
	line = journalRouteDecisionLine(t, output.String(), "om_journal_absent")
	if !strings.Contains(line, "message_type=-") {
		t.Fatalf("JOURNAL_ABSENT_TYPE_NOT_DASH %q", line)
	}
}

// Media close-out dispatch journals the durable binding kind: post (including
// the zero-image close-out) and single image, keyed by the original message id.
func TestFeishuJournalMediaDispatchRecordsKind(t *testing.T) {
	r := imgFixture(t)
	r.enablePost(true)
	output := captureJournalLog(t)

	postMsg := r.postMsg("om_journal_post", postContent("look", "img_jp"))
	if res := r.dispatch(postMsg); !res.Matched || res.Reply != feishuImageAcceptAck {
		t.Fatalf("JOURNAL_POST_ACCEPT %+v", res)
	}
	r.waitState("om_journal_post", "", "dispatched")
	line := journalRouteDecisionLine(t, output.String(), "om_journal_post")
	if !strings.Contains(line, "decision=durable_queued") || !strings.Contains(line, "message_type=post") {
		t.Fatalf("JOURNAL_POST_MESSAGE_TYPE_MISSING %q", line)
	}

	imgMsg := r.imageMsg("om_journal_image", "img_ji")
	if res := r.dispatch(imgMsg); !res.Matched || res.Reply != feishuImageAcceptAck {
		t.Fatalf("JOURNAL_IMAGE_ACCEPT %+v", res)
	}
	r.waitState("om_journal_image", "img_ji", "dispatched")
	line = journalRouteDecisionLine(t, output.String(), "om_journal_image")
	if !strings.Contains(line, "decision=durable_queued") || !strings.Contains(line, "message_type=image") {
		t.Fatalf("JOURNAL_IMAGE_MESSAGE_TYPE_MISSING %q", line)
	}
}
