// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package contact

import (
	"context"

	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetFriendDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetFriendDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFriendDetailLogic {
	return &GetFriendDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetFriendDetailLogic) GetFriendDetail(req *types.GetFriendDetailReq) (resp *types.GetFriendDetailResp, err error) {
	uid, err := parseID(req.UserId)
	if err != nil {
		return nil, err
	}
	fid, err := parseID(req.FriendId)
	if err != nil {
		return nil, err
	}

	var fd *types.FriendDetail
	fd, err = friendDetail(l.ctx, l.svcCtx, uid, fid)
	if err != nil {
		return nil, err
	}

	return &types.GetFriendDetailResp{
		FriendDetail: *fd,
	}, nil
}
