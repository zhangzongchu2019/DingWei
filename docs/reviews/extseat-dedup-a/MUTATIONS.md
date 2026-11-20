# S-EXTSEAT-DEDUP-A 删保护刀（K1～K14）

每刀：编译 0（`go build ./...`）／业务断言红（靶格 FAIL，非编译错／panic）／还原绿。
还原方式 `git checkout HEAD -- .`；还原绿集体证据＝`TestDedup` 全包 rc0（evidence／baseline-green）。
K1～K6 于完整树首跑；K7～K14 于完整树重跑（K7 的 `git rm` 曾留 staged 删除，已修复后重跑，靶格均不依赖 0116 索引）。
日志：evidence/knife-K*.log（含 mutation diff、build_rc、逐格 FAIL、test_rc）。

| 刀 | 变异（产品侧） | 靶格 | 读数 |
|---|---|---|---|
| K1 | pairedReuseCandidate 守卫后直 `return reuseCandidate{},false,nil`（删配对去重查询，直走新建） | G1／G8／G9 | build0／三格 FAIL／rc1 |
| K2 | applyReuseTokenPolicy `if live >= MaxLiveTokensPerSeat`→`if false`（删 cap 计数） | G16／G18 | build0／两格 FAIL／rc1 |
| K3 | 配对候选 `g.target_agent_id=$2`→按目标 name 子查询相等（名字匹配代稳定 ID） | G11 | build0／G11 FAIL／rc1 |
| K4 | 配对候选删 `s.revoked_at IS NULL AND a.state='active' AND u.state='active'` | G4 | build0／G4 FAIL／rc1 |
| K5 | 候选循环首条无条件 `return c,true,nil`（删组存活／普通组判定，一律复用） | G5／G6 | build0／两格 FAIL／rc1 |
| K6 | issueToken `pg_advisory_xact_lock(...)`→`SELECT 1`（删 advisory 锁） | G10（-race -count=3） | build0／G10 FAIL／rc1 |
| K7 | `git rm` 0116_extseat_dedup.sql（删迁移） | 账本 TestLedger_EmbeddedEntries／PartitionsRealLedger | build0／两格 FAIL／rc1 |
| K8 | 淘汰 UPDATE `SET revoked_at=$2`→`SET revoked_at=revoked_at`（删 cap 淘汰置位，保留计数与插入） | G16 | build0／G16 FAIL／rc1 |
| K9 | 淘汰排序 `ORDER BY created_at ASC,id ASC`→`DESC,DESC`（淘汰改最新） | G16 | build0／G16 FAIL（最旧断言）／rc1 |
| K10 | load() 删 `tr.Valid ||`＋续期 UPDATE 删 `revoked_at IS NULL`（删逐枚 revoked 复核） | G16（G17 另受席位／Agent／代际冗余保护，不红） | build0／G16 FAIL／rc1 |
| K11 | 配对／无配对候选 `s.principal_id=$1`→`$1::text IS NOT NULL`（删主体绑定，跨主体串用） | G3（G19 单主体场景不红） | build0／G3 FAIL／rc1 |
| K12 | 淘汰 UPDATE 由 `tx.Exec`→`s.Pool.Exec(ctx,s.Access,...)`（淘汰移出复用事务，独立提交） | G21／G24 | build0／两格 FAIL／rc1 |
| K13 | load() 删 `tr.Valid ||`＋续期 UPDATE 删 `revoked_at IS NULL`（删锁等待后 fresh revoked 复核） | G22 | build0／G22 FAIL／rc1 |
| K14 | routedSend 显式组授权 `choice`→`extshared.Routing{Mode:"direct"}`（删显式组重核；dissolved 拒绝本在 identity.AuthorizeCommunicationTx，group_routing 侧 currentGrant 仅核期限故取此点） | G20 | build0／G20 FAIL／rc1 |

## 披露
- K10／K13 同机制（load tr.Valid＋续期 revoked_at 守卫两处冗余防线须同删方红）；判别格分别为 G16（令牌单枚淘汰、席位未撤）与 G22（锁等待期吊销）。G17 全席 Revoke 另受 sr.Valid／astate／代际＋1 多重保护，单删 tr.Valid 不红，故 K10 判别格取 G16。
- K11 判别格 G3（跨主体配对合并）；G19 为单主体无配对场景，删主体绑定仍取自身席位故不红，如实记录。
- K14 dissolved 显式组的拒绝实际发生在冻结 identity.AuthorizeCommunicationTx；group_routing.go 的 currentGrant 仅核期限（dissolved≠expired），故刀取 routedSend 显式 choice→direct 以去除显式组重核，G20 借组断言红。
- K6 并发刀以 -race -count=3 跑，G10 红（无锁两并发新建撞席）。
