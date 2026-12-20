package offlinedata

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/chanmineom/infinitechat/common/constants"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/types"
	"github.com/chanmineom/infinitechat/service/user/rpc/user"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

const getAndDeleteOfflineDataLua = `
local sessionKey = KEYS[1]
local countKey = KEYS[2]

local sessionData = redis.call('HGETALL', sessionKey)
local countData = redis.call('HGETALL', countKey)
redis.call('DEL', sessionKey, countKey)

return {sessionData, countData}
`

func flatListToMap(list []any) map[string]string {
	result := make(map[string]string, len(list)/2)
	for i := 0; i < len(list)-1; i += 2 {
		key, _ := list[i].(string)
		val, _ := list[i+1].(string)
		if key != "" {
			result[key] = val
		}
	}
	return result
}

// messagesFromRedis 从会话对应的 zset 中读取最新消息。
func messagesFromRedis(rdb *redis.Redis, sessionID int64, limit int) []types.OfflineHistoryMessageItem {
	key := fmt.Sprintf("session:%d", sessionID)
	raw, err := rdb.Zrevrange(key, 0, int64(limit-1))
	if err != nil {
		return []types.OfflineHistoryMessageItem{}
	}
	return decodeMessages(raw)
}

// historyFromRedis 读取时间早于某个毫秒级时间戳的消息。
func historyFromRedis(rdb *redis.Redis, sessionID, beforeMillis int64, limit int) []types.OfflineHistoryMessageItem {
	key := fmt.Sprintf("session:%d", sessionID)
	pairs, err := rdb.ZrevrangebyscoreWithScoresAndLimit(key, 0, beforeMillis-1, 0, limit)
	if err != nil || len(pairs) == 0 {
		return []types.OfflineHistoryMessageItem{}
	}
	raw := make([]string, 0, len(pairs))
	for _, pair := range pairs {
		raw = append(raw, pair.Key)
	}
	return decodeMessages(raw)
}

func decodeMessages(raw []string) []types.OfflineHistoryMessageItem {
	result := make([]types.OfflineHistoryMessageItem, 0, len(raw))
	for _, item := range raw {
		var msg types.OfflineHistoryMessageItem
		if err := json.Unmarshal([]byte(item), &msg); err == nil {
			result = append(result, msg)
		}
	}
	return result
}

// messagesFromMySQL 加载时间早于 before 的消息，并通过 user RPC 补充发送者信息。
func messagesFromMySQL(ctx context.Context, c *svc.ServiceContext, sessionID int64, before time.Time, limit int) []types.OfflineHistoryMessageItem {
	records, err := c.MessageModel.FindBySessionBeforeTime(ctx, sessionID, before, limit)
	if err != nil || len(records) == 0 {
		return []types.OfflineHistoryMessageItem{}
	}

	senderIDs := make([]int64, 0, len(records))
	seen := make(map[int64]struct{}, len(records))
	for _, m := range records {
		if _, ok := seen[m.SenderId]; !ok {
			seen[m.SenderId] = struct{}{}
			senderIDs = append(senderIDs, m.SenderId)
		}
	}

	users := batchUsers(ctx, c, senderIDs)

	result := make([]types.OfflineHistoryMessageItem, 0, len(records))
	loc, _ := time.LoadLocation("Asia/Shanghai")
	for _, m := range records {
		body := types.MessageBody{}
		if m.Type == 3 {
			_ = json.Unmarshal([]byte(m.Content), &body)
		} else {
			body.Content = m.Content
			if m.ReplyId.Valid {
				body.ReplyId = m.ReplyId.Int64
			}
		}

		item := types.OfflineHistoryMessageItem{
			Type:        int32(m.Type),
			SenderId:    m.SenderId,
			CreatedTime: m.CreatedTime.In(loc).Format("2006-01-02 15:04:05"),
			Body:        body,
		}
		if info, ok := users[m.SenderId]; ok {
			item.Avatar = info.Avatar
			item.Name = info.Nickname
		}
		result = append(result, item)
	}
	return result
}

func batchUsers(ctx context.Context, c *svc.ServiceContext, ids []int64) map[int64]*user.UserInfoItem {
	result := make(map[int64]*user.UserInfoItem, len(ids))
	if len(ids) == 0 {
		return result
	}

	resp, err := c.UserRpc.BatchGetUserInfos(ctx, &user.BatchGetUserInfosReq{
		UserIds: ids,
	})
	if err == nil {
		for _, item := range resp.Users {
			result[item.UserId] = item
		}
		return result
	}

	logx.WithContext(ctx).Errorf("batch get user infos: %v", err)
	for _, id := range ids {
		info, err := c.UserRpc.GetUserInfo(ctx, &user.GetUserInfoReq{
			UserId: id,
		})
		if err != nil {
			continue
		}
		result[id] = &user.UserInfoItem{
			UserId:   info.UserId,
			Nickname: info.Nickname,
			Avatar:   info.Avatar,
		}
	}
	return result
}

// hotBoundary 返回区分 Redis 热数据与 MySQL 数据的时间戳边界。
func hotBoundary() int64 {
	return time.Now().UnixMilli() - constants.SevenDaysMillis
}
