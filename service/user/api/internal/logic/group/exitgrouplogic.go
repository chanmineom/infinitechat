// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package group

import (
	"context"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ExitGroupLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewExitGroupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ExitGroupLogic {
	return &ExitGroupLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ExitGroupLogic) ExitGroup(req *types.ExitGroupReq) (resp bool, err error) {
	if req.SessionId <= 0 {
		return false, errorx.WithMsg(errorx.ErrParams, "会话ID不能为空")
	}
	if req.UserId <= 0 {
		return false, errorx.WithMsg(errorx.ErrParams, "用户ID不能为空")
	}
	if _, err := mustGroup(l.ctx, l.svcCtx, req.SessionId); err != nil {
		return false, err
	}

	member, err := mustMember(l.ctx, l.svcCtx, req.SessionId, req.UserId)
	if err != nil {
		return false, err
	}
	if member.Role == constants.RoleGroupOwner {
		return false, errorx.WithMsg(errorx.ErrOperation, "群主不能退出群聊，请先转让群主")
	}

	if err := l.svcCtx.UserSessionModel.DeleteByUserIdSessionIdTx(l.ctx, req.UserId, req.SessionId); err != nil {
		return false, errorx.WithCause(errorx.ErrSystem, err)
	}

	return true, nil
}
