// Code scaffolded by goctl. Safe to edit.
package pool

import (
	"net/http"

	"gacha_srv/app/admin-gateway/internal/logic/pool"
	"gacha_srv/app/admin-gateway/internal/restx"
	"gacha_srv/app/admin-gateway/internal/svc"
	"gacha_srv/app/play/play"
)

// ListPlayPoolHistoryHandler 统一玩赏池修改历史（gacha.pool:read）。
func ListPlayPoolHistoryHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		poolId, err := restx.PathUint64(r, "poolId")
		if err != nil {
			restx.Error(w, r, err)
			return
		}
		limit, err := restx.QueryUint64(r, "limit")
		if err != nil {
			restx.Error(w, r, err)
			return
		}
		req := &play.ListPlayPoolHistoryReq{PoolId: int64(poolId), Limit: int64(limit)}
		resp, err := pool.NewListPlayPoolHistoryLogic(r.Context(), svcCtx).ListPlayPoolHistory(req)
		if err != nil {
			restx.Error(w, r, err)
			return
		}
		restx.WriteProto(w, r, resp)
	}
}
