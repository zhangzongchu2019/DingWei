package identity_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
)

func TestContactInviteOneHourPG(t *testing.T) {
	for _, tc := range []struct {
		name               string
		lifetime, redeemAt time.Duration
		createOK, redeemOK bool
	}{
		{"last-microsecond-and-single-use", 60 * time.Minute, 60*time.Minute - time.Microsecond, true, true},
		{"exact-expiry", 60 * time.Minute, 60 * time.Minute, true, false},
		{"61-minutes-rejected", 61 * time.Minute, 0, false, false},
		{"zero-lifetime-rejected", 0, 0, false, false},
		{"stored-15-minute-code-is-not-extended", 15 * time.Minute, 15 * time.Minute, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _, _, now := contactPG(t)
			ctx := context.Background()
			i := contactInvite(now)
			i.Expires = now.Add(tc.lifetime)
			err := s.CreateContactInvite(ctx, i, now)
			if (err == nil) != tc.createOK {
				t.Fatalf("CCTTL_CREATE_BOUNDARY: lifetime=%s accepted=%v want=%v", tc.lifetime, err == nil, tc.createOK)
			}
			if !tc.createOK {
				return
			}
			g, err := s.RedeemContactInvite(ctx, i.Digest, contactHuman(i), now.Add(tc.redeemAt))
			if (err == nil && g != nil) != tc.redeemOK {
				t.Fatalf("CCTTL_REDEEM_BOUNDARY: at=%s accepted=%v want=%v", tc.redeemAt, err == nil && g != nil, tc.redeemOK)
			}
			if tc.redeemOK {
				if _, err := s.RedeemContactInvite(ctx, i.Digest, contactHuman(i), now.Add(tc.redeemAt)); err == nil {
					t.Fatal("CCTTL_SINGLE_USE: second redemption accepted")
				}
			}
		})
	}
}

func TestContactInviteOneHourOwnerQuotaPG(t *testing.T) {
	s, p, a, now := contactPG(t)
	ctx := context.Background()
	if _, err := p.Exec(ctx, a, `INSERT INTO np_agent(id,owner_lc,name,name_lc,origin,state,credential_hash,created_at) VALUES('agent-two','alice','second','second','selfhost','active','cred2',$1),('bob-agent','bob','leader','leader','selfhost','active','cred3',$1)`, now); err != nil {
		t.Fatal(err)
	}
	makeInvite := func(n int) identity.ContactInvite {
		i := contactInvite(now)
		i.Digest = identity.ContactDigest(fmt.Sprintf("synthetic-code-%d", n))
		i.Expires = now.Add(60 * time.Minute)
		if n%2 == 1 {
			i.AgentID = "agent-two"
		}
		return i
	}
	first := makeInvite(0)
	for n := 0; n < 20; n++ {
		i := makeInvite(n)
		if n == 0 {
			i = first
		}
		if err := s.CreateContactInvite(ctx, i, now); err != nil {
			t.Fatalf("CCTTL_QUOTA_FIRST_20: %d %v", n, err)
		}
	}
	if _, err := s.RedeemContactInvite(ctx, first.Digest, contactHuman(first), now); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateContactInvite(ctx, makeInvite(20), now.Add(59*time.Minute)); err == nil {
		t.Fatal("CCTTL_QUOTA_USED_STILL_COUNTS: unexpired used code freed a slot or owner limit was exceeded")
	}
	bob := makeInvite(21)
	bob.Owner = "bob"
	bob.AgentID = "bob-agent"
	if err := s.CreateContactInvite(ctx, bob, now); err != nil {
		t.Fatal("CCTTL_QUOTA_OWNER_ISOLATION", err)
	}
	next := makeInvite(22)
	next.Expires = now.Add(120 * time.Minute)
	if err := s.CreateContactInvite(ctx, next, now.Add(60*time.Minute)); err != nil {
		t.Fatal("CCTTL_QUOTA_EXPIRY_RELEASE", err)
	}
}
