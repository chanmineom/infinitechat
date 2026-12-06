// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package user

import (
	"context"
	"errors"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/captcha"
	userconst "github.com/chanmineom/infinitechat/service/user/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"
	"github.com/redis/go-redis/v9"

	"github.com/zeromicro/go-zero/core/logx"
)

type SendCaptchaLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSendCaptchaLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendCaptchaLogic {
	return &SendCaptchaLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SendCaptchaLogic) SendCaptcha(req *types.SendCaptchaReq) (resp string, err error) {
	key, err := captcha.Key(req.Account)
	if err != nil {
		return "", errorx.ErrPhoneEmail
	}

	existing, err := l.svcCtx.Redis.Get(key)
	if err != nil && !errors.Is(err, redis.Nil) {
		return "", errorx.WithCause(errorx.ErrSystem, err)
	}
	if existing != "" {
		return "发送太频繁,请稍后再试", nil
	}

	code := captcha.Generate()

	if userconst.EmailRegexp.MatchString(req.Account) {
		if err := l.svcCtx.Mailer.SendCode(req.Account, code); err != nil {
			return "", errorx.WithCause(errorx.ErrSystem, err)
		}
	} else {
		// TODO：接入真实的短信服务商。在此之前，验证码只存储在
		// Redis 中，开发环境可通过 Register.DevPhoneCode 使用。
		l.Infof("phone captcha generated for %s", req.Account)
	}

	if err := l.svcCtx.Redis.Setex(key, code, userconst.SmsExpireSeconds); err != nil {
		return "", errorx.WithCause(errorx.ErrSystem, err)
	}
	return "验证码发送成功", nil
}
