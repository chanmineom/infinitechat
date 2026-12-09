package user_session

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/chanmineom/infinitechat/common/txctx"
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ UserSessionModel = (*customUserSessionModel)(nil)

type (
	// UserSessionModel is an interface to be customized, add more methods here,
	// and implement the added methods in customUserSessionModel.
	UserSessionModel interface {
		userSessionModel
		InsertTx(ctx context.Context, data *UserSession) (sql.Result, error)
	}

	customUserSessionModel struct {
		*defaultUserSessionModel
	}
)

// NewUserSessionModel returns a model for the database table.
func NewUserSessionModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) UserSessionModel {
	return &customUserSessionModel{
		defaultUserSessionModel: newUserSessionModel(conn, c, opts...),
	}
}

// InsertTx 如果 ctx 中有事务 session 则走事务连接，否则走原来的 CachedConn
func (m *customUserSessionModel) InsertTx(ctx context.Context, data *UserSession) (sql.Result, error) {
	if session := txctx.Session(ctx); session != nil {
		query := fmt.Sprintf("insert into %s (`user_id`,`session_id`,`role`,`status`) values (?, ?, ?, ?)", m.table)
		return session.ExecCtx(ctx, query, data.UserId, data.SessionId, data.Role, data.Status)
	}
	return m.Insert(ctx, data)
}
