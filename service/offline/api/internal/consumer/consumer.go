package consumer

import (
	"github.com/chanmineom/infinitechat/common/constants"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/config"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/svc"
	"github.com/zeromicro/go-queue/kq"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/service"
)

// NewGroup 组装消息与通知两个落库消费组，交给 go-zero 的 ServiceGroup 统一启停。
// Kafka 未配置时返回空组。
func NewGroup(svcCtx *svc.ServiceContext, c config.Config) *service.ServiceGroup {
	group := service.NewServiceGroup()
	if len(c.Kafka.Brokers) == 0 {
		logx.Error("offline: Kafka 未配置，落库消费者不启动")
		return group
	}

	group.Add(kq.MustNewQueue(kq.KqConf{
		ServiceConf: c.ServiceConf,
		Brokers:     c.Kafka.Brokers,
		Group:       c.Kafka.MessageStoreGroup,
		Topic:       constants.KafkaTopicMessageStore,
		Offset:      "last",
		Consumers:   3,
		Processors:  3,
	}, NewMessageConsumer(svcCtx)))

	group.Add(kq.MustNewQueue(kq.KqConf{
		ServiceConf: c.ServiceConf,
		Brokers:     c.Kafka.Brokers,
		Group:       c.Kafka.NotificationStoreGroup,
		Topic:       constants.KafkaTopicNotificationStore,
		Offset:      "last",
		Consumers:   3,
		Processors:  3,
	}, NewNotificationConsumer(svcCtx)))

	return group
}
