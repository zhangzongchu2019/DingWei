package m8

import "context"

// feishuJournalMessageTypeKey carries the inbound Feishu message_type into the
// session route decision journal (lead-approved additive logging, 2026-12-07).
// It is log-only: envelope meta, persisted bytes and routing semantics never
// change. Media close-out dispatch sets it from the durable binding kind; the
// live inbound path sets it from the verified FeishuReply metadata.
type feishuJournalMessageTypeKey struct{}

func withFeishuJournalMessageType(ctx context.Context, messageType string) context.Context {
	if messageType == "" {
		return ctx
	}
	return context.WithValue(ctx, feishuJournalMessageTypeKey{}, messageType)
}

func feishuJournalMessageType(ctx context.Context) string {
	if value, _ := ctx.Value(feishuJournalMessageTypeKey{}).(string); value != "" {
		return value
	}
	return "-"
}
