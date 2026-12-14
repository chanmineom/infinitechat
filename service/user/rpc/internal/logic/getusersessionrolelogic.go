package logic

import (
	"context"

	"github.com/chanmineom/infinitechat/service/user/rpc/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/rpc/user"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserSessionRoleLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetUserSessionRoleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserSessionRoleLogic {
	return &GetUserSessionRoleLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetUserSessionRoleLogic) GetUserSessionRole(in *user.GetUserSessionRoleReq) (*user.GetUserSessionRoleResp, error) {
	us, err := l.svcCtx.UserSessionModel.FindOneByUserIdSessionId(l.ctx, in.UserId, in.SessionId)
	if err != nil {
		return nil, status.Error(codes.NotFound, "user session not found")
	}

	return &user.GetUserSessionRoleResp{
		Role: int32(us.Role),
	}, nil
}
