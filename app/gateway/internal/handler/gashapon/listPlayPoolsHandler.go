// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package gashapon

import (
	"net/http"

	"gacha_srv/app/gateway/internal/logic/gashapon"
	"gacha_srv/app/gateway/internal/svc"
	"gacha_srv/app/gateway/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

// ListPlayPoolsHandler 已上线玩法池列表。
func ListPlayPoolsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ListPlayPoolsReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		l := gashapon.NewListPlayPoolsLogic(r.Context(), svcCtx)
		resp, err := l.ListPlayPools(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
