package apply_friend

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ ApplyFriendModel = (*customApplyFriendModel)(nil)

type (
	// ApplyFriendModel is an interface to be customized, add more methods here,
	// and implement the added methods in customApplyFriendModel.
	ApplyFriendModel interface {
		applyFriendModel
		FindPageByUserIdWithPagination(ctx context.Context, userId int64, pageNum, pageSize int32) ([]*ApplyFriend, int64, error)
	}

	customApplyFriendModel struct {
		*defaultApplyFriendModel
	}
)

// NewApplyFriendModel returns a model for the database table.
func NewApplyFriendModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) ApplyFriendModel {
	return &customApplyFriendModel{
		defaultApplyFriendModel: newApplyFriendModel(conn, c, opts...),
	}
}

// 分页查询与某用户相关的好友申请（发送或接收）
func (m *customApplyFriendModel) FindPageByUserIdWithPagination(ctx context.Context, userId int64, pageNum, pageSize int32) ([]*ApplyFriend, int64, error) {
	var total int64
	query := fmt.Sprintf("select count(*) from %s where `sender_id` = ? or `receiver_id` = ?", m.table)
	err := m.QueryRowNoCacheCtx(ctx, &total, query, userId, userId)
	if err != nil {
		return nil, 0, err
	}

	var res []*ApplyFriend
	offset := (pageNum - 1) * pageSize
	query = fmt.Sprintf("select %s from %s where `sender_id` = ? or `receiver_id` = ? order by `updated_time` desc limit ? offset ?", applyFriendRows, m.table)
	err = m.QueryRowsNoCacheCtx(ctx, &res, query, userId, userId, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}

	return res, total, nil
}
