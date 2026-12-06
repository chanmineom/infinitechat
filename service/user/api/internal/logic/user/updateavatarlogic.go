// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package user

import (
	"context"
	"errors"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type UpdateAvatarLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateAvatarLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateAvatarLogic {
	return &UpdateAvatarLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateAvatarLogic) UpdateAvatar(req *types.UpdateAvatarReq) (resp bool, err error) {
	if _, err := l.svcCtx.UserModel.FindOne(l.ctx, req.UserId); err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return false, errorx.ErrUserNotFound
		}
		return false, errorx.WithCause(errorx.ErrSystem, err)
	}

	if err := l.svcCtx.UserModel.UpdateAvatarByUserId(l.ctx, req.UserId, req.Uri); err != nil {
		return false, errorx.WithCause(errorx.ErrSystem, err)
	}

	return true, nil
}
