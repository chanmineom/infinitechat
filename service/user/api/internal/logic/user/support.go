package user

import (
	"context"
	"errors"
	"strconv"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/captcha"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/model/user"
	"github.com/zeromicro/go-zero/core/logx"
)

// verifyCaptcha 校验并消费验证码。
func verifyCaptcha(ctx context.Context, c *svc.ServiceContext, account, code string) error {
	err := captcha.VerifyAndConsume(ctx, c.Redis, account, code, c.Config.Register.DevPhoneCode)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, captcha.ErrInvalid):
		return errorx.ErrCaptcha
	default:
		return errorx.WithCause(errorx.ErrSystem, err)
	}
}

// accountOf 返回用户上存储的手机号或邮箱。
func accountOf(u *user.User) string {
	if u.Phone.Valid {
		return u.Phone.String
	}
	return u.Email.String
}

// assignWsURI 选择一个实时节点并将其缓存到 Redis 中。
func assignWsURI(ctx context.Context, c *svc.ServiceContext, userID int64) string {
	uid := strconv.FormatInt(userID, 10)
	uri := c.WsLocator.Get(uid)
	if uri == "" {
		return ""
	}
	if err := c.Redis.HsetCtx(ctx, constants.RedisWsServerHashKey, uid, uri); err != nil {
		logx.WithContext(ctx).Errorf("cache ws uri for user %d: %v", userID, err)
	}
	return uri
}
