package logic

import (
	"context"

	"github.com/chanmineom/infinitechat/service/user/rpc/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/rpc/user"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetGroupMemberIdsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetGroupMemberIdsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetGroupMemberIdsLogic {
	return &GetGroupMemberIdsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetGroupMemberIdsLogic) GetGroupMemberIds(in *user.GetGroupMemberIdsReq) (*user.GetGroupMemberIdsResp, error) {
	ids, err := l.svcCtx.UserSessionModel.FindMemberIdsBySessionId(l.ctx, in.SessionId)
	if err != nil {
		return nil, status.Error(codes.Internal, "query group members failed")
	}

	return &user.GetGroupMemberIdsResp{
		UserIds: ids,
	}, nil
}
