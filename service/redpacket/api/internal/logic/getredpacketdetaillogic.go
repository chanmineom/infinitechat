// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/pkg/money"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/pkg/redpacket"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetRedPacketDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetRedPacketDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRedPacketDetailLogic {
	return &GetRedPacketDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetRedPacketDetailLogic) GetRedPacketDetail(req *types.GetRedPacketDetailReq) (*types.GetRedPacketDetailResp, error) {
	rp, err := l.svcCtx.RedPacketModel.FindOne(l.ctx, req.RedPacketId)
	if err != nil {
		return nil, errorx.WithMsg(errorx.ErrNotFound, "红包不存在")
	}

	sessionType := 0
	if rp.SessionType.Valid {
		sessionType = int(rp.SessionType.Int64)
	}

	resp := &types.GetRedPacketDetailResp{
		RedPacketId:          rp.RedPacketId,
		SenderId:             rp.SenderId,
		SessionId:            rp.SessionId,
		SessionType:          sessionType,
		RedPacketWrapperText: rp.RedPacketWrapperText,
		RedPacketType:        int(rp.RedPacketType),
		TotalAmount:          money.FenToYuan(rp.TotalAmount),
		TotalCount:           int(rp.TotalCount),
		Status:               int(rp.Status),
		CreatedTime:          rp.CreatedTime.Format("2006-01-02 15:04:05"),
	}

	pageRecords, err := l.svcCtx.RedPacketReceiveModel.FindPageByRedPacketId(l.ctx, req.RedPacketId, req.PageNum, req.PageSize)
	if err != nil {
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}
	allRecords, err := l.svcCtx.RedPacketReceiveModel.FindByRedPacketId(l.ctx, req.RedPacketId)
	if err != nil {
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}

	resp.ReceivedCount = len(allRecords)
	var receivedFen int64
	for _, record := range allRecords {
		receivedFen += record.Amount
	}
	resp.ReceivedAmount = money.FenToYuan(receivedFen)

	userIDs := []int64{rp.SenderId}
	for _, record := range pageRecords {
		userIDs = append(userIDs, record.ReceiverId)
	}
	users := redpacket.BatchUserInfos(l.ctx, l.svcCtx, userIDs)

	if info, ok := users[rp.SenderId]; ok {
		resp.SenderNickname = info.Nickname
		resp.SenderAvatar = info.Avatar
	}

	items := make([]types.RedPacketReceiveItem, 0, len(pageRecords))
	for _, record := range pageRecords {
		item := types.RedPacketReceiveItem{
			ReceiverId: record.ReceiverId,
			Amount:     money.FenToYuan(record.Amount),
			ReceivedAt: record.ReceivedAt.Format("2006-01-02 15:04:05"),
		}
		if info, ok := users[record.ReceiverId]; ok {
			item.ReceiverNickname = info.Nickname
			item.ReceiverAvatar = info.Avatar
		}
		items = append(items, item)
	}
	resp.ReceiveRecords = items
	return resp, nil
}
