// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package offlinedata

import (
	"context"
	"sort"
	"time"

	"github.com/chanmineom/infinitechat/common/constants"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type HistoricMessagesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewHistoricMessagesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HistoricMessagesLogic {
	return &HistoricMessagesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *HistoricMessagesLogic) HistoricMessages(req *types.HistoryMessagesReq) (resp []types.OfflineHistoryMessageItem, err error) {
	if req.SessionId <= 0 {
		return []types.OfflineHistoryMessageItem{}, nil
	}

	loc, _ := time.LoadLocation("Asia/Shanghai")
	requestTime, err := time.ParseInLocation("2006-01-02 15:04:05", req.Time, loc)
	if err != nil {
		return []types.OfflineHistoryMessageItem{}, nil
	}

	limit := constants.LimitMessageCount
	boundary := hotBoundary()
	result := []types.OfflineHistoryMessageItem{}

	if requestTime.UnixMilli() > boundary {
		result = historyFromRedis(l.svcCtx.Redis, req.SessionId, requestTime.UnixMilli(), limit)
		if len(result) < limit {
			remaining := limit - len(result)
			result = append(result, messagesFromMySQL(l.ctx, l.svcCtx, req.SessionId, time.UnixMilli(boundary), remaining)...)
		} else {
			result = messagesFromMySQL(l.ctx, l.svcCtx, req.SessionId, requestTime, limit)
		}
	}

	sort.SliceStable(result, func(i, j int) bool {
		return result[i].CreatedTime > result[j].CreatedTime
	})
	return result, nil
}
