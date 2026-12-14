package logic

import (
	"context"

	"github.com/chanmineom/infinitechat/service/user/rpc/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type BatchGetUserInfosLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewBatchGetUserInfosLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BatchGetUserInfosLogic {
	return &BatchGetUserInfosLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *BatchGetUserInfosLogic) BatchGetUserInfos(in *user.BatchGetUserInfosReq) (*user.BatchGetUserInfosResp, error) {
	items := make([]*user.UserInfoItem, 0, len(in.UserIds))
	for _, uid := range in.UserIds {
		u, err := l.svcCtx.UserModel.FindOne(l.ctx, uid)
		if err != nil || u == nil {
			continue
		}
		items = append(items, &user.UserInfoItem{
			UserId:   u.UserId,
			Nickname: u.Nickname,
			Avatar:   u.Avatar,
		})
	}

	return &user.BatchGetUserInfosResp{
		Users: items,
	}, nil
}
