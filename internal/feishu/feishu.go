// Package feishu 是飞书网关抽象（接入层）。
//
// 规范 §14.1：Feishu Gateway 接口 → 真实(larksuite/oapi-sdk-go)/Mock 可换。
// 业务模块不依赖飞书 SDK，只依赖此接口（§13.1）。
package feishu

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	lark "github.com/larksuite/oapi-sdk-go/v3"
	larkcore "github.com/larksuite/oapi-sdk-go/v3/core"
	"github.com/larksuite/oapi-sdk-go/v3/event/dispatcher"
	larkcontact "github.com/larksuite/oapi-sdk-go/v3/service/contact/v3"
	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"
	larktask "github.com/larksuite/oapi-sdk-go/v3/service/task/v1"
	larkws "github.com/larksuite/oapi-sdk-go/v3/ws"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/redact"
)

// OutMessage 出站发送请求（目标可按 id 或名称，见规范 §4.5）。
type OutMessage struct {
	BotChannelID string
	ToID         string // chat_id / open_id（与 ToName 二选一）
	ToName       string // 群名 / 姓名（全局唯一可免 type）
	ToType       string // personal|group（按名发送时消歧用）
	Text         string
	// RequestID T17 v2.3 §C1 托管幂等键(UUIDv5,DeriveRequestID 派生,调用点填充)。
	// transport=proxy 托管路使用；空=ProxyGateway 走 legacy 立发。
	// 普通直连 Send 忽略；显式 SendQuestion 使用飞书 uuid 字段去重。
	RequestID string `json:"request_id,omitempty"`
}

// Gateway 飞书发送与解析抽象。
type Gateway interface {
	// Send 发送消息（按 chat_id / open_id）。
	Send(ctx context.Context, out OutMessage) (msgID string, err error)
	// ResolveChatName 群 chat_id → 群名（§2.5.2 入站名称解析）。
	ResolveChatName(ctx context.Context, botChannelID, chatID string) (string, error)
	// ResolveUserName open_id → 姓名。
	ResolveUserName(ctx context.Context, botChannelID, openID string) (string, error)
	// ResolveNameToID 名称 → id（§4.5 按名发送；重名返回错误/候选）。
	ResolveNameToID(ctx context.Context, botChannelID, name, chatType string) (id string, err error)
}

// Receiver 是长连接入站抽象。
type Receiver interface {
	// Start 建立长连接并阻塞。SDK 负责自动重连；ctx 取消时由进程退出完成收敛。
	Start(ctx context.Context, onInbound func(ctx context.Context, m model.Message) error) error
}

// SeenPersonCollector 拉取 bot 可见的飞书用户候选。
type SeenPersonCollector interface {
	CollectSeenPersons(ctx context.Context) ([]model.SeenPerson, error)
}

// Stub 是占位实现。真实运行应使用 LarkGateway；测试可使用 Fake。
type Stub struct{}

func (Stub) Send(ctx context.Context, out OutMessage) (string, error) { return "", ErrNotImplemented }
func (Stub) ResolveChatName(ctx context.Context, b, c string) (string, error) {
	return "", ErrNotImplemented
}
func (Stub) ResolveUserName(ctx context.Context, b, o string) (string, error) {
	return "", ErrNotImplemented
}
func (Stub) ResolveNameToID(ctx context.Context, b, n, t string) (string, error) {
	return "", ErrNotImplemented
}
func (Stub) CollectSeenPersons(ctx context.Context) ([]model.SeenPerson, error) {
	return nil, ErrNotImplemented
}

// ErrNotImplemented 占位错误。
var ErrNotImplemented = errString("feishu gateway feature not implemented")

type errString string

func (e errString) Error() string { return string(e) }

// LarkGateway 是飞书开放平台真实实现。一个实例对应一个 bot_channel。
type LarkGateway struct {
	botChannelID string
	appID        string
	appSecret    string
	api          *lark.Client
	logger       *slog.Logger
	ingress      feishuIngressCounters
	receiver     receiverLifecycle
	wsFactory    func(*dispatcher.EventDispatcher, func()) sdkConnection
}

type feishuIngressCounters struct {
	taskUpdateIgnored atomic.Uint64
	eventReceived     atomic.Uint64
	normalized        atomic.Uint64
	rejected          atomic.Uint64
	enqueued          atomic.Uint64
	enqueueError      atomic.Uint64
	wsReady           atomic.Uint64
	wsReconnecting    atomic.Uint64
	wsReconnected     atomic.Uint64
	wsDisconnected    atomic.Uint64
	wsError           atomic.Uint64
}

// MultiGateway dispatches calls to per-bot gateways by bot_channel_id.
type MultiGateway struct {
	mu       sync.RWMutex
	gateways map[string]*LarkGateway
}

func NewMultiGateway(gateways ...*LarkGateway) *MultiGateway {
	m := &MultiGateway{gateways: map[string]*LarkGateway{}}
	for _, g := range gateways {
		if g != nil {
			m.gateways[g.botChannelID] = g
		}
	}
	return m
}

func (m *MultiGateway) BotChannelIDs() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]string, 0, len(m.gateways))
	for id := range m.gateways {
		out = append(out, id)
	}
	return out
}

func (m *MultiGateway) Send(ctx context.Context, out OutMessage) (string, error) {
	g, err := m.gateway(out.BotChannelID)
	if err != nil {
		return "", err
	}
	return g.Send(ctx, out)
}

func (m *MultiGateway) ResolveChatName(ctx context.Context, botChannelID, chatID string) (string, error) {
	g, err := m.gateway(botChannelID)
	if err != nil {
		return "", err
	}
	return g.ResolveChatName(ctx, botChannelID, chatID)
}

func (m *MultiGateway) ResolveUserName(ctx context.Context, botChannelID, openID string) (string, error) {
	g, err := m.gateway(botChannelID)
	if err != nil {
		return "", err
	}
	return g.ResolveUserName(ctx, botChannelID, openID)
}

func (m *MultiGateway) ResolveNameToID(ctx context.Context, botChannelID, name, chatType string) (string, error) {
	g, err := m.gateway(botChannelID)
	if err != nil {
		return "", err
	}
	return g.ResolveNameToID(ctx, botChannelID, name, chatType)
}

func (m *MultiGateway) Start(ctx context.Context, onInbound func(ctx context.Context, m model.Message) error) error {
	m.mu.RLock()
	gateways := make([]*LarkGateway, 0, len(m.gateways))
	for _, g := range m.gateways {
		gateways = append(gateways, g)
	}
	m.mu.RUnlock()
	if len(gateways) == 0 {
		return errors.New("no feishu gateways configured")
	}
	errCh := make(chan error, len(gateways))
	for _, g := range gateways {
		go func(g *LarkGateway) {
			errCh <- g.Start(ctx, onInbound)
		}(g)
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-errCh:
		return err
	}
}

func (m *MultiGateway) CollectSeenPersons(ctx context.Context) ([]model.SeenPerson, error) {
	m.mu.RLock()
	gateways := make([]*LarkGateway, 0, len(m.gateways))
	for _, g := range m.gateways {
		gateways = append(gateways, g)
	}
	m.mu.RUnlock()
	var out []model.SeenPerson
	for _, g := range gateways {
		persons, err := g.CollectSeenPersons(ctx)
		if err != nil {
			return nil, err
		}
		out = append(out, persons...)
	}
	return out, nil
}

func (m *MultiGateway) gateway(botChannelID string) (*LarkGateway, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if g := m.gateways[botChannelID]; g != nil {
		return g, nil
	}
	if len(m.gateways) == 1 && strings.TrimSpace(botChannelID) == "" {
		for _, g := range m.gateways {
			return g, nil
		}
	}
	return nil, fmt.Errorf("feishu bot channel %s not configured", botChannelID)
}

// NewLarkGateway 构造真实飞书网关。appSecret 只来自 env/secret，不落库、不入日志。
func NewLarkGateway(botChannelID, appID, appSecret string, logger *slog.Logger) (*LarkGateway, error) {
	botChannelID = strings.TrimSpace(botChannelID)
	appID = strings.TrimSpace(appID)
	appSecret = strings.TrimSpace(appSecret)
	if botChannelID == "" {
		return nil, errors.New("missing bot channel id")
	}
	if appID == "" || appSecret == "" {
		return nil, errors.New("missing feishu app credentials")
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &LarkGateway{
		botChannelID: botChannelID,
		appID:        appID,
		appSecret:    appSecret,
		api:          lark.NewClient(appID, appSecret),
		logger:       logger,
	}, nil
}

// Send 通过 REST im/v1/messages 发送文本消息。
func (g *LarkGateway) Send(ctx context.Context, out OutMessage) (string, error) {
	return g.send(ctx, out, false)
}
func (g *LarkGateway) SendQuestion(ctx context.Context, out OutMessage) (string, error) {
	if err := validateQuestionMessage(out); err != nil {
		return "", err
	}
	if out.BotChannelID != g.botChannelID {
		return "", errors.New("question bot binding mismatch")
	}
	return g.send(ctx, out, true)
}
func (m *MultiGateway) SendQuestion(ctx context.Context, out OutMessage) (string, error) {
	g, err := m.gateway(out.BotChannelID)
	if err != nil {
		return "", err
	}
	return g.SendQuestion(ctx, out)
}

// ResourceToken fetches this bot's tenant_access_token through the official
// self-built-app endpoint, for inbound image resource download only. The
// credentials never leave this call and the token is never logged.
func (g *LarkGateway) ResourceToken(ctx context.Context) (string, error) {
	resp, err := g.api.GetTenantAccessTokenBySelfBuiltApp(ctx, &larkcore.SelfBuiltTenantAccessTokenReq{AppID: g.appID, AppSecret: g.appSecret})
	if err != nil {
		return "", err
	}
	if resp == nil || !resp.Success() || resp.TenantAccessToken == "" {
		return "", errors.New("feishu resource token unavailable")
	}
	return resp.TenantAccessToken, nil
}

// ResourceToken resolves the per-bot token source used by the inbound image
// downloader. Unknown bot channels are refused, never defaulted.
func (m *MultiGateway) ResourceToken(ctx context.Context, botChannelID string) (string, error) {
	g, err := m.gateway(botChannelID)
	if err != nil {
		return "", err
	}
	return g.ResourceToken(ctx)
}
func (g *LarkGateway) send(ctx context.Context, out OutMessage, question bool) (string, error) {
	toID := strings.TrimSpace(out.ToID)
	if toID == "" && strings.TrimSpace(out.ToName) != "" {
		id, err := g.ResolveNameToID(ctx, out.BotChannelID, out.ToName, out.ToType)
		if err != nil {
			return "", err
		}
		toID = id
	}
	if toID == "" {
		return "", errors.New("missing feishu receive id")
	}
	content, err := json.Marshal(map[string]string{"text": out.Text})
	if err != nil {
		return "", err
	}
	body := larkim.NewCreateMessageReqBodyBuilder().ReceiveId(toID).MsgType("text").Content(string(content))
	if question {
		body.Uuid(out.RequestID)
	}
	req := larkim.NewCreateMessageReqBuilder().ReceiveIdType(receiveIDType(out.ToType, toID)).Body(body.Build()).Build()
	resp, err := g.api.Im.Message.Create(ctx, req)
	if err != nil {
		return "", err
	}
	if resp == nil || !resp.Success() {
		if resp != nil {
			return "", fmt.Errorf("feishu send failed: code=%d msg=%s", resp.Code, resp.Msg)
		}
		return "", errors.New("feishu send failed: nil response")
	}
	if resp.Data == nil || resp.Data.MessageId == nil || *resp.Data.MessageId == "" {
		return "", errors.New("feishu send succeeded without message_id")
	}
	return *resp.Data.MessageId, nil
}

// Start 启动飞书长连接入站。
func (g *LarkGateway) Start(ctx context.Context, onInbound func(ctx context.Context, m model.Message) error) error {
	if onInbound == nil {
		return errors.New("missing inbound callback")
	}
	disp := g.eventDispatcher(onInbound)
	return g.startReceiver(ctx, disp)
}

func (g *LarkGateway) newWSClient(disp *dispatcher.EventDispatcher, ready func()) sdkConnection {
	return larkws.NewClient(g.appID, g.appSecret,
		larkws.WithEventHandler(disp),
		larkws.WithLogLevel(larkcore.LogLevelError),
		larkws.WithOnReady(func() {
			ready()
			g.observeWSLifecycle("ready", nil)
		}),
		larkws.WithOnReconnecting(func() {
			g.observeWSLifecycle("reconnecting", nil)
		}),
		larkws.WithOnReconnected(func() {
			ready()
			g.observeWSLifecycle("reconnected", nil)
		}),
		larkws.WithOnDisconnected(func() {
			g.observeWSLifecycle("disconnected", nil)
		}),
		larkws.WithOnError(func(err error) {
			g.observeWSLifecycle("error", err)
		}),
	)
}

// eventDispatcher is shared by the real WebSocket client and raw-event tests.
func (g *LarkGateway) eventDispatcher(onInbound func(context.Context, model.Message) error) *dispatcher.EventDispatcher {
	return dispatcher.NewEventDispatcher("", "").OnP2MessageReadV1(func(ctx context.Context, ev *larkim.P2MessageReadV1) error {
		return nil // 已读回执无需处理，注册空 handler 避免 SDK 报 "not found handler" 刷错误日志
	}).OnP2MessageReceiveV1(func(ctx context.Context, ev *larkim.P2MessageReceiveV1) error {
		return g.observeInboundEvent(ctx, ev, onInbound)
	}).OnP2TaskUpdateTenantV1(func(_ context.Context, _ *larktask.P2TaskUpdateTenantV1) error {
		// Tenant task updates are subscribed externally; they are not Hub messages.
		count := g.ingress.taskUpdateIgnored.Add(1)
		// Keep cumulative observability without one log line per ignored event.
		if count != 0 && count&(count-1) == 0 {
			g.log().Info("feishu ingress event_ignored", "bot_channel", g.botChannelID,
				"event_type", "task.task.update_tenant_v1", "reason", "unsupported_task_event", "count", count)
		}
		return nil
	})
}

func (g *LarkGateway) observeInboundEvent(
	ctx context.Context,
	ev *larkim.P2MessageReceiveV1,
	onInbound func(context.Context, model.Message) error,
) error {
	done, ok := g.receiver.callbacks.Enter("inbound")
	if !ok {
		g.receiver.rejected.Add(1)
		return ErrReceiverDraining
	}
	defer done()
	msgID := feishuEventMessageID(ev)
	received := g.ingress.eventReceived.Add(1)
	g.log().Info("feishu ingress event_received",
		"bot_channel", g.botChannelID, "feishu_msg_id", msgID, "count", received)
	msg, err := g.messageFromEvent(ev)
	if err != nil {
		rejected := g.ingress.rejected.Add(1)
		g.log().Warn("feishu ingress rejected",
			"bot_channel", g.botChannelID, "feishu_msg_id", msgID,
			"reason", err.Error(), "count", rejected)
		return err
	}
	normalized := g.ingress.normalized.Add(1)
	g.log().Info("feishu ingress normalized",
		"bot_channel", g.botChannelID, "feishu_msg_id", msg.FeishuMsgID, "count", normalized)
	if err := onInbound(ctx, msg); err != nil {
		failed := g.ingress.enqueueError.Add(1)
		g.log().Error("feishu ingress message_enqueue_error",
			"bot_channel", g.botChannelID, "feishu_msg_id", msg.FeishuMsgID,
			"reason", err.Error(), "count", failed)
		return err
	}
	enqueued := g.ingress.enqueued.Add(1)
	g.log().Info("feishu ingress message_enqueued",
		"bot_channel", g.botChannelID, "feishu_msg_id", msg.FeishuMsgID, "count", enqueued)
	return nil
}

func feishuEventMessageID(ev *larkim.P2MessageReceiveV1) string {
	if ev == nil || ev.Event == nil || ev.Event.Message == nil {
		return ""
	}
	return value(ev.Event.Message.MessageId)
}

func (g *LarkGateway) log() *slog.Logger {
	if g.logger != nil {
		return g.logger
	}
	return slog.Default()
}

func (g *LarkGateway) observeWSLifecycle(state string, err error) {
	var count uint64
	switch state {
	case "ready":
		count = g.ingress.wsReady.Add(1)
	case "reconnecting":
		count = g.ingress.wsReconnecting.Add(1)
	case "reconnected":
		count = g.ingress.wsReconnected.Add(1)
	case "disconnected":
		count = g.ingress.wsDisconnected.Add(1)
	case "error":
		count = g.ingress.wsError.Add(1)
	default:
		g.log().Warn("feishu ws lifecycle ignored", "state", state, "bot_channel", g.botChannelID)
		return
	}
	args := []any{"state", state, "bot_channel", g.botChannelID, "count", count}
	if err != nil {
		args = append(args, "error", err)
		g.log().Error("feishu ws lifecycle", args...)
		return
	}
	if state == "reconnecting" || state == "disconnected" {
		g.log().Warn("feishu ws lifecycle", args...)
		return
	}
	g.log().Info("feishu ws lifecycle", args...)
}

func (g *LarkGateway) messageFromEvent(ev *larkim.P2MessageReceiveV1) (model.Message, error) {
	if ev == nil || ev.Event == nil || ev.Event.Message == nil {
		return model.Message{}, errors.New("empty feishu message event")
	}
	m := ev.Event.Message
	msgID := value(m.MessageId)
	chatType, feishuID, err := normalizeChat(m.ChatType, m.ChatId, ev.Event.Sender)
	if err != nil {
		return model.Message{}, err
	}
	senderOpenID := senderOpenID(ev.Event.Sender)
	content := normalizeContent(value(m.Content))
	var reply *model.FeishuReplyMetadata
	if value(m.ParentId) != "" || value(m.RootId) != "" {
		reply = &model.FeishuReplyMetadata{Authenticated: true, FR1Verified: true, CreatedMillis: value(m.CreateTime), ContentSHA: fmt.Sprintf("%x", sha256.Sum256([]byte(content))), MessageID: msgID, ParentID: value(m.ParentId), RootID: value(m.RootId), MessageType: value(m.MessageType), ChatID: value(m.ChatId)}
		if ev.EventV2Base != nil && ev.EventV2Base.Header != nil {
			if ev.EventV2Base.Header.AppID != "" && ev.EventV2Base.Header.AppID != g.appID {
				return model.Message{}, errors.New("feishu reply application mismatch")
			}
			reply.EventID, reply.AppID, reply.Tenant = ev.EventV2Base.Header.EventID, ev.EventV2Base.Header.AppID, ev.EventV2Base.Header.TenantKey
		}
		if ev.Event.Sender != nil {
			reply.SenderType = value(ev.Event.Sender.SenderType)
			reply.SenderTenant = value(ev.Event.Sender.TenantKey)
			if tenant := value(ev.Event.Sender.TenantKey); tenant != "" && reply.Tenant != "" && tenant != reply.Tenant {
				return model.Message{}, errors.New("feishu reply tenant mismatch")
			}
		}
	}
	return model.Message{
		ID:                msgID,
		ChatEntityID:      entityID(g.botChannelID, chatType, feishuID),
		Direction:         model.DirectionIn,
		BotChannelID:      g.botChannelID,
		FeishuMsgID:       msgID,
		ChatType:          chatType,
		SenderOpenID:      senderOpenID,
		IngressProvenance: model.IngressFeishuWSAuthenticated,
		FeishuReply:       reply,
		FeishuContact:     contactProofFromAccount(accountProofFromEvent(g.botChannelID, g.appID, ev, msgID, senderOpenID, content), content),
		FeishuAccount:     accountProofFromEvent(g.botChannelID, g.appID, ev, msgID, senderOpenID, content),
		Content:           content,
		CreatedAt:         parseMillisTime(value(m.CreateTime)),
	}, nil
}

// ResolveChatName 通过 REST 获取群名称。
func (g *LarkGateway) ResolveChatName(ctx context.Context, _, chatID string) (string, error) {
	resp, err := g.api.Im.Chat.Get(ctx, larkim.NewGetChatReqBuilder().ChatId(chatID).UserIdType("open_id").Build())
	if err != nil {
		return "", err
	}
	if resp == nil || !resp.Success() {
		if resp != nil {
			return "", fmt.Errorf("feishu get chat failed: code=%d msg=%s", resp.Code, resp.Msg)
		}
		return "", errors.New("feishu get chat failed: nil response")
	}
	if resp.Data == nil || resp.Data.Name == nil {
		return "", nil
	}
	return *resp.Data.Name, nil
}

// ResolveUserName 通过 REST 获取用户姓名。
func (g *LarkGateway) ResolveUserName(ctx context.Context, _, openID string) (string, error) {
	resp, err := g.api.Contact.User.Get(ctx, larkcontact.NewGetUserReqBuilder().
		UserId(openID).
		UserIdType("open_id").
		DepartmentIdType("open_department_id").
		Build())
	if err != nil {
		return "", err
	}
	if resp == nil || !resp.Success() {
		if resp != nil {
			return "", fmt.Errorf("feishu get user failed: code=%d msg=%s", resp.Code, resp.Msg)
		}
		return "", errors.New("feishu get user failed: nil response")
	}
	if resp.Data == nil || resp.Data.User == nil || resp.Data.User.Name == nil {
		return "", nil
	}
	return *resp.Data.User.Name, nil
}

// ResolveNameToID 当前只对群名做精确搜索；个人按姓名反查容易重名，保守拒绝。
func (g *LarkGateway) ResolveNameToID(ctx context.Context, _, name, chatType string) (string, error) {
	if model.ChatType(chatType) != model.ChatGroup {
		return "", errors.New("resolve personal name to open_id is ambiguous")
	}
	resp, err := g.api.Im.Chat.Search(ctx, larkim.NewSearchChatReqBuilder().
		Query(name).
		UserIdType("open_id").
		PageSize(20).
		Build())
	if err != nil {
		return "", err
	}
	if resp == nil || !resp.Success() {
		if resp != nil {
			return "", fmt.Errorf("feishu search chat failed: code=%d msg=%s", resp.Code, resp.Msg)
		}
		return "", errors.New("feishu search chat failed: nil response")
	}
	if resp.Data == nil {
		return "", errors.New("chat name not found")
	}
	var matches []string
	for _, item := range resp.Data.Items {
		if item == nil || item.Name == nil || item.ChatId == nil {
			continue
		}
		if *item.Name == name {
			matches = append(matches, *item.ChatId)
		}
	}
	switch len(matches) {
	case 1:
		return matches[0], nil
	case 0:
		return "", errors.New("chat name not found")
	default:
		return "", errors.New("chat name is ambiguous")
	}
}

func (g *LarkGateway) CollectSeenPersons(ctx context.Context) ([]model.SeenPerson, error) {
	var out []model.SeenPerson
	pageToken := ""
	for {
		builder := larkim.NewListChatReqBuilder().UserIdType("open_id").PageSize(100).Types("group")
		if pageToken != "" {
			builder.PageToken(pageToken)
		}
		resp, err := g.api.Im.Chat.List(ctx, builder.Build())
		if err != nil {
			return nil, err
		}
		if resp == nil || !resp.Success() {
			if resp != nil {
				return nil, fmt.Errorf("feishu list chats failed: code=%d msg=%s", resp.Code, resp.Msg)
			}
			return nil, errors.New("feishu list chats failed: nil response")
		}
		if resp.Data != nil {
			for _, chat := range resp.Data.Items {
				if chat == nil || chat.ChatId == nil || *chat.ChatId == "" {
					continue
				}
				members, err := g.collectChatMembers(ctx, *chat.ChatId)
				if err != nil {
					return nil, err
				}
				out = append(out, members...)
			}
			if resp.Data.HasMore != nil && *resp.Data.HasMore && resp.Data.PageToken != nil {
				pageToken = *resp.Data.PageToken
				continue
			}
		}
		break
	}
	return out, nil
}

func (g *LarkGateway) collectChatMembers(ctx context.Context, chatID string) ([]model.SeenPerson, error) {
	var out []model.SeenPerson
	pageToken := ""
	for {
		builder := larkim.NewGetChatMembersReqBuilder().ChatId(chatID).MemberIdType("open_id").PageSize(100)
		if pageToken != "" {
			builder.PageToken(pageToken)
		}
		resp, err := g.api.Im.ChatMembers.Get(ctx, builder.Build())
		if err != nil {
			return nil, err
		}
		if resp == nil || !resp.Success() {
			if resp != nil {
				return nil, fmt.Errorf("feishu list chat members failed: code=%d msg=%s", resp.Code, resp.Msg)
			}
			return nil, errors.New("feishu list chat members failed: nil response")
		}
		if resp.Data != nil {
			for _, member := range resp.Data.Items {
				if member == nil || member.MemberId == nil || *member.MemberId == "" {
					continue
				}
				out = append(out, model.SeenPerson{
					OpenID:       *member.MemberId,
					BotChannelID: g.botChannelID,
					Name:         value(member.Name),
					Source:       "group",
					LastSeenAt:   time.Now().UTC(),
				})
			}
			if resp.Data.HasMore != nil && *resp.Data.HasMore && resp.Data.PageToken != nil {
				pageToken = *resp.Data.PageToken
				continue
			}
		}
		break
	}
	return out, nil
}

func normalizeChat(chatTypePtr, chatIDPtr *string, sender *larkim.EventSender) (model.ChatType, string, error) {
	switch value(chatTypePtr) {
	case "group", "topic_group":
		chatID := value(chatIDPtr)
		if chatID == "" {
			return "", "", errors.New("missing group chat_id")
		}
		return model.ChatGroup, chatID, nil
	case "p2p", "":
		openID := senderOpenID(sender)
		if openID == "" {
			return "", "", errors.New("missing sender open_id")
		}
		return model.ChatPersonal, openID, nil
	default:
		return "", "", fmt.Errorf("unsupported feishu chat_type %q", value(chatTypePtr))
	}
}

func senderOpenID(sender *larkim.EventSender) string {
	if sender == nil || sender.SenderId == nil || sender.SenderId.OpenId == nil {
		return ""
	}
	return *sender.SenderId.OpenId
}

func normalizeContent(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return `{"text":""}`
	}
	var js map[string]any
	if json.Unmarshal([]byte(raw), &js) == nil {
		return raw
	}
	b, _ := json.Marshal(map[string]string{"text": raw})
	return string(b)
}

func parseMillisTime(raw string) time.Time {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}
	}
	ms, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || ms <= 0 {
		return time.Time{}
	}
	return time.UnixMilli(ms).UTC()
}

func entityID(botChannelID string, chatType model.ChatType, feishuID string) string {
	return botChannelID + ":" + string(chatType) + ":" + feishuID
}

func receiveIDType(toType, toID string) string {
	if model.ChatType(toType) == model.ChatGroup || strings.HasPrefix(toID, "oc_") {
		return "chat_id"
	}
	return "open_id"
}

func value(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// Fake 是本地测试发送器：不访问飞书，只记录发送请求。
type Fake struct {
	mu   sync.Mutex
	Sent []OutMessage
	Seen []model.SeenPerson
}

func (f *Fake) Send(_ context.Context, out OutMessage) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Sent = append(f.Sent, out)
	return fmt.Sprintf("fake_msg_%d", len(f.Sent)), nil
}

func (f *Fake) ResolveChatName(_ context.Context, _, chatID string) (string, error) {
	return chatID, nil
}

func (f *Fake) ResolveUserName(_ context.Context, _, openID string) (string, error) {
	return openID, nil
}

func (f *Fake) ResolveNameToID(_ context.Context, _, name, _ string) (string, error) {
	return name, nil
}

func (f *Fake) CollectSeenPersons(_ context.Context) ([]model.SeenPerson, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]model.SeenPerson, len(f.Seen))
	copy(out, f.Seen)
	return out, nil
}

func (f *Fake) SentMessages() []OutMessage {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]OutMessage, len(f.Sent))
	copy(out, f.Sent)
	return out
}

func accountProofFromEvent(bot, app string, ev *larkim.P2MessageReceiveV1, id, subject, content string) *model.FeishuAccountProof {
	if ev == nil || ev.Event == nil || ev.Event.Sender == nil || ev.EventV2Base == nil || ev.EventV2Base.Header == nil {
		return nil
	}
	h := ev.EventV2Base.Header
	s := ev.Event.Sender
	if app == "" || h.AppID != app || h.TenantKey == "" || value(s.TenantKey) != h.TenantKey {
		return nil
	}
	union := ""
	if s.SenderId != nil {
		union = value(s.SenderId.UnionId)
	}
	return &model.FeishuAccountProof{Verified: true, Bot: bot, App: app, Tenant: h.TenantKey, SenderTenant: value(s.TenantKey), Subject: subject, UnionID: union, SenderType: value(s.SenderType), MessageID: id, ContentSHA: fmt.Sprintf("%x", sha256.Sum256([]byte(content)))}
}

func contactProofFromAccount(p *model.FeishuAccountProof, content string) *model.FeishuContactProof {
	if p == nil {
		return nil
	}
	return &model.FeishuContactProof{Verified: p.Verified, Bot: p.Bot, App: p.App, Tenant: p.Tenant, SenderTenant: p.SenderTenant, Subject: p.Subject, SenderType: p.SenderType, MessageID: p.MessageID, ContentSHA: p.ContentSHA, StoredContentSHA: fmt.Sprintf("%x", sha256.Sum256([]byte(redact.Content(content))))}
}

// PrepareContactProof is called by the webhook adapter only after app/token
// verification; body-supplied provenance never reaches this constructor.
func PrepareContactProof(m *model.Message) {
	if m.FeishuAccount != nil && m.FeishuAccount.Verified {
		m.FeishuContact = contactProofFromAccount(m.FeishuAccount, m.Content)
	}
}
