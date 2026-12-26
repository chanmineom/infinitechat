package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/pkg/redpacket"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/svc"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// expirationEvent 是过期事件；兼容直接投递 redPacketId 字符串或 JSON。
type expirationEvent struct {
	RedPacketId int64 `json:"redPacketId"`
}

// ExpirationConsumer 消费过期事件：把剩余金额退回发送者并置为已过期。
type ExpirationConsumer struct {
	svcCtx *svc.ServiceContext
}

// NewExpirationConsumer 创建过期事件消费者。
func NewExpirationConsumer(svcCtx *svc.ServiceContext) *ExpirationConsumer {
	return &ExpirationConsumer{
		svcCtx: svcCtx,
	}
}

func (c *ExpirationConsumer) Consume(ctx context.Context, key, value string) error {
	redPacketID, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		var event expirationEvent
		if jsonErr := json.Unmarshal([]byte(value), &event); jsonErr != nil {
			logx.WithContext(ctx).Errorf("redpacket: failed to parse expiration event: %v", jsonErr)
			return nil
		}
		redPacketID = event.RedPacketId
	}

	rp, err := c.svcCtx.RedPacketModel.FindOne(ctx, redPacketID)
	if err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return nil
		}
		return err
	}
	if rp.Status != constants.StatusNotCompleted {
		return nil
	}

	remaining := redpacket.RemainAmount(ctx, c.svcCtx, redPacketID)
	if remaining > 0 {
		// 退款失败就返回错误让 kq 重试；此时红包状态还没改，RemainAmount 仍能读到剩余金额。
		if err := redpacket.AddBalance(ctx, c.svcCtx, rp.SenderId, remaining); err != nil {
			return err
		}
		redpacket.InsertBalanceLog(ctx, c.svcCtx, rp.SenderId, remaining, constants.BalanceLogTypeRefund, redPacketID)
	}

	rp.Status = constants.StatusExpired
	rp.UpdatedTime = time.Now()
	if err := c.svcCtx.RedPacketModel.Update(ctx, rp); err != nil {
		return err
	}
	redpacket.CleanCache(c.svcCtx, redPacketID)
	return nil
}
