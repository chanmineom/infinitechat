// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package user

import (
	"context"
	"errors"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/auth"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/userx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type LoginCodeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLoginCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginCodeLogic {
	return &LoginCodeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginCodeLogic) LoginCode(req *types.LoginCodeReq) (resp *types.LoginResp, err error) {
	if err := verifyCaptcha(l.ctx, l.svcCtx, req.Account, req.Code); err != nil {
		return nil, err
	}

	user, err := userx.GetByAccount(l.ctx, l.svcCtx, req.Account)
	if err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return nil, errorx.ErrUserNotFound
		}
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}

	tokens, err := auth.Issue(l.svcCtx, user.UserId)
	if err != nil {
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}

	return &types.LoginResp{
		UserId:       user.UserId,
		Account:      accountOf(user),
		Nickname:     user.Nickname,
		Avatar:       user.Avatar,
		Gender:       int32(user.Gender),
		Description:  user.Description.String,
		Token:        tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		WsServerUri:  assignWsURI(l.ctx, l.svcCtx, user.UserId),
	}, nil
}
