// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package svc

import (
	"time"

	"github.com/chanmineom/infinitechat/common/kafka"
	"github.com/chanmineom/infinitechat/common/wslocator"
	"github.com/chanmineom/infinitechat/service/user/api/internal/config"
	userconst "github.com/chanmineom/infinitechat/service/user/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/mailer"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/notify"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/storage"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/token"
	"github.com/chanmineom/infinitechat/service/user/model/apply_friend"
	"github.com/chanmineom/infinitechat/service/user/model/balance_log"
	"github.com/chanmineom/infinitechat/service/user/model/friend"
	"github.com/chanmineom/infinitechat/service/user/model/session"
	"github.com/chanmineom/infinitechat/service/user/model/user"
	"github.com/chanmineom/infinitechat/service/user/model/user_balance"
	"github.com/chanmineom/infinitechat/service/user/model/user_session"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config config.Config

	DB    sqlx.SqlConn
	Redis *redis.Redis

	UserModel        user.UserModel
	UserBalanceModel user_balance.UserBalanceModel
	BalanceLogModel  balance_log.BalanceLogModel
	FriendModel      friend.FriendModel
	ApplyFriendModel apply_friend.ApplyFriendModel
	SessionModel     session.SessionModel
	UserSessionModel user_session.UserSessionModel

	Tokens    *token.Manager
	Mailer    *mailer.Mailer
	Storage   *storage.Storage
	Notifier  *notify.Notifier
	WsLocator *wslocator.Locator
	Kafka     *kafka.PusherManager
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.DataSource)
	rdb := redis.MustNewRedis(c.Redis)

	userModel := user.NewUserModel(conn, c.Cache)
	userBalanceModel := user_balance.NewUserBalanceModel(conn, c.Cache)
	balanceLogModel := balance_log.NewBalanceLogModel(conn, c.Cache)
	friendModel := friend.NewFriendModel(conn, c.Cache)
	applyFriendModel := apply_friend.NewApplyFriendModel(conn, c.Cache)
	sessionModel := session.NewSessionModel(conn, c.Cache)
	userSessionModel := user_session.NewUserSessionModel(conn, c.Cache)

	accessTTL := time.Duration(c.Auth.AccessExpire) * time.Second
	if accessTTL <= 0 {
		accessTTL = 30 * time.Minute
	}

	mailer := mailer.New(mailer.Config{
		Host:     c.Mail.Host,
		Port:     c.Mail.Port,
		Username: c.Mail.Username,
		Password: c.Mail.Password,
		FromName: c.Mail.FromName,
		Subject:  c.Mail.Subject,
	})

	var pusher *kafka.PusherManager
	if len(c.Kafka.Brokers) > 0 {
		pusher = kafka.NewPusherManager(c.Kafka.Brokers, userconst.AllKafkaTopics())
	}

	var store *storage.Storage
	if c.Minio.URL != "" {
		s, err := storage.New(c.Minio.URL, c.Minio.AccessKey, c.Minio.SecretKey, c.Minio.Bucket)
		if err != nil {
			logx.Errorf("init minio: %v", err)
		}
		store = s
	}

	locator, err := wslocator.New(c.Etcd.Endpoints, c.Etcd.Prefix, "/ws/chat")
	if err != nil {
		logx.Errorf("init ws locator: %v", err)
		locator, _ = wslocator.New(nil, "", "/ws/chat")
	}

	return &ServiceContext{
		Config:           c,
		DB:               conn,
		Redis:            rdb,
		UserModel:        userModel,
		UserBalanceModel: userBalanceModel,
		BalanceLogModel:  balanceLogModel,
		FriendModel:      friendModel,
		ApplyFriendModel: applyFriendModel,
		SessionModel:     sessionModel,
		UserSessionModel: userSessionModel,
		Tokens:           token.New(c.Auth.AccessSecret, accessTTL),
		Mailer:           mailer,
		Storage:          store,
		Notifier:         notify.New(pusher),
		WsLocator:        locator,
		Kafka:            pusher,
	}
}
