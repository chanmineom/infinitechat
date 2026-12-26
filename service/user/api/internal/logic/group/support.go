package group

import (
	"context"
	"strconv"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/model/session"
	"github.com/chanmineom/infinitechat/service/user/model/user_session"
)

func parseSessionID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, errorx.WithMsg(errorx.ErrParams, "会话ID格式错误")
	}
	return id, nil
}

func formatID(id int64) string {
	return strconv.FormatInt(id, 10)
}

// filterFriends 保留 userID 的正常好友（status 为“正常”）对应的候选 ID。
func filterFriends(ctx context.Context, c *svc.ServiceContext, userID int64, candidates []int64, failed *[]string) []int64 {
	valid := make([]int64, 0, len(candidates))
	for _, id := range candidates {
		rel, err := c.FriendModel.FindOneByUserIdFriendIdNoCache(ctx, userID, id)
		if err != nil || rel == nil || rel.Status != constants.FriendStatusNormal {
			if failed != nil {
				*failed = append(*failed, strconv.FormatInt(id, 10))
			}
			continue
		}
		valid = append(valid, id)
	}
	return valid
}

// groupName 把前几个成员的昵称拼接起来（作为群名称）。
func groupName(ctx context.Context, c *svc.ServiceContext, creatorID int64, memberIDs []int64) string {
	ids := append([]int64{creatorID}, memberIDs...)
	name := ""
	for _, id := range ids {
		u, err := c.UserModel.FindOne(ctx, id)
		if err != nil || u == nil {
			continue
		}
		if name != "" {
			name += "、"
		}
		name += u.Nickname + " "
		if len([]rune(name)) >= 16 {
			return string([]rune(name)[:16])
		}
	}
	return name
}

// mustGroup 加载会话并校验其类型为群聊。
func mustGroup(ctx context.Context, c *svc.ServiceContext, sessionID int64) (*session.Session, error) {
	if sessionID <= 0 {
		return nil, errorx.WithMsg(errorx.ErrParams, "会话ID不能为空")
	}
	sess, err := c.SessionModel.FindOne(ctx, sessionID)
	if err != nil {
		return nil, errorx.WithMsg(errorx.ErrNotFound, "群聊不存在或已解散")
	}
	if sess.Type != constants.SessionTypeGroup {
		return nil, errorx.WithMsg(errorx.ErrParams, "该会话不是群聊")
	}
	return sess, nil
}

// mustMember 校验该用户是否属于该群组，并返回对应的关系记录。
func mustMember(ctx context.Context, c *svc.ServiceContext, sessionID, userID int64) (*user_session.UserSession, error) {
	us, err := c.UserSessionModel.FindOneByUserIdSessionId(ctx, userID, sessionID)
	if err != nil {
		return nil, errorx.WithMsg(errorx.ErrNoAuth, "您不在该群聊中")
	}
	return us, nil
}

// filterExistingMembers 移除已经加入该群组的用户。
func filterExistingMembers(ctx context.Context, c *svc.ServiceContext, sessionID int64, candidates []int64, failed *[]int64) []int64 {
	valid := make([]int64, 0, len(candidates))
	for _, id := range candidates {
		us, err := c.UserSessionModel.FindOneByUserIdSessionId(ctx, id, sessionID)
		if err == nil && us != nil {
			if failed != nil {
				*failed = append(*failed, id)
			}
			continue
		}
		valid = append(valid, id)
	}
	return valid
}
