package user

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"

	"github.com/chanmineom/infinitechat/common/txctx"
)

var _ UserModel = (*customUserModel)(nil)

type (
	// UserModel is an interface to be customized, add more methods here,
	// and implement the added methods in customUserModel.
	UserModel interface {
		userModel
		InsertTx(ctx context.Context, data *User) (sql.Result, error)
		UpdatePasswordByUserId(ctx context.Context, data *User) error
		UpdateAvatarByUserId(ctx context.Context, id int64, uri string) error
		UpdateProfileByUserId(ctx context.Context, id int64, nickname, description string, gender int64) error
	}

	customUserModel struct {
		*defaultUserModel
	}
)

// NewUserModel returns a model for the database table.
func NewUserModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) UserModel {
	return &customUserModel{
		defaultUserModel: newUserModel(conn, c, opts...),
	}
}

// InsertTx 如果 ctx 中有事务 session 则走事务连接，否则走原来的 CachedConn
func (m *customUserModel) InsertTx(ctx context.Context, data *User) (sql.Result, error) {
	if session := txctx.Session(ctx); session != nil {
		query := fmt.Sprintf("insert into %s (%s) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)", m.table, userRowsExpectAutoSet)
		return session.ExecCtx(ctx, query, data.UserId, data.Phone, data.Email, data.Password, data.Nickname, data.Avatar, data.Gender, data.Description, data.State, data.Role, data.CreatedTime, data.UpdatedTime, data.IsDelete)
	}
	return m.Insert(ctx, data)
}

func (m *customUserModel) UpdatePasswordByUserId(ctx context.Context, data *User) error {
	userEmailKey := cacheUserEmailPrefix + data.Email.String
	userPhoneKey := cacheUserPhonePrefix + data.Phone.String
	userUserIdKey := cacheUserUserIdPrefix + strconv.FormatInt(data.UserId, 10)
	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := "UPDATE `user` SET `password` = ? WHERE `user_id` = ?"
		return conn.ExecCtx(ctx, query, data.Password, data.UserId)
	}, userEmailKey, userPhoneKey, userUserIdKey)
	return err
}

func (m *customUserModel) UpdateAvatarByUserId(ctx context.Context, id int64, uri string) error {
	userIDKey := cacheUserUserIdPrefix + strconv.FormatInt(id, 10)
	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := "UPDATE `user` SET `avatar` = ? WHERE `user_id` = ?"
		return conn.ExecCtx(ctx, query, uri, id)
	}, userIDKey)
	return err
}

func (m *customUserModel) UpdateProfileByUserId(ctx context.Context, id int64, nickname, description string, gender int64) error {
	userIDKey := cacheUserUserIdPrefix + strconv.FormatInt(id, 10)
	desc := sql.NullString{String: description, Valid: description != ""}
	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := "UPDATE `user` SET `nickname` = ?, `description` = ?, `gender` = ? WHERE `user_id` = ?"
		return conn.ExecCtx(ctx, query, nickname, desc, gender, id)
	}, userIDKey)
	return err
}
