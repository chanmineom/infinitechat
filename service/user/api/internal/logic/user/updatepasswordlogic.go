// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package user

import (
	"context"
	"errors"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/password"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/userx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type UpdatePasswordLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdatePasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdatePasswordLogic {
	return &UpdatePasswordLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdatePasswordLogic) UpdatePassword(req *types.UpdatePasswordReq) (resp string, err error) {
	user, err := userx.GetByAccount(l.ctx, l.svcCtx, req.Account)
	if err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return "", errorx.ErrUserNotFound
		}
		return "", errorx.WithCause(errorx.ErrSystem, err)
	}
	if err := verifyCaptcha(l.ctx, l.svcCtx, req.Account, req.Code); err != nil {
		return "", err
	}
	if req.Password != req.ConfirmPassword {
		return "", errorx.ErrPasswordMismatch
	}
	if len(req.Password) < 6 {
		return "", errorx.WithMsg(errorx.ErrParams, "密码长度不能少于6位")
	}

	user.Password = password.Hash(req.Password)
	if err = l.svcCtx.UserModel.UpdatePasswordByUserId(l.ctx, user); err != nil {
		return "", errorx.WithCause(errorx.ErrSystem, err)
	}

	return "修改密码成功", nil
}
