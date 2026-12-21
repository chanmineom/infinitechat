package user_balance

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/chanmineom/infinitechat/common/txctx"
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ UserBalanceModel = (*customUserBalanceModel)(nil)

type (
	// UserBalanceModel is an interface to be customized, add more methods here,
	// and implement the added methods in customUserBalanceModel.
	UserBalanceModel interface {
		userBalanceModel
		InsertTx(ctx context.Context, data *UserBalance) (sql.Result, error)
		AddBalance(ctx context.Context, userId, amount int64) error
		DeductBalance(ctx context.Context, userId, amount int64) (int64, error)
	}

	customUserBalanceModel struct {
		*defaultUserBalanceModel
	}
)

// NewUserBalanceModel returns a model for the database table.
func NewUserBalanceModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) UserBalanceModel {
	return &customUserBalanceModel{
		defaultUserBalanceModel: newUserBalanceModel(conn, c, opts...),
	}
}

// 如果 ctx 中有事务 session 则走事务连接，否则走原来的 CachedConn
func (m *customUserBalanceModel) InsertTx(ctx context.Context, data *UserBalance) (sql.Result, error) {
	if session := txctx.Session(ctx); session != nil {
		query := fmt.Sprintf("insert into %s (%s) values (?, ?, ?, ?)", m.table, userBalanceRowsExpectAutoSet)
		return session.ExecCtx(ctx, query, data.UserId, data.Balance, data.CreatedTime, data.UpdatedTime)
	}
	return m.Insert(ctx, data)
}

// 增加余额
func (m *customUserBalanceModel) AddBalance(ctx context.Context, userId, amount int64) error {
	query := fmt.Sprintf(
		"UPDATE %s SET `balance` = `balance` + ?, `updated_time` = NOW() WHERE `user_id` = ?",
		m.table,
	)
	if session := txctx.Session(ctx); session != nil {
		_, err := session.ExecCtx(ctx, query, amount, userId)
		return err
	}
	key := fmt.Sprintf("%s%v", cacheUserBalanceUserIdPrefix, userId)
	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		return conn.ExecCtx(ctx, query, amount, userId)
	}, key)
	return err
}

// 扣减余额，返回受影响行数（0 表示余额不足）
func (m *customUserBalanceModel) DeductBalance(ctx context.Context, userId, amount int64) (int64, error) {
	query := fmt.Sprintf("UPDATE %s SET `balance` = `balance` - ?, `updated_time` = NOW() WHERE `user_id` = ? AND `balance` >= ?", m.table)
	if session := txctx.Session(ctx); session != nil {
		result, err := session.ExecCtx(ctx, query, amount, userId, amount)
		if err != nil {
			return 0, err
		}
		return result.RowsAffected()
	}
	// 非事务时需要清除缓存
	key := fmt.Sprintf("%s%v", cacheUserBalanceUserIdPrefix, userId)
	result, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		return conn.ExecCtx(ctx, query, amount, userId, amount)
	}, key)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
