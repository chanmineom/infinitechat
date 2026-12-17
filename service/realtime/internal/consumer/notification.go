package consumer

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/chanmineom/infinitechat/common/constants"
	"github.com/chanmineom/infinitechat/service/realtime/internal/svc"
	"github.com/zeromicro/go-zero/core/logx"
)

// Notification 负责分发系统通知；当用户离线时将其持久化。
type Notification struct {
	svcCtx *svc.ServiceContext
}

// NewNotification 返回一个通知消费者。
func NewNotification(svcCtx *svc.ServiceContext) *Notification {
	return &Notification{
		svcCtx: svcCtx,
	}
}

type notificationEnvelope struct {
	MessageId  string `json:"messageId"`
	ReceiverId int64  `json:"receiverId"`
	Type       int    `json:"type"`
}

// Consume 处理一条 Kafka 通知。
func (c *Notification) Consume(ctx context.Context, key, value string) error {
	var envelope notificationEnvelope
	if err := json.Unmarshal([]byte(value), &envelope); err != nil {
		logx.WithContext(ctx).Errorf("realtime: parse notification: %v", err)
		return nil
	}

	receiverId := strconv.FormatInt(envelope.ReceiverId, 10)
	if c.svcCtx.ChannelManager.Send(receiverId, []byte(value)) {
		return nil
	}

	// 用户可能连接在另一个节点上，由该节点负责投递。
	online, _ := c.svcCtx.Redis.Hexists(constants.RedisWsServerUri, receiverId)
	if online {
		return nil
	}

	if c.svcCtx.NotificationStorePusher == nil {
		logx.WithContext(ctx).Errorf("realtime: offline notification dropped, messageId=%s", envelope.MessageId)
		return nil
	}
	if err := c.svcCtx.NotificationStorePusher.Push(ctx, value); err != nil {
		logx.WithContext(ctx).Errorf("realtime: persist offline notification: %v", err)
	}
	return nil
}
