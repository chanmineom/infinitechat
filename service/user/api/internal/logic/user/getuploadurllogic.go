// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package user

import (
	"context"
	"time"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

const uploadTTL = 30000 * time.Second

type GetUploadUrlLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUploadUrlLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUploadUrlLogic {
	return &GetUploadUrlLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetUploadUrlLogic) GetUploadUrl(req *types.GetUploadUrlReq) (resp *types.GetUploadUrlResp, err error) {
	if l.svcCtx.Storage == nil {
		return nil, errorx.WithMsg(errorx.ErrSystem, "对象存储未配置")
	}

	uploadUrl, err := l.svcCtx.Storage.UploadURL(req.FileName, uploadTTL)
	if err != nil {
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}

	return &types.GetUploadUrlResp{
		UploadUrl:   uploadUrl,
		DownloadUrl: l.svcCtx.Storage.DownloadURL(req.FileName),
	}, nil
}
