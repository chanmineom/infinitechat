// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package systemnotification

import (
	"context"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type MarkAllAsReadLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewMarkAllAsReadLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MarkAllAsReadLogic {
	return &MarkAllAsReadLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *MarkAllAsReadLogic) MarkAllAsRead(req *types.MarkAllAsReadReq) (resp int32, err error) {
	if req.UserId <= 0 {
		return 0, errorx.WithMsg(errorx.ErrParams, "用户ID无效")
	}
	affected, err := l.svcCtx.SystemNotificationModel.MarkAllAsRead(l.ctx, req.UserId)
	if err != nil {
		return 0, errorx.WithCause(errorx.ErrSystem, err)
	}
	return int32(affected), nil
}
