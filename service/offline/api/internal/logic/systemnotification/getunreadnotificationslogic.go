// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package systemnotification

import (
	"context"

	"github.com/chanmineom/infinitechat/common/errorx"
	commontypes "github.com/chanmineom/infinitechat/common/types"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUnreadNotificationsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUnreadNotificationsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUnreadNotificationsLogic {
	return &GetUnreadNotificationsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetUnreadNotificationsLogic) GetUnreadNotifications(req *types.GetUnreadNotificationsReq) (resp *types.GetUnreadNotificationsResp, err error) {
	offset := int((req.PageNum - 1) * req.PageSize)

	notifications, err := l.svcCtx.SystemNotificationModel.FindUnreadByReceiverId(l.ctx, req.UserId, offset, int(req.PageSize))
	if err != nil {
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}
	total, err := l.svcCtx.SystemNotificationModel.CountUnreadByReceiverId(l.ctx, req.UserId)
	if err != nil {
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}

	items := make([]types.NotificationItem, 0, len(notifications))
	for _, n := range notifications {
		items = append(items, types.NotificationItem{
			Id:          n.Id,
			MessageId:   n.MessageId,
			ReceiverId:  n.ReceiverId,
			Type:        n.Type,
			Content:     n.Content,
			IsRead:      n.IsRead,
			CreatedTime: n.CreatedTime.Format("2006-01-02 15:04:05"),
			UpdatedTime: n.UpdatedTime.Format("2006-01-02 15:04:05"),
		})
	}

	page := commontypes.NewPage(items, total, int(req.PageNum), int(req.PageSize))

	return &types.GetUnreadNotificationsResp{
		List:        page.List,
		Total:       page.Total,
		PageSize:    page.PageSize,
		PageNum:     page.PageNum,
		Pages:       page.Pages,
		HasNext:     page.HasNext,
		HasPrevious: page.HasPrevious,
	}, nil
}
