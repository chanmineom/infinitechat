package group

import (
	"context"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type TransferGroupLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTransferGroupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TransferGroupLogic {
	return &TransferGroupLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TransferGroupLogic) TransferGroup(req *types.TransferGroupReq) (resp bool, err error) {
	if _, err := mustGroup(l.ctx, l.svcCtx, req.SessionId); err != nil {
		return false, err
	}
	owner, err := mustMember(l.ctx, l.svcCtx, req.SessionId, req.OwnerId)
	if err != nil {
		return false, err
	}
	if owner.Role != constants.RoleGroupOwner {
		return false, errorx.WithMsg(errorx.ErrNoAuth, "只有群主可以转让群主")
	}
	if req.NewOwnerId == req.OwnerId {
		return false, errorx.WithMsg(errorx.ErrParams, "不能转让给自己")
	}
	target, err := mustMember(l.ctx, l.svcCtx, req.SessionId, req.NewOwnerId)
	if err != nil {
		return false, err
	}
	if target.Role == constants.RoleGroupOwner {
		return false, errorx.WithMsg(errorx.ErrParams, "该用户已经是群主")
	}

	if err := l.svcCtx.UserSessionModel.UpdateRoleByUserIdSessionId(l.ctx, req.NewOwnerId, req.SessionId, constants.RoleGroupOwner); err != nil {
		return false, errorx.WithCause(errorx.ErrSystem, err)
	}
	if err := l.svcCtx.UserSessionModel.UpdateRoleByUserIdSessionId(l.ctx, req.OwnerId, req.SessionId, constants.RoleGroupAdmin); err != nil {
		return false, errorx.WithCause(errorx.ErrSystem, err)
	}
	return true, nil
}
