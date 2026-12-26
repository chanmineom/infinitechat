package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/chanmineom/infinitechat/common/idgen"
	"github.com/chanmineom/infinitechat/common/mysqlx"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/pkg/redpacket"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/redpacket/model/red_packet_receive"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// receiveEvent 是领取成功事件。
type receiveEvent struct {
	UserId         int64 `json:"userId"`
	RedPacketId    int64 `json:"redPacketId"`
	ReceivedAmount int64 `json:"receivedAmount"`
	ReceiveTime    int64 `json:"receiveTime"`
}

// ReceiveConsumer 消费领取事件：落库领取记录并给领取者加余额。
// (red_packet_id, receiver_id) 上有唯一索引，重复投递按已处理成功返回。
type ReceiveConsumer struct {
	svcCtx *svc.ServiceContext
}

// NewReceiveConsumer 创建领取事件消费者。
func NewReceiveConsumer(svcCtx *svc.ServiceContext) *ReceiveConsumer {
	return &ReceiveConsumer{
		svcCtx: svcCtx,
	}
}

func (c *ReceiveConsumer) Consume(ctx context.Context, key, value string) error {
	var event receiveEvent
	if err := json.Unmarshal([]byte(value), &event); err != nil {
		logx.WithContext(ctx).Errorf("redpacket: failed to parse receive event: %v", err)
		return nil
	}

	_, err := c.svcCtx.RedPacketReceiveModel.FindOneByRedPacketIdReceiverId(ctx, event.RedPacketId, event.UserId)
	if err == nil {
		return nil
	}
	if !errors.Is(err, sqlx.ErrNotFound) {
		return err
	}

	now := time.Now()
	if _, err := c.svcCtx.RedPacketReceiveModel.Insert(ctx, &red_packet_receive.RedPacketReceive{
		RedPacketReceiveId: idgen.Next(),
		RedPacketId: event.RedPacketId,
		ReceiverId: event.UserId,
		Amount: event.ReceivedAmount,
		ReceivedAt: time.UnixMilli(event.ReceiveTime),
		CreatedTime: now,
		UpdatedTime: now,
	}); err != nil {
		if mysqlx.IsDuplicateKey(err) {
			return nil
		}
		return err
	}

	// 领取记录已落库，这里失败不能再重试，否则重试会在上面的查重处直接返回，反而丢余额。
	if err := redpacket.AddBalance(ctx, c.svcCtx, event.UserId, event.ReceivedAmount); err != nil {
		logx.WithContext(ctx).Errorf("redpacket: add balance failed, userId=%d, redPacketId=%d: %v",
			event.UserId, event.RedPacketId, err)
	}
	redpacket.InsertBalanceLog(ctx, c.svcCtx, event.UserId, event.ReceivedAmount, constants.BalanceLogTypeReceive, event.RedPacketId)
	return nil
}