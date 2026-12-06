package userx

import (
	"context"
	"database/sql"

	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/model/user"
)

// GetByAccount 按手机号或邮箱查找用户。
// 当没有匹配项时，返回 user.ErrNotFound（sqlx.ErrNotFound）。
func GetByAccount(ctx context.Context, c *svc.ServiceContext, account string) (*user.User, error) {
	switch {
	case constants.PhoneRegexp.MatchString(account):
		return c.UserModel.FindOneByPhone(ctx, sql.NullString{String: account, Valid: true})
	case constants.EmailRegexp.MatchString(account):
		return c.UserModel.FindOneByEmail(ctx, sql.NullString{String: account, Valid: true})
	default:
		return nil, user.ErrNotFound
	}
}

// GetByID 按主键加载用户。
func GetByID(ctx context.Context, c *svc.ServiceContext, id int64) (*user.User, error) {
	return c.UserModel.FindOne(ctx, id)
}
