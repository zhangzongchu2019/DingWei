package identity_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
)

func mediaPG(t *testing.T) *identity.PGStore {
	t.Helper()
	p, a := pgSchemaFactory(t)(t)
	if _, e := p.Exec(context.Background(), a, identity.PGSchemaSQL); e != nil {
		t.Fatal(e)
	}
	return identity.NewPGStore(p)
}

func mediaBinding(now time.Time) identity.MediaBinding {
	return identity.MediaBinding{
		ID: identity.ContactRandom(), BotChannelID: "bot1", MessageID: "om_L", ImageKey: "img_v2_x",
		Tenant: "FEISHU_ID_FAKE_TEST_628b49d96d", SenderOpenID: "ou_E", AppID: "cli_FAKE_TEST_172dd4a036", ContentSHA: strings.Repeat("d", 64),
		Created: now, Expires: now.Add(7 * 24 * time.Hour),
	}
}

func mediaAsset() identity.MediaAsset {
	return identity.MediaAsset{
		ManifestSHA: strings.Repeat("a", 64), AssetSHA: strings.Repeat("b", 64), FileID: strings.Repeat("c", 64),
		Media: "image/png", Width: 640, Height: 200, Size: 1234,
		ManifestJSON: `{"v":1,"bot_channel_id":"bot1","app_id":"cli_FAKE_TEST_172dd4a036","tenant":"FEISHU_ID_FAKE_TEST_628b49d96d","sender_open_id":"ou_E","message_id":"om_L","event_id":"","content_sha":"` + strings.Repeat("d", 64) + `","image_key":"img_v2_x","asset_sha":"` + strings.Repeat("b", 64) + `","media":"image/png","width":640,"height":200,"size":1234}`,
	}
}

func acceptComplete(t *testing.T, s *identity.PGStore, b identity.MediaBinding, now time.Time) {
	t.Helper()
	if created, err := s.AcceptMediaBinding(context.Background(), b, now); err != nil || !created {
		t.Fatalf("accept created=%v err=%v", created, err)
	}
	if err := s.CompleteMediaBinding(context.Background(), b.ID, mediaAsset(), now); err != nil {
		t.Fatalf("complete err=%v", err)
	}
}

func TestMediaBindingAcceptCompleteIdempotentAndConflict(t *testing.T) {
	s := mediaPG(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)
	b := mediaBinding(now)
	acceptComplete(t, s, b, now)
	got, err := s.MediaBindingByMessage(ctx, "bot1", "om_L", "img_v2_x")
	if err != nil || got == nil || got.State != "stored" || got.FileID != mediaAsset().FileID {
		t.Fatalf("get got=%+v err=%v", got, err)
	}
	// replay acceptance is idempotent (no second row, still stored)
	replay := b
	replay.ID = identity.ContactRandom()
	if created, err := s.AcceptMediaBinding(ctx, replay, now); err != nil || created {
		t.Fatalf("replay accept created=%v err=%v (want false,nil)", created, err)
	}
	// completing again with the identical manifest is idempotent
	if err := s.CompleteMediaBinding(ctx, b.ID, mediaAsset(), now); err != nil {
		t.Fatalf("re-complete identical err=%v", err)
	}
	// a swapped manifest for the same binding is a conflict, never an overwrite
	swapped := mediaAsset()
	swapped.ManifestSHA = strings.Repeat("d", 64)
	swapped.AssetSHA = strings.Repeat("e", 64)
	if err := s.CompleteMediaBinding(ctx, b.ID, swapped, now); !errors.Is(err, identity.ErrMediaBindingConflict) {
		t.Fatalf("swapped manifest err=%v want conflict", err)
	}
	after, _ := s.MediaBindingByMessage(ctx, "bot1", "om_L", "img_v2_x")
	if after.ManifestSHA != mediaAsset().ManifestSHA {
		t.Fatalf("conflict overwrote manifest: %s", after.ManifestSHA)
	}
	// a different image_key on the same message is a distinct binding
	other := b
	other.ID = identity.ContactRandom()
	other.ImageKey = "img_v2_y"
	acceptComplete(t, s, other, now)
}

func TestMediaBindingDispatchOnce(t *testing.T) {
	s := mediaPG(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)
	b := mediaBinding(now)
	acceptComplete(t, s, b, now)
	if err := s.MarkMediaDispatched(ctx, b.ID, "dlv_1", now); err != nil {
		t.Fatalf("dispatch err=%v", err)
	}
	got, _ := s.MediaBindingByMessage(ctx, "bot1", "om_L", "img_v2_x")
	if got.State != "dispatched" || got.DeliveryID != "dlv_1" {
		t.Fatalf("after dispatch %+v", got)
	}
	// a second dispatch is refused (an unknown result is never re-dispatched)
	if err := s.MarkMediaDispatched(ctx, b.ID, "dlv_2", now); !errors.Is(err, identity.ErrMediaState) {
		t.Fatalf("re-dispatch err=%v want ErrMediaState", err)
	}
	// a pending binding cannot dispatch before it is stored
	pending := mediaBinding(now)
	pending.ID = identity.ContactRandom()
	pending.MessageID = "om_FAKE001"
	if _, err := s.AcceptMediaBinding(ctx, pending, now); err != nil {
		t.Fatal(err)
	}
	if err := s.MarkMediaDispatched(ctx, pending.ID, "dlv_x", now); !errors.Is(err, identity.ErrMediaState) {
		t.Fatalf("dispatch pending err=%v want ErrMediaState", err)
	}
}

func TestMediaBindingTerminalTombstone(t *testing.T) {
	s := mediaPG(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)
	b := mediaBinding(now)
	acceptComplete(t, s, b, now)
	if err := s.MarkMediaTerminal(ctx, b.ID, "expired", now); err != nil {
		t.Fatalf("terminal err=%v", err)
	}
	if err := s.MarkMediaDispatched(ctx, b.ID, "dlv_1", now); !errors.Is(err, identity.ErrMediaState) {
		t.Fatalf("dispatch after expired err=%v", err)
	}
	// tombstone retained: replay acceptance is idempotent and the row survives
	replay := b
	replay.ID = identity.ContactRandom()
	if created, err := s.AcceptMediaBinding(ctx, replay, now); err != nil || created {
		t.Fatalf("tombstone replay created=%v err=%v", created, err)
	}
	got, _ := s.MediaBindingByMessage(ctx, "bot1", "om_L", "img_v2_x")
	if got == nil || got.State != "expired" {
		t.Fatalf("tombstone not retained %+v", got)
	}
	// a pending binding can also be tombstoned (accept then fail before download)
	pending := mediaBinding(now)
	pending.ID = identity.ContactRandom()
	pending.MessageID = "om_FFFY"
	if _, err := s.AcceptMediaBinding(ctx, pending, now); err != nil {
		t.Fatal(err)
	}
	if err := s.MarkMediaTerminal(ctx, pending.ID, "failed", now); err != nil {
		t.Fatalf("terminal from pending err=%v", err)
	}
	if err := s.CompleteMediaBinding(ctx, pending.ID, mediaAsset(), now); !errors.Is(err, identity.ErrMediaState) {
		t.Fatalf("complete after failed err=%v want ErrMediaState", err)
	}
}

func TestMediaBindingRecovery(t *testing.T) {
	s := mediaPG(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)
	// pending (accepted, not downloaded) is recoverable
	pending := mediaBinding(now)
	pending.MessageID = "om_J"
	if _, err := s.AcceptMediaBinding(ctx, pending, now); err != nil {
		t.Fatal(err)
	}
	// stored (downloaded, not dispatched) is recoverable
	stored := mediaBinding(now)
	stored.ID = identity.ContactRandom()
	stored.MessageID = "om_F"
	acceptComplete(t, s, stored, now)
	rec, err := s.RecoverableMediaBindings(ctx, now, 10)
	if err != nil || len(rec) != 2 {
		t.Fatalf("recoverable=%d err=%v want 2", len(rec), err)
	}
	// dispatched is not recoverable
	if err := s.MarkMediaDispatched(ctx, stored.ID, "dlv_1", now); err != nil {
		t.Fatal(err)
	}
	// terminal is not recoverable
	if err := s.MarkMediaTerminal(ctx, pending.ID, "failed", now); err != nil {
		t.Fatal(err)
	}
	rec, err = s.RecoverableMediaBindings(ctx, now, 10)
	if err != nil || len(rec) != 0 {
		t.Fatalf("after dispatch/terminal recoverable=%d err=%v want 0", len(rec), err)
	}
	// an expired pending row is not recoverable even though not dispatched
	expired := mediaBinding(now)
	expired.ID = identity.ContactRandom()
	expired.MessageID = "om_A"
	expired.Expires = now.Add(-time.Hour)
	if _, err := s.AcceptMediaBinding(ctx, expired, now); err == nil {
		t.Fatalf("accept with past expiry should be rejected")
	}
}

func TestMediaBindingInvalidInput(t *testing.T) {
	s := mediaPG(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)
	bad := []func(m *identity.MediaBinding){
		func(m *identity.MediaBinding) { m.ID = "" },
		func(m *identity.MediaBinding) { m.MessageID = "" },
		func(m *identity.MediaBinding) { m.ImageKey = "" },
		func(m *identity.MediaBinding) { m.Tenant = "" },
		func(m *identity.MediaBinding) { m.AppID = "" },
		func(m *identity.MediaBinding) { m.ContentSHA = "short" },
		func(m *identity.MediaBinding) { m.Expires = now },
	}
	for i, mut := range bad {
		m := mediaBinding(now)
		mut(&m)
		if _, err := s.AcceptMediaBinding(ctx, m, now); !errors.Is(err, identity.ErrMediaState) {
			t.Fatalf("bad accept %d err=%v want ErrMediaState", i, err)
		}
	}
	b := mediaBinding(now)
	if _, err := s.AcceptMediaBinding(ctx, b, now); err != nil {
		t.Fatal(err)
	}
	badAsset := []func(a *identity.MediaAsset){
		func(a *identity.MediaAsset) { a.ManifestSHA = "short" },
		func(a *identity.MediaAsset) { a.AssetSHA = "short" },
		func(a *identity.MediaAsset) { a.FileID = "" },
		func(a *identity.MediaAsset) { a.Media = "" },
		func(a *identity.MediaAsset) { a.Width = 0 },
		func(a *identity.MediaAsset) { a.Height = 0 },
		func(a *identity.MediaAsset) { a.Size = 0 },
		func(a *identity.MediaAsset) { a.ManifestJSON = "" },
		func(a *identity.MediaAsset) { a.ManifestJSON = strings.Repeat("x", 8193) },
	}
	for i, mut := range badAsset {
		a := mediaAsset()
		mut(&a)
		if err := s.CompleteMediaBinding(ctx, b.ID, a, now); !errors.Is(err, identity.ErrMediaState) {
			t.Fatalf("bad asset %d err=%v want ErrMediaState", i, err)
		}
	}
	if err := s.MarkMediaTerminal(ctx, "x", "bogus", now); !errors.Is(err, identity.ErrMediaState) {
		t.Fatalf("bogus terminal state err=%v", err)
	}
	if got, err := s.MediaBindingByMessage(ctx, "bot1", "absent", "img"); err != nil || got != nil {
		t.Fatalf("missing got=%v err=%v", got, err)
	}
}

func TestMediaBindingIdentityAndManifestBytesVerbatim(t *testing.T) {
	s := mediaPG(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)
	b := mediaBinding(now)
	acceptComplete(t, s, b, now)
	got, err := s.MediaBindingByMessage(ctx, "bot1", "om_L", "img_v2_x")
	if err != nil || got == nil {
		t.Fatalf("get err=%v", err)
	}
	if got.AppID != b.AppID || got.ContentSHA != strings.Repeat("d", 64) {
		t.Fatalf("BINDING_NATIVE_IDENTITY_LOST app=%q sha=%q", got.AppID, got.ContentSHA)
	}
	if got.ManifestJSON != mediaAsset().ManifestJSON {
		t.Fatal("BINDING_MANIFEST_BYTES_NOT_VERBATIM")
	}
	rec, err := s.RecoverableMediaBindings(ctx, now, 10)
	if err != nil || len(rec) != 1 || rec[0].ManifestJSON != mediaAsset().ManifestJSON || rec[0].AppID != b.AppID || rec[0].ContentSHA != strings.Repeat("d", 64) {
		t.Fatalf("RECOVERY_MANIFEST_BYTES_LOST n=%d err=%v", len(rec), err)
	}
}
