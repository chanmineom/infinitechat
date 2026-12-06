// constants 包存放用户服务的常量。
package constants

import "regexp"

var (
	PhoneRegexp = regexp.MustCompile(`^1[3-9]\d{9}$`)
	EmailRegexp = regexp.MustCompile(`^[a-zA-Z0-9_+&*-]+(?:\.[a-zA-Z0-9_+&*-]+)*@(?:[a-zA-Z0-9-]+\.)+[a-zA-Z]{2,}$`)
)

const (
	PasswordSalt = "USER"

	LoginCodeEmailPrefix = "login_code_email:"
	LoginCodePhonePrefix = "login_code_phone:"
	SmsExpireSeconds     = 5 * 60
)

// 令牌存储键。
const (
	AccessTokenKeyPrefix      = "access_token:"
	RefreshTokenKeyPrefix     = "refresh_token:"
	UserRefreshTokenKeyPrefix = "user:refresh:"
)

// RedisWsServerHashKey 缓存 userId -> websocket uri 的映射。
const RedisWsServerHashKey = "wsServerUri"
