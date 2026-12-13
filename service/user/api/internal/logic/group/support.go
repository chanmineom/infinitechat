package group

import (
	"context"
	"strconv"

	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
)

func formatID(id int64) string {
	return strconv.FormatInt(id, 10)
}

// filterFriends 保留 userID 的正常好友（status 为“正常”）对应的候选 ID。
func filterFriends(ctx context.Context, c *svc.ServiceContext, userID int64, candidates []int64, failed *[]string) []int64 {
	valid := make([]int64, 0, len(candidates))
	for _, id := range candidates {
		rel, err := c.FriendModel.FindOneByUserIdFriendId(ctx, userID, id)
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