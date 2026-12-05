package middleware

import (
	"net/http"

	"github.com/chanmineom/infinitechat/common/errcode"
	"github.com/chanmineom/infinitechat/common/logger"
	"github.com/chanmineom/infinitechat/common/response"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func RecoverMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				if bizErr, ok := err.(errcode.ErrorCode); ok {
					// 系统级错误走 ErrorCode，让 user.go 的 SetErrorHandlerCtx 统一处理
					if bizErr.Code >= 50000 {
						httpx.ErrorCtx(r.Context(), w, bizErr)
						return
					}
					httpx.OkJsonCtx(r.Context(), w, response.Fail(bizErr))
					return
				}
				logger.Errorf("panic recovered: %v", err)
				httpx.ErrorCtx(r.Context(), w, errcode.SystemError)
			}
		}()
		next(w, r)
	}
}
