package logic

// import (
// 	"context"
// 	"database/sql"
// 	"encoding/json"
// 	"fmt"
// 	"strconv"
// 	"time"

// 	"github.com/chanmineom/infinitechat/common/idgen"
// 	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/pkg/constants"
// 	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/pkg/script"
// 	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/svc"
// 	"github.com/chanmineom/infinitechat/service/user/model/balance_log"
// 	"github.com/chanmineom/infinitechat/service/user/rpc/userrpc"
// 	"github.com/zeromicro/go-zero/core/logx"
// 	"github.com/zeromicro/go-zero/core/stores/redis"
// )

// // ExecuteReceive 执行领取红包的 Lua 脚本。
// //
// // 脚本返回值的语义：
// //
// //	返回            resultCode  completed  含义
// //	{-1}            -1          0          用户已领过（幂等拦截）
// //	{-2}            -2          0          红包已领完（金额池为空）
// //	{amount, 0}     amount      0          领取成功，红包尚未领完
// //	{amount, 1}     amount      1          领取成功，且这是最后一个（红包领完）
// //
// // 其中 amount 为领取到的金额（单位：分）；resultCode 为负值表示失败，
// // 正值为领取成功对应的金额。completed=1 时调用方应触发"红包结束"后续逻辑。
// func ExecuteReceive(ctx context.Context, c *svc.ServiceContext, redPacketID, userID int64) (resultCode, completed int64, err error) {
// 	keys := []string{constants.GetPoolKey(redPacketID), constants.GetRecordsKey(redPacketID)}
// 	value, err := c.Redis.ScriptRunCtx(ctx, redis.NewScript(script.ReceiveRedPacket), keys, strconv.FormatInt(userID, 10))
// 	if err != nil {
// 		return 0, 0, fmt.Errorf("red packet: receive lua: %w", err)
// 	}

// 	list, ok := value.([]any)
// 	if !ok || len(list) == 0 {
// 		return 0, 0, fmt.Errorf("red packet: unexpected lua result")
// 	}
// 	resultCode = toInt64(list[0])
// 	if len(list) > 1 {
// 		completed = toInt64(list[1])
// 	}
// 	return resultCode, completed, nil
// }

// // ReceivedAmount 返回用户已领取的金额（单位为元）。
// func ReceivedAmount(c *svc.ServiceContext, redPacketID, userID int64) string {
// 	raw, _ := c.Redis.Hget(constants.GetRecordsKey(redPacketID), strconv.FormatInt(userID, 10))
// 	if raw == "" {
// 		return ""
// 	}
// 	fen, _ := strconv.ParseInt(raw, 10, 64)
// 	return fmt.Sprintf("%.2f", float64(fen)/constants.YuanToFenMultiplier)
// }

// // UserInfo 是详情接口所需的用户数据子集。
// type UserInfo struct {
// 	Nickname string
// 	Avatar   string
// }

// // BatchUserInfos 通过 user RPC 解析用户资料。
// func BatchUserInfos(ctx context.Context, c *svc.ServiceContext, ids []int64) map[int64]UserInfo {
// 	result := make(map[int64]UserInfo, len(ids))
// 	if len(ids) == 0 {
// 		return result
// 	}

// 	resp, err := c.UserRpc.BatchGetUserInfos(ctx, &userrpc.BatchGetUserInfosReq{
// 		UserIds: ids,
// 	})
// 	if err != nil || resp == nil {
// 		if err != nil {
// 			logx.WithContext(ctx).Errorf("red packet: batch get users: %v", err)
// 		}
// 		return result
// 	}
// 	for _, item := range resp.Users {
// 		result[item.UserId] = UserInfo{
// 			Nickname: item.Nickname,
// 			Avatar:   item.Avatar,
// 		}
// 	}
// 	return result
// }

// // AddBalance 增加用户余额。
// func AddBalance(ctx context.Context, c *svc.ServiceContext, userID, amount int64) error {
// 	return c.UserBalanceModel.AddBalance(ctx, userID, amount)
// }

// // DeductBalance 扣减用户余额，余额不足时返回失败。
// func DeductBalance(ctx context.Context, c *svc.ServiceContext, userID, amount int64) error {
// 	affected, err := c.UserBalanceModel.DeductBalance(ctx, userID, amount)
// 	if err != nil {
// 		return fmt.Errorf("red packet: deduct balance: %w", err)
// 	}
// 	if affected == 0 {
// 		return fmt.Errorf("red packet: insufficient balance")
// 	}
// 	return nil
// }

// // InsertBalanceLog 追加一条余额变动记录。
// func InsertBalanceLog(ctx context.Context, c *svc.ServiceContext, userID, amount int64, logType int, relatedID int64) {
// 	now := time.Now()
// 	_, err := c.BalanaceLogMode.InsertTx(ctx, &balance_log.BalanceLog{
// 		BalanceLogId: idgen.Next(),
// 		UserId:       userID,
// 		Amount:       amount,
// 		Type:         int64(logType),
// 		RelatedId: sql.NullInt64{
// 			Int64: relatedID,
// 			Valid: true,
// 		},
// 		CreatedTime: now,
// 		UpdatedTime: now,
// 	})
// 	if err != nil {
// 		logx.WithContext(ctx).Errorf("red packet: insert balance log: %v", err)
// 	}
// }

// // CleanCache 清理已结束或已过期红包的 Redis 状态。
// func CleanCache(c *svc.ServiceContext, redPacketID int64) {
// 	_, _ = c.Redis.Del(constants.GetPoolKey(redPacketID))
// 	_, _ = c.Redis.Del(constants.GetRecordsKey(redPacketID))
// 	_, _ = c.Redis.Zrem(constants.ExpireZSet, strconv.FormatInt(redPacketID, 10))
// }

// // RemainAmount 汇总 Redis 红包池中仍剩余的金额。
// func RemainAmount(ctx context.Context, c *svc.ServiceContext, redPacketID int64) int64 {
// 	value, err := c.Redis.ScriptRunCtx(ctx, redis.NewScript(script.RemainAmount), []string{constants.GetPoolKey(redPacketID)})
// 	if err != nil || value == nil {
// 		return 0
// 	}
// 	return toInt64(value)
// }

// // InitPool 初始化 Redis 红包池，并登记过期截止时间。
// func InitPool(c *svc.ServiceContext, redPacketID int64, amounts []int64) {
// 	poolKey := constants.GetPoolKey(redPacketID)
// 	recordsKey := constants.GetRecordsKey(redPacketID)

// 	for _, amount := range amounts {
// 		_, _ = c.Redis.Rpush(poolKey, strconv.FormatInt(amount, 10))
// 	}
// 	_ = c.Redis.Expire(poolKey, constants.RedisCacheExpireHours*3600)
// 	_ = c.Redis.Expire(recordsKey, constants.RedisCacheExpireHours*3600)

// 	expireAt := time.Now().UnixMilli() + constants.ExpireTimeMs
// 	_, _ = c.Redis.Zadd(constants.ExpireZSet, expireAt, strconv.FormatInt(redPacketID, 10))
// }

// // toInt64 将 Redis 客户端返回的值统一转换为 int64。
// func toInt64(v any) int64 {
// 	switch value := v.(type) {
// 	case int64:
// 		return value
// 	case int:
// 		return int64(value)
// 	case float64:
// 		return int64(value)
// 	case string:
// 		n, _ := strconv.ParseInt(value, 10, 64)
// 		return n
// 	case json.Number:
// 		n, _ := value.Int64()
// 		return n
// 	default:
// 		return 0
// 	}
// }
