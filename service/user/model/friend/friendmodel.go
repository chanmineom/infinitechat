package friend

import (
	"context"
	"database/sql"
	"errors"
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
		InsertTx(ctx context.Context, data *Friend) (sql.Result, error)
		FindListByUserId(ctx context.Context, userId int64) ([]*Friend, error)
		DeleteByBothDirectionsTx(ctx context.Context, userId, friendId int64) error
		DeleteByBothDirections(ctx context.Context, userId, friendId int64) error
		UpdateStatusByUserIdFriendId(ctx context.Context, userId, friendId, status int64) error
		FindOneByUserIdFriendIdNoCache(ctx context.Context, userId int64, friendId int64) (*Friend, error)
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

// 如果 ctx 中有事务 session 则走事务连接，否则走原来的 CachedConn
func (m *customFriendModel) InsertTx(ctx context.Context, data *Friend) (sql.Result, error) {
	if session := txctx.Session(ctx); session != nil {
		query := fmt.Sprintf("insert into %s (%s) values (?, ?, ?, ?, ?)", m.table, friendRowsExpectAutoSet)
		return session.ExecCtx(ctx, query, data.UserId, data.FriendId, data.Status, data.CreatedTime, data.UpdatedTime)
	}
	return m.Insert(ctx, data)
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

// 双向删除好友关系
func (m *customFriendModel) DeleteByBothDirectionsTx(ctx context.Context, userId, friendId int64) error {
	if session := txctx.Session(ctx); session != nil {
		query := fmt.Sprintf("delete from %s where (`user_id` = ? and `friend_id` = ?) or (`user_id` = ? and `friend_id` = ?)", m.table)
		_, err := session.ExecCtx(ctx, query, userId, friendId, friendId, userId)
		return err
	}
	return m.DeleteByBothDirections(ctx, userId, friendId)
}

// 双向删除好友关系(非事务)
func (m *customFriendModel) DeleteByBothDirections(ctx context.Context, userId, friendId int64) error {
	key1 := fmt.Sprintf("%s%v:%v", cacheFriendUserIdFriendIdPrefix, userId, friendId)
	key2 := fmt.Sprintf("%s%v:%v", cacheFriendUserIdFriendIdPrefix, friendId, userId)
	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := fmt.Sprintf("delete from %s where (`user_id` = ? and `friend_id` = ?) or (`user_id` = ? and `friend_id` = ?)", m.table)
		return conn.ExecCtx(ctx, query, userId, friendId, friendId, userId)
	}, key1, key2)
	return err
}

// 按 userId+friendId 更新好友状态
func (m *customFriendModel) UpdateStatusByUserIdFriendId(ctx context.Context, userId, friendId, status int64) error {
	friendUserIdFriendIdKey := fmt.Sprintf("%s%v:%v", cacheFriendUserIdFriendIdPrefix, userId, friendId)
	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := fmt.Sprintf("update %s set `status` = ?, `updated_time` = now() where `user_id` = ? and `friend_id` = ?", m.table)
		return conn.ExecCtx(ctx, query, status, userId, friendId)
	}, friendUserIdFriendIdKey)
	return err
}

// FindOneByUserIdFriendIdNoCache 直接查库，绕过缓存（用于刚写入好友关系后的立即校验）。
func (m *customFriendModel) FindOneByUserIdFriendIdNoCache(ctx context.Context, userId int64, friendId int64) (*Friend, error) {
	var resp Friend
	query := fmt.Sprintf("select %s from %s where `user_id` = ? and `friend_id` = ? limit 1", friendRows, m.table)
	if err := m.QueryRowNoCacheCtx(ctx, &resp, query, userId, friendId); err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &resp, nil
}
