// Package dedup 管两件去重：入站签名的重放去重，和入队幂等键的构成。
//
// 🔴 判定输入清单（DW05-AD-002-S18 的五处之一）：本包的输入只有
// 「收件主体、消息 ID、设备、签名字节、服务端时刻」。调用方自填的那一块
// 文本不在其中，本包也不 import 它的类型——结构上就拿不到。
package dedup

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtime"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/store"
)

// EnqueueKeyFields 是入队幂等键的字段集，恰为三项、顺序固定。
//
// 🔴 **内容摘要不是键的组成部分**（DW05-AD-002-S08）。它只用于
// DW05-DL-003-S05 的「同键异内容」校验，MUST NOT 被混进键的比较里。
// 这个变量存在的理由就是让「字段集恰为三项」变成可被断言的读数，
// 而不是一句写在文档里的话。
var EnqueueKeyFields = [3]string{"recipient_principal", "msg_id", "device_id"}

// keySep 是键内分隔符。用 0x1f（单元分隔符）而不是冒号或竖线：
// 主体与消息 ID 里出现冒号是正常的，用可打印字符当分隔符会让
// ("a:b", "c") 与 ("a", "b:c") 算出同一个键。
const keySep = "\x1f"

// EnqueueKey 按固定字段集与固定规则算出入队幂等键。
//
// 规则写死在这里，供对照组的「组内自校验」按本组消息 ID 复算
// （DW05-AD-002-S07 两步法的第一步）。
func EnqueueKey(recipient, msgID, device string) string {
	h := sha256.New()
	h.Write([]byte(recipient))
	h.Write([]byte(keySep))
	h.Write([]byte(msgID))
	h.Write([]byte(keySep))
	h.Write([]byte(device))
	return "eq-" + hex.EncodeToString(h.Sum(nil))
}

// NormalizedMessageIDPlaceholder 是跨组比较第二步用的占位消息 ID。
//
// 两组本来就必须用不同的消息 ID（不共享幂等键空间），所以跨组 MUST NOT
// 直接比键的原值；把消息 ID 归一化成同一个占位值之后再逐位比，比的才是
// 「字段集与计算规则」而不是「消息 ID 恰好相同」。
const NormalizedMessageIDPlaceholder = "<normalized-msg-id>"

// NormalizedEnqueueKey 用占位消息 ID 算键，供跨组逐位比较。
func NormalizedEnqueueKey(recipient, device string) string {
	return EnqueueKey(recipient, NormalizedMessageIDPlaceholder, device)
}

// SignatureKey 由签名字节算出重放去重键。
//
// 只取签名本身：同一条已被受理的签名消息被原样重放，签名字节必然相同。
func SignatureKey(signature []byte) string {
	sum := sha256.Sum256(signature)
	return "sig-" + hex.EncodeToString(sum[:])
}

// ErrReplay 是「这条签名之前已经受理过」。
var ErrReplay = errors.New("dw05/dedup: 签名重放")

// Seen 报这条签名之前有没有出现过。**只读**。
//
// 🔴 它是一道**前置检查**，不是那道闸。闸在 MarkSeenTx：去重登记必须与受理、
// 待投件落在同一个原子提交里。单独先提交去重记录会留下一个窗口——
// 去重已登记而受理失败，这条消息此后既投不出去、也再投不进来。
//
// 记录在库里而不是内存里：只放内存等于 Hub 重启后重放一次就能过
// （DW05-AD-002-S05）。
func (s *Store) Seen(ctx context.Context, sigKey string) (bool, error) {
	row, err := s.db.QueryRow(ctx,
		`SELECT count(*) FROM dw05_signature_seen WHERE sig_key = ?`, sigKey)
	if err != nil {
		return false, err
	}
	var n int
	if err := row.Scan(&n); err != nil {
		return false, err
	}
	return n > 0, nil
}

// MarkSeenTx 在**调用方的事务里**登记一条签名。已存在即返回 ErrReplay。
//
// 这才是重放那道闸：它与受理、待投件同在一个提交里，要么一起成、要么一起不成。
func MarkSeenTx(ctx context.Context, tx store.Tx, sigKey string, nowMS int64) error {
	res, err := tx.Exec(ctx,
		`INSERT OR IGNORE INTO dw05_signature_seen(sig_key, first_seen_at_ms)
         VALUES (?, ?)`, sigKey, nowMS)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("%w: %s", ErrReplay, sigKey)
	}
	return nil
}

// MarkSeen 是 MarkSeenTx 的独立事务形态，只给「不需要与受理同提交」的
// 场景用（例如只验签不受理的探针）。
func (s *Store) MarkSeen(ctx context.Context, sigKey string, clk dwtime.Clock) error {
	return s.db.InTx(ctx, store.Normal, func(tx store.Tx) error {
		return MarkSeenTx(ctx, tx, sigKey, dwtime.Millis(clk.Now()))
	})
}

// FirstSeen 返回某条签名首次出现的服务端时刻（毫秒）。
func (s *Store) FirstSeen(ctx context.Context, sigKey string) (int64, error) {
	row, err := s.db.QueryRow(ctx,
		`SELECT first_seen_at_ms FROM dw05_signature_seen WHERE sig_key = ?`, sigKey)
	if err != nil {
		return 0, err
	}
	var ms int64
	if err := row.Scan(&ms); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, store.ErrNotFound
		}
		return 0, err
	}
	return ms, nil
}

// Store 是去重记录的落点。
type Store struct{ db *store.DB }

// New 包一个库句柄。
func New(db *store.DB) *Store { return &Store{db: db} }

// DecisionInputs 返回本处判定的输入清单，供 DW05-AD-002-S18 的自动检查比对。
func DecisionInputs() []string {
	return []string{
		EnqueueKeyFields[0], EnqueueKeyFields[1], EnqueueKeyFields[2],
		"signature_bytes", "server_now_ms",
	}
}

// KeyRule 返回键的计算规则的可读描述，供跨组比较第二步断言「规则相同」。
func KeyRule() string {
	return strings.Join([]string{
		"sha256",
		EnqueueKeyFields[0], EnqueueKeyFields[1], EnqueueKeyFields[2],
	}, "+")
}
