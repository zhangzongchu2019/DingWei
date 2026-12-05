// Package testkit builds synthetic, isolated PG data for tests and loopback browser fixtures only.
package testkit

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/extconsole"
	"github.com/zhangzongchu2019/dingwei/internal/extshared"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
	"github.com/zhangzongchu2019/dingwei/internal/store/migrate"
	"github.com/zhangzongchu2019/dingwei/internal/tempgroup"
)

type Fixture struct {
	Pool    *repo.Pool
	Access  repo.AccessCtx
	PG      *extconsole.PG
	Service *extconsole.Service
	Proof   extshared.Principal
	admin   *repo.Pool
	schema  string
}

func New(ctx context.Context, dsn string, clock func() time.Time) (*Fixture, error) {
	f := &Fixture{schema: fmt.Sprintf("extconsole_%d", time.Now().UnixNano())}
	var err error
	f.Access, err = repo.NewAccessCtx("team", "extconsole-test")
	if err != nil {
		return nil, err
	}
	f.admin, err = repo.OpenPG(ctx, dsn)
	if err != nil {
		return nil, err
	}
	if _, err = f.admin.Exec(ctx, f.Access, `CREATE SCHEMA `+f.schema); err != nil {
		f.Close()
		return nil, err
	}
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	f.Pool, err = repo.OpenPG(ctx, dsn+sep+"search_path="+f.schema)
	if err != nil {
		f.Close()
		return nil, err
	}
	if _, err = migrate.Migrate(ctx, f.Pool, migrate.HubDomains()); err != nil {
		f.Close()
		return nil, err
	}
	now := clock()
	err = f.Pool.InTx(ctx, f.Access, nil, func(tx repo.Tx) error {
		_, e := tx.Exec(ctx, `INSERT INTO np_user(user_id_lc,user_id,short_name,short_name_lc,display_name,type,state,created_at) VALUES('owner','owner','owner','owner','Owner','member','active',$1)`, now)
		if e != nil {
			return e
		}
		for _, suffix := range []string{"a", "b"} {
			_, e = tx.Exec(ctx, `INSERT INTO np_external_principal(id,provider,tenant_key,issuer,subject,display_name,owner_lc,created_at) VALUES($1,'feishu','team','app',$2,$3,'owner',$4)`, "principal-"+suffix, "subject-"+suffix, "Test "+suffix, now)
			if e != nil {
				return e
			}
			_, e = tx.Exec(ctx, `INSERT INTO np_agent(id,owner_lc,name,name_lc,origin,state,created_at,display_name) VALUES($1,'owner',$2,$2,'external','active',$3,$2)`, "seat-"+suffix, "lite"+suffix, now)
			if e != nil {
				return e
			}
			_, e = tx.Exec(ctx, `INSERT INTO np_extseat(agent_id,principal_id,short_name,ag_code,ag_generation,auth_generation,created_at,routing_enabled) VALUES($1,$2,$3,NULL,NULL,1,$4,true)`, "seat-"+suffix, "principal-"+suffix, suffix, now)
			if e != nil {
				return e
			}
			_, e = tx.Exec(ctx, `INSERT INTO np_extseat_token(id,token_hash,seat_id,audience,scopes,auth_generation,created_at,last_auth_at,expires_at) VALUES($1,$2,$3,'https://console.invalid/mcp',$4,1,$5,$5,$6)`, strings.Repeat(suffix, 32), extconsole.Hash("synthetic-token-"+suffix), "seat-"+suffix, extshared.ScopeString(), now, now.Add(15*24*time.Hour))
			if e != nil {
				return e
			}
		}
		return nil
	})
	if err != nil {
		f.Close()
		return nil, err
	}
	groups := &tempgroup.Service{}
	f.PG = &extconsole.PG{Pool: f.Pool, Access: f.Access, Groups: groups, Resource: "https://console.invalid/mcp", TenantKey: "team", Issuer: "app"}
	f.Service = &extconsole.Service{Backend: f.PG, TenantKey: "team", Issuer: "app", Now: clock}
	f.Proof = extshared.Principal{Provider: "feishu", TenantKey: "team", Issuer: "app", Subject: "subject-a", DisplayName: "Test a"}
	return f, nil
}

func (f *Fixture) Close() {
	if f.Pool != nil {
		f.Pool.Close()
	}
	if f.admin != nil {
		_, _ = f.admin.Exec(context.Background(), f.Access, `DROP SCHEMA IF EXISTS `+f.schema+` CASCADE`)
		f.admin.Close()
	}
}

func (f *Fixture) Pair(ctx context.Context, at time.Time) error {
	return f.Pool.InTx(ctx, f.Access, nil, func(tx repo.Tx) error {
		_, e := tx.Exec(ctx, `INSERT INTO np_agent(id,owner_lc,name,name_lc,origin,state,created_at) VALUES('target','owner','target','target','selfhost','active',$1)`, at)
		if e != nil {
			return e
		}
		_, e = tx.Exec(ctx, `INSERT INTO np_group(code,short_name,creator_lc,leader_agent_id,created_at,updated_at) VALUES('AG1','AG1','owner','target',$1,$1)`, at)
		if e != nil {
			return e
		}
		_, e = tx.Exec(ctx, `INSERT INTO np_group_member(code,agent_id,created_at) VALUES('AG1','target',$1),('AG1','seat-a',$1)`, at)
		if e != nil {
			return e
		}
		_, e = tx.Exec(ctx, `INSERT INTO np_temp_group(code,seq,generation,created_by,created_by_display,owner_lc,external_agent_id,target_agent_id,created_at,expires_at) VALUES('AG1',1,1,'subject-a','Test a','owner','seat-a','target',$1,$2)`, at, at.Add(15*24*time.Hour))
		if e != nil {
			return e
		}
		_, e = tx.Exec(ctx, `INSERT INTO np_temp_group_member(code,agent_id,role,created_at) VALUES('AG1','target','internal',$1),('AG1','seat-a','external',$1)`, at)
		if e != nil {
			return e
		}
		_, e = tx.Exec(ctx, `UPDATE np_extseat SET ag_code='AG1',ag_generation=1 WHERE agent_id='seat-a'`)
		return e
	})
}
