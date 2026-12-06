package response

import (
	"context"
	"net/http"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// Body 是每个 HTTP API 的响应封装。
type Body struct {
	Code    int    `json:"code"`
	Data    any    `json:"data"`
	Message string `json:"message"`
}

// Init 将封装安装到 go-zero 的 httpx 包中。
// 在每个 HTTP 服务的 main 中启动服务器之前调用一次。
func Init() {
	httpx.SetOkHandler(func(ctx context.Context, a any) any {
		return &Body{
			Code:    200,
			Data:    a,
			Message: "ok",
		}
	})

	httpx.SetErrorHandlerCtx(func(ctx context.Context, err error) (int, any) {
		if e, ok := errorx.As(err); ok {
			if e.Code >= 50000 {
				logx.WithContext(ctx).Errorf("system error: %v", e)
			} else {
				logx.WithContext(ctx).Infof("business error: %v", e)
			}
			return http.StatusOK, &Body{Code: e.Code, Data: nil, Message: e.Msg}
		}

		logx.WithContext(ctx).Errorf("unhandled error: %v", err)
		return http.StatusInternalServerError, &Body{
			Code:    errorx.ErrSystem.Code,
			Data:    nil,
			Message: errorx.ErrSystem.Msg,
		}
	})
}
