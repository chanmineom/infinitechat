package consumer

import (
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/config"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/svc"
	"github.com/zeromicro/go-queue/kq"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/service"
)

// NewGroup 组装领取、领完、过期三个消费组，交给 go-zero 的 ServiceGroup 统一启停。
// Kafka 未配置时返回空组。
func NewGroup(svcCtx *svc.ServiceContext, c config.Config) *service.ServiceGroup {
	group := service.NewServiceGroup()
	if len(c.Kafka.Brokers) == 0 {
		logx.Error("redpacket: kafka brokers not configured, consumers disabled")
		return group
	}

	group.Add(kq.MustNewQueue(kq.KqConf{
		ServiceConf: c.ServiceConf,
		Brokers:     c.Kafka.Brokers,
		Group:       "redpacket-receive-handler-group",
		Topic:       constants.TopicRedpacketReceive,
		Offset:      "last",
		Consumers:   3,
		Processors:  3,
	}, NewReceiveConsumer(svcCtx)))

	group.Add(kq.MustNewQueue(kq.KqConf{
		ServiceConf: c.ServiceConf,
		Brokers:     c.Kafka.Brokers,
		Group:       "redpacket-completed-handler-group",
		Topic:       constants.TopicRedpacketCompleted,
		Offset:      "last",
		Consumers:   3,
		Processors:  3,
	}, NewCompletedConsumer(svcCtx)))

	group.Add(kq.MustNewQueue(kq.KqConf{
		ServiceConf: c.ServiceConf,
		Brokers:     c.Kafka.Brokers,
		Group:       "expiration-task-executor-group",
		Topic:       constants.TopicRedpacketExpiration,
		Offset:      "last",
		Consumers:   3,
		Processors:  3,
	}, NewExpirationConsumer(svcCtx)))

	return group
}
