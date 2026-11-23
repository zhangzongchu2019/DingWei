# r63归档能力上下文

发布源：eb1d47a6b79e6ab2f8775e26a18855d411e68fc3，0.2.3.43。2026-11-23按方案甲把 `extseat-dedup-a` 的全勾任务归档为 `openspec/changes/archive/2026-11-23-extseat-dedup-a`，未改产品。归档只同步已冻结规格，不替代功能/生产验收；逐任务证据和未完成事项见 docs/reviews/r63-closeout-20261123/REPORT.md 与 MANIFEST.json，发布与G2依据为rulings补154。

现实现：internal/extseat/service.go 与 reauthenticate.go、PG0116。最终合同为ESD-003甲（代际+1、单有效），历史丙文书仅追溯。F4锁后重采样已终审PASS；0116+0117真实组合在r63集成证据中，PM05A不因本归档获得实现授权。

## 原冻结最小基线（历史，不冒称当前实现）

# 上下文

冻结基线 r62 集成第一段 5248e813a11443f1f0a2948508337fd1e6ee5eec（togpt60lunazzc/r62-integration，含 NAME 0112／GROUPS 0113／COPY 0114；DCR 0115 已冻结未入）。签发核心 internal/extseat/service.go：IssueToken:75 → issueToken:86，主体 advisory 锁:134，无配对复用分支:164 起，配对路径无条件 CreateTempGroup（tempgroup/service.go:39）新建席位与 AG。手选恢复 internal/extseat/reauthenticate.go:37（Reauthenticate，只插新令牌、不抬代际、不吊销旧令牌、置 routing_enabled=true）。令牌代际校验 service.go:254（load：席位代际≠令牌代际 ⇒ ErrTokenRevoked）；Revoke service.go:354 已用代际＋1。组存活判定 tempgroup/service.go:90（recheckGroup：dissolved_at 或 expires_at 到期 ⇒ ErrGroupDissolved）；普通组成员判定 group_routing.go:320（hasOrdinaryTx）。组行永不物理删除（tempgroup/console.go:153 只标 dissolved_at）。

自动流短名：feishulogin/defaults.go:33 AutomaticShortName＝姓名首字母＋UTC 时间戳（060102150405），handler.go:162 在 OAuth 回调后赋值；shortNameRE 允许 1～20 位（extshared.go:100）。connect 页在 allowUnpaired／allowReauthentication／有目标任一开启时即自动流（connect.go:169 起），故 r62 基线下短名每次授权不同。选择页 mcpgw/selection.go:9 恢复项与新目标并列手选；extwire/issuer.go:30 按 ExistingSeatID／WithoutPair／TargetAgent 三路分发。装配门控 cmd/workpulse/r53_extseat.go:131（allowReauthentication＝externalGroups 或 HasRoutingSeats）。

迁移账本断言：internal/store/migrate/domains_test.go:118/224/306、migrate_test.go:151/249、consent_test.go:33（计数 17）。COPY 偏好按 np_agent.feishu_copy_enabled（0114），收件人解析 owner_lc→np_user→np_identity。需求来源见 proposal.md；本能力首次变更，本文件即最小基线。

复用令牌策略（2026-11-20 已切甲，业主㊿-补143／组长 01:2xZ 令；原 PM05 暂裁丙 2026-11-19T14:49:11Z 退役；design §4／§12）：Revoke（service.go:354-363）已置全部令牌 revoked_at＋席位代际＋1＋席位／Agent 撤销 ⇒ 一键全吊销在多活下原样成立；load()（service.go:242／254）逐枚 revoked_at（tr.Valid）＋席位代际校验天然支持同代际多活令牌，被淘汰枚下次使用 ErrTokenRevoked；Reauthenticate（reauthenticate.go:37）与配对／无配对两路现均经 applyReuseTokenPolicy 统一同事务代际＋1（甲），返回新代际同步 Seat。TokenTTL 滑动 14d（extshared.go:64）；MaxLiveTokensPerSeat 随切甲退役（每人 4 席配额归 PM05A 另片）。audit() 现固定 after_json='{}'（service.go:380／382），签发 detail（含 token_id／client_id／auth_generation）经 auditTokenDetail 专用插入；淘汰审计随切甲退役；client_id 传参链 mcpgw oauth.go:26／137→feishulogin IssueRequest→extwire→extseat types.go（现无该字段）。单收件箱结构性事实：np_extseat_inbox 按 seat_id 键控，Wait FOR UPDATE 取一条租约 5 秒（inbox.go:249／265／266）。
