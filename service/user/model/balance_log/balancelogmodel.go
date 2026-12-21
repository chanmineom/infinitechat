package balance_log

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/chanmineom/infinitechat/common/txctx"
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ BalanceLogModel = (*customBalanceLogModel)(nil)

type (
	// BalanceLogModel is an interface to be customized, add more methods here,
	// and implement the added methods in customBalanceLogModel.
	BalanceLogModel interface {
		balanceLogModel
		InsertTx(ctx context.Context, data *BalanceLog) (sql.Result, error)
		CountByUserId(ctx context.Context, userId int64) (int64, error)
		FindPageByUserId(ctx context.Context, userId int64, pageNum, pageSize int) ([]*BalanceLog, error)
	}

	customBalanceLogModel struct {
		*defaultBalanceLogModel
	}
)

// NewBalanceLogModel returns a model for the database table.
func NewBalanceLogModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) BalanceLogModel {
	return &customBalanceLogModel{
		defaultBalanceLogModel: newBalanceLogModel(conn, c, opts...),
	}
}

// InsertTx 如果 ctx 中有事务 session 则走事务连接，否则走原来的 CachedConn
func (m *customBalanceLogModel) InsertTx(ctx context.Context, data *BalanceLog) (sql.Result, error) {
	if session := txctx.Session(ctx); session != nil {
		query := fmt.Sprintf("insert into %s (%s) values (?, ?, ?, ?, ?, ?, ?)", m.table, balanceLogRowsExpectAutoSet)
		return session.ExecCtx(ctx, query, data.BalanceLogId, data.UserId, data.Amount, data.Type, data.RelatedId, data.CreatedTime, data.UpdatedTime)
	}
	return m.Insert(ctx, data)
}

// CountByUserId 统计总数，用于分页计算
func (m *customBalanceLogModel) CountByUserId(ctx context.Context, userId int64) (int64, error) {
	query := fmt.Sprintf("select count(*) from %s where `user_id` = ?", m.table)
	var count int64
	err := m.CachedConn.QueryRowNoCacheCtx(ctx, &count, query, userId)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (m *customBalanceLogModel) FindPageByUserId(ctx context.Context, userId int64, pageNum, pageSize int) ([]*BalanceLog, error) {
	offset := (pageNum - 1) * pageSize
	query := fmt.Sprintf("select %s from %s where `user_id` = ? order by `created_time` desc limit ?, ?", balanceLogRows, m.table)

	var res []*BalanceLog
	err := m.CachedConn.QueryRowsNoCacheCtx(ctx, &res, query, userId, offset, pageSize)
	if err != nil {
		return nil, err
	}
	return res, nil
}
