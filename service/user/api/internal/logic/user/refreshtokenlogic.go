// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package user

import (
	"context"
	"strconv"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/auth"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RefreshTokenLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRefreshTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RefreshTokenLogic {
	return &RefreshTokenLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RefreshTokenLogic) RefreshToken(req *types.RefreshTokenReq) (resp string, err error) {
	if req.RefreshToken == "" {
		return "", errorx.ErrParams
	}

	userID, err := auth.Refresh(l.svcCtx, req.RefreshToken)
	if err != nil {
		return "", errorx.ErrNotLogin
	}

	accessToken, err := l.svcCtx.Tokens.Sign(userID)
	if err != nil {
		return "", errorx.WithCause(errorx.ErrSystem, err)
	}

	ttl := int(auth.AccessTTL(l.svcCtx).Seconds())
	if err := l.svcCtx.Redis.Setex(constants.AccessTokenKeyPrefix+accessToken, strconv.FormatInt(userID, 10), ttl); err != nil {
		return "", errorx.WithCause(errorx.ErrSystem, err)
	}

	return accessToken, nil
}
