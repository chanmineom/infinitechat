// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package contact

import (
	"context"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/common/txctx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteFriendLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteFriendLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteFriendLogic {
	return &DeleteFriendLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteFriendLogic) DeleteFriend(req *types.DeleteFriendReq) (resp bool, err error) {
	userID, err := parseID(req.UserId)
	if err != nil {
		return false, err
	}
	friendID, err := parseID(req.ReceiveUserId)
	if err != nil {
		return false, err
	}

	err = txctx.WithTransaction(l.ctx, l.svcCtx.DB, func(ctx context.Context) error {
		if err := l.svcCtx.ApplyFriendModel.DeleteByBothDirectionsTx(ctx, userID, friendID); err != nil {
			return err
		}
		if err := l.svcCtx.FriendModel.DeleteByBothDirectionsTx(ctx, userID, friendID); err != nil {
			return err
		}
		deleteSessionRecords(ctx, l.svcCtx, userID, friendID)
		return nil
	})
	if err != nil {
		return false, errorx.WithCause(errorx.ErrSystem, err)
	}

	evictFriendStatusCache(l.ctx, l.svcCtx, userID, friendID)
	return true, nil
}
