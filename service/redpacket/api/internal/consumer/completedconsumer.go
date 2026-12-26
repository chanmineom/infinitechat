package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/pkg/redpacket"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/svc"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// completedEvent 是红包领完事件。
type completedEvent struct {
	RedPacketId int64 `json:"redPacketId"`
}

// CompletedConsumer 消费领完事件：把红包置为已领完并清理 Redis 缓存。
type CompletedConsumer struct {
	svcCtx *svc.ServiceContext
}

// NewCompletedConsumer 创建领完事件消费者。
func NewCompletedConsumer(svcCtx *svc.ServiceContext) *CompletedConsumer {
	return &CompletedConsumer{
		svcCtx: svcCtx,
	}
}

func (c *CompletedConsumer) Consume(ctx context.Context, key, value string) error {
	var event completedEvent
	if err := json.Unmarshal([]byte(value), &event); err != nil {
		logx.WithContext(ctx).Errorf("redpacket: failed to parse completed event: %v", err)
		return nil
	}

	rp, err := c.svcCtx.RedPacketModel.FindOne(ctx, event.RedPacketId)
	if err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return nil
		}
		return err
	}

	rp.Status = constants.StatusCompleted
	rp.UpdatedTime = time.Now()
	if err := c.svcCtx.RedPacketModel.Update(ctx, rp); err != nil {
		return err
	}
	redpacket.CleanCache(c.svcCtx, event.RedPacketId)
	return nil
}
