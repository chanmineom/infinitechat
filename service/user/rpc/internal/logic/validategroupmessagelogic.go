package logic

import (
	"context"

	"github.com/chanmineom/infinitechat/service/user/rpc/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type ValidateGroupMessageLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewValidateGroupMessageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ValidateGroupMessageLogic {
	return &ValidateGroupMessageLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ValidateGroupMessageLogic) ValidateGroupMessage(in *user.ValidateGroupMessageReq) (*user.ValidateGroupMessageResp, error) {
	sender, err := l.svcCtx.UserModel.FindOne(l.ctx, in.SenderId)
	if err != nil || sender == nil || sender.State != 0 {
		return &user.ValidateGroupMessageResp{
			Allowed:      false,
			RejectReason: "SENDER_DISABLED",
			ErrorCode:    91006,
		}, nil
	}

	us, err := l.svcCtx.UserSessionModel.FindOneByUserIdSessionId(l.ctx, in.SenderId, in.SessionId)
	if err != nil || us == nil {
		return &user.ValidateGroupMessageResp{
			Allowed:      false,
			RejectReason: "NOT_GROUP_MEMBER",
			ErrorCode:    91005,
		}, nil
	}

	return &user.ValidateGroupMessageResp{
		Allowed: true,
	}, nil
}
