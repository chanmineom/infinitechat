package friend

import (
	"context"
	"fmt"

	"github.com/chanmineom/infinitechat/common/txctx"
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ FriendModel = (*customFriendModel)(nil)

type (
	// FriendModel is an interface to be customized, add more methods here,
	// and implement the added methods in customFriendModel.
	FriendModel interface {
		friendModel
		FindListByUserId(ctx context.Context, userId int64) ([]*Friend, error)
	}

	customFriendModel struct {
		*defaultFriendModel
	}
)

// NewFriendModel returns a model for the database table.
func NewFriendModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) FriendModel {
	return &customFriendModel{
		defaultFriendModel: newFriendModel(conn, c, opts...),
	}
}

// 根据 userId 查询好友关系列表（不含已删除）
func (m *customFriendModel) FindListByUserId(ctx context.Context, userId int64) ([]*Friend, error) {
	var res []*Friend
	query := fmt.Sprintf("select %s from %s where `user_id` = ? and `status` != 2 order by `created_time` desc", friendRows, m.table)

	if session := txctx.Session(ctx); session != nil {
		err := session.QueryRowsCtx(ctx, &res, query, userId)
		return res, err
	}

	err := m.CachedConn.QueryRowsNoCacheCtx(ctx, &res, query, userId)
	return res, err
}
