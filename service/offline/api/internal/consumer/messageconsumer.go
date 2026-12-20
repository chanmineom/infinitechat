package consumer

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/chanmineom/infinitechat/common/mysqlx"
	"github.com/chanmineom/infinitechat/common/types"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/offline/model/message"
	"github.com/zeromicro/go-zero/core/logx"
)

// MessageConsumer 消费 store-topic，把聊天消息写入 message 表。
// message_id 是主键，重复投递会撞主键，因此按重复消费处理。
type MessageConsumer struct {
	svcCtx *svc.ServiceContext
}

// NewMessageConsumer 创建消息落库消费者。
func NewMessageConsumer(svcCtx *svc.ServiceContext) *MessageConsumer {
	return &MessageConsumer{
		svcCtx: svcCtx,
	}
}

func (c *MessageConsumer) Consume(ctx context.Context, key, value string) error {
	var req types.MessageRequest
	if err := json.Unmarshal([]byte(value), &req); err != nil {
		logx.WithContext(ctx).Errorf("offline: 解析消息失败: %v", err)
		return nil
	}

	err := c.save(ctx, &req)
	if err == nil || mysqlx.IsDuplicateKey(err) {
		return nil
	}
	logx.WithContext(ctx).Errorf("offline: 消息落库失败, messageId=%d: %v", req.MessageId, err)
	return err
}

func (c *MessageConsumer) save(ctx context.Context, req *types.MessageRequest) error {
	now := time.Now()
	row := &message.Message{
		MessageId:   req.MessageId,
		SenderId:    req.SenderId,
		SessionId:   req.SessionId,
		Type:        int64(req.Type),
		SessionType: int64(req.SessionType),
		CreatedTime: now,
		UpdatedTime: now,
	}
	if req.CreatedTime != nil {
		row.CreatedTime = *req.CreatedTime
	}

	if req.Body != nil {
		if req.Type == types.MessageTypeRedPacket {
			encoded, err := json.Marshal(req.Body)
			if err != nil {
				return err
			}
			row.Content = string(encoded)
		} else {
			row.Content = req.Body.Content
		}
		if req.Body.ReplyId != nil {
			row.ReplyId = sql.NullInt64{
				Int64: *req.Body.ReplyId,
				Valid: true,
			}
		}
	}

	_, err := c.svcCtx.MessageModel.Insert(ctx, row)
	return err
}
