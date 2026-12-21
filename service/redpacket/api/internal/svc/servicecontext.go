// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package svc

import (
	"github.com/chanmineom/infinitechat/common/kafka"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/config"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/redpacket/model/red_packet"
	"github.com/chanmineom/infinitechat/service/redpacket/model/red_packet_receive"
	"github.com/chanmineom/infinitechat/service/user/model/balance_log"
	"github.com/chanmineom/infinitechat/service/user/model/user_balance"
	"github.com/chanmineom/infinitechat/service/user/rpc/userrpc"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config config.Config

	Redis *redis.Redis
	DB    sqlx.SqlConn

	RedPacketModel        red_packet.RedPacketModel
	RedPacketReceiveModel red_packet_receive.RedPacketReceiveModel
	UserBalanceModel      user_balance.UserBalanceModel
	BalanaceLogMode       balance_log.BalanceLogModel

	UserRpc userrpc.UserRpc
	Kafka   *kafka.PusherManager
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.DataSource)
	rdb := redis.MustNewRedis(c.Redis)

	var pusher *kafka.PusherManager
	if len(c.Kafka.Brokers) > 0 {
		pusher = kafka.NewPusherManager(c.Kafka.Brokers, constants.AllKafkaTopics())
	}

	return &ServiceContext{
		Config: c,
		Redis:  rdb,
		DB:     conn,

		RedPacketModel:        red_packet.NewRedPacketModel(conn, c.Cache),
		RedPacketReceiveModel: red_packet_receive.NewRedPacketReceiveModel(conn, c.Cache),
		UserBalanceModel:      user_balance.NewUserBalanceModel(conn, c.Cache),
		BalanaceLogMode:       balance_log.NewBalanceLogModel(conn, c.Cache),

		UserRpc: userrpc.NewUserRpc(zrpc.MustNewClient(c.UserRpc)),
		Kafka:   pusher,
	}
}
