// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package offlinedata

import (
	"context"
	"time"

	"github.com/chanmineom/infinitechat/service/offline/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type OfflineMessagesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOfflineMessagesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OfflineMessagesLogic {
	return &OfflineMessagesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *OfflineMessagesLogic) OfflineMessages(req *types.OfflineMessagesReq) (resp []types.OfflineHistoryMessageItem, err error) {
	if req.SessionId <= 0 || req.UnreadOfflineCount <= 0 {
		return []types.OfflineHistoryMessageItem{}, nil
	}

	result := messagesFromRedis(l.svcCtx.Redis, req.SessionId, int(req.UnreadOfflineCount))
	if len(result) < int(req.UnreadOfflineCount) {
		remaining := int(req.UnreadOfflineCount) - len(result)
		boundary := time.UnixMilli(hotBoundary())
		result = append(result, messagesFromMySQL(l.ctx, l.svcCtx, req.SessionId, boundary, remaining)...)
	}

	return result, nil
}
