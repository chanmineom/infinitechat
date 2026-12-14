// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package group

import (
	"context"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetGroupMemberCountLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetGroupMemberCountLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetGroupMemberCountLogic {
	return &GetGroupMemberCountLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetGroupMemberCountLogic) GetGroupMemberCount(req *types.GetGroupMemberCountReq) (resp *types.GetGroupMemberCountResp, err error) {
	if req.SessionId <= 0 {
		return nil, errorx.WithMsg(errorx.ErrParams, "会话ID不能为空")
	}

	var count int
	if err := l.svcCtx.DB.QueryRowCtx(l.ctx, &count,
		"select count(*) from `user_session` where `session_id` = ? and `status` = 0", req.SessionId); err != nil {
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}

	return &types.GetGroupMemberCountResp{
		MemberCount: count,
	}, nil
}
