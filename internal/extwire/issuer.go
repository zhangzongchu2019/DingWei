// Package extwire 把 r53 各路的包装配到一起；这里只放跨路适配，不放业务逻辑。
package extwire

import (
	"context"
	"errors"

	"github.com/zhangzongchu2019/dingwei/internal/consenttargets"
	"github.com/zhangzongchu2019/dingwei/internal/extseat"
	"github.com/zhangzongchu2019/dingwei/internal/extshared"
	"github.com/zhangzongchu2019/dingwei/internal/feishulogin"
)

// SeatIssuer 是 A 路 extseat.Service.IssueToken 的签名（只取这一个方法，便于测试替身）。
type SeatIssuer interface {
	IssueToken(ctx context.Context, p extshared.Principal, short, target string) (string, extseat.Seat, string, error)
}

// clientSeatIssuer 可选携带 client_id（仅审计 detail，不作安全边界、不去重键）；
// 测试替身不实现时回落原签名，client_id 不入审计。
type clientSeatIssuer interface {
	IssueTokenWithClient(ctx context.Context, p extshared.Principal, short, target, clientID string) (string, extseat.Seat, string, error)
	IssueTokenWithoutPairWithClient(ctx context.Context, p extshared.Principal, short, clientID string) (string, extseat.Seat, string, error)
	ReauthenticateWithClient(ctx context.Context, p extshared.Principal, seatID, clientID string) (string, extseat.Seat, string, error)
}

// Issuer 把 C 路的 feishulogin.TokenIssuer 接到 A 路。
// 幂等：A 路 IssueToken 不接幂等键；重复签发由 C 路一次性 state 防住（回调重放不会再次进入这里），
// 因此 req.AttemptID 在这里不使用。
type Issuer struct {
	Seats          SeatIssuer
	ObserveAccount func(context.Context, string, string, extshared.Principal)
	Resource       string // MCP 受保护资源标识，与 A 路 Service.Resource 同一配置
}

var _ feishulogin.TokenIssuer = Issuer{}

// IssueToken 实现 feishulogin.TokenIssuer。
func (a Issuer) IssueToken(ctx context.Context, req feishulogin.IssueRequest) (feishulogin.IssuedToken, error) {
	ctx = consenttargets.WithBinding(ctx, req.Policy)
	if a.Seats == nil || a.Resource == "" {
		return feishulogin.IssuedToken{}, extshared.ErrNotPermitted
	}
	var raw, group string
	var seat extseat.Seat
	var err error
	if req.ExistingSeatID != "" {
		issuer, ok := a.Seats.(interface {
			Reauthenticate(context.Context, extshared.Principal, string) (string, extseat.Seat, string, error)
		})
		if !ok || req.TargetAgent != "" || req.WithoutPair {
			return feishulogin.IssuedToken{}, extshared.ErrNotPermitted
		}
		if ci, ok2 := a.Seats.(clientSeatIssuer); ok2 && req.ClientID != "" {
			raw, seat, group, err = ci.ReauthenticateWithClient(ctx, req.Principal, req.ExistingSeatID, req.ClientID)
		} else {
			raw, seat, group, err = issuer.Reauthenticate(ctx, req.Principal, req.ExistingSeatID)
		}
	} else if req.WithoutPair {
		issuer, ok := a.Seats.(interface {
			IssueTokenWithoutPair(context.Context, extshared.Principal, string) (string, extseat.Seat, string, error)
		})
		if !ok || req.TargetAgent != "" {
			return feishulogin.IssuedToken{}, extshared.ErrNotPermitted
		}
		if ci, ok2 := a.Seats.(clientSeatIssuer); ok2 && req.ClientID != "" {
			raw, seat, group, err = ci.IssueTokenWithoutPairWithClient(ctx, req.Principal, req.ShortName, req.ClientID)
		} else {
			raw, seat, group, err = issuer.IssueTokenWithoutPair(ctx, req.Principal, req.ShortName)
		}
	} else {
		if ci, ok := a.Seats.(clientSeatIssuer); ok && req.ClientID != "" {
			raw, seat, group, err = ci.IssueTokenWithClient(ctx, req.Principal, req.ShortName, req.TargetAgent, req.ClientID)
		} else {
			raw, seat, group, err = a.Seats.IssueToken(ctx, req.Principal, req.ShortName, req.TargetAgent)
		}
	}
	if err != nil {
		return feishulogin.IssuedToken{}, err
	}
	if (req.ExistingSeatID != "" && seat.ID != req.ExistingSeatID) || raw == "" || seat.ID == "" || (!req.WithoutPair && req.ExistingSeatID == "" && group == "") || (req.WithoutPair && group != "") {
		return feishulogin.IssuedToken{}, errors.New("extwire: incomplete issue result from extseat")
	}
	if a.ObserveAccount != nil {
		a.ObserveAccount(ctx, seat.OwnerLC, seat.AgentID, req.Principal)
	}
	return feishulogin.IssuedToken{
		Token:                 raw,
		SeatID:                seat.ID,
		ExternalAgentFullName: seat.FullName,
		Group:                 extshared.AGCode(group),
		ExpiresAt:             seat.ExpiresAt,
		Audience:              a.Resource,
		Scopes:                append([]string(nil), extshared.MVPScopes[:]...),
	}, nil
}

func (a Issuer) ExistingSeats(ctx context.Context, p extshared.Principal) ([]extshared.SeatChoice, error) {
	if provider, ok := a.Seats.(interface {
		ExistingSeats(context.Context, extshared.Principal) ([]extshared.SeatChoice, error)
	}); ok {
		return provider.ExistingSeats(ctx, p)
	}
	return nil, nil
}
