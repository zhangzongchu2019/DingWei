package routing_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtime"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/routing"
)

// 🔴 来源是调用方自己填的一个字符串。只检枚举的话，任何能调到 Choose 的
// 代码路径都能填 human-explicit 把规则建出来——那条判据等于没有。
func TestR6_P15_ChooseRequiresTrustedHumanSession(t *testing.T) {
	ctx := context.Background()

	cases := map[string]struct {
		setup func(t *testing.T, f *dwtest.Fixture) routing.Actor
		want  error
	}{
		"不带会话": {
			setup: func(*testing.T, *dwtest.Fixture) routing.Actor {
				return routing.Actor{Principal: dwtest.Recipient}
			},
			want: routing.ErrNoTrustedSession,
		},
		"会话不在本机册上": {
			setup: func(*testing.T, *dwtest.Fixture) routing.Actor {
				return routing.Actor{SessionID: "ghost", Principal: dwtest.Recipient}
			},
			want: routing.ErrNoTrustedSession,
		},
		"会话未验证为自然人": {
			setup: func(t *testing.T, f *dwtest.Fixture) routing.Actor {
				if err := f.Node.Routes.RegisterSession(ctx, dwtest.Machine, "bot-sess",
					dwtest.Recipient, false,
					dwtime.Millis(f.Clock.Now().Add(time.Hour))); err != nil {
					t.Fatal(err)
				}
				return routing.Actor{SessionID: "bot-sess", Principal: dwtest.Recipient}
			},
			want: routing.ErrNoTrustedSession,
		},
		"会话已过期": {
			setup: func(t *testing.T, f *dwtest.Fixture) routing.Actor {
				if err := f.Node.Routes.RegisterSession(ctx, dwtest.Machine, "old-sess",
					dwtest.Recipient, true,
					dwtime.Millis(f.Clock.Now().Add(-time.Second))); err != nil {
					t.Fatal(err)
				}
				return routing.Actor{SessionID: "old-sess", Principal: dwtest.Recipient}
			},
			want: routing.ErrNoTrustedSession,
		},
		"自称的主体与会话主体不符": {
			setup: func(*testing.T, *dwtest.Fixture) routing.Actor {
				return routing.Actor{SessionID: dwtest.SessionID, Principal: "ou_someone_else"}
			},
			want: routing.ErrNoTrustedSession,
		},
		"选择者不是该规则的收件主体": {
			setup: func(t *testing.T, f *dwtest.Fixture) routing.Actor {
				if err := f.Node.Routes.RegisterSession(ctx, dwtest.Machine, "other-sess",
					"ou_other_person", true,
					dwtime.Millis(f.Clock.Now().Add(time.Hour))); err != nil {
					t.Fatal(err)
				}
				return routing.Actor{SessionID: "other-sess", Principal: "ou_other_person"}
			},
			want: routing.ErrActorNotRecipient,
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			f := dwtest.NewFixture(t)
			if err := f.Node.Routes.RegisterBot(ctx, dwtest.Machine, dwtest.BotOne, true); err != nil {
				t.Fatal(err)
			}
			actor := c.setup(t, f)
			err := f.Node.Routes.Choose(ctx, routing.Key{
				MachineID: dwtest.Machine, Recipient: dwtest.Recipient,
				Sender: dwtest.Sender,
			}, dwtest.BotOne, routing.OriginHumanExplicit, actor)
			if !errors.Is(err, c.want) {
				t.Fatalf("[DW05-MUT-T-70] 必须被拒（%v），实为 %v", c.want, err)
			}
			// 拒绝必须是拒绝：一行都不许写。
			n, cerr := f.Node.Routes.Count(ctx)
			if cerr != nil {
				t.Fatal(cerr)
			}
			if n != 0 {
				t.Fatalf("被拒之后仍写进了 %d 条规则", n)
			}
		})
	}

	t.Run("本人可信会话", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		if err := f.Node.Routes.RegisterBot(ctx, dwtest.Machine, dwtest.BotOne, true); err != nil {
			t.Fatal(err)
		}
		if err := f.Node.Routes.Choose(ctx, routing.Key{
			MachineID: dwtest.Machine, Recipient: dwtest.Recipient, Sender: dwtest.Sender,
		}, dwtest.BotOne, routing.OriginHumanExplicit, dwtest.HumanActor()); err != nil {
			t.Fatalf("本人可信会话应被接受: %v", err)
		}
		n, err := f.Node.Routes.Count(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Fatalf("应恰好建一条规则，实为 %d", n)
		}
	})
}
