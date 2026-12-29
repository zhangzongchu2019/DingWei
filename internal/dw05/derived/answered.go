// Package derived 放**派生视图**。目前只有一个：answered。
package derived

import (
	"context"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/store"
)

// View 是派生视图的读面。
type View struct{ db *store.DB }

// New 包一个库句柄。
func New(db *store.DB) *View { return &View{db: db} }

// Answered 现算「有没有一条回信引用了这条消息」。
//
// 它不读任何状态列，也不写任何东西——派生视图就该是只读的。
func (v *View) Answered(ctx context.Context, msgID string) (bool, error) {
	row, err := v.db.QueryRow(ctx,
		`SELECT count(*) FROM dw05_messages WHERE in_reply_to = ?`, msgID)
	if err != nil {
		return false, err
	}
	var n int
	if err := row.Scan(&n); err != nil {
		return false, err
	}
	return n > 0, nil
}

// Replies 列出引用了这条消息的回信消息 ID。
func (v *View) Replies(ctx context.Context, msgID string) ([]string, error) {
	rows, err := v.db.Query(ctx,
		`SELECT msg_id FROM dw05_messages WHERE in_reply_to = ? ORDER BY msg_id`, msgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
