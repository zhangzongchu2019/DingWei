package envelope_test

import (
	"context"
	"crypto/ed25519"
	"errors"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/binding"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dedup"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtime"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/envelope"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/store"
)

func base(f *dwtest.Fixture) envelope.Verified {
	return envelope.Verified{
		Recipient: dwtest.Recipient, MessageID: "m-1", ContentDigest: "d-1",
		InReplyTo: "", Sender: dwtest.Sender, DeviceID: dwtest.SenderDev,
		Audience: envelope.BridgeAudience, Scopes: []string{dwtest.Scope},
		AuthGeneration: 1, IssuedAt: f.Clock.Now(),
	}
}

func sign(t *testing.T, f *dwtest.Fixture, v envelope.Verified) envelope.Verified {
	t.Helper()
	signed, err := envelope.Sign(f.Keys.Priv, v)
	if err != nil {
		t.Fatalf("签名: %v", err)
	}
	return signed
}

// TestAD002_SigningCoverageIsFourItems 核 DW05-AD-002 正文的覆盖面：
// 签名 MUST 至少覆盖收件人、消息 ID、内容摘要、回复关联四项。
func TestAD002_SigningCoverageIsFourItems(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	signed := sign(t, f, base(f))

	// 先确认原件验得过。
	if _, err := f.Node.Verifier.Verify(ctx, signed); err != nil {
		t.Fatalf("原件应验得过: %v", err)
	}

	cases := map[string]func(envelope.Verified) envelope.Verified{
		"改收件人":          func(v envelope.Verified) envelope.Verified { v.Recipient = "ou_other"; return v },
		"换消息ID":         func(v envelope.Verified) envelope.Verified { v.MessageID = "m-2"; return v },
		"改正文内容摘要":       func(v envelope.Verified) envelope.Verified { v.ContentDigest = "d-2"; return v },
		"伪造in_reply_to": func(v envelope.Verified) envelope.Verified { v.InReplyTo = "m-9"; return v },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			// 每个子用例都用新夹具：重放去重记录不共享。
			f := dwtest.NewFixture(t)
			tampered := mutate(sign(t, f, base(f)))
			_, err := f.Node.Verifier.Verify(ctx, tampered)
			if !errors.Is(err, envelope.ErrBadSignature) {
				t.Fatalf("[DW05-MUT-T-20] 改动 %s 之后签名必须验不过，实为 %v", name, err)
			}
		})
	}

	// 同一件事的静态形态：SelfCheckCoverage 自己能查出覆盖面缺口。
	if err := envelope.SelfCheckCoverage(); err != nil {
		t.Fatalf("[DW05-MUT-T-20s] 覆盖面自检不该失败: %v", err)
	}
	if got := len(envelope.RequiredCoverage()); got != 4 {
		t.Fatalf("规格写死的覆盖项应为 4 项，实为 %d", got)
	}
}

// TestAD002_S01_FourWayConsistency 核 S01：四者中任一不一致即拒，
// MUST NOT 以「签名本身有效」为由放行。
func TestAD002_S01_FourWayConsistency(t *testing.T) {
	ctx := context.Background()

	t.Run("公钥属于别人", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		// 另造一把钥匙并登记到**另一个主体**名下，用它签、却自称是 Sender。
		other := dwtest.NewKeys(t, 3)
		if err := f.Node.Bindings.UpsertPrincipal(ctx, binding.Principal{
			Principal: "ou_third", AuthGeneration: 1,
			GrantedScopes: []string{dwtest.Scope},
		}); err != nil {
			t.Fatal(err)
		}
		if err := f.Node.Bindings.Upsert(ctx, binding.Record{
			Principal: "ou_third", DeviceID: "dev-third", PublicKey: other.Pub,
			AuthGeneration: 1, ExpiresAtMS: dwtime.Millis(f.Clock.Now().Add(time.Hour)),
		}); err != nil {
			t.Fatal(err)
		}
		v := base(f)
		signed, err := envelope.Sign(other.Priv, v) // 自称 Sender／SenderDev
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Node.Verifier.Verify(ctx, signed); !errors.Is(err, envelope.ErrBadSignature) {
			t.Fatalf("用别人的私钥签、却自称本主体，必须拒；实为 %v", err)
		}
	})

	t.Run("绑定代际早于主体当前代际", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		signed := sign(t, f, base(f))
		// 主体代际推进到 2，而绑定还停在 1。
		if err := f.Node.Bindings.UpsertPrincipal(ctx, binding.Principal{
			Principal: dwtest.Sender, AuthGeneration: 2,
			GrantedScopes: []string{dwtest.Scope},
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := f.Node.Verifier.Verify(ctx, signed); !errors.Is(err, binding.ErrGenerationStale) {
			t.Fatalf("[DW05-MUT-T-73] 绑定代际过期必须拒；实为 %v", err)
		}
	})

	t.Run("绑定已过期", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		signed := sign(t, f, base(f))
		f.Clock.Advance(16 * 24 * time.Hour)
		if _, err := f.Node.Verifier.Verify(ctx, signed); !errors.Is(err, binding.ErrExpired) {
			t.Fatalf("[DW05-MUT-T-73e] 绑定过期必须拒；实为 %v", err)
		}
	})

	t.Run("绑定已撤销", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		signed := sign(t, f, base(f))
		if err := f.Node.Bindings.Revoke(ctx, dwtest.Sender, dwtest.SenderDev); err != nil {
			t.Fatal(err)
		}
		if _, err := f.Node.Verifier.Verify(ctx, signed); !errors.Is(err, binding.ErrRevoked) {
			t.Fatalf("[DW05-MUT-T-73r] 被撤销设备的历史签名必须拒；实为 %v", err)
		}
	})
}

// TestAD002_S02_MissingOrBadSignatureRejected 核 S02：签名验不过或缺失即拒收，
// MUST NOT 降级成「只有自述块的消息」继续投递。
func TestAD002_S02_MissingOrBadSignatureRejected(t *testing.T) {
	ctx := context.Background()

	f := dwtest.NewFixture(t)
	unsigned := base(f)
	if _, err := f.Node.Verifier.Verify(ctx, unsigned); !errors.Is(err, envelope.ErrNoSignature) {
		t.Fatalf("缺签必须拒；实为 %v", err)
	}

	f2 := dwtest.NewFixture(t)
	bad := sign(t, f2, base(f2))
	bad.Signature[0] ^= 0xff
	if _, err := f2.Node.Verifier.Verify(ctx, bad); !errors.Is(err, envelope.ErrBadSignature) {
		t.Fatalf("签名验不过必须拒；实为 %v", err)
	}
}

// TestAD002_S03_AudienceAndRevocationCheckedEveryTime 核 S03。
func TestAD002_S03_AudienceAndRevocationCheckedEveryTime(t *testing.T) {
	ctx := context.Background()

	t.Run("受众不符", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		v := base(f)
		v.Audience = "mcp-gateway"
		signed, err := envelope.Sign(f.Keys.Priv, v)
		if err != nil {
			t.Fatal(err)
		}
		signed.Audience = "mcp-gateway" // Sign 不覆盖空值时的默认填充
		if _, err := f.Node.Verifier.Verify(ctx, signed); !errors.Is(err, envelope.ErrAudience) {
			t.Fatalf("受众不是 bridge 专用 audience 必须拒；实为 %v", err)
		}
	})

	t.Run("撤销状态每次入站都查_不缓存判定结果", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		// 第一条过，第二条在撤销之后必须被拒：判定结果不得被缓存。
		first := sign(t, f, base(f))
		if _, err := f.Node.Verifier.Verify(ctx, first); err != nil {
			t.Fatalf("第一条应过: %v", err)
		}
		if err := f.Node.Bindings.Revoke(ctx, dwtest.Sender, dwtest.SenderDev); err != nil {
			t.Fatal(err)
		}
		v := base(f)
		v.MessageID = "m-2"
		second := sign(t, f, v)
		if _, err := f.Node.Verifier.Verify(ctx, second); !errors.Is(err, binding.ErrRevoked) {
			t.Fatalf("撤销后第二条必须拒；实为 %v", err)
		}
	})
}

// TestAD002_S04_ServerClockGoverns 核 S04：时刻一律以服务端为准，
// 超出偏移窗口的消息被拒，客户端自报时刻不延长任何有效期。
func TestAD002_S04_ServerClockGoverns(t *testing.T) {
	ctx := context.Background()

	for name, skew := range map[string]time.Duration{
		"客户端回拨": -2 * envelope.DefaultSkewWindow,
		"客户端快进": 2 * envelope.DefaultSkewWindow,
	} {
		t.Run(name, func(t *testing.T) {
			f := dwtest.NewFixture(t)
			v := base(f)
			v.IssuedAt = f.Clock.Now().Add(skew)
			signed := sign(t, f, v)
			if _, err := f.Node.Verifier.Verify(ctx, signed); !errors.Is(err, envelope.ErrClockSkew) {
				t.Fatalf("超出偏移窗口必须拒；实为 %v", err)
			}
		})
	}

	// 客户端把时刻快进到很久以后，也延不了绑定的寿命：
	// 绑定过期是按**服务端**时刻判的。
	t.Run("自报时刻延不了有效期", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		f.Clock.Advance(16 * 24 * time.Hour) // 服务端已过绑定有效期
		v := base(f)
		v.IssuedAt = f.Clock.Now() // 自报时刻与服务端一致，窗口内
		signed := sign(t, f, v)
		if _, err := f.Node.Verifier.Verify(ctx, signed); !errors.Is(err, binding.ErrExpired) {
			t.Fatalf("服务端侧已过期就该拒，自报时刻帮不上忙；实为 %v", err)
		}
	})
}

// TestAD002_S05_ReplayRejectedAcrossRestart 核 S05：去重记录跨 Hub 重启存活。
func TestAD002_S05_ReplayRejectedAcrossRestart(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	signed := sign(t, f, base(f))

	res, err := f.Node.Verifier.Verify(ctx, signed)
	if err != nil {
		t.Fatalf("首次应过: %v", err)
	}
	// 🔴 Verify 只做**前置检查**，登记那一步与受理同在一个原子提交里。
	// 这里显式走一次登记，模拟那次受理把去重记录提交掉。
	if err := f.Node.Seen.MarkSeen(ctx, res.SignatureKey, f.Clock); err != nil {
		t.Fatalf("登记去重: %v", err)
	}
	if _, err := f.Node.Verifier.Verify(ctx, signed); !errors.Is(err, envelope.ErrReplay) {
		t.Fatalf("[DW05-MUT-T-75] 原样重放必须被判为重放；实为 %v", err)
	}

	// 「跨 Hub 重启」要**换一个库句柄**来验，不能只换一个 Verifier。
	//
	// 🔴 这一点是被变异测出来的：把去重记录改成进程内的一张 map，再用
	// 「新建一个 Verifier」去验，重放照样被拦下——因为那张 map 在同一个进程里
	// 根本没被重启掉。于是那条变异假性为绿，判据等于没验。
	// 正确的读法是另开一个指向**同一个库文件**的句柄，去库里把那条去重记录读出来：
	// 只放内存的实现，库里压根没有这一行。
	reopenedDB, err := store.OpenRole(ctx, f.Node.Hub.Path(), store.RoleHub)
	if err != nil {
		t.Fatalf("重开库: %v", err)
	}
	defer reopenedDB.Close()
	reopenedSeen := dedup.New(reopenedDB)
	sigKey := dedup.SignatureKey(signed.Signature)
	if _, err := reopenedSeen.FirstSeen(ctx, sigKey); err != nil {
		t.Fatalf("重启后库里查不到那条去重记录（去重记录不得只放内存）: %v", err)
	}
	reopened := envelope.NewVerifier(binding.NewRegistry(reopenedDB), reopenedSeen, f.Clock, 0)
	if _, err := reopened.Verify(ctx, signed); !errors.Is(err, envelope.ErrReplay) {
		t.Fatalf("重启后重放必须仍被拦下；实为 %v", err)
	}
}

func TestAD002_ScopeMustMatchCurrentGrant(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	v := base(f)
	v.Scopes = []string{dwtest.Scope, "admin:all"}
	signed := sign(t, f, v)
	if _, err := f.Node.Verifier.Verify(ctx, signed); !errors.Is(err, envelope.ErrScopeExceedsGrant) {
		t.Fatalf("断言范围超出当前授权必须拒；实为 %v", err)
	}
}

// TestSignRejectsShortKey 核 Sign 的入参校验。
func TestSignRejectsShortKey(t *testing.T) {
	if _, err := envelope.Sign(ed25519.PrivateKey("too-short"), envelope.Verified{}); err == nil {
		t.Fatal("短私钥应被拒")
	}
}
