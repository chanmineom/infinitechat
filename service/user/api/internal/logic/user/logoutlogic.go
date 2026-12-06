// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package user

import (
	"context"
	"strconv"

	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type LogoutLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLogoutLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LogoutLogic {
	return &LogoutLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LogoutLogic) Logout(req *types.UserIdReq) (resp bool, err error) {
	id := strconv.FormatInt(req.UserId, 10)

	if refreshToken, _ := l.svcCtx.Redis.Get(constants.UserRefreshTokenKeyPrefix + id); refreshToken != "" {
		_, _ = l.svcCtx.Redis.Del(constants.RefreshTokenKeyPrefix + refreshToken)
	}
	_, _ = l.svcCtx.Redis.Del(constants.UserRefreshTokenKeyPrefix + id)
	_, _ = l.svcCtx.Redis.Hdel(constants.RedisWsServerHashKey, id)

	return true, nil
}
