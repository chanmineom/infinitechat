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

type CreateGroupLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateGroupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateGroupLogic {
	return &CreateGroupLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateGroupLogic) CreateGroup(req *types.CreateGroupReq) (resp *types.CreateGroupResp, err error) {
	if req.CreatorId <= 0 {
		return nil, errorx.WithMsg(errorx.ErrParams, "创建者ID不能为空")
	}
	if len(req.MemberIds) == 0 {
		return nil, errorx.WithMsg(errorx.ErrParams, "成员ID列表不能为空")
	}

	creator, err := l.svcCtx.UserModel.FindOne(l.ctx, req.CreatorId)
	if err != nil || creator.State != 0 {
		return nil, errorx.WithMsg(errorx.ErrNotFound, "用户不存在或状态异常")
	}

	var failedIDs []string
	validIDs := 

	return
}
