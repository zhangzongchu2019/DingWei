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
| K15 | reauthenticate policyRecheck 传空 target → 传 string(seat.Group)（非空，LT 无目标契约刀，发现一决议一） | G25 | build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K15.log） |

## 披露
- K10／K13 同机制（load tr.Valid＋续期 revoked_at 守卫两处冗余防线须同删方红）；判别格分别为 G16（令牌单枚淘汰、席位未撤）与 G22（锁等待期吊销）。G17 全席 Revoke 另受 sr.Valid／astate／代际＋1 多重保护，单删 tr.Valid 不红，故 K10 判别格取 G16。
- K11 判别格 G3（跨主体配对合并）；G19 为单主体无配对场景，删主体绑定仍取自身席位故不红，如实记录。
- K14 dissolved 显式组的拒绝实际发生在冻结 identity.AuthorizeCommunicationTx；group_routing.go 的 currentGrant 仅核期限（dissolved≠expired），故刀取 routedSend 显式 choice→direct 以去除显式组重核，G20 借组断言红。
- K6 并发刀以 -race -count=3 跑，G10 红（无锁两并发新建撞席）。

## 切甲 rework 刀表（2026-11-20，14 把，evidence/rework/knife-K*.log）

原 K1～K14 对丙源 69d7e626 有效；切甲后 K2／K8／K9／K12 换甲新语义，K10／K13 靶格改常驻 P1／G22，其余保留重跑。每刀编译 0／业务红 rc1／原 SHA 还原／还原绿 rc0（逐刀含 green 段，非仅集体基线）。

| 刀 | 变异（产品侧，甲源） | 靶格 | 读数 |
|---|---|---|---|
| K1 | pairedReuseCandidate 守卫后直 return（删配对去重查询） | G1／G8／G9 | build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K1.log） |
| K2 | applyReuseTokenPolicy 删代际＋1 UPDATE（保留 next 计算与插枚） | G1／G12／G16／甲三路 | build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K2.log） |
| K3 | 配对候选 g.target_agent_id=$2 → 按目标 name 子查询 | G11 | build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K3.log） |
| K4 | 配对候选删 revoked_at IS NULL／active 过滤 | G4 | build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K4.log） |
| K5 | 候选循环首条无条件 return c,true,nil | G5／G6 | build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K5.log） |
| K6 | issueToken advisory 锁 → SELECT 1 | G10（-race -count=3） | build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K6.log） |
| K7 | 0116_extseat_dedup.sql 改名出 embed glob（还原 SHA 同） | TestLedger_EmbeddedEntries／TestLedgerInDomains_PartitionsRealLedger | build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K7.log） |
| K8 | 配对复用分支删 seat.AuthGeneration=next（DB 代际抬而返回 Seat 不更新） | G1／甲 paired | build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K8.log） |
| K9 | reauthenticate 绕 applyReuseTokenPolicy 直插同代际令牌 | G12／甲 manual | build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K9.log） |
| K10 | load() 删 tr.Valid＋续期 UPDATE 删 revoked_at IS NULL（两处冗余同删） | 常驻 P1 revoked 子格 | build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K10.log） |
| K11 | 配对／无配对候选 s.principal_id=$1 → $1::text IS NOT NULL | G3 | build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K11.log） |
| K12 | 代际 UPDATE 由 tx.Exec → s.Pool.Exec(ctx,s.Access,...)（独立提交）；脚手架：unpaired／paired／restore 三处 FOR UPDATE＋reauth routing_enabled UPDATE 同删避 tx 自锁挂起（披露，非靶保护；attempt2 仅删三锁仍经 routing_enabled 行锁自锁，探针实证后补删）；G24 第五次签发走复用路，attempt3 实测亦红（failed policy advanced generation） | G21（paired／unpaired／restore）／G24 | build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K12.log） |
| K13 | 同 K10 机制 | G22 | build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K13.log） |
| K14 | routedSend choice → Routing{Mode:"direct"} | G20 | build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K14.log） |

披露（甲）：K10／K13 同机制不同判别格（P1 真实行锁等待期吊销／G22 策略复核等待期吊销）；G17 全席 Revoke 受 sr.Valid＋代际＋1 多重保护，单删 tr.Valid 不红，如实记录。K8 只动配对路调用方（无配对／手选两路同步保留），判别格 G1 与甲 paired 子格足矣；K9 只动手选路，判别格 G12 与甲 manual 子格。K2 删 UPDATE 后 next 仍＝generation＋1 用于插枚与审计 ⇒ 新枚代际与席位代际不一致，旧枚不失效、G16 代际断言红，属业务红非编译错。

## F3 返工刀表（2026-11-20，2 把，evidence/rework-f3/knife-K*.log）

| 刀 | 变异 | 判别格 | 读数 |
| --- | --- | --- | --- |
| K16 | F3 配对谓词改用候选 SELECT 起始 JOIN 的陈旧快照值（st.found 保留，dissolved/expires/generation 回退 c.dissolved/c.groupExpires/c.groupGeneration，删锁后重读判据） | TestDedupDissolvedGroupNotReusedAfterSeatRowLockWait | build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-f3/knife-K16.log） |
| K17 | sort.Strings(codes) 换恒假比较器 sort.Slice（＝候选优先级锁序，删固定升序锁序） | TestDedupCrossingReuseLocksAGsInCanonicalOrder | build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-f3/knife-K17.log） |

披露（F3）：K16 红在 DEDUP_DISSOLVED_GROUP_REUSED_AFTER_SEAT_ROW_WAIT（业务断言）；K17 红在 DEDUP_AG_LOCK_ORDER_NOT_CANONICAL（FOR UPDATE NOWAIT 探针证较大 AG 被先持）。修前（bd83e726 原 service.go）解散格业务红、锁序格等待超时红（原代码无 AG 锁语句），分列不混计；锁序格判别力由 K17 业务红证明。两刀还原 SHA 逐字节核同、还原绿。

## F4 返工刀表（2026-11-20，1 把，evidence/rework-f4/knife-K*.log）

| 刀 | 变异 | 判别格 | 读数 |
| --- | --- | --- | --- |
| K18 | 删全部候选 AG 锁取得后的 now=s.now() 重采样（判定钟回到 AG 锁前，F2 席位锁后采样保留） | TestReviewDedupGroupExpiresWhileWaitingForFreshAGLock | build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-f4/knife-K18.log） |

披露（F4）：K18 红在 DEDUP_EXPIRED_GROUP_REUSED_AFTER_FRESH_AG_LOCK_WAIT（业务断言）；修前（b5a276e2 原 service.go）同格同文案业务红。还原 SHA 逐字节核同、还原绿。232／复用分支两处采样改齐不另设刀（只影响新枚有效期起点、无复用判定变化），由聚焦 count3 全族覆盖。
