package user

import (
	"context"
	"errors"
	"strings"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type UpdateProfileLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateProfileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateProfileLogic {
	return &UpdateProfileLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateProfileLogic) UpdateProfile(req *types.UpdateProfileReq) (resp bool, err error) {
	nickname := strings.TrimSpace(req.Nickname)
	if nickname == "" {
		return false, errorx.WithMsg(errorx.ErrParams, "昵称不能为空")
	}
	if len([]rune(nickname)) > 32 {
		return false, errorx.WithMsg(errorx.ErrParams, "昵称最多32个字符")
	}
	if req.Gender != 0 && req.Gender != 1 && req.Gender != 2 {
		return false, errorx.WithMsg(errorx.ErrParams, "性别参数不合法")
	}
	if len([]rune(req.Description)) > 128 {
		return false, errorx.WithMsg(errorx.ErrParams, "个性签名最多128个字符")
	}
	if _, err := l.svcCtx.UserModel.FindOne(l.ctx, req.UserId); err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return false, errorx.ErrUserNotFound
		}
		return false, errorx.WithCause(errorx.ErrSystem, err)
	}
	if err := l.svcCtx.UserModel.UpdateProfileByUserId(l.ctx, req.UserId, nickname, strings.TrimSpace(req.Description), req.Gender); err != nil {
		return false, errorx.WithCause(errorx.ErrSystem, err)
	}
	return true, nil
}
