package middleware

import (
	"net/http"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// Recover 将意外的 panic 转换为统一的错误封装。
// 业务代码不得依赖 panic 进行控制流。
func Recover(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				logx.WithContext(r.Context()).Errorf("panic recovered: %v", v)
				httpx.ErrorCtx(r.Context(), w, errorx.ErrSystem)
			}
		}()
		next(w, r)
	}
}
