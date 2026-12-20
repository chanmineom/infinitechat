// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package systemnotification

import (
	"net/http"

	"github.com/chanmineom/infinitechat/service/offline/api/internal/logic/systemnotification"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetUnreadNotificationsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetUnreadNotificationsReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := systemnotification.NewGetUnreadNotificationsLogic(r.Context(), svcCtx)
		resp, err := l.GetUnreadNotifications(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
