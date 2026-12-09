// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package contact

import (
	"context"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUnreadApplyCountLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUnreadApplyCountLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUnreadApplyCountLogic {
	return &GetUnreadApplyCountLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetUnreadApplyCountLogic) GetUnreadApplyCount(req *types.GetUnreadApplyCountReq) (resp *types.GetUnreadApplyCountResp, err error) {
	count, err := l.svcCtx.ApplyFriendModel.CountByReceiverAndStatus(l.ctx, req.UserId, constants.ApplicationUnread)
	if err != nil {
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}

	return &types.GetUnreadApplyCountResp{
		Count: count,
	}, nil
}
