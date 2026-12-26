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
		DeleteByUserIdSessionId(ctx context.Context, userId int64, sessionId int64) error
		DeleteByUserIdSessionIdTx(ctx context.Context, userId int64, sessionId int64) error
		FindMemberIdsBySessionId(ctx context.Context, sessionId int64) ([]int64, error)
		UpdateRoleByUserIdSessionId(ctx context.Context, userId int64, sessionId int64, role int64) error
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

func (m *customUserSessionModel) DeleteByUserIdSessionId(ctx context.Context, userId int64, sessionId int64) error {
	userSessionKey := fmt.Sprintf("%s%v:%v", cacheUserSessionUserIdSessionIdPrefix, userId, sessionId)
	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := fmt.Sprintf("delete from %s where `user_id` = ? and `session_id` = ?", m.table)
		return conn.ExecCtx(ctx, query, userId, sessionId)
	}, userSessionKey)
	return err
}

// DeleteTx 如果 ctx 中有事务 session 则走事务连接，否则走原来的 CachedConn
func (m *customUserSessionModel) DeleteByUserIdSessionIdTx(ctx context.Context, userId int64, sessionId int64) error {
	if session := txctx.Session(ctx); session != nil {
		query := fmt.Sprintf("delete from %s where `user_id` = ? and `session_id` = ?", m.table)
		_, err := session.ExecCtx(ctx, query, userId, sessionId)
		return err
	}
	return m.DeleteByUserIdSessionId(ctx, userId, sessionId)
}

func (m *customUserSessionModel) UpdateRoleByUserIdSessionId(ctx context.Context, userId int64, sessionId int64, role int64) error {
	userSessionKey := fmt.Sprintf("%s%v:%v", cacheUserSessionUserIdSessionIdPrefix, userId, sessionId)
	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := fmt.Sprintf("update %s set `role` = ? where `user_id` = ? and `session_id` = ?", m.table)
		return conn.ExecCtx(ctx, query, role, userId, sessionId)
	}, userSessionKey)
	return err
}

func (m *customUserSessionModel) FindMemberIdsBySessionId(ctx context.Context, sessionId int64) ([]int64, error) {
	query := fmt.Sprintf("select `user_id` from %s where `session_id` = ? and `status` = 0", m.table)

	var members []struct {
		UserId int64 `db:"user_id"`
	}

	err := m.QueryRowsNoCacheCtx(ctx, &members, query, sessionId)
	if err != nil {
		return nil, err
	}

	userIds := make([]int64, 0, len(members))
	for _, m := range members {
		userIds = append(userIds, m.UserId)
	}

	return userIds, nil
}
