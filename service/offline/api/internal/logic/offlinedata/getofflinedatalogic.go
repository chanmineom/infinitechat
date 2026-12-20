// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package offlinedata

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

type GetOfflineDataLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetOfflineDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetOfflineDataLogic {
	return &GetOfflineDataLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetOfflineDataLogic) GetOfflineData(req *types.GetOfflineDataReq) (resp []types.OfflineDataItem, err error) {
	sessionKey := fmt.Sprintf("user:%d", req.UserId)
	countKey := fmt.Sprintf("user:%d:count", req.UserId)

	val, err := l.svcCtx.Redis.ScriptRunCtx(l.ctx, redis.NewScript(getAndDeleteOfflineDataLua), []string{sessionKey, countKey})
	if err != nil {
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}

	outer, ok := val.([]any)
	if !ok || len(outer) < 2 {
		return []types.OfflineDataItem{}, nil
	}
	sessionData, ok1 := outer[0].([]any)
	countData, ok2 := outer[1].([]any)
	if !ok1 || !ok2 {
		return []types.OfflineDataItem{}, nil
	}

	sessionMap := flatListToMap(sessionData)
	countMap := flatListToMap(countData)

	responses := make([]types.OfflineDataItem, 0, len(sessionMap))
	for sessionID, payload := range sessionMap {
		var data map[string]string
		if err := json.Unmarshal([]byte(payload), &data); err != nil {
			continue
		}

		unread := "0"
		if v, ok := countMap[sessionID]; ok {
			unread = v
		}

		sid, _ := strconv.ParseInt(sessionID, 10, 64)
		msgType, _ := strconv.Atoi(data["types"])
		sessionType, _ := strconv.Atoi(data["sessionType"])
		count, _ := strconv.Atoi(unread)
		senderID, _ := strconv.ParseInt(data["senderId"], 10, 64)

		responses = append(responses, types.OfflineDataItem{
			Type:           int32(msgType),
			SessionType:    int32(sessionType),
			SessionId:      sid,
			SenderId:       senderID,
			Avatar:         data["avatar"],
			Name:           data["name"],
			LastMsgContent: data["lastMsgContent"],
			LastMsgTime:    data["lastMsgTime"],
			Count:          int32(count),
		})
	}

	return responses, nil
}
