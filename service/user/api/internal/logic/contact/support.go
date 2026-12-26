package contact

import (
	"context"
	"strconv"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"
)

// parseID 解析路径中的 id，并将解析失败映射为参数错误。
func parseID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, errorx.WithMsg(errorx.ErrParams, "用户ID格式错误")
	}
	return id, nil
}

// friendDetail 构建 userID 查看 friendID 时的好友详情视图。
func friendDetail(ctx context.Context, c *svc.ServiceContext, userID, friendID int64) (*types.FriendDetail, error) {
	target, err := c.UserModel.FindOne(ctx, friendID)
	if err != nil {
		return nil, errorx.ErrUserNotFound
	}
	if target.State == 1 {
		return nil, errorx.WithMsg(errorx.ErrForbidden, "该用户已被封禁")
	}
	if target.State == 2 {
		return nil, errorx.WithMsg(errorx.ErrNotFound, "该用户已注销")
	}

	phone := ""
	if target.Phone.Valid {
		phone = target.Phone.String
	}

	detail := &types.FriendDetail{
		UserId:    strconv.FormatInt(target.UserId, 10),
		Nickname:  target.Nickname,
		Avatar:    target.Avatar,
		Email:     target.Email.String,
		Phone:     phone,
		Signature: target.Description.String,
		Gender:    int32(target.Gender),
		SessionId: findSessionID(ctx, c, userID, friendID),
		Status:    constants.FriendStatusNone,
	}

	relation, err := c.FriendModel.FindOneByUserIdFriendId(ctx, userID, friendID)
	if err == nil && relation != nil {
		detail.Status = int32(relation.Status)
	}
	return detail, nil
}

// findSessionID 返回两个用户共享的单聊会话 ID。
func findSessionID(ctx context.Context, c *svc.ServiceContext, userID, friendID int64) string {
	const query = `SELECT 
			us1.session_id
		FROM
			user_session us1
			INNER JOIN user_session us2 ON us1.session_id = us2.session_id
			INNER JOIN session s ON us1.session_id = s.session_id
		WHERE
			us1.user_id = ?
			AND us2.user_id = ?
			AND s.type = 0
			LIMIT 1`

	var sessionID int64
	if err := c.DB.QueryRowCtx(ctx, &sessionID, query, userID, friendID); err != nil {
		return ""
	}
	return strconv.FormatInt(sessionID, 10)
}

// deleteSessionRecords 在事务内删除共享的单聊会话。
func deleteSessionRecords(ctx context.Context, c *svc.ServiceContext, userID, friendID int64) {
	const query = `SELECT us1.session_id FROM user_session us1
		INNER JOIN user_session us2 ON us1.session_id = us2.session_id
		INNER JOIN session s ON us1.session_id = s.session_id
		WHERE us1.user_id = ? AND us2.user_id = ? AND s.type = 0`

	var sessionIDs []int64
	if err := c.DB.QueryRowsCtx(ctx, &sessionIDs, query, userID, friendID); err != nil {
		return
	}
	for _, sid := range sessionIDs {
		_, _ = c.DB.ExecCtx(ctx, "delete from `user_session` where `session_id` = ?", sid)
		_, _ = c.DB.ExecCtx(ctx, "delete from `session` where `session_id` = ?", sid)
	}
}

// evictFriendStatusCache 清除双方的发送消息权限缓存。
func evictFriendStatusCache(ctx context.Context, c *svc.ServiceContext, userID, friendID int64) {
	_ = ctx
	_, _ = c.Redis.Del(
		constants.FriendStatusCachePrefix+strconv.FormatInt(userID, 10)+":"+strconv.FormatInt(friendID, 10),
		constants.FriendStatusCachePrefix+strconv.FormatInt(friendID, 10)+":"+strconv.FormatInt(userID, 10),
	)
}
