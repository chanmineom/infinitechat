package group

import (
	"context"
	"time"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DissolveGroupLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDissolveGroupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DissolveGroupLogic {
	return &DissolveGroupLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DissolveGroupLogic) DissolveGroup(req *types.DissolveGroupReq) (resp bool, err error) {
	sess, err := mustGroup(l.ctx, l.svcCtx, req.SessionId)
	if err != nil {
		return false, err
	}
	owner, err := mustMember(l.ctx, l.svcCtx, req.SessionId, req.OwnerId)
	if err != nil {
		return false, err
	}
	if owner.Role != constants.RoleGroupOwner {
		return false, errorx.WithMsg(errorx.ErrNoAuth, "只有群主可以解散群聊")
	}

	memberIDs, err := l.svcCtx.UserSessionModel.FindMemberIdsBySessionId(l.ctx, req.SessionId)
	if err != nil {
		return false, errorx.WithCause(errorx.ErrSystem, err)
	}
	for _, uid := range memberIDs {
		if err := l.svcCtx.UserSessionModel.DeleteByUserIdSessionId(l.ctx, uid, req.SessionId); err != nil {
			return false, errorx.WithCause(errorx.ErrSystem, err)
		}
	}

	sess.Status = 1
	sess.UpdatedTime = time.Now()
	if err := l.svcCtx.SessionModel.Update(l.ctx, sess); err != nil {
		return false, errorx.WithCause(errorx.ErrSystem, err)
	}
	return true, nil
}
