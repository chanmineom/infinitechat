// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package systemnotification

import (
	"context"
	"errors"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/types"
	"github.com/chanmineom/infinitechat/service/offline/model/system_notification"

	"github.com/zeromicro/go-zero/core/logx"
)

type MarkAsReadLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewMarkAsReadLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MarkAsReadLogic {
	return &MarkAsReadLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *MarkAsReadLogic) MarkAsRead(req *types.MarkAsReadReq) (resp bool, err error) {
	if req.UserId <= 0 {
		return false, errorx.WithMsg(errorx.ErrParams, "用户ID无效")
	}
	if req.NotificationId <= 0 {
		return false, errorx.WithMsg(errorx.ErrParams, "通知ID无效")
	}

	notification, err := l.svcCtx.SystemNotificationModel.FindOne(l.ctx, req.NotificationId)
	if err != nil {
		if errors.Is(err, system_notification.ErrNotFound) {
			return false, errorx.ErrNotFound
		}
		return false, errorx.WithCause(errorx.ErrSystem, err)
	}
	if notification.ReceiverId != req.UserId {
		return false, errorx.ErrNoAuth
	}
	if notification.IsRead == 1 {
		return true, nil
	}

	affected, err := l.svcCtx.SystemNotificationModel.MarkAsRead(l.ctx, req.UserId, req.NotificationId)
	if err != nil {
		return false, errorx.WithCause(errorx.ErrSystem, err)
	}

	return affected > 0, nil
}
