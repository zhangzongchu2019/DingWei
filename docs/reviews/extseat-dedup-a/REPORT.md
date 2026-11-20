# S-EXTSEAT-DEDUP-A 实现交件报告（qwen38mvb4.zzc）

## 〇 对象与锚
- 仓库：工蜂 wego-ai/dingwei。分支：qwen38mvb4/extseat-dedup-a。
- 基线：r62 集成第一段冻结 5248e813a11443f1f0a2948508337fd1e6ee5eec（含 NAME／GROUPS／COPY）。
- 设计冻结：09cabc5d4f9eb9fe3c1e17a1eaf85cf6d0cf4d16（tree 3f1897c6；组长 2026-11-19T16:10:27Z 冻结＋实现令）。
- 产品提交：ebea05157（Go＋0116 迁移）。测试提交：32fed2702（G1～G24＋cap 钉值＋账本钉值）。测试稳定化追加：eebc1ffef（G9 冻结时钟确定性）。
- 裁定：PM01 甲（键不含短名）／PM02 定（ph）有条件接受（coder56 会审 b1f285db）／PM03 关闭／PM04 0116／PM05 暂裁丙（多活令牌＋cap N＝4＋最旧淘汰；业主若改甲按 design §4 单一决策点小改切换）。
- 不做：不推 main、不部署、不动现网数据、不改 VERSION、不出发布件。0115 留 DCR、0117 留 LIVE-TARGETS。

## 一 实现（产品 ebea05157）
- 复用键：配对＝（ph，目标稳定 ID）；无配对＝ph（不含短名）；手选恢复＝既有席位 ID。三入口共用 applyReuseTokenPolicy 单一决策点。
- 丙语义：复用不抬代际、按现 generation 插新枚；活令牌 ≥N（MaxLiveTokensPerSeat＝4，代码常量＋测试钉值，不进 env）同事务吊销最旧一枚（created_at ASC,id ASC）；签发／淘汰入审计 extseat.token_issued／token_evicted，detail 含 token_id＋client_id（仅审计，不作安全边界、不去重键、不记 bearer）。
- 候选判定：配对 Reusable＝活配对（未解散∧未到期∧代际相符）或 routing_enabled∧hasOrdinaryTx；确定性排序 last_seen_at DESC NULLS LAST,created_at DESC,agent_id DESC，落选不动。无配对候选不混有 AG 席位（ag_code IS NULL）。
- 复用 effects：保留原地址／已有普通组／偏好／旧件绑定；不强制未编组；新短名不写回旧地址；显式失效组不借他组授权。
- 签发事务交点（组长 15:56:56Z）：advisory 锁后先 applyReuseTokenPolicy（复用／cap 淘汰），后 PolicyRecheck 只读策略复核钩子（LIVE-TARGETS 0117，nil 跳过；合入前用 fail-closed 桩 G24）；任一失败整体回滚（含淘汰），不发新令牌也不吊销既有令牌。
- client_id 传参：feishulogin（IssueRequest／StartRequest／connectPageData）→extwire（clientSeatIssuer 可选接口断言，测试替身回落原签名）→extseat（IssueTokenWithClient／IssueTokenWithoutPairWithClient／ReauthenticateWithClient）。
- 授权页文案（connect.go／selection.go 纯加性 <p>）：复用保留编组与配对期限、现有连接在线、最多 4 并发连接超出最旧替换、单收件箱「谁先取谁处理」（租约最长约 5 秒）。target_hint 与 target input 未触（AUTH-FIRST 去灰值格仍绿）。
- 迁移 0116：仅 partial index np_extseat_paired_principal ON np_extseat(principal_id) WHERE ag_code IS NOT NULL AND revoked_at IS NULL；IF NOT EXISTS 幂等；无新列／新状态／回填。
- 健壮性：pairedReuseCandidate／reauthenticate 加 to_regclass('np_temp_group') 守卫（base fixture 无 0106 表）；pairedReuseCandidate 先收集候选 close rows 后再判 hasOrdinaryTx（修 pgx 同事务 conn busy）。
- 热路径零改动：Authenticate／Send／Wait 逻辑未改（仅 load() 既有复核被刀验证）；flood 判据不受影响。

## 二 回归格 G1～G24（测试 32fed2702＋eebc1ffef，真 PG）
- 全格定义见 design §9；dedup_pg_test.go G1～G24＋extshared/dedup_cap_test.go 钉值 ==4。
- G1～G24 单遍全绿（evidence/extseat-extshared-count1.log，extseat 583s rc0）；G9 冻结时钟确定性稳定化后 -count=20 rc0（evidence/g9-stability-count20.log）。
- 会审必补格1～5 映射：格1→G19/G3/G9/G13；格2→G10；格3→G20；格4→G21/G22；格5→G23/G7。

## 三 删保护刀 K1～K14
- 每刀编译 0／业务红／还原绿；详见 MUTATIONS.md 与 evidence/knife-K*.log。
- 还原绿集体证据：TestDedup 全包 rc0（evidence/baseline-green-dedup.log，303.9s）。

## 四 门读数
- openspec strict：change rc0；--all 51 passed 0 failed（evidence/openspec-strict-*-impl.log）。
- 聚焦四包真 PG strict -count=3 全绿 rc0：extseat 1305.680s（evidence/pg-extseat-count3.log）；tempgroup 493.542s／extshared 0.008s／identity 633.709s（evidence/pg-tempgroup-extshared-identity-count3.log）。extseat 需 -timeout 40m（默认 10m 会超时）。四包源码零 t.Skip 调用（rg 核）⇒ SKIP=0；FAIL=0（rc0）。
- 迁移三遍：internal/store/migrate -count=3 rc0，772.003s（evidence/pg-migrate-count3.log）。
- focused race：HUB_TEST_PG_STRICT=1 go test -race -p 1 ./internal/extseat/ ./internal/extshared/ -count=1 rc0；extseat 519.334s／extshared 1.033s，DATA RACE 0（evidence/focused-race.log）。
- m8 整包串行五轮（Z-3 三格白名单）：🔴 未达「≥3 次整包全绿」，按组长 01:37Z 令即停、未补第六轮，已报组长待裁。段 2026-11-19T19:34:18Z–20:07:06Z（HUB_TEST_PG_STRICT=1，go test ./internal/m8 -count=1 -p 1 -timeout 90m -v，逐轮原日志 gz＋analysis＋skips 逐名＋conn 快照）：
  - r1 rc0 全绿：985 顶层／1650 含子项 PASS，27 顶层＋18 子项 SKIP，0 FAIL。
  - r2 rc1：唯一 FAIL＝TestNewSessionNameNotifiesFeishuOnceAndReconnectFlappingStaySilent，hub_test.go:3746 interrupted(9)；1649 PASS。
  - r3 rc0 全绿（同 r1 读数）。
  - r4 rc1：同格 hub_test.go:3746 interrupted(9)。
  - r5 rc1：同格 hub_test.go:3741 interrupted(9)。
  - 三次 FAIL 全部落在白名单 FeishuOnce 格（函数域 3707–3753）且均为 interrupted(9) t.Logf 标记；名单外 FAIL 0、非 interrupted FAIL 0、panic／超时 0。N4 与 ViewMentionRoute 子格五轮全绿。全绿 2／5。
  - 上下文（不推断因果）：本片 internal/m8 仅改 claim_client_integration_test.go 账本钉值（产品零改动）；该格近两次五轮门（r60 集成、AUTH-FIRST）各 1／5，本次 3／5 偏高；16 核共享机、段末 loadavg 6.53／5.86／5.97，逐轮 loadavg 未记录（如实披露）；r1 期间在线 helper WS 重连 1 次（每轮前后 conn 快照），r2 起稳定。
- 组长 20:12:15Z 裁定（4b09ab2626d1，20:42:26Z 重述）：甲＋乙并做、门口径不放宽。第一次五轮原日志保留不拼接。
- 乙（两锚 ×20，先做）：FeishuOnce 单格基线 5248e813 对候选 eebc1ffef 同机串行各 ×20（-count=1 独立进程循环，逐次 rc＋interrupted 行＋loadavg；evidence/two-anchor-x20/）。基线红 7／20、候选红 9／20；16 次红全部为该格 interrupted(9)（:3741/:3746），无其它格红。比值 1.29＜2、差值 2≤3 ⇒ 未触停线，按令进甲。段内 loadavg 1min 6.7–15.0（共享机），两锚红率均高，支持负载敏感继承抖定性；只作记录、不推断因果。
- 甲（全新五轮，20:30Z 后，前缀 m8b）：🔴 第 2 轮名单外 FAIL，按令即停、r3–r5 未跑、不补轮不拼接，已报组长待裁（信 efa8aea0514e，21:11:39Z）。段 2026-11-19T20:50:07Z 起（evidence/m8b-round*，逐轮 loadavg＋conn 快照）：
  - r1（20:50:07–20:57:19Z）rc0 全绿：985 顶层／1650 含子项 PASS，27＋18 SKIP 逐名；loadavg 8.03→5.35；helper PID 555221、WS inode 1237490066 前后不变，0 重连。
  - r2（20:57:20–21:04:36Z）rc1：982 顶层／1646 含子项 PASS，27＋18 SKIP；loadavg 5.35→5.32（低负载）；conn 前后不变 0 重连。4 条 FAIL（行号见 evidence/m8b-round2.stop-analysis.txt）：
    - 🔴 名单外（停轮触发）：TestExternalSeatSenderReplyRoundTripPGAndHub（17.66s），extseat_sender_e2e_test.go:209「MCP_LEN_EXACT_UTF8 automatic count=0 err=ERROR: deadlock detected (SQLSTATE 40P01)」，落点为该格 seats.Wait 的 PG 查询死锁。与 COPY 复核期 cand1 该格红（:110 readEnvelope WS reader 超时）不同失败模式；COPY 条件项 09:13Z 结论（两锚单格 ×20 均 20/0 绿＋整包 ×2 该格 PASS ⇒ 未复现未归因）在案。该测试件相对基线零改动；本片产品改动在 extseat（复用判定／令牌 cap／0116 部分索引）等 ⇒ 关联既不能排除也未证实，不自行定因，待组长裁（建议两锚对照）。
    - 名单内：FeishuOnce，hub_test.go:3746 interrupted(9) t.Logf 标记。
    - TestViewMentionRoute 父格＋子格 a_peer_without_delivery_ack_v1_is_not_sent_to：view_mention_route_test.go:420 回执=[]，紧邻 3 条 lease-release interrupted(9) 环境行（日志行 8113/8117/8121）。两读法并陈呈裁：与 coder56 DCR／AUTH-FIRST 信所述已知形态一致；本席分析器要求 t.Logf 标记、该格无标记故机器判「无 interrupted(9)」。无论 VM 如何计，名单外死锁已独立触发即停。
  - 浏览器全量与 build 第三轮未跑、待裁；原五轮（m8-round*，2/5）与乙 ×20 日志独立保留。
- 分析器白名单规则修订（组长 21:16:35Z 裁定 b，VM 子格计名单内）：TestViewMentionRoute 父格与子格 a_peer_without_delivery_ack_v1_is_not_sent_to 的 FAIL，除原有 t.Logf「.go:行号: interrupted (9)」标记形态外，新增认「邻近形态」——块内有 view_mention_route_test.go:420「回执=[]」断言，且该断言行前后 12 行内存在环境行「session delivery lease release failed … error="interrupted (9)"」。此规则仅适用于这两个测试名，不扩到别的格；无邻近环境行的回执空仍判停（合成用例双向验证：无邻近⇒STOP、有邻近⇒WL_OK）。与既往 coder56 DCR／AUTH-FIRST 读法一致。
- 名单外死锁定因（组长 21:16:35Z 令，按「本片引入」排查直到证伪）：a2 锁序读码见 evidence/deadlock-a2-lock-inventory.md；a3 两锚单格 ×20 见 evidence/two-anchor-sender-x20/；a1 DETAIL 抓取见 evidence/deadlock-repro/（临时诊断插桩：测试件 PgError 全字段＋log_lock_waits=on＋DW_PGLOG_KEEP 抄服务端日志，两树用后均已还原、不入产品）。
  - a 结论＝既有（基线同样复现，证据在案）：cand 复现 2 次（×20 的 cand-15，Ack 点；诊断循环 run-13，Ack 点），base 5248e813 复现 1 次（×20 0/20 后诊断循环 base-run-24，ProjectOne 点）。合并读数 base 1/44、cand 2/33，样本小不推断因果。
  - DETAIL 双方语句逐字（DETAIL-verbatim.txt／DETAIL-base-verbatim.txt＋pglog 服务端原文）：席先锁方＝load() FOR UPDATE OF t,s,a,u（cand 两例）或 ProjectOne 席锁 FOR UPDATE OF s,a,u（base 例，outbox.go:44）；agent 先锁方＝AuthorizeCommunicationTx 外部席主体核 FOR SHARE OF s,p（communication.go:73，三例逐字同）。环＝席先锁持席要 np_agent tuple (0,2) × agent 先锁持两端 agent 要席 SHARE；三例同 tuple。
  - 归因：环双方语句全部基线代码（load/authTx/seen 函数体与基线逐字节同；outbox.go／group_routing.go／communication.go／inbox.go／tempgroup 零改动）；夹具不含 0116；循环内无再签发（本片新代码只在 setup 执行）；该格相对基线唯一差异＝setup 期 1 条 audit INSERT＋1 条 cap count SELECT（seat/token 值逐字节同）。⇒ 既有锁序交叉并发窗，非本片引入；本片不改其语义。修法（统一锁序或只读路径 readOnly）触冻语义，建议另立小单另裁。
  - 按组长 c：甲已跑两轮保留不计，待回令后从头起算；浏览器全量与 build 第三轮仍待。
- 组长 22:01:35Z 核收＋裁定：a 既有结论认可（非本片引入）；b 邻近形态规则认可。修法不进本片，另立 r63 候选 S-EXTSEAT-LOCK-ORDER（组长另派），本件 a2 锁序清单与环图作为该单输入、交件保留。Z-3 名单增第四格：TestExternalSeatSenderReplyRoundTripPGAndHub 仅限失败原文含「SQLSTATE 40P01 deadlock detected」；该格其他失败形态（超时、断言值、panic 等）仍名单外即停。现行名单四格：FeishuOnce、ViewMentionRoute/a_peer_without_delivery_ack_v1_is_not_sent_to、TestSessionNameReconnectKeepsNameAndReleaseReuses、ExtSeatSender（仅 40P01）。分析器已按此实现并合成验证（40P01⇒WL_OK；WS reader 超时⇒STOP）；r2 原日志按新名单复判为 WL_OK（唯一停轮因消除，但 r2 仍保留不计、甲从头起算）。
- 甲重起（组长 22:01:35Z 令 c，前缀 m8c，已跑 m8/m8b 保留不计）：🔴 r3 后按「全绿不足 3 即停」即停（22:29:11Z），全绿 0／3、3／5 数学上不可达，停跑待裁。段 22:03:53Z 起（evidence/m8c-round1..3.*，逐轮 loadavg＋conn＋skips 全；停轮判定与合规核对见 evidence/m8c-stop-analysis.txt）：
  - r1（22:03:53–22:11:00Z）rc1：唯一 FAIL＝FeishuOnce hub_test.go:3746 interrupted(9)（名单内）；984 顶层／1649 含子项 PASS，27＋18 SKIP；loadavg 4.27→4.59。
  - r2（22:11:01–22:18:03Z）rc1：唯一 FAIL＝N4 TestSessionNameReconnectKeepsNameAndReleaseReuses hub_test.go:3505 interrupted(9)（名单内）；同计数；loadavg 4.59→6.42。
  - r3（22:18:04–22:25:13Z）rc1：唯一 FAIL＝FeishuOnce hub_test.go:3746 interrupted(9)（名单内）；同计数；loadavg 6.42→6.91。
  - r4 22:25:13Z 起跑、3 分 58 秒被停：partial 日志 771 RUN／740 PASS 行／0 FAIL 判定，存 m8c-round4.partial.log.gz（不计、无 rc）；r5 未跑。不补轮不拼接。kill -TERM 进程组 1833646（脚本＋go test＋m8.test，停后 defunct 按增量记）；停后无本轮残留存活 PG。
  - 合规：名单外 FAIL 0、非 interrupted FAIL 0、panic／超时 0；三次红均名单内两格 interrupted(9) 标记。helper PID 555221／WS inode 1238961549 全程不变 ⇒ 段内 0 重连；停时 loadavg 5.06（m8c-stop.conn.json／m8c-stop.loadavg）。
  - 上下文（不推断因果）：乙×20 base 7/20、cand 9/20 红均同两格 interrupted(9)；本段红率 3/3，样本小不推断概率变化。停报信 226c4b0e5114（22:33Z）；组长 22:37:52Z 裁定「停得对」，m8 门改同窗配对对照（见下 m8p），m8c 三轮＋r4 partial 全保留不计。
- 甲同窗配对对照（组长 22:37:52Z 裁定，仅本片替代 ≥3／5，前缀 m8p）：
  - 裁定依据：候选 eebc1ffef 相对基线 5248e813 在 internal/m8 只改 claim_client_integration_test.go（非测试文件 0 改动）⇒ m8 被测产品代码与基线逐字节同；三组五轮红全在名单内 interrupted(9)、两锚×20 无红率差证据；既有 modernc 迟到 interrupt 缺陷未修前，单锚 ≥3／5 在当前共享机负载下不能区分本片回归与环境抖。
  - 方法：同一时段交替串行十轮整包，顺序 B C B C B C B C B C（B=基线 5248e813／tmp/wt-dedup-base，C=候选 eebc1ffef／tmp/wt-extseat-dedup-a，各五轮）；两锚同一 env（常规工作环境＋HUB_TEST_PG_STRICT=1，内嵌 PG）同一四格分析器（/tmp/m8_analyze.py）；逐轮记 rc／FAIL 名单与形态／loadavg-start/end／conn-before/after／HEAD／internal-m8 status／skips.txt（evidence/m8p-{B,C}{1..5}.*）。脚本 /tmp/m8-paired-10.sh，22:41:17Z 起跑。
  - 通过条件（全部满足）：候选名单外 FAIL=0 ∧ 非 interrupted(9)（ExtSeatSender 非 40P01）FAIL=0 ∧ 候选全绿轮数 ≥ 基线全绿轮数−1；任一不满足即停报。任一轮分析器 STOP（含基线）即停整组报组长。
  - 前提复核（条件③）：git diff --name-only 5248e813..eebc1ffef -- internal/m8 | grep -v _test.go 为空（仅 claim_client_integration_test.go）；交件时再跑一次，若 m8 非测试有改动则本裁定失效回 ≥3／5。
  - 逐轮（B=基线 5248e813／C=候选 eebc1ffef；每轮 head 核正、internal/m8 status CLEAN、conn inode 1238961549 前后不变；evidence/m8p-{B,C}{1..5}.*）：
    - B1 22:41:17–22:48:24 rc1：N4 hub_test.go:3505 interrupted(9)（WL）；B2 22:54:30–23:01:14 rc0 全绿；B3 23:08:09–23:14:52 rc0 全绿；B4 23:21:45–23:29:53 rc0 全绿；B5 23:36:33–23:43:09 rc1：FeishuOnce hub_test.go:3746 interrupted(9)（WL）。基线全绿 3／5。
    - C1 22:48:25–22:54:29 rc1：VM 父＋子 a_peer_without_delivery_ack_v1_is_not_sent_to（view_mention_route_test.go:420 回执=[]，±12 行内 lease-release interrupted(9)，邻近规则 WL）；C2 23:01:15–23:08:08 rc0 全绿；C3 23:14:53–23:21:44 rc0 全绿；C4 23:29:54–23:36:32 rc0 全绿；C5 23:43:10–23:50:46 rc0 全绿。候选全绿 4／5。
    - PASS／SKIP 计数：rc0 轮 985 顶层／1650 含子项 PASS、27 顶层＋18 子项 SKIP；rc1 轮 984／1649 PASS、27＋18 SKIP（逐轮 skips.txt 逐名）。
  - 判定：候选名单外 FAIL=0 ∧ 非 interrupted(9)（ExtSeatSender 非 40P01）FAIL=0（候选十轮无 ExtSeatSender FAIL）∧ 候选全绿 4 ≥ 基线全绿 3−1=2 ⇒ COUNT_CONDITION_OK；十轮无分析器 STOP、无 panic／超时／build 异常。⇒ m8p 配对门 PASS（evidence/m8p-summary.txt：baseline_green=3 candidate_green=4）。
  - 段内 loadavg 1min 4.19–6.99（16 核共享机）；helper PID 555221／WS inode 1238961549 十轮前后全程不变 ⇒ 段内 0 重连。前提复核③已跑（internal/m8 非测试 diff 空），交件时再跑一次。
  - m8／m8b／m8c 三组读数全部保留进本报告、不删不拼（条件④）。
- 浏览器全量 runner（m8p 后串行，env -i 白名单＋SOURCE_COMMIT=eebc1ffef）：56 套全 rc0、aggregate_rc=0（evidence/browser.receipt，generated_at 2026-11-20T00:11:22Z，commit_sha=eebc1ffef）；含 r15 两格与 console_browser 零组格本轮均绿（继承抖未显现）；renderer_flood_stress loadavg 5.38→6.37。授权页丙版文案格在套内绿。
- build.sh --test-only（venv python，m8p／浏览器后串行）r3（evidence/build-test-only-venv-r3.log）：静态闸 repo-boundary／dependency-ratchet／tenant-isolation 全过、HELPER_INVENTORY_OK files=97；helper 闸 claude profile rc0（1290＋9＝1299/1299 全 OK）、codex profile rc1（1290 组 failures=1＋9 组 OK＝1298/1299），唯一 FAIL＝test_guide_staging.claude_stream_json_user_frame_boundary_counts_zero_one_two（timed out waiting for adapter boundary）＝组长 09:17Z 核收明定之 S-HELPER-FLAKE-2 继承抖（基锚同红、本单不修），本片零 Python/helper 改动（git diff 09cabc5d4..HEAD 非 docs 仅 17 Go/SQL 件）⇒ 非本片回归；因该继承抖 codex rc1、未达 BUILD_TESTS_OK 标记（与 r1/r2 同口径，见 §五）。canonical Python 27 件全 OK、shell 2 件 PASS 另件绿（evidence/canonical-python.log／canonical-shell.log）。r1／r2 读数见 §五披露。
- 门环境：go1.22.2；PG/race/m8/m8p 用常规工作环境＋HUB_TEST_PG_STRICT=1（内嵌 PG）；浏览器 runner 用 env -i 白名单变量（见 §四浏览器条）；m8 每轮前后 conn 快照（evidence/m8-round*.conn-*.json、m8b-round*.conn-*.json、m8c-round*.conn-*.json、m8p-{B,C}*.conn-*.json，只读 /proc）。

## 五 披露
- helper Python 继承抖（非本片回归）：本片两提交仅 Go＋SQL，零 Python/helper/view-service/tools 改动（git diff --name-only 09cabc5d4 HEAD 核）。build.sh --test-only r1 claude failures=2（AdmissionDeadline＋project_context scope=config）／codex failures=1（AdmissionDeadline），三格单跑×3 OK；r2 claude rc0／codex failures=1＝test_guide_staging.claude_stream_json_user_frame_boundary_counts_zero_one_two（组长 09:17Z 核收明定「基锚同红、归 S-HELPER-FLAKE-2、本单不修」）；r3 claude rc0（1299/1299）／codex failures=1＝同 guide_staging 格（timed out waiting for adapter boundary，同上继承抖）。三轮红点均落 AdmissionDeadline 族与该 guide_staging 格，均组长裁定继承、非本片回归。系统 python3 缺 websockets，须用 /opt/dingwei/sessionhelper-venv/bin/python3 跑 helper 闸。
- cmd/workpulse 账本钉值继承缺口：migrate_refuse_test.go:76（要 16）与 np_session_migration_binary_test.go（要 8）在基线 5248e813 已红（NAME/GROUPS 集成未更新其钉值，实为 18/10），非本片所致、不在本片门内，未改；本片只更新 internal/store/migrate 与 m8/claim_client 账本钉值（Hub 18→19、全账本 19→20、双轨 track-A 加 0116）。
- K10/K13 同机制（load tr.Valid＋续期 revoked_at 守卫须同删）；G17 全席 Revoke 另受 sr.Valid/astate/代际冗余保护，K10 判别格 G16。K11 判别格 G3（G19 单主体不红）。K14 dissolved 拒绝在冻结 identity.AuthorizeCommunicationTx，刀取 routedSend 显式 choice→direct。
- G9 冻结时钟 created_at 并列（ties）回落随机 agent_id 序致 -count>1 抖；测试侧逐次 +1s 修复（断言不改），-count=20 rc0。
- 自动短名事实／DCR 假设 A1／存量残余（AG7/AG9 等只给方案不动现网）／回退行为／开户键语义变化不冒称 GROUPS 合同未变：见 design §10／§11。
- 交接与发版说明明写：同席位多客户端共享收件箱、谁先取谁处理（会审条件④）。
- 死锁定因诊断插桩（临时、已还原）：为抓 40P01 DETAIL，曾在 cand 与 base 两工作树临时改 internal/m8/extseat_sender_e2e_test.go（diagPgErr 全字段＋ALTER SYSTEM log_lock_waits=on＋pg_reload_conf，deadlock_timeout 默认未改）与 internal/store/pgtest/pgtest.go（stop 前按 DW_PGLOG_KEEP 抄服务端日志）；抓证后两树均 git checkout 还原，internal/ 相对 HEAD 零改动，插桩不入产品/测试提交。复现脚本与插桩补丁存 evidence/deadlock-repro/（diag-original.patch＋README＋两循环脚本）。

## 六 复现
- 工作树 /tmp/wt-extseat-dedup-a；HUB_TEST_PG_STRICT=1（内嵌 PG）。
- 四包：go test -p 1 ./internal/extseat/ ./internal/tempgroup/ ./internal/extshared/ ./internal/identity/ -count=3 -timeout 40m。
- 刀：见 MUTATIONS.md（git checkout HEAD -- . 还原）。
- VERIFY.py＋SHA256SUMS：见同目录（产品/测试/证据 SHA 核）。

## 切甲 rework（2026-11-20，coder56 复核 REWORK F1／F2＋组长切甲令）

### R〇 依据与锚
- coder56 独立复核 review/coder56solzzc/dedup-a-review-20261120 tip 17e7138468bdc51e8a307aec916ed7201fdf7c0d：REWORK，F1（旧存量六枚同代际活令牌再授权不收敛）／F2（真实主体 advisory 锁／候选行锁等待跨 AG 到期仍复用）两项阻断；P1／P2 非阻断、D1 覆盖说明、A1 甲三路新验收。组长 01:17Z 认阻断、令切甲处理 F1、F2 仍必修；业主㊿-补143（7bf57f7b）「同一个飞书账号，至多4个mcp-Agent，但，同一个IDE只能有一个」⇒ 甲（再授权立即作废旧凭证）。每人 4 席配额与 client_family 键归 S-EXTSEAT-DEDUP-PM05A 另片（基 69d7e626，设计先行），不在本源。
- 基线：原交件 69d7e626＋PM05 评估 2f1ac251（远端 tip）。rework 追加提交（产品／测试分提交）：
  - 产品 3ba36a46b：F1 applyReuseTokenPolicy 三路统一同事务 auth_generation＋1＋按新代际插新枚＋审计（detail 增 auth_generation），返回新代际、三路调用方同步 Seat.AuthGeneration；旧枚经 load()（service.go:298）代际比对即 ErrTokenRevoked，不物理删除、不改写 revoked_at；失败整体回滚（含代际与新枚）。MaxLiveTokensPerSeat 常量退役。F2 issueToken 主体 advisory 锁后＋pairedReuseCandidate 候选行锁（rows.Close()）后重采样 now。授权页甲版文案（connect.go／selection.go）：「授权成功后，该席位其他客户端的令牌将立即失效——另一个 IDE 会掉线，需要重新授权」＋单收件箱附注。顺手 gofmt connect.go:148 既有字段对齐偏差（原件即有，非本轮引入）。
  - 测试 e6853ad0b＋13bcb49ce（fmt import）：G1／G12／G15／G16／G18／G21／G22／G24 甲改写；G16→TestDedupG16AlphaReauthSingleValidCredentialPG、G18→TestDedupG18ConcurrentAlphaGenerationsSerialPG、G22→TestDedupG22RecheckRevocationFreshRejectsPG、G24→TestDedupG24PolicyFailureRollsBackGenerationPG；extshared/dedup_cap_test.go 常量钉值格随常量退役删除。G2～G11／G13／G14／G17／G19／G20／G23 静态核与甲兼容、不改（G17 全吊销受席位撤销＋代际多重保护；G9 落选席不被再授权故令牌仍有效；G20／G23 用最新枚）。
  - openspec 6a188201b：ESD-003 甲版（代际独占，424 字符）＋S006／S015／S016／S017／S018／S021 甲断言＋ESD-002 锁钟条款＋ESD-S022 真实锁等待跨到期格＋S020 旧客户端令牌失效附注；design §3／§4／§9／§11.4／§11.5 改写＋§12 切甲修订记录；context／proposal／tasks 同步（T-12）。strict：change valid、--all 51／0。
- 常驻评审格（移植 coder56 17e71384 探针，internal/extseat/dedup_alpha_review_pg_test.go，六枚）：TestReviewAlphaReuseInvalidatesSixLegacyCredentials（paired／unpaired／manual 三路，六枚旧凭证全失效仅新有效）；TestReviewDedupLegacyAboveCapConvergesOnReauthorization（F1 存量收敛甲版）；TestReviewDedupGroupExpiryWhileWaitingForPrincipalLock（F2-a）；TestReviewDedupGroupExpiryWhileWaitingForSeatRow（F2-b）；TestReviewDedupFreshTokenAfterActualRowLock（P1 revoked／expired，真实 token 行锁＋pg_stat_activity Lock 观测）；TestReviewDedupDistinctAuthenticatedClientsShareSingleLease（P2 甲版，夹具直插同代际第二枚构造两个分别认证客户端）。F2-a／F2-b／P1 均以 pg_stat_activity wait_event_type='Lock' 实测进锁，非 sleep 猜测。
- 发现一决议并入（组长 2026-11-20T03:41Z 令，LT 复核 §三 决议一）：产品 3dedbcb2ae26a3ff9be1a31f5c8038b9a4ea49c4（reauthenticate 删组目标回查块、policyRecheck 传空 target，LT 无目标恢复契约）；测试 f1fe69b9ed5788e1875bcd266684b8bf9079f0f8（G25 TestDedupG25ManualRestoreTargetlessPolicyContractPG：带非空组目标席位恢复，LT 契约桩非空 target 必拒下恢复须过、复核恰一次 target 空、代际＋1、旧枚 ErrTokenRevoked、新枚有效）；openspec e5572f82745dbabc325c9b8f59282729b6ae9f25（ESD-S023＋design §12 发现一条＋G25／K15 表项）。刀 K15＝恢复改传组码（非空 target）⇒ G25 红。G22／G24 fail-closed 桩不依赖 target，不受影响。
- 不做：不推 main、不部署、不动现网数据、不改 VERSION、0116 迁移不变（仅索引）。

### R一 聚焦门（SOURCE_COMMIT＝本节产品提交，HUB_TEST_PG_STRICT=1，-p 1）
- SOURCE_COMMIT=e5572f82745dbabc325c9b8f59282729b6ae9f25（发现一并入后最终锚）；2026-11-20T05:00:51Z～2026-11-20T05:41:58Z；env -i＋HUB_TEST_PG_STRICT=1、-p 1。F1 extseat 聚焦 count3（TestDedup｜TestReview｜GROUPS 两冻结格，含 G25）rc=0：顶层 99 PASS／0 FAIL／0 SKIP，含子项 123 PASS／0 FAIL／0 SKIP。F2 extshared 整包 count1 rc=0：顶层 11 PASS／0 FAIL／0 SKIP，含子项 11 PASS／0 FAIL／0 SKIP。F3 focused race（TestDedup｜TestReview，-race count1）rc=0：DATA RACE=0，顶层 31 PASS／0 FAIL／0 SKIP。F4 刀 rc=0：15 把全 OK（build=0／red=1／sha_ok／green=0），异常 0。原日志 evidence/rework-final/focused-*.log／extshared-count1.log／alpha-knives-driver.log。首遍（发现一前 13bcb49ce，14 刀）留档 evidence/rework/，不混计；K8／K12 首尝异常与 K12 attempt2 探针件同目录。

### R二 刀（15 把，甲版＋发现一 K15）
- K2／K8／K9／K12 换甲新语义：K2 删代际＋1 UPDATE（靶 G1／G12／G16／甲三路）；K8 返回代际不同步 Seat 配对路（靶 G1／甲 paired）；K9 手选恢复绕统一决策点直插同代际令牌（靶 G12／甲 manual）；K12 代际 UPDATE 移出复用事务经 s.Pool.Exec 独立提交（靶 G21 三路＋G24；attempt3 实测 G21 paired／unpaired／restore 与 G24 均红在代际断言「failed txn／policy advanced generation」——G24 第五次签发走复用路，原「G24 不敏感」判断更正）。🔴 K12 首尝仅换 Pool.Exec：复用事务已持候选行 FOR UPDATE 锁⇒跨连接 UPDATE 自锁挂起至 30min go test 超时（knife-K12-initial-hang.log，超时红不计业务刀）；重设计同删 unpaired／paired／restore 三处 FOR UPDATE 作脚手架（披露：锁删除非靶保护，靶保护＝代际 bump 的事务性）；attempt2 仍挂起——pg_stat_activity 探针实证 reauth 事务内 routing_enabled UPDATE（reauthenticate.go:74）先持席位行锁、Pool.Exec 代际 UPDATE 被同事务行锁挡死（knife-K12-attempt2-lockprobe.txt，kill 还原、不计业务刀）；attempt3 补删 routing_enabled UPDATE 脚手架后重跑，红在 G21「failed txn advanced generation」业务断言。K8 首尝删 seat.AuthGeneration=next 行致 next 未用编译错（knife-K8-initial-buildfail.log，不计），改 _ = next 重跑。两首尝日志均留档不混计。
- K10／K13 同机制（load tr.Valid＋续期 UPDATE revoked_at 守卫两处冗余同删）：K10 靶常驻 P1 revoked 子格、K13 靶 G22；G17 受席位撤销／代际多重保护不红，如实记录（原丙 G16 最旧断言退役）。
- K1／K3／K4／K5／K6／K7／K11／K14 保留原语义重跑（K6 -race -count=3；K7 以文件改名出 embed glob，还原后 SHA 同）。
- 每刀：编译 0／靶格业务断言红 rc1（非编译错／panic）／原 SHA 还原／还原绿 rc0。逐刀原日志 evidence/rework-final/knife-K*.log（最终锚）、汇总 alpha-knives-summary.json；首遍（发现一前）留档 evidence/rework/。
- K1（删配对去重查询直走新建（保留））：build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K1.log）。
- K2（删代际＋1 UPDATE（甲新语义））：build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K2.log）。
- K3（目标按名字匹配代稳定 ID（保留））：build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K3.log）。
- K4（删撤销／active 过滤（保留））：build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K4.log）。
- K5（候选循环首条无条件复用（保留））：build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K5.log）。
- K6（删 advisory 锁（保留，-race -count=3））：build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K6.log）。
- K7（删 0116 迁移（保留，文件改名））：build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K7.log）。
- K8（返回代际不同步 Seat（配对路，甲新语义））：build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K8.log）。
- K9（手选恢复绕统一决策点直插同代际令牌（甲新语义））：build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K9.log）。
- K10（删 load tr.Valid＋续期 revoked_at 守卫（靶常驻 P1 revoked））：build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K10.log）。
- K11（删两候选主体谓词（保留））：build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K11.log）。
- K12（代际 UPDATE 移出复用事务独立提交（甲新语义）；脚手架：三处候选/席位 FOR UPDATE 同删以避免 tx 自锁挂起（披露，非靶保护））：build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K12.log）。
- K13（删 load tr.Valid＋续期守卫（靶 G22，与 K10 同机制））：build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K13.log）。
- K14（routedSend 显式 choice→direct（保留））：build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K14.log）。
- K15（手选恢复改传组码（非空 target），LT 无目标契约刀（决议一））：build=0／red=1／sha_ok=True／green=0 ⇒ OK（evidence/rework-final/knife-K15.log）。

### R三 长门交接
- 长门（canonical 双 profile、m8 配对窗口、浏览器全量、03 试合 cmd 整包）按组长令由 coder56 终审对新冻结源一次跑，不拼旧读数；本源不冒称长门 PASS。原丙交件长门读数（§四～§六）仅对 69d7e626 有效。
- 与 LIVE-TARGETS 交点：PolicyRecheck 钩子位置不变（applyReuseTokenPolicy 后、提交前）；G24 仍用 fail-closed 桩，真实 0116＋0117 组合留 r63 集成门（本席另件 live-targets-review 试合已证次序，见该件 §三）。
- 发现一并入后对 LT 冻结 tip 3b657980 再试合一次（go build＋三发现格读数），随交件信报组长；LT 原格探针机制性失效（发现二）与迁移钉值（发现三）仍归 r63 集成者，不在本源修。

## F3 返工（2026-11-20，coder56 CHECKPOINT-F3＋组长 07:5xZ 两点补充；检查点 2026-11-21T06:00Z）

### F〇 依据与锚
- 缺陷出处：review/coder56solzzc/dedup-a-review-20261120 tip 009118fe9eb096f5126fdec8f2292459ffff1a0e 之 CHECKPOINT-F3（真实持锁＋pg_stat_activity 探针）：pairedReuseCandidate 候选 SELECT `FOR UPDATE OF s,a,u` 只锁席位／Agent／属主行，JOIN 的 np_temp_group 快照不在 READ COMMITTED EPQ 重取范围；席位锁等待期间另一事务提交解散 ⇒ 陈旧 g.dissolved_at=NULL 致已解散配对被复用（违 ESD-002／S004）。F2 锁后重采样钟只挡到期、不挡解散。
- 组长 07:5xZ 令（dw-dlv_6ee45cd29f54800d862f3cc68af63b69）方案准＋两点补充：①一个事务锁多个候选 AG 按主键固定顺序加锁＋「两席并发复用、候选集合交叉」count3 格；②复用路径不写 AG 行时 FOR UPDATE vs FOR SHARE 选型说理。两点均落，见 F一／F二。
- 返工基：bd83e726（产品 3dedbcb2a）＋39 件证据补件 885a9141（只 docs，全新克隆 VERIFY rc0，已报组长 request_id 4ec5f0b29de8）。本节产品／测试提交只追加，旧锚不动。

### F一 修复与选型
- 修复（internal/extseat/service.go）：取得席位行锁并重采样钟后，候选 AG 去重按主键 code 升序，逐一以新语句 `SELECT dissolved_at,expires_at,generation FROM np_temp_group WHERE code=$1 FOR UPDATE` 重读并锁定（lockedGroupStateTx），再按候选优先级（last_seen_at DESC／created_at DESC／agent_id DESC）用新鲜值重判配对谓词；AG 行不存在则配对分支不成立、普通组分支另判。锁序 seat→AG：解散（tempgroup/console.go:127）、延期（tempgroup/service.go:136）、清扫（worker.go:14）均只锁 AG 不触 np_extseat，无环；固定 AG 升序使候选集合交叉的两个复用事务加锁次序全局一致（组长补点一）。
- FOR UPDATE vs FOR SHARE（组长补点二，选 FOR UPDATE）：复用路径现不写 AG 行（applyReuseTokenPolicy 只写 np_extseat／np_extseat_token／audit_log；policyRecheck 只读钩子），FOR SHARE 亦挡解散且允许同 AG 并发复用。但全部 AG 写方均 FOR UPDATE，统一锁型消除同事务后续若写 AG 时的 SHARE→UPDATE 升级死锁面；同 ph 签发已被 pg_advisory_xact_lock(ph) 串行、AG 按主体建跨 ph 不共享，FOR SHARE 的并发收益在生产形状下为零。取更强且可单序陈述的 FOR UPDATE。
- 交叉锁序格夹具披露：生产形状不存在跨 ph 共享 AG 的自然路径，TestDedupCrossingReuseLocksAGsInCanonicalOrder 以直接 SQL 插入构造交叉候选集（防御性钉值），函数级直调 pairedReuseCandidate（不经 IssueToken advisory 锁）；持锁者锁较小 AG，pg_stat_activity 实观测两条 Lock 等待，FOR UPDATE NOWAIT 探针证较大 AG 未被先持，释放后两事务均按优先级复用成功。

### F二 常驻格与判别力（真 PG strict，-p 1）
- TestDedupDissolvedGroupNotReusedAfterSeatRowLockWait（移植复核探针为常驻格）：真实席位行锁持有＋pg_stat_activity Lock 等待观测＋解散持久写（UPDATE dissolved_at＋DELETE np_group）＋提交后读回再释放；断言新席 ID≠旧且不绑原 AG，失败文案 DEDUP_DISSOLVED_GROUP_REUSED_AFTER_SEAT_ROW_WAIT。
- TestDedupCrossingReuseLocksAGsInCanonicalOrder：失败文案 DEDUP_AG_LOCK_ORDER_NOT_CANONICAL（NOWAIT 探针）／等待观测超时／优先级复用断言。
- 修前红（bd83e726 原 service.go 换入，两格同跑）：解散格业务断言红（DEDUP_DISSOLVED_GROUP_REUSED_AFTER_SEAT_ROW_WAIT despite committed owner dissolve）；锁序格为等待超时红（原代码根本不锁 AG，无等待可观测——如实单列，其判别力由 K17 业务红证明）。原日志 evidence/rework-f3/f3-cells-prefix-red.log；修后单跑两格 PASS（f3-cells-fixed-single.log）；还原修复版 SHA 逐字节核同。
- 刀 K16（谓词改用陈旧 JOIN 快照值）：build=0／red=1（token 命中）／sha_ok=True／green=0 ⇒ OK（evidence/rework-f3/knife-K16.log）。
- 刀 K17（sort.Strings 换恒假比较器＝候选优先级锁序）：build=0／red=1（DEDUP_AG_LOCK_ORDER_NOT_CANONICAL 命中）／sha_ok=True／green=0 ⇒ OK（evidence/rework-f3/knife-K17.log）。

### F三 门读数（SOURCE_COMMIT＝本节产品提交；工作树门 focused-head=885a9141ca1e6ec5485db8d0a6af775941e4928f＋focused-source-sha.txt 钉源；2026-11-20T08:08:39Z～2026-11-20T08:30:28Z；env -i＋HUB_TEST_PG_STRICT=1，-p 1）
- F1 extseat 聚焦 count3（TestDedup｜TestReview｜GROUPS 两冻结格，含 F3 两新格）rc=0：顶层 105 PASS／0 FAIL／0 SKIP，含子项 129 PASS／0 FAIL／0 SKIP，1066.257s（evidence/rework-f3/focused-extseat-count3.log）。
- F2 extshared 整包 count1 rc=0：顶层 11 PASS／0 FAIL／0 SKIP，含子项 11 PASS／0 FAIL／0 SKIP，0.007s（evidence/rework-f3/extshared-count1.log）。
- F3 focused race（TestDedup｜TestReview，-race count1）rc=0：DATA RACE=0，顶层 33 PASS／0 FAIL／0 SKIP，238.354s（evidence/rework-f3/focused-race.log）。
- openspec strict：change extseat-dedup-a rc0；--all 51 passed 0 failed（evidence/rework-f3/openspec-strict-change-f3.log／openspec-strict-all-f3.log）。
- 长门沿 rework 口径（R三）：canonical、m8 配对、浏览器全量、03 试合由 coder56 终审对新冻结源一次跑，本源不冒称长门 PASS。

### F四 披露
- 交叉锁序格为防御性夹具（跨 ph 共享 AG 直接 SQL 构造、函数级直调），不冒称生产自然形状；其价值在钉死「候选 AG 升序加锁」 invariant，K17 证判别力。
- 修前锁序格红为等待超时红而非断言红（原代码无 AG 锁语句），与解散格的业务红分列，不混计。
- F3 只改 pairedReuseCandidate 与其新 helper；unpaired／手选恢复两路不经候选 AG JOIN，不受影响（聚焦 count3 含 G1／G12／G21／G24／G25 全族复核）。
- 39 件证据补件（885a9141）与本节分提交；.gitignore 第 44 行 *.log 挡日志，本节 evidence/rework-f3 各 .log 亦 git add -f 原样入 Git。

## F4 返工（2026-11-20，coder56 CHECKPOINT-F4＋组长 08:4xZ REWORK 令；检查点 2026-11-21T06:00Z）

### F4〇 依据与锚
- 缺陷出处：review/coder56solzzc/dedup-a-review-20261120 tip 8316c4074e8df8f56d81e48da01de4d8b73c204f 之 CHECKPOINT-F4：F3 在候选席位锁后采样 now（约 496 行），其后才对全部候选 AG 加 FOR UPDATE（约 552 行）；AG 锁等待期间组到期，仍用等待前 now 判未到期而复用过期配对，违 ESD-002 未到期总契约（ESD-S022 枚举遗漏不放宽总契约）。复核真实 PG 探针 count3 三红 DEDUP_EXPIRED_GROUP_REUSED_AFTER_FRESH_AG_LOCK_WAIT；因果对照（仅挪采样到全部 AG 锁后）count3 三绿。F3 两格／K16／K17／锁序披露／FOR UPDATE 理由复核方均已认可，不继续记红。
- 返工基：b5a276e27（F3 冻结 tip）。本节产品／测试提交只追加，旧锚不动。

### F4一 修复与采样点审计（组长令逐处一行）
- 核心修复（最小改）：pairedReuseCandidate 在全部候选 AG 锁取得（states 建全）后、重判循环前补一次 now=s.now()；锁／固定升序／新鲜 AG 值／谓词全不变。
- 144／151：已合规——144 为事务前初样，151 在主体 advisory 锁后重采样（F2），判定钟以锁后值为准。
- 294：已合规——load 在 FOR UPDATE OF t,s,a,u 锁等待结束后采样（既有注释钉死）。
- 346／367：已合规——Authenticate 346 事务前初样由 load 锁后重采样覆盖；组分支经 RecheckGroup（AG FOR UPDATE）后 current() 重采样；else 分支 367 在 load 锁后，token 行已为本事务持有、UPDATE 无新锁等待。
- 393：已合规——Recheck→authTx：load 锁后重采样，RecheckGroup AG 锁后 current() 再重采样，判定钟在最后一把锁后。
- 400：已合规——Revoke 纯时间戳写（revoked_at），无到期判定、无复活面。
- 583 current()：已合规——契约即锁／消费者调用后重取时钟，expiry 整点先拒绝。
- 232 create() 属主行 FOR UPDATE：已改——锁后重采样 now 并重算 seat.ExpiresAt（新枚有效期起点原在锁前采样；方向保守只会缩短新枚有效期、无复活面，按令统一为最后一把锁后采样）。
- 复用两分支（unpaired／paired 候选返回 found 后、applyReuseTokenPolicy 前）：已改——重采样 now，新枚 expires_at／last_auth_at 与审计用锁后钟（候选席位／AG 行锁均已取得）。
- 496：保留 F2 席位锁后采样；F4 在其后（全部 AG 锁取得后）再加一次重采样，即核心修复。
- 另核：hasOrdinaryTx 只读无锁；seen() 纯时间戳 UPDATE；均无判定钟问题。

### F4二 常驻格与判别力（真 PG strict，-p 1）
- TestReviewDedupGroupExpiresWhileWaitingForFreshAGLock：复核探针原样收为常驻格，断言逐字不变（仅更正其遗留 F3 注释头为 F4 文案）；真实持锁事务只 SELECT AG FOR UPDATE 不写、正常 IssueToken 进入、pg_stat_activity 实观测新 AG SELECT 的 Lock 等待、等待中测试钟跨 expiry 并断言已越过、释放后断言新席 ID≠旧且不绑原 AG。失败文案 DEDUP_EXPIRED_GROUP_REUSED_AFTER_FRESH_AG_LOCK_WAIT。
- 修前红（b5a276e2 原 service.go 换入）：业务断言红（evidence/rework-f4/f4-cell-prefix-red.log）；修后单跑 PASS（f4-cell-fixed-single.log）；还原修复版 SHA 逐字节核同。
- 刀 K18（删 AG 锁后重采样＝判定钟回到锁前）：build=0／red=1（token 命中）／sha_ok=True／green=0 ⇒ OK（evidence/rework-f4/knife-K18.log）。

### F4三 门读数（SOURCE_COMMIT＝本节产品提交；工作树门 focused-head=b5a276e270b5cdd172e643370010f9e3f42489be＋focused-source-sha.txt／-r2 钉源；round1 2026-11-20T08:50:59Z～09:12:05Z（F2／F3 沿用）＋round2 09:25:33Z～09:39:28Z（F1 重跑）；env -i＋HUB_TEST_PG_STRICT=1，-p 1）
- F1 extseat 聚焦 count3（TestDedup｜TestReview｜GROUPS 两冻结格，含 F4 新格）：round1 rc=1（唯一 FAIL＝常驻格第 1 轮起库阶段环境红，见 F4四 披露与 ENV-RED-round1-note.md；同格第 2／3 轮 PASS 12.36／12.90s；顶层 107 PASS／1 FAIL／0 SKIP，含子项 131 PASS／1 FAIL／0 SKIP；evidence/rework-f4/focused-extseat-count3.log 原样归档）；代码零改动＋死 socket 清理后 round2 整体重跑同口径 **rc=0**：顶层 108 PASS／0 FAIL／0 SKIP，含子项 132 PASS／0 FAIL／0 SKIP，835.768s（evidence/rework-f4/focused-extseat-count3-r2.log）。
- F2 extshared 整包 count1 rc=0：顶层 11 PASS／0 FAIL／0 SKIP，含子项 11 PASS／0 FAIL／0 SKIP，0.009s（evidence/rework-f4/extshared-count1.log）。
- F3 focused race（TestDedup｜TestReview，-race count1）rc=0：DATA RACE=0，顶层 34 PASS／0 FAIL／0 SKIP，242.823s（evidence/rework-f4/focused-race.log）。
- openspec strict：change extseat-dedup-a rc0；--all 51 passed 0 failed（evidence/rework-f4/openspec-strict-change-f4.log／openspec-strict-all-f4.log）。
- 全新克隆 VERIFY：rc0——独立克隆 /tmp/dd-fresh-verify-20261120（F3 复用）fetch 快进 b5a276e27→b5aa485b6，VERIFY_OK head=b5aa485b6fb0f3a803b9e4b5663aa94417855884 products=9 tests=10 raw_files=541 mutations=14 rework_mutations=15 f3_mutations=2 f4_mutations=1 scope_changed=560。本行填实后纯 docs 提交快进（最终 tip 见交件信），全新克隆再 VERIFY rc0。
- 长门归复核方在新锚一次跑（组长令），本源不冒称长门 PASS。

### F4四 披露
- 232 与复用分支两处「已改」只移动新枚有效期起点的采样时刻，不改锁、不改谓词、不改代际语义；原方向保守（锁等待只会使新枚有效期变短、无复活面），改齐后亦消除「长锁等待致新枚出生即过期」的可用性边角。
- 探针注释头更正不涉断言；探针不覆盖跨 tenant／HTTP 角色鉴权，证实的是签发复用了过期配对身份／组（沿复核方口径）。
- F4 只改 service.go 采样位置；F3 两格与 K16／K17 语义不受影响（聚焦 count3 全族同跑复核）。
- F1 round1 环境红（非业务红）：pgtest 随机端口 41423 撞 stale socket——lock 件逐字指向本席 R60 复核隔离 TMPDIR r60rev1 泄漏的 pgtest postmaster 孤儿（PID 551854，start 2026-11-17T01:27:23Z），ps 核死（非僵尸）；另 42503（PID 106366，rv8，2026-11-14T08:45:07Z）亦本席死孤儿。容器 PID 1 不收孤儿 ⇒ 与旧平台 pgtest-reap 残留家族同类；本单不修 pgtest 本体，是否另单由组长裁。处置：留证 ENV-RED-round1-note.md；unlink 两组死 socket（前 2 组／后空，未动任何存活进程）；失败轮 RUNTIME／LOGDIR 核查时已被同 run 后续用例清扫（全文在 gate log）；代码零改动（service.go 等 sha 与 round1 逐字同）；F1 round2 重跑 rc=0，F2／F3 沿用 round1（同 HEAD 同源码）。
