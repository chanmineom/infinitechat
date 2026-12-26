// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"
	"time"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/pkg/money"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/pkg/redpacket"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ReceiveRedPacketLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewReceiveRedPacketLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReceiveRedPacketLogic {
	return &ReceiveRedPacketLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ReceiveRedPacketLogic) ReceiveRedPacket(req *types.RedPacketReceiveReq) (*types.RedPacketReceiveResp, error) {
	code, completed, err := redpacket.ExecuteReceive(l.ctx, l.svcCtx, req.RedPacketId, req.UserId)
	if err != nil {
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}

	resp := &types.RedPacketReceiveResp{}
	switch code {
	case constants.AlreadyReceived:
		return &types.RedPacketReceiveResp{
			Status:  constants.StatusNotCompleted,
			Message: "您已经领取过该红包了",
			Amount:  redpacket.ReceivedAmount(l.svcCtx, req.RedPacketId, req.UserId),
		}, nil

	case constants.EmptyPool:
		rp, err := l.svcCtx.RedPacketModel.FindOne(l.ctx, req.RedPacketId)
		if err != nil {
			resp.Status = constants.StatusNotExist
			resp.Message = "红包不存在"
			return resp, nil
		}
		resp.Status = int(rp.Status)
		switch rp.Status {
		case constants.StatusCompleted:
			resp.Message = "红包已被领完"
		case constants.StatusExpired:
			resp.Message = "红包已过期"
		default:
			resp.Message = "红包暂时无法领取"
		}
		return resp, nil
	}

	resp.Status = constants.StatusNotCompleted
	resp.Amount = money.FenToYuan(code)
	resp.Message = "恭喜您，领取成功"

	if l.svcCtx.Kafka != nil {
		_ = l.svcCtx.Kafka.Push(l.ctx, constants.TopicRedpacketReceive, map[string]any{
			"userId":         req.UserId,
			"redPacketId":    req.RedPacketId,
			"receivedAmount": code,
			"receiveTime":    time.Now().UnixMilli(),
		})
		if constants.IsCompleted(completed) {
			resp.Status = constants.StatusCompleted
			_ = l.svcCtx.Kafka.Push(l.ctx, constants.TopicRedpacketCompleted, map[string]any{
				"redPacketId": req.RedPacketId,
			})
		}
	}

	return resp, nil
}
