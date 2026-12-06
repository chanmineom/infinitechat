package captcha

import (
	"context"
	"errors"
	"fmt"
	"math/rand"

	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/constants"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

// 当验证码不匹配时返回 ErrInvalid。
var ErrInvalid = errors.New("captcha: invalid code")

// Generate 返回一个 6 位数字验证码。
func Generate() string {
	return fmt.Sprintf("%06d", rand.Intn(1000000))
}

// Key 返回账户的 Redis 键。当账户既不是手机号也不是邮箱地址时，它会失败。
func Key(account string) (string, error) {
	switch {
	case constants.PhoneRegexp.MatchString(account):
		return constants.LoginCodePhonePrefix + account, nil
	case constants.EmailRegexp.MatchString(account):
		return constants.LoginCodeEmailPrefix + account, nil
	default:
		return "", errors.New("captcha: unsupported account")
	}
}

// VerifyAndConsume 原子地读取并删除已存储的验证码。
// devPhoneCode 仅在未存储验证码且配置的开发验证码匹配时用于手机账户；请仅在开发环境中配置它。
func VerifyAndConsume(ctx context.Context, rdb *redis.Redis, account, code, devPhoneCode string) error {
	key, err := Key(account)
	if err != nil {
		return err
	}

	// go-zero 的 GetDelCtx 已把 redis.Nil（key 不存在）转成 ("", nil)，
	// 所以这里只需要判断真实错误。
	stored, err := rdb.GetDelCtx(ctx, key)
	if err != nil {
		return fmt.Errorf("captcha: read: %w", err)
	}
	if stored != "" && stored == code {
		return nil
	}

	if constants.PhoneRegexp.MatchString(account) && devPhoneCode != "" && code == devPhoneCode {
		return nil
	}
	return ErrInvalid
}
