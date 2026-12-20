package consumer

import (
	"context"
	"encoding/json"
	"time"

	"github.com/chanmineom/infinitechat/common/idgen"
	"github.com/chanmineom/infinitechat/common/mysqlx"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/offline/model/system_notification"
	"github.com/zeromicro/go-zero/core/logx"
)

// notificationEvent 只取落库需要的字段，完整内容原样存入 content。
type notificationEvent struct {
	MessageId  string `json:"messageId"`
	ReceiverId int64  `json:"receiverId"`
	Type       int64  `json:"type"`
}

// NotificationConsumer 消费 store-notification-topic，把离线通知写入数据库。
// message_id 上有唯一索引，重复投递按重复消费处理。
type NotificationConsumer struct {
	svcCtx *svc.ServiceContext
}

// NewNotificationConsumer 创建通知落库消费者。
func NewNotificationConsumer(svcCtx *svc.ServiceContext) *NotificationConsumer {
	return &NotificationConsumer{
		svcCtx: svcCtx,
	}
}

func (c *NotificationConsumer) Consume(ctx context.Context, key, value string) error {
	var event notificationEvent
	if err := json.Unmarshal([]byte(value), &event); err != nil {
		logx.WithContext(ctx).Errorf("offline: 解析通知失败: %v", err)
		return nil
	}

	now := time.Now()
	row := &system_notification.SystemNotification{
		Id:          idgen.Next(),
		MessageId:   event.MessageId,
		ReceiverId:  event.ReceiverId,
		Type:        event.Type,
		Content:     value,
		IsRead:      0,
		CreatedTime: now,
		UpdatedTime: now,
	}

	if _, err := c.svcCtx.SystemNotificationModel.Insert(ctx, row); err != nil {
		if mysqlx.IsDuplicateKey(err) {
			return nil
		}
		logx.WithContext(ctx).Errorf("offline: 通知落库失败, messageId=%s: %v", event.MessageId, err)
		return err
	}
	return nil
}
