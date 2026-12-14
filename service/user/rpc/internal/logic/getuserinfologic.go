package logic

import (
	"context"

	"github.com/chanmineom/infinitechat/service/user/rpc/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/rpc/user"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserInfoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserInfoLogic {
	return &GetUserInfoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetUserInfoLogic) GetUserInfo(in *user.GetUserInfoReq) (*user.GetUserInfoResp, error) {
	u, err := l.svcCtx.UserModel.FindOne(l.ctx, in.UserId)
	if err != nil {
		return nil, status.Error(codes.NotFound, "user not found")
	}

	return &user.GetUserInfoResp{
		UserId:   u.UserId,
		Nickname: u.Nickname,
		Avatar:   u.Avatar,
	}, nil
}
