package svc

import (
	"github.com/chanmineom/infinitechat/service/user/model/friend"
	"github.com/chanmineom/infinitechat/service/user/model/user"
	"github.com/chanmineom/infinitechat/service/user/model/user_session"
	"github.com/chanmineom/infinitechat/service/user/rpc/internal/config"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config config.Config

	UserModel        user.UserModel
	UserSessionModel user_session.UserSessionModel
	FriendModel      friend.FriendModel
	Redis            *redis.Redis
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.DataSource)
	return &ServiceContext{
		Config:           c,
		UserModel:        user.NewUserModel(conn, c.Cache),
		UserSessionModel: user_session.NewUserSessionModel(conn, c.Cache),
		FriendModel:      friend.NewFriendModel(conn, c.Cache),
		Redis:            redis.MustNewRedis(c.UserRedis),
	}
}
