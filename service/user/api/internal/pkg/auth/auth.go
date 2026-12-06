package auth

import (
	"strconv"
	"time"

	"github.com/chanmineom/infinitechat/common/idgen"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
)

// Tokens 是返回给客户端的令牌对。
type Tokens struct {
	AccessToken  string
	RefreshToken string
}

// Issue 为用户创建新的令牌对，并使之前的刷新令牌失效，从而实现单点登录。
func Issue(c *svc.ServiceContext, userID int64) (Tokens, error) {
	userIDStr := strconv.FormatInt(userID, 10)

	refreshKey := constants.UserRefreshTokenKeyPrefix + userIDStr
	if _, err := c.Redis.Del(refreshKey); err != nil {
		return Tokens{}, err
	}

	accessToken, err := c.Tokens.Sign(userID)
	if err != nil {
		return Tokens{}, err
	}
	refreshToken := idgen.NextStr()

	accessTTL := int(c.Config.Auth.AccessExpire)
	if accessTTL <= 0 {
		accessTTL = 30 * 60
	}
	refreshTTL := int(c.Config.Auth.RefreshExpire)
	if refreshTTL <= 0 {
		refreshTTL = 7 * 24 * 60 * 60
	}

	if err := c.Redis.Setex(constants.AccessTokenKeyPrefix+accessToken, userIDStr, accessTTL); err != nil {
		return Tokens{}, err
	}
	if err := c.Redis.Setex(constants.RefreshTokenKeyPrefix+refreshToken, userIDStr, refreshTTL); err != nil {
		return Tokens{}, err
	}
	if err := c.Redis.Setex(refreshKey, refreshToken, refreshTTL); err != nil {
		return Tokens{}, err
	}

	return Tokens{AccessToken: accessToken, RefreshToken: refreshToken}, nil
}

// Refresh 校验刷新令牌并返回其所有者 ID。
func Refresh(c *svc.ServiceContext, refreshToken string) (int64, error) {
	userIDStr, err := c.Redis.Get(constants.RefreshTokenKeyPrefix + refreshToken)
	if err != nil || userIDStr == "" {
		return 0, ErrInvalidRefresh
	}
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		return 0, ErrInvalidRefresh
	}
	return userID, nil
}

// 对于未知的刷新令牌，返回 ErrInvalidRefresh。
var ErrInvalidRefresh = errInvalidRefresh{}

type errInvalidRefresh struct{}

func (errInvalidRefresh) Error() string {
	return "auth: invalid refresh token"
}

// AccessTTL 返回服务使用的访问令牌有效期。
func AccessTTL(c *svc.ServiceContext) time.Duration {
	if c.Config.Auth.AccessExpire <= 0 {
		return 30 * time.Minute
	}
	return time.Duration(c.Config.Auth.AccessExpire) * time.Second
}
