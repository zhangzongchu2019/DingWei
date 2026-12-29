package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Role 决定建哪一套表。
type Role int

const (
	// RoleHub 是 Hub 侧的库：目录、投递账本、两种凭据、签名去重、授予记录、
	// 会话事件流。
	RoleHub Role = iota
	RoleBridge
)

func (r Role) String() string {
	if r == RoleBridge {
		return "bridge"
	}
	return "hub"
}

const hubSchema = `
-- 消息目录。state 不落列：可见状态按三段现算（DW05-DL-001-S08）。
CREATE TABLE IF NOT EXISTS dw05_messages (
    msg_id              TEXT PRIMARY KEY,
    sender_principal    TEXT NOT NULL,
    recipient_principal TEXT NOT NULL,
    content_digest      TEXT NOT NULL,
    in_reply_to         TEXT NOT NULL DEFAULT '',
    accepted_at_ms      INTEGER NOT NULL,
    failed              INTEGER NOT NULL DEFAULT 0,
    fail_reason         TEXT NOT NULL DEFAULT '',
    -- 账本关联与授权来源：🔴 它们**真实落账**，不是只在返回值里构造一遍。
    -- 三项全部由已验证块算出（link_device 取签名设备，auth_* 取设备绑定），
    -- 自述文本不是其中任何一项的输入（DW05-AD-002-S08）。
    link_principal      TEXT NOT NULL DEFAULT '',
    link_device         TEXT NOT NULL DEFAULT '',
    auth_kind           TEXT NOT NULL DEFAULT '',
    auth_ref            TEXT NOT NULL DEFAULT '',
    auth_generation     INTEGER NOT NULL DEFAULT 0,
    -- 受理时实际落盘的正文摘要。🔴 它是**冻结值**：同一条消息此后任何一次
    -- 入队提交都按它校验内容，失效的历史 attempt 也不例外
    -- （否则失效之后同键异内容能生成一个新 attempt）。
    frozen_digest       TEXT NOT NULL DEFAULT '',
    -- 原件正文。🔴 durable 队列 MUST NOT 只放 bridge 本地（DW05-DL-003 正文）：
    -- 队列整体丢失之后，Hub 侧仍须持有尚未 given 的消息，否则「按原消息 ID 与
    -- 原幂等键补一次队列」补的是一个空壳（DW05-DL-003-S11）。
    body                BLOB NOT NULL DEFAULT x''
);
CREATE INDEX IF NOT EXISTS dw05_messages_recipient
    ON dw05_messages(recipient_principal);
-- answered 是派生视图，靠 in_reply_to 现算，故这里只建索引、不建状态列。
CREATE INDEX IF NOT EXISTS dw05_messages_in_reply_to
    ON dw05_messages(in_reply_to) WHERE in_reply_to <> '';

-- 入队凭据：键为「收件主体 + 消息 ID + 设备」，每设备一份、可以有多份。
-- 它只证明已持久入队，MUST NOT 被当作已交给 agent 的证明。
--
-- 🔴 多出来的 attempt 列是 DW05-DL-003-S11 逼出来的，不是设计冗余：
-- 「先显式失效旧入队记录、再按原消息 ID 与原幂等键补一次队列」要求**失效这件事
-- 在事后仍然看得见**。若补队列是把原来那一行改回可用，末态就看不出「失效过」，
-- 「不失效就补队列」与「先失效再补队列」两种做法会留下一模一样的痕迹——
-- 那条判据也就验不了了（上游 dw05_reconcile.py 的 queue_loss_resupply 正是
-- 按「enqueued 里存在 invalidated 记录」核它）。
-- 故失效的那一行**留档**，补队列另起一次 attempt。
CREATE TABLE IF NOT EXISTS dw05_enqueue_receipts (
    recipient_principal TEXT NOT NULL,
    msg_id              TEXT NOT NULL,
    device_id           TEXT NOT NULL,
    attempt             INTEGER NOT NULL DEFAULT 1,
    idem_key            TEXT NOT NULL,
    content_digest      TEXT NOT NULL,
    enqueued_at_ms      INTEGER NOT NULL,
    invalidated         INTEGER NOT NULL DEFAULT 0,
    invalidated_reason  TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (recipient_principal, msg_id, device_id, attempt)
);
-- 幂等键在**可用**记录里唯一：同键重复提交只受理一次（DW05-AD-002-S15），
-- 而已失效的历史记录不占这个名额（否则补队列就无从下手）。
CREATE UNIQUE INDEX IF NOT EXISTS dw05_enqueue_idem_key_live
    ON dw05_enqueue_receipts(idem_key) WHERE invalidated = 0;

-- 最终交接凭据：键为「收件主体 + 消息 ID」，全局至多一份。
-- 🔴 键里**没有设备**：把设备塞进来就等于允许每设备各交一次。
CREATE TABLE IF NOT EXISTS dw05_handoff_receipts (
    recipient_principal TEXT NOT NULL,
    msg_id              TEXT NOT NULL,
    device_id           TEXT NOT NULL,
    agent_id            TEXT NOT NULL,
    handed_at_ms        INTEGER NOT NULL,
    -- 🔴 agent 侧回出的**真实成功证据**。空证据即不成交接：
    -- 没有它，given 就退化成「我们自己说交过了」。
    proof               TEXT NOT NULL,
    PRIMARY KEY (recipient_principal, msg_id)
);

-- 签名重放去重。跨 Hub 重启存活，故它必须在库里而不是内存里
-- （DW05-AD-002-S05）。
CREATE TABLE IF NOT EXISTS dw05_signature_seen (
    sig_key          TEXT PRIMARY KEY,
    first_seen_at_ms INTEGER NOT NULL
);

-- 设备绑定的读模型。发证侧归 DW05-ID-*（本批不做），这里只存验签要用的
-- 四项：主体、设备公钥、授权代际、有效期，外加撤销位。
CREATE TABLE IF NOT EXISTS dw05_device_bindings (
    principal       TEXT NOT NULL,
    device_id       TEXT NOT NULL,
    public_key      BLOB NOT NULL,
    auth_generation INTEGER NOT NULL,
    expires_at_ms   INTEGER NOT NULL,
    revoked         INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (principal, device_id)
);

-- 主体当前代际与当前授权范围。范围用于「签名所断言的范围须与当前授权一致」。
CREATE TABLE IF NOT EXISTS dw05_principals (
    principal       TEXT PRIMARY KEY,
    auth_generation INTEGER NOT NULL,
    granted_scopes  TEXT NOT NULL DEFAULT ''
);

-- 跨区唯一授予的本地镜像（权威在主 Git 托管，这里只缓存读到的结果，
-- MUST NOT 被当作权威）。
CREATE TABLE IF NOT EXISTS dw05_grant_observations (
    repo_key     TEXT NOT NULL,
    change_key   TEXT NOT NULL,
    task_key     TEXT NOT NULL,
    holder       TEXT NOT NULL,
    generation   INTEGER NOT NULL,
    observed_ms  INTEGER NOT NULL,
    PRIMARY KEY (repo_key, change_key, task_key)
);

-- 每会话一条推送事件流。seq 是会话内单调序号，不是全局序号
-- （主干 MUST NOT 引入全局序号）。
CREATE TABLE IF NOT EXISTS dw05_stream_events (
    session_id    TEXT NOT NULL,
    seq           INTEGER NOT NULL,
    kind          TEXT NOT NULL,
    payload       TEXT NOT NULL,
    created_at_ms INTEGER NOT NULL,
    PRIMARY KEY (session_id, seq)
);

-- 各端各自确认到哪儿。resume 位置的权威在这里，不在客户端本地
-- （DW05-VP-001-S08）。
CREATE TABLE IF NOT EXISTS dw05_stream_cursors (
    session_id   TEXT NOT NULL,
    client_id    TEXT NOT NULL,
    acked_seq    INTEGER NOT NULL,
    updated_at_ms INTEGER NOT NULL,
    PRIMARY KEY (session_id, client_id)
);

-- 每个客户端**实际被投到**的最后一条。ACK 的上界取它，不取整条流的长度
-- ：只收到前两条的客户端确认到第五条，中间那三条就被整段跳过了。
CREATE TABLE IF NOT EXISTS dw05_stream_delivered (
    session_id    TEXT NOT NULL,
    client_id     TEXT NOT NULL,
    delivered_seq INTEGER NOT NULL,
    updated_at_ms INTEGER NOT NULL,
    PRIMARY KEY (session_id, client_id)
);

-- 状态读数的权威版本。🔴 它在**状态事务里**递增，不靠流水条数推算：
-- 判失败压根不写流水，用流水条数当版本会让 stored 与 failed 同号。
CREATE TABLE IF NOT EXISTS dw05_state_versions (
    recipient_principal TEXT NOT NULL,
    msg_id              TEXT NOT NULL,
    version             INTEGER NOT NULL,
    updated_at_ms       INTEGER NOT NULL,
    PRIMARY KEY (recipient_principal, msg_id)
);

-- 对账所需权威查询不可达时的未知标记。它只是一个展示位，
-- MUST NOT 参与三段判定（DW05-DL-003-S20）。
CREATE TABLE IF NOT EXISTS dw05_unknown_marks (
    recipient_principal TEXT NOT NULL,
    msg_id              TEXT NOT NULL,
    marked_at_ms        INTEGER NOT NULL,
    PRIMARY KEY (recipient_principal, msg_id)
);

-- 交接认领。
--
-- 🔴 它解决的是**并发下 agent 侧实收条数**：最终交接凭据靠主键能保证「至多
-- 一份」，但那是在投递**之后**才写的——两台设备同时发起时，两边都会先真的
-- 投一次给 agent，凭据虽然只有一份，agent 却收了两条。所以要先认领、再投递：
-- 认领成功的那一台才去投，另一台等凭据。投递失败时认领要释放，否则这条消息
-- 再也没人敢投。
CREATE TABLE IF NOT EXISTS dw05_handoff_claims (
    recipient_principal TEXT NOT NULL,
    msg_id              TEXT NOT NULL,
    device_id           TEXT NOT NULL,
    -- 🔴 所有权令牌。释放认领必须**按所有权**释放：没有它，任何一方都能把
    -- 别人正在用的认领删掉，认领就从协调状态退化成一个谁都能拔的插销。
    claim_token         TEXT NOT NULL DEFAULT '',
    claimed_ms          INTEGER NOT NULL,
    -- 🔴 明示的过期时刻。到点**不是自动释放**，而是强制重新去查下游：
    -- 查到已执行就补凭据，查到未执行才释放认领。纯时间 TTL 到点就放，
    -- 等于把「下游已接收但确认丢失」那一路重新打开成重复交接。
    expires_ms          INTEGER NOT NULL DEFAULT 0,
    -- last_lookup_ms 是上一次真的去问过下游的时刻，运维面要看它。
    last_lookup_ms      INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (recipient_principal, msg_id)
);

-- 待投意图。
--
-- 🔴 它是「Hub 先持久化受理与待投意图、bridge 在本机原子写原件与凭据、
-- Hub 收到凭据才认 stored」这条次序的中间状态。
-- 原先的次序是反的（Hub 先写入队凭据、再写 bridge），于是 bridge 写不成时
-- 账本上已经有一份可用入队凭据——对账把这条消息算成 stored，而目标机上
-- 什么都没有。待投意图落盘之后，「受理」与「真的到了目标机」就分得开了。
CREATE TABLE IF NOT EXISTS dw05_pending_deliveries (
    recipient_principal TEXT NOT NULL,
    msg_id              TEXT NOT NULL,
    device_id           TEXT NOT NULL,
    idem_key            TEXT NOT NULL,
    content_digest      TEXT NOT NULL,
    created_ms          INTEGER NOT NULL,
    confirmed           INTEGER NOT NULL DEFAULT 0,
    confirmed_ms        INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (recipient_principal, msg_id, device_id)
);

-- 补队列意图。
--
-- 🔴 它存在的理由只有一个：DW05-DL-003-S11 的处置是「先显式失效旧入队记录，
-- 再按原消息 ID 与原幂等键补一次队列」两步。若在两步之间断掉，重启后再对账
-- 看到的是「没有可用入队记录、也没有待失效的队列」，于是会停在 accepted 不动——
-- 那条消息就此卡死。把「还欠一次补队列」这件事落盘，再次对账才接得上。
CREATE TABLE IF NOT EXISTS dw05_requeue_intents (
    recipient_principal TEXT NOT NULL,
    msg_id              TEXT NOT NULL,
    device_id           TEXT NOT NULL,
    idem_key            TEXT NOT NULL,
    -- 🔴 意图关联的那一次 attempt。不带它的话，补完一次之后这条意图
    -- 看起来仍然适用于新的 attempt，于是会被反复当成「还欠一次」。
    attempt             INTEGER NOT NULL DEFAULT 0,
    created_ms          INTEGER NOT NULL,
    settled             INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (recipient_principal, msg_id, device_id)
);

-- 账本事件流水：入队提交、交接尝试、凭据重取、对账结果。
--
-- 🔴 它是**证据面**，不是状态来源：三段判定 MUST NOT 读它。
-- 立这张表的理由是验收 harness（dw05_reconcile.py）要逐条核
-- 「登记新交接恰好一次」「补队列前先失效」「迟到事件不改状态」这类过程事实，
-- 只看末态读不出来。
CREATE TABLE IF NOT EXISTS dw05_ledger_events (
    recipient_principal TEXT NOT NULL,
    msg_id              TEXT NOT NULL,
    seq                 INTEGER NOT NULL,
    kind                TEXT NOT NULL,
    device_id           TEXT NOT NULL DEFAULT '',
    agent_id            TEXT NOT NULL DEFAULT '',
    outcome             TEXT NOT NULL DEFAULT '',
    detail              TEXT NOT NULL DEFAULT '',
    -- reason 与 outcome／detail 分开存：导出面要逐次报「原结果、原因与当时
    -- 状态」三样，挤进一个字段就分不开了。
    reason              TEXT NOT NULL DEFAULT '',
    -- attempt_id 把「开始」与「结局」配成一对。没有它，「这一次到底怎么了」
    -- 就只能看最后一条结局，而那条结局可能属于上一次。
    attempt_id          TEXT NOT NULL DEFAULT '',
    at_ms               INTEGER NOT NULL,
    PRIMARY KEY (recipient_principal, msg_id, seq)
);

-- 设备在线与注销。注销只改这里，MUST NOT 去动入队记录
-- （注销不使完好的入队记录失效）。
CREATE TABLE IF NOT EXISTS dw05_device_sessions (
    principal   TEXT NOT NULL,
    device_id   TEXT NOT NULL,
    logged_in   INTEGER NOT NULL DEFAULT 1,
    changed_ms  INTEGER NOT NULL,
    PRIMARY KEY (principal, device_id)
);
`

const bridgeSchema = `
-- 本机收件箱。首投没有本机路由规则时消息只到这一步
-- （DW05-AD-001-S01 / DW05-DL-003-S01）。
CREATE TABLE IF NOT EXISTS dw05_inbox (
    recipient_principal TEXT NOT NULL,
    msg_id              TEXT NOT NULL,
    sender_principal    TEXT NOT NULL,
    content_digest      TEXT NOT NULL,
    idem_key            TEXT NOT NULL,
    enqueued_at_ms      INTEGER NOT NULL,
    handed_to_agent     TEXT NOT NULL DEFAULT '',
    -- 🔴 原件正文。没有它，「收件箱」就只是一行元数据：设备上线之后拿什么
    -- 续投给 agent？DW05-DL-003-S07 的「续投原来那一条」要求原件还在。
    body                BLOB NOT NULL DEFAULT x'',
    PRIMARY KEY (recipient_principal, msg_id)
);
CREATE UNIQUE INDEX IF NOT EXISTS dw05_inbox_idem_key ON dw05_inbox(idem_key);

-- 本机收件凭据。
--
-- 🔴 它是 bridge 交回 Hub 的那份回执的依据：原件、键、凭据三件在**本机的
-- 同一个事务**里落盘，Hub 收到回执才认 stored。Hub 自己写一份入队凭据
-- 不算「到了目标机」。
CREATE TABLE IF NOT EXISTS dw05_inbox_receipts (
    recipient_principal TEXT NOT NULL,
    msg_id              TEXT NOT NULL,
    device_id           TEXT NOT NULL,
    idem_key            TEXT NOT NULL,
    content_digest      TEXT NOT NULL,
    written_ms          INTEGER NOT NULL,
    PRIMARY KEY (recipient_principal, msg_id, device_id)
);

-- 本机路由规则。键恰为「本机 + 收件主体 + 已验证发件主体」三元组。
-- origin 记这条规则是怎么来的：只有 'human-explicit' 才被接受
-- （DW05-AD-001-S02 / S03）。
CREATE TABLE IF NOT EXISTS dw05_route_rules (
    machine_id          TEXT NOT NULL,
    recipient_principal TEXT NOT NULL,
    sender_principal    TEXT NOT NULL,
    target_bot          TEXT NOT NULL,
    origin              TEXT NOT NULL,
    disabled            INTEGER NOT NULL DEFAULT 0,
    created_at_ms       INTEGER NOT NULL,
    PRIMARY KEY (machine_id, recipient_principal, sender_principal, target_bot)
);

-- 本机已知的 bot。规则指向一个不在册或已停用的 bot 时回收件箱
-- （DW05-AD-001-S04）。
CREATE TABLE IF NOT EXISTS dw05_local_bots (
    machine_id TEXT NOT NULL,
    bot_id     TEXT NOT NULL,
    enabled    INTEGER NOT NULL DEFAULT 1,
    PRIMARY KEY (machine_id, bot_id)
);

-- 本机**服务的设备**。bridge 一机一个、路由规则只存本机 bridge，所以
-- 「这台设备归不归本机管」必须可查：不归本机管的设备，本机不得按**本机的**
-- 路由规则去替它交接。
-- basis／evidence_ms／registered_ms 是**运维可查的放行来历**：
-- 注册一旦建立就不再回看历史证据，所以「这台设备当初凭什么登记进来」必须留在
-- 册上——别机污染发生时，ops 要据此判断该清哪一台。
CREATE TABLE IF NOT EXISTS dw05_local_devices (
    machine_id    TEXT NOT NULL,
    principal     TEXT NOT NULL,
    device_id     TEXT NOT NULL,
    basis         TEXT NOT NULL DEFAULT '',
    evidence_ms   INTEGER NOT NULL DEFAULT 0,
    registered_ms INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (machine_id, principal, device_id)
);

-- 本机**可信人会话**。路由规则只能由收信本人的一次显式选择建立，
-- 所以「这次选择是谁做的」必须可查：只认在册、未过期、且已验证为自然人的
-- 本机会话，且该会话的主体必须等于规则键里的收件主体
-- （DW05-AD-001-S02／S03）。
CREATE TABLE IF NOT EXISTS dw05_local_sessions (
    machine_id    TEXT NOT NULL,
    session_id    TEXT NOT NULL,
    principal     TEXT NOT NULL,
    human_verified INTEGER NOT NULL DEFAULT 0,
    expires_at_ms INTEGER NOT NULL,
    PRIMARY KEY (machine_id, session_id)
);

-- 本机地址映射：DingWei 地址（人）到当下 Orca 侧标识。Orca 侧 ID 变了这里
-- 自行更新，地址不变（DW05-AD-001-S07）。
CREATE TABLE IF NOT EXISTS dw05_orca_bindings (
    machine_id   TEXT NOT NULL,
    principal    TEXT NOT NULL,
    worktree_id  TEXT NOT NULL DEFAULT '',
    agent_id     TEXT NOT NULL DEFAULT '',
    updated_ms   INTEGER NOT NULL,
    PRIMARY KEY (machine_id, principal)
);
`

func (d *DB) applySchema(ctx context.Context, schema string) error {
	d.plainQ.Add(1)
	if _, err := d.pool.Exec(ctx, d.acc, schema); err != nil {
		return fmt.Errorf("dw05/store: 建表: %w", err)
	}
	return nil
}

// SchemaVersion 是本仓当前这一版表结构的版本号。
const SchemaVersion = 3

// migrations 按版本号给出要补的那些列与表。
//
// 🔴 每一条都必须是**幂等**的：同一条跑两遍不能出错，因为新库建表时那些列本来
// 就在，而旧库补完之后也可能再跑一次。SQLite 的 ALTER TABLE ADD COLUMN 对已存在
// 的列会报错，所以这里逐列先查再补。
var migrations = []struct {
	version int
	columns []columnPatch
	extra   []string
}{
	{
		version: 2,
		columns: []columnPatch{
			{"dw05_ledger_events", "reason", "TEXT NOT NULL DEFAULT ''"},
			{"dw05_ledger_events", "attempt_id", "TEXT NOT NULL DEFAULT ''"},
			{"dw05_enqueue_receipts", "attempt", "INTEGER NOT NULL DEFAULT 0"},
			{"dw05_handoff_claims", "claim_token", "TEXT NOT NULL DEFAULT ''"},
			{"dw05_handoff_claims", "expires_ms", "INTEGER NOT NULL DEFAULT 0"},
			{"dw05_handoff_claims", "last_lookup_ms", "INTEGER NOT NULL DEFAULT 0"},
			{"dw05_requeue_intents", "attempt", "INTEGER NOT NULL DEFAULT 0"},
		},
	},
	{
		version: 3,
		columns: []columnPatch{
			{"dw05_local_devices", "basis", "TEXT NOT NULL DEFAULT ''"},
			{"dw05_local_devices", "evidence_ms", "INTEGER NOT NULL DEFAULT 0"},
			{"dw05_local_devices", "registered_ms", "INTEGER NOT NULL DEFAULT 0"},
		},
	},
}

// columnPatch 是「给某张表补一列」。
type columnPatch struct {
	table, column, decl string
}

// migrate 把旧库补到当前版本。
//
// 次序是：先建缺的表（applySchema 已经做了），再补缺的列，最后写版本号。
// 🔴 补列这一步对**不存在的表**要跳过而不是报错：bridge 与 Hub 各有各的那套表，
// 同一份迁移清单跑在两边，缺表是正常的。
func (d *DB) migrate(ctx context.Context) error {
	if _, err := d.Exec(ctx, `
        CREATE TABLE IF NOT EXISTS dw05_schema_version (
            id INTEGER PRIMARY KEY CHECK (id = 1),
            version INTEGER NOT NULL
        )`); err != nil {
		return fmt.Errorf("dw05/store: 建版本表: %w", err)
	}
	current := 0
	row, err := d.QueryRow(ctx, `SELECT version FROM dw05_schema_version WHERE id = 1`)
	if err != nil {
		return err
	}
	if err := row.Scan(&current); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	for _, m := range migrations {
		if current >= m.version {
			continue
		}
		for _, c := range m.columns {
			has, err := d.HasTable(ctx, c.table)
			if err != nil {
				return err
			}
			if !has {
				continue // 这一侧没有这张表，跳过
			}
			hasCol, err := d.hasColumn(ctx, c.table, c.column)
			if err != nil {
				return err
			}
			if hasCol {
				continue
			}
			if _, err := d.Exec(ctx, "ALTER TABLE "+c.table+" ADD COLUMN "+
				c.column+" "+c.decl); err != nil {
				return fmt.Errorf("dw05/store: 给 %s 补列 %s: %w", c.table, c.column, err)
			}
		}
		for _, stmt := range m.extra {
			if _, err := d.Exec(ctx, stmt); err != nil {
				return fmt.Errorf("dw05/store: 迁移语句失败: %w", err)
			}
		}
	}
	// 比支持版本更新的库：**拒绝打开**。这一版不认识它的结构，继续用下去只会
	// 把问题变成数据问题。
	//
	// 🔴 权威那一道在 refuseIfTooNew（排在所有 DDL 之前）；这里是二次保险，
	// 挡住「打开之后别人把版本号改大」这种局面。
	if current > SchemaVersion {
		return fmt.Errorf(
			"%w: 库里的结构版本是 %d，本版只支持到 %d——"+
				"这是一个更新的库，请用对应版本打开，不要降级",
			ErrSchemaTooNew, current, SchemaVersion)
	}
	if _, err := d.Exec(ctx, `
        INSERT INTO dw05_schema_version(id, version) VALUES (1, ?)
        ON CONFLICT(id) DO UPDATE SET version = max(dw05_schema_version.version, excluded.version)`,
		SchemaVersion); err != nil {
		return fmt.Errorf("dw05/store: 写版本号: %w", err)
	}
	return nil
}

// ErrSchemaTooNew 是「库里的结构版本比本版新」。
var ErrSchemaTooNew = errors.New("dw05/store: 库的结构版本比本版新")

// hasColumn 报某张表上有没有这一列。
func (d *DB) hasColumn(ctx context.Context, table, column string) (bool, error) {
	rows, err := d.Query(ctx, "PRAGMA table_info("+table+")")
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			cid        int
			name, typ  string
			notNull    int
			dfltValue  sql.NullString
			primaryKey int
		)
		if err := rows.Scan(&cid, &name, &typ, &notNull, &dfltValue,
			&primaryKey); err != nil {
			return false, err
		}
		if name == column {
			return true, nil
		}
	}
	return false, rows.Err()
}

// OpenRaw 只开库、不建任何表（造旧版库的读数要用）。
func OpenRaw(ctx context.Context, path string) (*DB, error) { return openRaw(ctx, path) }

// OpenRole 按角色开库并只建该角色的那套表。
func OpenRole(ctx context.Context, path string, role Role) (*DB, error) {
	db, err := openRaw(ctx, path)
	if err != nil {
		return nil, err
	}
	schema := hubSchema
	if role == RoleBridge {
		schema = bridgeSchema
	}
	if err := db.refuseIfTooNew(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := db.applySchema(ctx, schema); err != nil {
		_ = db.Close()
		return nil, err
	}
	// 🔴 建表之后还要**补列**：旧库里那些表早就在了，CREATE IF NOT EXISTS
	// 对它们什么都不做，后来加的列一个都不会出现。
	if err := db.migrate(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

// refuseIfTooNew 只读地核一次结构版本，比本版新就拒。
//
// 🔴 它**不建任何表**：版本表不在时视作「还没有版本记录」，交给后面的迁移去建。
// 这一步必须排在所有 DDL 之前——否则「拒绝打开」之后库已经被动过了。
func (d *DB) refuseIfTooNew(ctx context.Context) error {
	has, err := d.HasTable(ctx, "dw05_schema_version")
	if err != nil {
		return err
	}
	if !has {
		return nil
	}
	row, err := d.QueryRow(ctx, `SELECT version FROM dw05_schema_version WHERE id = 1`)
	if err != nil {
		return err
	}
	var current int
	if err := row.Scan(&current); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	}
	if current > SchemaVersion {
		return fmt.Errorf(
			"%w: 库里的结构版本是 %d，本版只支持到 %d——"+
				"这是一个更新的库，请用对应版本打开，不要降级",
			ErrSchemaTooNew, current, SchemaVersion)
	}
	return nil
}

// HasTable 报某张表在本库里存不存在。判据「Hub 不持有路由规则」靠它取读数。
func (d *DB) HasTable(ctx context.Context, name string) (bool, error) {
	d.plainQ.Add(1)
	row, err := d.pool.QueryRow(ctx, d.acc,
		`SELECT count(*) FROM sqlite_master WHERE type='table' AND name=?`, name)
	if err != nil {
		return false, err
	}
	var n int
	if err := row.Scan(&n); err != nil {
		return false, err
	}
	return n > 0, nil
}
