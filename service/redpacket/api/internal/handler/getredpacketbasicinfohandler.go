// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package handler

import (
	"net/http"

	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/logic"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetRedPacketBasicInfoHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetRedPacketBasicInfoReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := logic.NewGetRedPacketBasicInfoLogic(r.Context(), svcCtx)
		resp, err := l.GetRedPacketBasicInfo(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
