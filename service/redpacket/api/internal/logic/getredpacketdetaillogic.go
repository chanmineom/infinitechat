// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"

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

func (l *GetRedPacketDetailLogic) GetRedPacketDetail(req *types.GetRedPacketDetailReq) (resp *types.GetRedPacketDetailResp, err error) {
	// todo: add your logic here and delete this line

	return
}
