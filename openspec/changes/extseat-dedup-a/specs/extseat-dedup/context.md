# 上下文

冻结基线 r62 集成第一段 5248e813a11443f1f0a2948508337fd1e6ee5eec（togpt60lunazzc/r62-integration，含 NAME 0112／GROUPS 0113／COPY 0114；DCR 0115 已冻结未入）。签发核心 internal/extseat/service.go：IssueToken:75 → issueToken:86，主体 advisory 锁:134，无配对复用分支:164 起，配对路径无条件 CreateTempGroup（tempgroup/service.go:39）新建席位与 AG。手选恢复 internal/extseat/reauthenticate.go:37（Reauthenticate，只插新令牌、不抬代际、不吊销旧令牌、置 routing_enabled=true）。令牌代际校验 service.go:254（load：席位代际≠令牌代际 ⇒ ErrTokenRevoked）；Revoke service.go:354 已用代际＋1。组存活判定 tempgroup/service.go:90（recheckGroup：dissolved_at 或 expires_at 到期 ⇒ ErrGroupDissolved）；普通组成员判定 group_routing.go:320（hasOrdinaryTx）。组行永不物理删除（tempgroup/console.go:153 只标 dissolved_at）。

自动流短名：feishulogin/defaults.go:33 AutomaticShortName＝姓名首字母＋UTC 时间戳（060102150405），handler.go:162 在 OAuth 回调后赋值；shortNameRE 允许 1～20 位（extshared.go:100）。connect 页在 allowUnpaired／allowReauthentication／有目标任一开启时即自动流（connect.go:169 起），故 r62 基线下短名每次授权不同。选择页 mcpgw/selection.go:9 恢复项与新目标并列手选；extwire/issuer.go:30 按 ExistingSeatID／WithoutPair／TargetAgent 三路分发。装配门控 cmd/workpulse/r53_extseat.go:131（allowReauthentication＝externalGroups 或 HasRoutingSeats）。

迁移账本断言：internal/store/migrate/domains_test.go:118/224/306、migrate_test.go:151/249、consent_test.go:33（计数 17）。COPY 偏好按 np_agent.feishu_copy_enabled（0114），收件人解析 owner_lc→np_user→np_identity。需求来源见 proposal.md；本能力首次变更，本文件即最小基线。
