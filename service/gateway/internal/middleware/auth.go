package middleware

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/chanmineom/infinitechat/service/gateway/internal/config"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

const accessTokenKeyPrefix = "access_token:"

type unauthorizedResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Auth 通过查询 Redis 来校验访问令牌。
type Auth struct {
	rdb       *redis.Redis
	whiteList map[string]struct{}
}

// NewAuth 构建鉴权中间件。
func NewAuth(rdb *redis.Redis, conf config.AuthConf) *Auth {
	whiteList := make(map[string]struct{}, len(conf.WhiteList))
	for _, path := range conf.WhiteList {
		whiteList[path] = struct{}{}
	}
	return &Auth{rdb: rdb, whiteList: whiteList}
}

// Handle 为已通过认证的请求注入 X-User-Id。
func (m *Auth) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if _, ok := m.whiteList[path]; ok {
			next(w, r)
			return
		}

		token := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		if token == "" {
			m.unauthorized(w)
			return
		}

		userID, err := m.rdb.Get(accessTokenKeyPrefix + token)
		if err != nil || userID == "" {
			logx.Infof("gateway: invalid token, path=%s", path)
			m.unauthorized(w)
			return
		}

		r.Header.Set("X-User-Id", userID)
		next(w, r)
	}
}

func (m *Auth) unauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(w).Encode(unauthorizedResponse{
		Code:    401,
		Message: "未授权的访问，请提供有效的Token",
	})
}