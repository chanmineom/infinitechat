package middleware

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/chanmineom/infinitechat/service/gateway/internal/config"
)

// Cors 写入配置好的 CORS 响应头，并响应预检请求。
type Cors struct {
	conf config.CorsConf
}

// NewCors 构建 CORS 中间件。
func NewCors(conf config.CorsConf) *Cors {
	return &Cors{
		conf: conf,
	}
}

// Handle 包装下一个处理函数。
func (m *Cors) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if m.originAllowed(origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		}
		w.Header().Set("Access-Control-Allow-Methods", strings.Join(m.conf.AllowedMethods, ", "))
		w.Header().Set("Access-Control-Allow-Headers", m.conf.AllowedHeaders)
		w.Header().Set("Access-Control-Allow-Credentials", strconv.FormatBool(m.conf.AllowCredentials))
		w.Header().Set("Access-Control-Max-Age", strconv.Itoa(m.conf.MaxAge))

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next(w, r)
	}
}

func (m *Cors) originAllowed(origin string) bool {
	if origin == "" {
		return false
	}
	for _, allowed := range m.conf.AllowedOrigins {
		if allowed == "*" || allowed == origin {
			return true
		}
	}
	return false
}
