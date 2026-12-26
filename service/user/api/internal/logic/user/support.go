package user

import (
	"context"
	"errors"
	"strconv"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/captcha"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/model/user"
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

// assignWsURI 选择一个实时节点并返回给客户端。
// 注意：wsServerUri 这个 Redis hash 由 realtime 在真正建立/关闭 WebSocket 时维护，
// 登录时不要写入，否则离线通知会被误判为“用户在线”而丢失。
func assignWsURI(ctx context.Context, c *svc.ServiceContext, userID int64) string {
	uid := strconv.FormatInt(userID, 10)
	_ = ctx
	return c.WsLocator.Get(uid)
}
