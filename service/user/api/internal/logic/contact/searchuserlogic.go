// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package contact

import (
	"context"
	"database/sql"
	"errors"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"
	"github.com/chanmineom/infinitechat/service/user/model/user"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type SearchUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSearchUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SearchUserLogic {
	return &SearchUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SearchUserLogic) SearchUser(req *types.SearchUserReq) (resp *types.SearchUserResp, err error) {
	uid, err := parseID(req.UserId)
	if err != nil {
		return nil, err
	}
	if req.Keyword == "" {
		return nil, errorx.WithMsg(errorx.ErrParams, "搜索关键字不能为空")
	}

	var target *user.User
	switch {
	case constants.PhoneRegexp.MatchString(req.Keyword):
		target, err = l.svcCtx.UserModel.FindOneByPhone(l.ctx, sql.NullString{String: req.Keyword, Valid: true})
	case constants.EmailRegexp.MatchString(req.Keyword):
		target, err = l.svcCtx.UserModel.FindOneByEmail(l.ctx, sql.NullString{String: req.Keyword, Valid: true})
	default:
		return nil, errorx.WithMsg(errorx.ErrParams, "请输入有效的手机号或邮箱")
	}
	if err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return nil, errorx.WithMsg(errorx.ErrNotFound, "用户不存在")
		}
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}

	friendDetail, err := friendDetail(l.ctx, l.svcCtx, uid, target.UserId)
	if err != nil {
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}

	return &types.SearchUserResp{
		FriendDetail: *friendDetail,
	}, nil
}
