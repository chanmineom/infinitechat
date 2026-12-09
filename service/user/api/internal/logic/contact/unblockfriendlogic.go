// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package contact

import (
	"context"
	"errors"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"
	"github.com/chanmineom/infinitechat/service/user/model/friend"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type UnblockFriendLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUnblockFriendLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UnblockFriendLogic {
	return &UnblockFriendLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UnblockFriendLogic) UnblockFriend(req *types.UnblockFriendReq) (resp bool, err error) {
	userID, err := parseID(req.UserId)
	if err != nil {
		return false, err
	}
	friendID, err := parseID(req.ReceiveUserId)
	if err != nil {
		return false, err
	}

	relation, err := l.svcCtx.FriendModel.FindOneByUserIdFriendId(l.ctx, userID, friendID)
	if err != nil {
		if errors.Is(err, friend.ErrNotFound) || errors.Is(err, sqlx.ErrNotFound) {
			return false, errorx.WithMsg(errorx.ErrNotFound, "好友关系不存在")
		}
		return false, errorx.WithCause(errorx.ErrSystem, err)
	}
	if relation == nil {
		return false, errorx.WithMsg(errorx.ErrNotFound, "好友关系不存在")
	}
	if relation.UserId != userID {
		return false, errorx.ErrNoAuth
	}
	if relation.Status != constants.FriendStatusBlocked {
		return false, errorx.WithMsg(errorx.ErrOperation, "该好友未被拉黑")
	}

	if err := l.svcCtx.FriendModel.UpdateStatusByUserIdFriendId(l.ctx, userID, friendID, constants.FriendStatusNormal); err != nil {
		return false, errorx.WithCause(errorx.ErrSystem, err)
	}

	evictFriendStatusCache(l.ctx, l.svcCtx, userID, friendID)
	return true, nil
}
