// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/pkg/money"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetRedPacketBasicInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetRedPacketBasicInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRedPacketBasicInfoLogic {
	return &GetRedPacketBasicInfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetRedPacketBasicInfoLogic) GetRedPacketBasicInfo(req *types.GetRedPacketBasicInfoReq) (resp *types.GetRedPacketBasicInfoResp, err error) {
	rp, err := l.svcCtx.RedPacketModel.FindOne(l.ctx, req.RedPacketId)
	if err != nil {
		return nil, errorx.WithMsg(errorx.ErrNotFound, "红包不存在")
	}

	records, err := l.svcCtx.RedPacketReceiveModel.FindByRedPacketId(l.ctx, req.RedPacketId)
	if err != nil {
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}
	var receivedFen int64
	for _, record := range records {
		receivedFen += record.Amount
	}

	return &types.GetRedPacketBasicInfoResp{
		RedPacketId:    rp.RedPacketId,
		RedPacketType:  int(rp.RedPacketType),
		TotalAmount:    money.FenToYuan(rp.TotalAmount),
		TotalCount:     int(rp.TotalCount),
		ReceivedCount:  len(records),
		ReceivedAmount: money.FenToYuan(receivedFen),
		Status:         int(rp.Status),
		CreatedTime:    rp.CreatedTime.Format("2006-01-02 15:04:05"),
	}, nil
}
